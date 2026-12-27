// main.go
package main

import (
	"errors"
	"fmt"
	"os"
	"sort"
	"time"

	"github.com/mrtoadie/go-velero-manager/internal/ui"
	"github.com/mrtoadie/go-velero-manager/internal/velero"

	"github.com/charmbracelet/huh"
)

var version = "dev"

const itemsPerPage = 10

const (
	navNext = -1
	navPrev = -2
	navDone = -3
)

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "-version", "--version", "version":
			fmt.Printf("velero-manager %s\n", version)
			return
		}
	}

	fmt.Println(ui.Paint(ui.ColBlue, "=== VELERO-MANAGER ==="))

	for {
		choice, err := ui.ShowMainMenu()
		if err != nil {
			if errors.Is(err, huh.ErrUserAborted) {
				fmt.Println("Bye!")
				return
			}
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

		case "detail":
			if err := handleBackupDetails(); err != nil {
				ui.PrintError(err.Error())
			}

		case "delete":
			if err := handleDeleteBackups(); err != nil {
				ui.PrintError(err.Error())
			}

		case "exit":
			fmt.Printf("%s\n", ui.Paint(ui.ColGreen, "Bye!"))
			os.Exit(0)
		}

		fmt.Printf("\n%s ", ui.Paint(ui.ColYellow, "Press Enter to return to the menu..."))
		fmt.Scanln()
	}
}

// pageRange returns start/end for page p of total items
func pageRange(p, total int) (int, int) {
	start := p * itemsPerPage
	end := start + itemsPerPage
	if end > total {
		end = total
	}
	return start, end
}

// waitForKey pauses between pages; returns false when the user types q
func waitForKey(msg string) bool {
	fmt.Printf("\n%s ", ui.Paint(ui.ColYellow, msg))
	var answer string
	fmt.Scanln(&answer)
	return answer != "q"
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

	total := len(backups)
	pages := (total + itemsPerPage - 1) / itemsPerPage

	for page := 0; page < pages; page++ {
		start, end := pageRange(page, total)

		ui.PrintHeader(fmt.Sprintf("BACKUP LIST (%d backups) — page %d/%d", total, page+1, pages))
		fmt.Println(ui.BackupHeader())
		fmt.Println(ui.Rule())

		for _, b := range backups[start:end] {
			fmt.Println(ui.FormatBackup(b))
		}

		if page < pages-1 {
			if !waitForKey(fmt.Sprintf("Press Enter for the next page (%d/%d), q to stop:", page+2, pages)) {
				break
			}
		}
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

	excludes, err := ui.InputField("Excluded namespaces", "Comma-separated list, leave empty for none", "kube-system")
	if err != nil {
		return err
	}

	fmt.Printf("\n%s\n", ui.Paint(ui.ColYellow, "Summary:"))
	fmt.Printf("  Name:       %s\n", backupName)
	fmt.Printf("  Namespace:  %s\n", namespaceLabel(namespace))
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

	fmt.Printf("\n%s\n", ui.Paint(ui.ColCyan, "Creating backup..."))
	if err := velero.CreateManualBackup(backupName, namespace, excludes); err != nil {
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

	fmt.Printf("\n%s\n", ui.Paint(ui.ColYellow, "Summary:"))
	fmt.Printf("  Name:      %s\n", scheduleName)
	fmt.Printf("  Namespace: %s\n", namespaceLabel(namespace))
	fmt.Printf("  Schedule:  %s\n", cron)

	confirmed, err := ui.ConfirmField("Create schedule now?")
	if err != nil {
		return err
	}
	if !confirmed {
		fmt.Println("Cancelled")
		return nil
	}

	fmt.Printf("\n%s\n", ui.Paint(ui.ColCyan, "Creating schedule..."))
	if err := velero.CreateSchedule(scheduleName, cron, namespace); err != nil {
		return err
	}

	ui.PrintSuccess(fmt.Sprintf("Schedule '%s' created successfully", scheduleName))
	return nil
}

// namespaceLabel renders the "all" sentinel for humans
func namespaceLabel(ns string) string {
	if ns == "" || ns == "all" {
		return "all namespaces"
	}
	return ns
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
	fmt.Println(ui.ScheduleHeader())
	fmt.Println(ui.Rule())

	for _, s := range schedules {
		fmt.Println(ui.FormatSchedule(s))
	}

	fmt.Printf("\n%s ✓ Active  ⏸ Paused  ✗ Failed\n", ui.Paint(ui.ColDim, "Legend:"))
}

func handleDeleteBackups() error {
	const deleteIndent = "      " // matches huh's "> [ ] " marker width

	backups, err := velero.FetchBackups("")
	if err != nil {
		return fmt.Errorf("could not load backups: %v", err)
	}

	if len(backups) == 0 {
		ui.PrintWarning("No backups to delete")
		return nil
	}

	total := len(backups)
	pages := (total + itemsPerPage - 1) / itemsPerPage
	selected := make(map[int]bool)

	page := 0
	done := false

	for !done {
		start, end := pageRange(page, total)

		opts := make([]huh.Option[int], 0, end-start+3)
		for i := start; i < end; i++ {
			opts = append(opts, huh.NewOption(ui.FormatBackup(backups[i]), i).Selected(selected[i]))
		}
		if page < pages-1 {
			opts = append(opts, huh.NewOption("➡ Next page", navNext))
		}
		if page > 0 {
			opts = append(opts, huh.NewOption("⬅ Previous page", navPrev))
		}
		opts = append(opts, huh.NewOption("✔ Done selecting", navDone))

		title := fmt.Sprintf("Select backups (%d/%d) — space to toggle, enter to confirm", page+1, pages)
		picked, err := ui.MultiSelectField[int](title, opts)
		if err != nil {
			if errors.Is(err, huh.ErrUserAborted) {
				fmt.Println("Cancelled")
				return nil
			}
			return fmt.Errorf("selection error: %w", err)
		}

		// merge this page's selection into the accumulated map
		pickedSet := make(map[int]bool, len(picked))
		for _, v := range picked {
			pickedSet[v] = true
		}
		for i := start; i < end; i++ {
			selected[i] = pickedSet[i]
		}

		switch {
		case pickedSet[navNext]:
			page++
		case pickedSet[navPrev]:
			page--
		default:
			done = true
		}
	}

	var selectedNames []string
	for i := 0; i < total; i++ {
		if selected[i] {
			selectedNames = append(selectedNames, backups[i].Name)
		}
	}

	if len(selectedNames) == 0 {
		fmt.Println("No backups selected")
		return nil
	}

	sort.Strings(selectedNames)

	fmt.Printf("\n%s\n", ui.Paint(ui.ColRed, fmt.Sprintf("Delete %d backup(s)?", len(selectedNames))))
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

	fmt.Printf("\n%s\n\n", ui.Paint(ui.ColCyan, "Deleting backups..."))
	results := velero.DeleteBackups(selectedNames)

	fmt.Println(ui.Paint(ui.ColDim, "─────────────────────────────"))
	success := 0
	failed := 0
	for _, name := range selectedNames {
		if results[name] {
			success++
			fmt.Printf("  %s %s\n", ui.Paint(ui.ColGreen, "✓"), name)
		} else {
			failed++
			fmt.Printf("  %s %s\n", ui.Paint(ui.ColRed, "✗"), name)
		}
	}

	if failed == 0 {
		ui.PrintSuccess(fmt.Sprintf("All %d backups deleted successfully", success))
	} else {
		fmt.Printf("%d/%d succeeded, %d failed\n", success, len(selectedNames), failed)
	}

	return nil
}

const (
	selNext = "__next__"
	selPrev = "__prev__"
)

func handleBackupDetails() error {
	backups, err := velero.FetchBackups("")
	if err != nil {
		return fmt.Errorf("could not load backups: %v", err)
	}
	if len(backups) == 0 {
		ui.PrintWarning("No backups found")
		return nil
	}

	total := len(backups)
	pages := (total + itemsPerPage - 1) / itemsPerPage

	// paged single select
	page := 0
	var choiceName string
	for choiceName == "" {
		start, end := pageRange(page, total)

		opts := make([]huh.Option[string], 0, end-start+2)
		for i := start; i < end; i++ {
			opts = append(opts, huh.NewOption(ui.FormatBackup(backups[i]), backups[i].Name))
		}
		if page < pages-1 {
			opts = append(opts, huh.NewOption("➡ Next page", selNext))
		}
		if page > 0 {
			opts = append(opts, huh.NewOption("⬅ Previous page", selPrev))
		}

		title := fmt.Sprintf("Select backup (%d/%d) — enter to open", page+1, pages)
		sel, err := ui.SelectField(title, "", opts)
		if err != nil {
			if errors.Is(err, huh.ErrUserAborted) {
				fmt.Println("Cancelled")
				return nil
			}
			return err
		}

		switch sel {
		case selNext:
			page++
		case selPrev:
			page--
		default:
			choiceName = sel
		}
	}

	errs, warns, logErr := velero.FetchBackupProblems(choiceName)
	detail, err := velero.FetchBackupDetail(choiceName)
	if err != nil {
		return fmt.Errorf("could not load backup details: %v", err)
	}

	ui.RenderBackupDetail(detail, errs, warns)
	if logErr != nil {
		ui.PrintWarning(fmt.Sprintf("Could not read backup logs: %v", logErr))
	}

	return nil
}
