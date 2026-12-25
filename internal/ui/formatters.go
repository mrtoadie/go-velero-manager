// internal/ui/formatters.go
package ui

import (
	"fmt"

	"velero-manager/internal/velero"
)

const (
	ColReset  = "\033[0m"
	ColRed    = "\033[31m"
	ColGreen  = "\033[32m"
	ColYellow = "\033[33m"
	ColBlue   = "\033[34m"
	ColCyan   = "\033[36m"
)

func FormatBackup(b velero.Backup) string {
	dateStr := "-"
	if !b.CreatedTime.IsZero() {
		dateStr = b.CreatedTime.Format("2006-01-02 15:04")
	}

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

	return fmt.Sprintf("%s | %-35s | %-8s | %s |%s%s",
		statusEmoji, b.Name, b.Status, dateStr, errorIndicator, warningIndicator)
}

func FormatSchedule(s velero.Schedule) string {
	statusEmoji := "✓"
	if s.Status == "Disabled" {
		statusEmoji = "⏸"
	} else if s.Status == "Failed" {
		statusEmoji = "✗"
	}

	return fmt.Sprintf("%s | %-30s | %-20s | %-15s | %s",
		statusEmoji, s.Name, s.Cron, s.Template, s.Status)
}

func PrintHeader(title string) {
	fmt.Printf("\n%s=== %s ===%s\n\n", ColBlue, title, ColReset)
}

func PrintSuccess(msg string) {
	fmt.Printf("%s✓ %s%s\n", ColGreen, msg, ColReset)
}

func PrintError(msg string) {
	fmt.Printf("%s✗ ERROR:%s %s\n", ColRed, ColReset, msg)
}

func PrintWarning(msg string) {
	fmt.Printf("%s⚠ WARNING:%s %s\n", ColYellow, ColReset, msg)
}
