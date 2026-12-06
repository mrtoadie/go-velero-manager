// main.go
package main

import (
	"fmt"
	"os"
	"time"

	"github.com/charmbracelet/huh"
	"velero-manager/internal/ui"
	"velero-manager/internal/velero"
)

const itemsPerPage = 10

func main() {
	fmt.Printf("%s=== VELERO-MANAGER ===%s\n", ui.ColBlue, ui.ColReset)

	for {
		choice, err := ui.ShowMainMenu()
		if err != nil {
			break
		}

		switch choice {
		case "list":
			handleListBackups()

		case "manual":
			if err := handleManualBackup(); err != nil {
				ui.PrintError(err.Error())
			}

		case "schedule":
			if err := handleCreateSchedule(); err != nil {
				ui.PrintError(err.Error())
			}

		case "schedules-list":
			handleListSchedules()

		case "delete":
			if err := handleDeleteBackups(); err != nil {
				ui.PrintError(err.Error())
			}

		case "exit":
			fmt.Printf("%sBye!%s\n", ui.ColGreen, ui.ColReset)
			os.Exit(0)
		}

		fmt.Printf("\n%sDrücke Enter für Hauptmenü...%s\n", ui.ColYellow, ui.ColReset)
		fmt.Scanln()
	}
}

func handleListBackups() {
	backups, err := velero.FetchBackups("")
	if err != nil {
		ui.PrintError("Konnte Backups nicht laden: " + err.Error())
		return
	}

	fmt.Printf("[DEBUG] Found %d backups\n", len(backups))

	if len(backups) == 0 {
		ui.PrintWarning("Keine Backups gefunden")

		// Debug: Zeige raw output
		fmt.Printf("\n%sDebug: Raw velero output:%s\n", ui.ColYellow, ui.ColReset)
		rawOutput, _ := velero.ExecuteCommandRaw("velero", "backup", "get")
		fmt.Println(rawOutput)
		return
	}

	ui.PrintHeader(fmt.Sprintf("BACKUP LISTE (%d Backups)", len(backups)))
	fmt.Printf("%s─────────────────────────────────────────────────────────────────────────────%s\n", ui.ColYellow, ui.ColReset)
	fmt.Printf("%-4s | %-35s | %-8s | %-19s | Errors | Warnings\n", "Sta", "NAME", "STATUS", "CREATED")
	fmt.Printf("%s─────────────────────────────────────────────────────────────────────────────%s\n\n", ui.ColYellow, ui.ColReset)

	for _, b := range backups {
		fmt.Printf("  %s\n", ui.FormatBackup(b))
	}
}

func handleManualBackup() error {
	// Get namespaces
	namespaces, err := velero.FetchNamespaces()
	if err != nil {
		return fmt.Errorf("konnte Namespaces nicht abrufen: %v", err)
	}

	// Build namespace options
	nsOpts := make([]huh.Option[string], 0, len(namespaces)+1)
	nsOpts = append(nsOpts, huh.NewOption("Alle Namespaces (default)", "all"))
	for _, ns := range namespaces {
		nsOpts = append(nsOpts, huh.NewOption(ns, ns))
	}

	// Step 1: Backup Name
	backupName, err := ui.InputField("Backup Name", "Eindeutiger Name für dieses Backup", "backup-"+time.Now().Format("20060102"))
	if err != nil {
		return err
	}
	if backupName == "" {
		backupName = "backup-" + time.Now().Format("20060102-150405")
	}

	// Step 2: Namespace
	namespace, err := ui.SelectField("Namespace auswählen", "Welche Namespaces sollen gesichert werden?", nsOpts)
	if err != nil {
		return err
	}

	// Step 3: Includes (optional)
	includes, err := ui.InputField("Inklusive Namespaces", "Komma-getrennte Liste, leer für alle", "prod-api,prod-db")
	if err != nil {
		return err
	}

	// Step 4: Excludes (optional)
	excludes, err := ui.InputField("Exkludierte Namespaces", "Komma-getrennte Liste, leer für keine", "")
	if err != nil {
		return err
	}

	// Confirmation
	fmt.Printf("\n%sZusammenfassung:%s\n", ui.ColYellow, ui.ColReset)
	fmt.Printf("  Name:       %s\n", backupName)
	fmt.Printf("  Namespace:  %s\n", namespace)
	if includes != "" {
		fmt.Printf("  Inklusive:  %s\n", includes)
	}
	if excludes != "" {
		fmt.Printf("  Exkludiert: %s\n", excludes)
	}

	confirmed, err := ui.ConfirmField("Backup jetzt erstellen?")
	if err != nil {
		return err
	}
	if !confirmed {
		fmt.Println("Abgebrochen")
		return nil
	}

	// Execute
	fmt.Printf("\n%sErstelle Backup...%s\n", ui.ColCyan, ui.ColReset)
	err = velero.CreateManualBackup(backupName, namespace, includes, excludes)
	if err != nil {
		return err
	}

	ui.PrintSuccess(fmt.Sprintf("Backup '%s' erfolgreich erstellt", backupName))
	return nil
}

func handleCreateSchedule() error {
	// Get namespaces
	namespaces, err := velero.FetchNamespaces()
	if err != nil {
		return fmt.Errorf("konnte Namespaces nicht abrufen: %v", err)
	}

	// Build namespace options
	nsOpts := make([]huh.Option[string], 0, len(namespaces)+1)
	nsOpts = append(nsOpts, huh.NewOption("Alle Namespaces (default)", "all"))
	for _, ns := range namespaces {
		nsOpts = append(nsOpts, huh.NewOption(ns, ns))
	}

	// Preset schedule options
	presetOpts := []huh.Option[string]{
		huh.NewOption("Jeden Tag um 02:00", "0 2 * * *"),
		huh.NewOption("Jeden Sonntag um 03:00", "0 3 * * 0"),
		huh.NewOption("Jeden Monat am 1. um 04:00", "0 4 1 * *"),
		huh.NewOption("Custom Cron", "__custom__"),
	}

	// Step 1: Schedule Name
	scheduleName, err := ui.InputField("Schedule Name", "Eindeutiger Name für diesen Schedule", "daily-backup")
	if err != nil {
		return err
	}
	if scheduleName == "" {
		return fmt.Errorf("Schedule Name ist erforderlich")
	}

	// Step 2: Namespace
	namespace, err := ui.SelectField("Namespace auswählen", "Welche Namespaces sollen gesichert werden?", nsOpts)
	if err != nil {
		return err
	}

	// Step 3: Schedule
	cron, err := ui.SelectField("Zeitplan auswählen", "Wähle einen Preset oder Custom Cron", presetOpts)
	if err != nil {
		return err
	}

	if cron == "__custom__" {
		cron, err = ui.InputField("Cron Ausdruck", "Format: min hour day month weekday", "0 */6 * * *")
		if err != nil {
			return err
		}
	}

	// Step 4: Includes (optional)
	includes, err := ui.InputField("Inklusive Namespaces", "Komma-getrennte Liste, leer für alle", "prod-api,prod-db")
	if err != nil {
		return err
	}

	// Confirmation
	fmt.Printf("\n%sZusammenfassung:%s\n", ui.ColYellow, ui.ColReset)
	fmt.Printf("  Name:      %s\n", scheduleName)
	fmt.Printf("  Namespace: %s\n", namespace)
	fmt.Printf("  Schedule:  %s\n", cron)
	if includes != "" {
		fmt.Printf("  Inklusive: %s\n", includes)
	}

	confirmed, err := ui.ConfirmField("Schedule jetzt erstellen?")
	if err != nil {
		return err
	}
	if !confirmed {
		fmt.Println("Abgebrochen")
		return nil
	}

	// Execute
	fmt.Printf("\n%sErstelle Schedule...%s\n", ui.ColCyan, ui.ColReset)
	err = velero.CreateSchedule(scheduleName, cron, namespace, includes)
	if err != nil {
		return err
	}

	ui.PrintSuccess(fmt.Sprintf("Schedule '%s' erfolgreich erstellt", scheduleName))
	return nil
}

func handleListSchedules() {
	schedules, err := velero.FetchSchedules()
	if err != nil {
		ui.PrintError("Konnte Schedules nicht laden: " + err.Error())
		return
	}

	if len(schedules) == 0 {
		fmt.Println("Keine Schedules gefunden")
		return
	}

	ui.PrintHeader(fmt.Sprintf("SCHEDULE LISTE (%d Schedules)", len(schedules)))
	fmt.Printf("%s─────────────────────────────────────────────────────────────────────────────%s\n", ui.ColYellow, ui.ColReset)
	fmt.Printf("%-4s | %-30s | %-20s | %-15s | %s\n", "Sta", "NAME", "SCHEDULE", "NAMESPACE", "STATUS")
	fmt.Printf("%s─────────────────────────────────────────────────────────────────────────────%s\n\n", ui.ColYellow, ui.ColReset)

	for _, s := range schedules {
		fmt.Printf("  %s\n", ui.FormatSchedule(s))
	}

	fmt.Printf("\n%sLegende:%s ✓=Aktiv ⏸=Deaktiviert ✗=Fehlgeschlagen%s\n", ui.ColYellow, ui.ColReset, ui.ColReset)
}

func handleDeleteBackups() error {
	backups, err := velero.FetchBackups("")
	if err != nil {
		return fmt.Errorf("konnte Backups nicht laden: %v", err)
	}

	if len(backups) == 0 {
		ui.PrintWarning("Keine Backups zum Löschen")
		return nil
	}

	fmt.Printf("[DEBUG] Building delete options for %d backups\n", len(backups))

	// Build options mit Index
	opts := make([]huh.Option[int], len(backups))
	for i, b := range backups {
		label := ui.FormatBackup(b)
		opts[i] = huh.NewOption(label, i)
		fmt.Printf("[DEBUG] Option %d: %s\n", i, b.Name)
	}

	// Multi-select ohne Pagination
	selectedIndices, err := ui.MultiSelectField[int]("Backups auswählen (Space to toggle, Enter wenn fertig)", opts)
	if err != nil {
		return fmt.Errorf("selection error: %w", err)
	}

	fmt.Printf("[DEBUG] Selected %d backup(s): %v\n", len(selectedIndices), selectedIndices)

	if len(selectedIndices) == 0 {
		fmt.Println("Keine Backups ausgewählt")
		return nil
	}

	// Collect names
	var selectedNames []string
	for _, idx := range selectedIndices {
		if idx >= 0 && idx < len(backups) {
			selectedNames = append(selectedNames, backups[idx].Name)
		}
	}

	// Confirmation
	fmt.Printf("\n%sLöschen von %d Backup(s)?%s\n", ui.ColRed, len(selectedNames), ui.ColReset)
	for _, name := range selectedNames {
		fmt.Printf("  • %s\n", name)
	}
	fmt.Println()

	confirmed, err := ui.ConfirmField("Dieser Vorgang kann nicht rückgängig gemacht werden!")
	if err != nil {
		return err
	}
	if !confirmed {
		fmt.Println("Abgebrochen")
		return nil
	}

	// Batch deletion
	fmt.Printf("\n%sLösche Backups...%s\n\n", ui.ColCyan, ui.ColReset)
	results := velero.DeleteBackups(selectedNames)

	fmt.Printf("%s─────────────────────────────%s\n", ui.ColYellow, ui.ColReset)
	success := 0
	failed := 0
	for name, ok := range results {
		if ok {
			success++
			fmt.Printf("  %s✓ %s%s\n", ui.ColGreen, name, ui.ColReset)
		} else {
			failed++
			fmt.Printf("  %s✗ %s%s\n", ui.ColRed, name, ui.ColReset)
		}
	}

	if failed == 0 {
		ui.PrintSuccess(fmt.Sprintf("Alle %d Backups erfolgreich gelöscht", success))
	} else {
		fmt.Printf("%d/%d erfolgreich, %d fehlgeschlagen\n", success, len(selectedNames), failed)
	}

	return nil
}
