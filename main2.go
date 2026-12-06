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

// Check whether an index is already selected
func isSelected(selected []int, idx int) bool {
	for _, s := range selected {
		if s == idx {
			return true
		}
	}
	return false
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

	// Calculate total pages
	totalPages := (len(allBackups) + itemsPerPage - 1) / itemsPerPage

	// Main pagination loop
	for {
		startIdx := currentPage * itemsPerPage
		endIdx := startIdx + itemsPerPage
		if endIdx > len(allBackups) {
			endIdx = len(allBackups)
		}

		var selectedOption string
		var quit bool

		// Build menu: all backups of the current page as toggle options
		menuOpts := make([]huh.Option[string], 0, itemsPerPage+3)

		for i := startIdx; i < endIdx; i++ {
			checkbox := "[ ]"
			if isSelected(globalSelectedIndexes, i) {
				checkbox = "[x]"
			}
			menuOpts = append(menuOpts, huh.NewOption(
				fmt.Sprintf("%s %s", checkbox, formatBackupLabel(allBackups[i])),
				fmt.Sprintf("__sel_%d__", i),
			))
		}

		// Navigation options
		menuOpts = append(menuOpts,
			huh.NewOption("← Previous Page", "__prev__"),
			huh.NewOption("→ Next Page", "__next__"),
			huh.NewOption("✓ Done - Proceed to Delete", "__done__"),
		)

		err := huh.NewForm(
			huh.NewGroup(
				huh.NewSelect[string]().
					Title(fmt.Sprintf("Page %d/%d | Select backups to delete", currentPage+1, totalPages)).
					Description(fmt.Sprintf("Total: %d backups | Selected so far: %d", len(allBackups), len(globalSelectedIndexes))).
					Options(menuOpts...).
					Value(&selectedOption),
			).WithTheme(huh.ThemeBase16()),
		).Run()

		if err != nil {
			fmt.Println(ColGreen, "\nBye...")
			os.Exit(0)
		}

		switch selectedOption {
		case "__prev__":
			if currentPage > 0 {
				currentPage--
			}

		case "__next__":
			if currentPage < totalPages-1 {
				currentPage++
			}

		case "__done__":
			quit = true

		default:
			// Handle individual item selection (__sel_X__)
			if strings.HasPrefix(selectedOption, "__sel_") {
				idxStr := strings.TrimSuffix(strings.TrimPrefix(selectedOption, "__sel_"), "__")
				idx := -1
				fmt.Sscanf(idxStr, "%d", &idx)

				if idx >= 0 && idx < len(allBackups) {
					// Toggle selection
					if isSelected(globalSelectedIndexes, idx) {
						globalSelectedIndexes = removeSelected(globalSelectedIndexes, idx)
					} else {
						globalSelectedIndexes = append(globalSelectedIndexes, idx)
					}
				}
			}
		}

		if quit {
			break
		}
	}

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
				Title(fmt.Sprintf("%d Really delete backup(s)?", len(selectedNames))).
				Description(fmt.Sprintf("Selected:\n • %s This action is irrevocable!", backupList)).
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
		fmt.Printf("  [%d/%d] %s... ", success+failed+1, len(selectedNames), backupName)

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
