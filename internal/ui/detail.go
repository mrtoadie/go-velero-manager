// internal/ui/detail.go
package ui

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/mrtoadie/go-velero-manager/internal/velero"
)

const maxProblems = 15

func RenderBackupDetail(d *velero.BackupDetail, errs, warns []velero.Problem) {
	fmt.Printf("\n%s\n\n", Paint(ColBlue, "══ BACKUP DETAILS: "+d.Name+" ══"))

	row := func(label, value string) {
		fmt.Printf("  %s %s\n", Paint(ColDim, padRight(label+":", 11)), value)
	}

	row("Phase", Paint(PhaseColor(d.Phase), d.Phase))
	if !d.Started.IsZero() {
		row("Created", d.Started.Local().Format("2006-01-02 15:04"))
	}
	if !d.Started.IsZero() && !d.Completed.IsZero() {
		row("Duration", d.Completed.Sub(d.Started).Round(time.Second).String())
	}
	if !d.Expires.IsZero() {
		row("Expires", fmt.Sprintf("%s  %s",
			d.Expires.Local().Format("2006-01-02 15:04"),
			Paint(ColDim, "("+humanAge(time.Until(d.Expires))+")")))
	}
	row("Namespaces", namespaceSummary(d))
	if d.StorageLocation != "" {
		row("Storage", d.StorageLocation)
	}
	if d.ItemsTotal > 0 {
		row("Items", fmt.Sprintf("%d / %d backed up", d.ItemsBackedUp, d.ItemsTotal))
	}
	row("Errors", Paint(countColor(d.Errors, ColRed), fmt.Sprintf("%d", d.Errors)))
	row("Warnings", Paint(countColor(d.Warnings, ColYellow), fmt.Sprintf("%d", d.Warnings)))

	if d.FailureReason != "" {
		fmt.Printf("\n%s\n  %s\n", Paint(ColRed, "Failure reason:"), d.FailureReason)
	}
	if len(d.ValidationErrors) > 0 {
		fmt.Printf("\n%s\n", Paint(ColRed, "Validation errors:"))
		for i, e := range d.ValidationErrors {
			fmt.Printf("  %2d. %s\n", i+1, e)
		}
	}

	printProblems("Errors from logs", ColRed, errs)
	printProblems("Warnings from logs", ColYellow, warns)

	if d.Errors == 0 && d.Warnings == 0 && len(errs) == 0 && len(warns) == 0 {
		fmt.Printf("\n%s\n", Paint(ColGreen, "  ✓ clean — no errors, no warnings"))
	}
}

func printProblems(title, color string, problems []velero.Problem) {
	if len(problems) == 0 {
		return
	}
	fmt.Printf("\n%s\n", Paint(color, title+":"))
	for i, p := range problems {
		if i == maxProblems {
			fmt.Printf("  %s\n", Paint(ColDim,
				fmt.Sprintf("… and %d more distinct messages", len(problems)-i)))
			break
		}
		suffix := ""
		if p.Count > 1 {
			suffix = Paint(ColDim, fmt.Sprintf("  ×%d", p.Count))
		}
		fmt.Printf("  %2d. %s%s\n", i+1, truncate(p.Message, 100), suffix)
	}
}

// PhaseColor maps Velero backup phases to the family colors
func PhaseColor(phase string) string {
	switch phase {
	case "Completed":
		return ColGreen
	case "PartiallyFailed", "WaitingForPluginOperations", "WaitingForPluginOperationsPartiallyFailed":
		return ColYellow
	case "Failed", "FailedValidation":
		return ColRed
	default:
		return ColCyan
	}
}

func countColor(n int, nonZero string) string {
	if n == 0 {
		return ColDim
	}
	return nonZero
}

func namespaceSummary(d *velero.BackupDetail) string {
	if len(d.IncludedNS) > 0 {
		return strings.Join(d.IncludedNS, ", ")
	}
	if len(d.ExcludedNS) > 0 {
		return "all except " + strings.Join(d.ExcludedNS, ", ")
	}
	return "all namespaces"
}

func truncate(s string, width int) string {
	if utf8.RuneCountInString(s) <= width {
		return s
	}
	r := []rune(s)
	return string(r[:width-1]) + "…"
}

func humanAge(d time.Duration) string {
	neg := d < 0
	if neg {
		d = -d
	}
	var s string
	switch {
	case d >= 24*time.Hour:
		s = fmt.Sprintf("%dd", int(d/(24*time.Hour)))
	case d >= time.Hour:
		s = fmt.Sprintf("%dh", int(d/time.Hour))
	case d >= time.Minute:
		s = fmt.Sprintf("%dm", int(d/time.Minute))
	default:
		s = fmt.Sprintf("%ds", int(d/time.Second))
	}
	if neg {
		return "expired " + s + " ago"
	}
	return s + " left"
}
