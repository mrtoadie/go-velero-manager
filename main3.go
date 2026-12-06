// Autor: 	MrToadie
// GitHub: 	https://github.com/mrtoadie/
// Repo: 	https://github.com/mrtoadie/go-velero-manager
// License: MIT
// last modification: September 27 2026
package main

import (
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/huh"
)

const (
	ColReset  = "\033[0m"
	ColRed    = "\033[31m"
	ColGreen  = "\033[32m"
	ColYellow = "\033[33m"
	ColBlue   = "\033[34m"
)

type Backup struct {
	Name        string
	Status      string
	Errors      int
	Warnings    int
	Created     string
	CreatedTime time.Time
	Expires     string
}

// Pagination config
const itemsPerPage = 10

func executeCommand(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	output, err := cmd.CombinedOutput()
	return string(output), err
}

func fetchBackupsDetailed() ([]Backup, error) {
	output, err := executeCommand("velero", "backup", "get")
	if err != nil {
		fmt.Printf("Warning: %s\n", err)
	}

	lines := strings.Split(strings.TrimSpace(output), "\n")
	var backups []Backup

	re := regexp.MustCompile(`^(\S+)\s+(Completed|Failed|Partial|Pending)\s+(\d+)\s+(\d+)\s+(\d{4}-\d{2}-\d{2}\s+\d{2}:\d{2}:\d{2}\s+[+-]\d{4}\s+\w+)\s+(\d+d|\d+h|\d+m)`)

	for _, line := range lines {
		line = strings.TrimSpace(line)

		if line == "" ||
			strings.HasPrefix(line, "NAME") ||
			strings.HasPrefix(line, "<none>") ||
			strings.HasPrefix(line, "SELECTOR") {
			continue
		}

		matches := re.FindStringSubmatch(line)
		if matches == nil {
			continue
		}

		errors := 0
		warnings := 0
		fmt.Sscanf(matches[3], "%d", &errors)
		fmt.Sscanf(matches[4], "%d", &warnings)

		createdTime, err := time.Parse("2006-01-02 15:04:05 -0700 MST", matches[5])
		if err != nil {
			fmt.Printf("Could not parse date for %s: %s\n", matches[1], matches[5])
			continue
		}

		backups = append(backups, Backup{
			Name:        matches[1],
			Status:      matches[2],
			Errors:      errors,
			Warnings:    warnings,
			Created:     matches[5],
			CreatedTime: createdTime,
			Expires:     matches[6],
		})
	}

	sort.Slice(backups, func(i, j int) bool {
		return backups[i].CreatedTime.After(backups[j].CreatedTime)
	})

	return backups, nil
}

func formatBackupLabel(b Backup) string {
	dateStr := b.CreatedTime.Format("2006-01-02 15:04")

	statusEmoji := "✓"
	if b.Status == "Failed" {
		statusEmoji = "✗"
	} else if b.Status == "Partial" {
		statusEmoji = "⚠️"
	}

	errorIndicator := ""
	if b.Errors > 0 {
		errorIndicator = fmt.Sprintf(" ERR:%d", b.Errors)
	}

	warningIndicator := ""
	if b.Warnings > 0 {
		warningIndicator = fmt.Sprintf(" WRN:%d", b.Warnings)
	}

	label := fmt.Sprintf("%s | %-35s | %-8s | %s | %s%s%s",
		statusEmoji, b.Name, b.Status, dateStr, errorIndicator, warningIndicator)
	return label
}

// Remove an index from the selection
func removeSelected(selected []int, idx int) []int {
	for i, s := range selected {
		if s == idx {
			return append(selected[:i], selected[i+1:]...)
		}
	}
	return selected
}

func main() {
	fmt.Printf("%s=== VELERO-MANAGER ===%s\n", ColBlue, ColReset)
	fmt.Println("\nLoading Backups from Velero...")

	allBackups, err := fetchBackupsDetailed()
	fmt.Printf("%sFound %d backup(s)%s\n\n", ColYellow, len(allBackups), ColReset)
	if err != nil {
		fmt.Printf("Error: %s\n", err)
		os.Exit(1)
	}

	if len(allBackups) == 0 {
		fmt.Println("No backups found!")
		fmt.Println("Note: 'velero backup get' runs in the current namespace.")
		os.Exit(0)
	}

	// Global selection tracking across all pages
	var globalSelectedIndexes []int
	currentPage := 0

	totalPages := (len(allBackups) + itemsPerPage - 1) / itemsPerPage

	for {
		startIdx := currentPage * itemsPerPage
		endIdx := startIdx + itemsPerPage
		if endIdx > len(allBackups) {
			endIdx = len(allBackups)
		}

		// Build options for this page (value = GLOBAL index)
		opts := make([]huh.Option[int], 0, endIdx-startIdx)
		for i := startIdx; i < endIdx; i++ {
			opts = append(opts, huh.NewOption(formatBackupLabel(allBackups[i]), i))
		}

		// Pre-seed page selections from global selection
		pageSelections := []int{}
		for _, g := range globalSelectedIndexes {
			if g >= startIdx && g < endIdx {
				pageSelections = append(pageSelections, g)
			}
		}

		// Step 1: MultiSelect for this page (like original main.go)
		if err := huh.NewForm(
			huh.NewGroup(
				huh.NewMultiSelect[int]().
					Title(fmt.Sprintf("Page %d/%d | Select backups (Space to toggle)", currentPage+1, totalPages)).
					Description(fmt.Sprintf("Total: %d | Selected (all pages): %d | Press Enter when done with this page",
						len(allBackups), len(globalSelectedIndexes))).
					Options(opts...).
					Limit(0).
					Value(&pageSelections),
			).WithTheme(huh.ThemeBase16()),
		).Run(); err != nil {
			fmt.Println(ColGreen, "\nBye...")
			os.Exit(0)
		}

		// Merge: replace all page indexes in global with current pageSelections
		for i := startIdx; i < endIdx; i++ {
			globalSelectedIndexes = removeSelected(globalSelectedIndexes, i)
		}
		globalSelectedIndexes = append(globalSelectedIndexes, pageSelections...)

		// Step 2: Navigation after MultiSelect
		var navChoice string

		// Build navigation options dynamically
		navOpts := []huh.Option[string]{}

		if currentPage < totalPages-1 {
			navOpts = append(navOpts, huh.NewOption("→ Next Page", "__next__"))
		}
		if currentPage > 0 {
			navOpts = append(navOpts, huh.NewOption("← Previous Page", "__prev__"))
		}
		navOpts = append(navOpts, huh.NewOption("✓ Done - Proceed to Delete", "__done__"))

		if err := huh.NewForm(
			huh.NewGroup(
				huh.NewSelect[string]().
					Title(fmt.Sprintf("Page %d/%d Complete | Where to Next?", currentPage+1, totalPages)).
					Description(fmt.Sprintf("Currently selected: %d backups | Choose action below",
						len(globalSelectedIndexes))).
					Options(navOpts...).
					Value(&navChoice),
			).WithTheme(huh.ThemeBase16()),
		).Run(); err != nil {
			fmt.Println(ColGreen, "\nBye...")
			os.Exit(0)
		}

		switch navChoice {
		case "__prev__":
			currentPage--

		case "__next__":
			currentPage++

		case "__done__":
			goto selectionDone
		}
	}

selectionDone:
	if len(globalSelectedIndexes) == 0 {
		fmt.Println("No backups selected")
		os.Exit(0)
	}

	// Collect selected backups
	var selectedNames []string
	for _, idx := range globalSelectedIndexes {
		if idx >= 0 && idx < len(allBackups) {
			selectedNames = append(selectedNames, allBackups[idx].Name)
		}
	}

	// Confirmation
	backupList := strings.Join(selectedNames, "\n  • ")
	var confirmed bool
	if err := huh.NewForm(
		huh.NewGroup(
			huh.NewConfirm().
				Title(fmt.Sprintf("Really delete %d backup(s)?", len(selectedNames))).
				Description(fmt.Sprintf("Selected:\n • %s\n\nThis action is irrevocable!", backupList)).
				Value(&confirmed),
		),
	).Run(); err != nil {
		os.Exit(0)
	}

	if !confirmed {
		fmt.Println("Deletion process aborted")
		os.Exit(0)
	}

	// Batch deletion
	fmt.Printf("\nDelete %d backup(s)...\n\n", len(selectedNames))
	failed := 0
	success := 0

	for _, backupName := range selectedNames {
		fmt.Printf("  [%d/%d] %s... ", success+failed+1, len(allBackups), backupName)

		if _, err := executeCommand("velero", "backup", "delete", backupName, "--confirm"); err != nil {
			fmt.Printf("ERROR: %v\n", err)
			failed++
		} else {
			fmt.Printf("OK\n")
			success++
		}
	}

	// Summary
	fmt.Printf("\n─────────────────────────────\n")
	if failed == 0 {
		fmt.Printf("All %d backups successfully deleted!\n", success)
	} else {
		fmt.Printf("%d/%d succeeded, %d failed\n", success, len(selectedNames), failed)
		os.Exit(1)
	}
}
