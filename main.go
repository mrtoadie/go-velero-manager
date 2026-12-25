// main.go
package main

import (
	"fmt"
	"os"
	"time"

	"velero-manager/internal/ui"
	"velero-manager/internal/velero"

	"github.com/charmbracelet/huh"
)

var version = "dev"

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "-version", "--version", "version":
			fmt.Printf("velero-manager %s\n", version)
			return
		}
	}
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

		fmt.Printf("\n%sPress Enter to return to the menu...%s\n", ui.ColYellow, ui.ColReset)
		fmt.Scanln()
	}
}

func handleListBackups() {
	backups, err := velero.FetchBackups("")
	if err != nil {
		ui.PrintError("Could not load backups: " + err.Error())
		return
	}

	if len(backups) == 0 {
		ui.PrintWarning("No backups found")
		return
	}

	ui.PrintHeader(fmt.Sprintf("BACKUP LIST (%d backups)", len(backups)))
	fmt.Printf("%s─────────────────────────────────────────────────────────────────────────────%s\n", ui.ColYellow, ui.ColReset)
	fmt.Printf("%-4s | %-35s | %-8s | %-19s | Errors | Warnings\n", "Sta", "NAME", "STATUS", "CREATED")
	fmt.Printf("%s─────────────────────────────────────────────────────────────────────────────%s\n\n", ui.ColYellow, ui.ColReset)

	for _, b := range backups {
		fmt.Printf("  %s\n", ui.FormatBackup(b))
	}
}

func handleManualBackup() error {
	namespaces, err := velero.FetchNamespaces()
	if err != nil {
		return fmt.Errorf("could not fetch namespaces: %v", err)
	}

	nsOpts := make([]huh.Option[string], 0, len(namespaces)+1)
	nsOpts = append(nsOpts, huh.NewOption("All namespaces (default)", "all"))
	for _, ns := range namespaces {
		nsOpts = append(nsOpts, huh.NewOption(ns, ns))
	}

	backupName, err := ui.InputField("Backup name", "Unique name for this backup", "backup-"+time.Now().Format("20060102"))
	if err != nil {
		return err
	}
	if backupName == "" {
		backupName = "backup-" + time.Now().Format("20060102-150405")
	}

	namespace, err := ui.SelectField("Select namespace", "Which namespaces should be backed up?", nsOpts)
	if err != nil {
		return err
	}

	includes, err := ui.InputField("Included namespaces", "Comma-separated list, leave empty for all", "prod-api,prod-db")
	if err != nil {
		return err
	}

	excludes, err := ui.InputField("Excluded namespaces", "Comma-separated list, leave empty for none", "")
	if err != nil {
		return err
	}

	fmt.Printf("\n%sSummary:%s\n", ui.ColYellow, ui.ColReset)
	fmt.Printf("  Name:       %s\n", backupName)
	fmt.Printf("  Namespace:  %s\n", namespace)
	if includes != "" {
		fmt.Printf("  Included:   %s\n", includes)
	}
	if excludes != "" {
		fmt.Printf("  Excluded:   %s\n", excludes)
	}

	confirmed, err := ui.ConfirmField("Create backup now?")
	if err != nil {
		return err
	}
	if !confirmed {
		fmt.Println("Cancelled")
		return nil
	}

	fmt.Printf("\n%sCreating backup...%s\n", ui.ColCyan, ui.ColReset)
	if err := velero.CreateManualBackup(backupName, namespace, includes, excludes); err != nil {
		return err
	}

	ui.PrintSuccess(fmt.Sprintf("Backup '%s' created successfully", backupName))
	return nil
}

func handleCreateSchedule() error {
	namespaces, err := velero.FetchNamespaces()
	if err != nil {
		return fmt.Errorf("could not fetch namespaces: %v", err)
	}

	nsOpts := make([]huh.Option[string], 0, len(namespaces)+1)
	nsOpts = append(nsOpts, huh.NewOption("All namespaces (default)", "all"))
	for _, ns := range namespaces {
		nsOpts = append(nsOpts, huh.NewOption(ns, ns))
	}

	presetOpts := []huh.Option[string]{
		huh.NewOption("Every day at 02:00", "0 2 * * *"),
		huh.NewOption("Every Sunday at 03:00", "0 3 * * 0"),
		huh.NewOption("Monthly on the 1st at 04:00", "0 4 1 * *"),
		huh.NewOption("Custom cron", "__custom__"),
	}

	scheduleName, err := ui.InputField("Schedule name", "Unique name for this schedule", "daily-backup")
	if err != nil {
		return err
	}
	if scheduleName == "" {
		return fmt.Errorf("schedule name is required")
	}

	namespace, err := ui.SelectField("Select namespace", "Which namespaces should be backed up?", nsOpts)
	if err != nil {
		return err
	}

	cron, err := ui.SelectField("Select schedule", "Pick a preset or a custom cron expression", presetOpts)
	if err != nil {
		return err
	}

	if cron == "__custom__" {
		cron, err = ui.InputField("Cron expression", "Format: min hour day month weekday", "0 */6 * * *")
		if err != nil {
			return err
		}
	}

	includes, err := ui.InputField("Included namespaces", "Comma-separated list, leave empty for all", "prod-api,prod-db")
	if err != nil {
		return err
	}

	fmt.Printf("\n%sSummary:%s\n", ui.ColYellow, ui.ColReset)
	fmt.Printf("  Name:      %s\n", scheduleName)
	fmt.Printf("  Namespace: %s\n", namespace)
	fmt.Printf("  Schedule:  %s\n", cron)
	if includes != "" {
		fmt.Printf("  Included:  %s\n", includes)
	}

	confirmed, err := ui.ConfirmField("Create schedule now?")
	if err != nil {
		return err
	}
	if !confirmed {
		fmt.Println("Cancelled")
		return nil
	}

	fmt.Printf("\n%sCreating schedule...%s\n", ui.ColCyan, ui.ColReset)
	if err := velero.CreateSchedule(scheduleName, cron, namespace, includes); err != nil {
		return err
	}

	ui.PrintSuccess(fmt.Sprintf("Schedule '%s' created successfully", scheduleName))
	return nil
}

func handleListSchedules() {
	schedules, err := velero.FetchSchedules()
	if err != nil {
		ui.PrintError("Could not load schedules: " + err.Error())
		return
	}

	if len(schedules) == 0 {
		ui.PrintWarning("No schedules found")
		return
	}

	ui.PrintHeader(fmt.Sprintf("SCHEDULE LIST (%d schedules)", len(schedules)))
	fmt.Printf("%s─────────────────────────────────────────────────────────────────────────────%s\n", ui.ColYellow, ui.ColReset)
	fmt.Printf("%-4s | %-30s | %-20s | %-15s | %s\n", "Sta", "NAME", "SCHEDULE", "NAMESPACE", "STATUS")
	fmt.Printf("%s─────────────────────────────────────────────────────────────────────────────%s\n\n", ui.ColYellow, ui.ColReset)

	for _, s := range schedules {
		fmt.Printf("  %s\n", ui.FormatSchedule(s))
	}

	fmt.Printf("\n%sLegend:%s ✓=Active ⏸=Paused ✗=Failed%s\n", ui.ColYellow, ui.ColReset, ui.ColReset)
}

func handleDeleteBackups() error {
	backups, err := velero.FetchBackups("")
	if err != nil {
		return fmt.Errorf("could not load backups: %v", err)
	}

	if len(backups) == 0 {
		ui.PrintWarning("No backups to delete")
		return nil
	}

	opts := make([]huh.Option[int], len(backups))
	for i, b := range backups {
		opts[i] = huh.NewOption(ui.FormatBackup(b), i)
	}

	selectedIndices, err := ui.MultiSelectField[int]("Select backups (space to toggle, enter when done)", opts)
	if err != nil {
		return fmt.Errorf("selection error: %w", err)
	}

	if len(selectedIndices) == 0 {
		fmt.Println("No backups selected")
		return nil
	}

	var selectedNames []string
	for _, idx := range selectedIndices {
		if idx >= 0 && idx < len(backups) {
			selectedNames = append(selectedNames, backups[idx].Name)
		}
	}

	fmt.Printf("\n%sDelete %d backup(s)?%s\n", ui.ColRed, len(selectedNames), ui.ColReset)
	for _, name := range selectedNames {
		fmt.Printf("  • %s\n", name)
	}
	fmt.Println()

	confirmed, err := ui.ConfirmField("This action cannot be undone!")
	if err != nil {
		return err
	}
	if !confirmed {
		fmt.Println("Cancelled")
		return nil
	}

	fmt.Printf("\n%sDeleting backups...%s\n\n", ui.ColCyan, ui.ColReset)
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
		ui.PrintSuccess(fmt.Sprintf("All %d backups deleted successfully", success))
	} else {
		fmt.Printf("%d/%d succeeded, %d failed\n", success, len(selectedNames), failed)
	}

	return nil
}
