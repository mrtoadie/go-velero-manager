// internal/ui/formatters.go
package ui

import (
	"fmt"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/mrtoadie/go-velero-manager/internal/velero"
)

// kube-tools family palette (256-color, same as kubediff/clustercheck)
const (
	ColReset  = "\033[0m"
	ColBold   = "\033[1m"
	ColDim    = "\033[38;5;244m"
	ColRed    = "\033[38;5;203m"
	ColGreen  = "\033[38;5;114m"
	ColYellow = "\033[38;5;179m"
	ColBlue   = "\033[38;5;110m" // #87afaf
	ColCyan   = "\033[38;5;116m"
)

// colors auto-disable when piped, like clustercheck does
var colorEnabled = func() bool {
	fi, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}()

func Paint(color, s string) string {
	if !colorEnabled || color == "" {
		return s
	}
	return color + s + ColReset
}

func StatusColor(status string) string {
	switch status {
	case "Completed", "Enabled":
		return ColGreen
	case "Partial", "Pending":
		return ColYellow
	case "Failed", "Error":
		return ColRed
	case "Disabled":
		return ColDim
	default:
		return ""
	}
}

// rune-aware so multi-byte names don't shift the columns
func padRight(s string, width int) string {
	n := utf8.RuneCountInString(s)
	if n > width {
		r := []rune(s)
		s = string(r[:width-1]) + "…"
		n = width
	}
	return s + strings.Repeat(" ", width-n)
}

const (
	nameWidth   = 36
	statusWidth = 10
	dateWidth   = 16
	numWidth    = 4
)

// joinRow keeps header and data rows on the exact same cell width
func joinRow(cells ...string) string {
	return strings.Join(cells, " │ ")
}

func BackupHeader() string {
	return joinRow(
		padRight("NAME", nameWidth),
		padRight("STATUS", statusWidth),
		padRight("CREATED", dateWidth),
		padRight("ERR", numWidth),
		padRight("WRN", numWidth),
	)
}

func ScheduleHeader() string {
	return joinRow(
		padRight("NAME", 24),
		padRight("STATUS", statusWidth),
		padRight("SCHEDULE", 14),
		padRight("LAST BACKUP", dateWidth),
	)
}

func Rule() string {
	width := nameWidth + statusWidth + dateWidth + numWidth + numWidth + 4*3
	return Paint(ColDim, strings.Repeat("─", width))
}

func FormatBackup(b velero.Backup) string {
	dateStr := "—"
	if !b.CreatedTime.IsZero() {
		dateStr = b.CreatedTime.Format("2006-01-02 15:04")
	}

	errStr, wrnStr := "", ""
	if b.Errors > 0 {
		errStr = fmt.Sprintf("%d", b.Errors)
	}
	if b.Warnings > 0 {
		wrnStr = fmt.Sprintf("%d", b.Warnings)
	}

	return joinRow(
		padRight(b.Name, nameWidth),
		Paint(StatusColor(b.Status), padRight(b.Status, statusWidth)),
		padRight(dateStr, dateWidth),
		padRight(errStr, numWidth),
		padRight(wrnStr, numWidth),
	)
}

func FormatSchedule(s velero.Schedule) string {
	last := s.LastBackup
	if last == "" {
		last = "—"
	}
	if len(last) > dateWidth {
		last = last[:dateWidth]
	}

	return joinRow(
		padRight(s.Name, 24),
		Paint(StatusColor(s.Status), padRight(s.Status, statusWidth)),
		padRight(s.Schedule, 14),
		padRight(last, dateWidth),
	)
}

func PrintHeader(title string) {
	fmt.Printf("\n%s\n\n", Paint(ColBlue, "══ "+title+" ══"))
}

func PrintSuccess(msg string) {
	fmt.Printf("%s %s\n", Paint(ColGreen, "✓"), msg)
}

func PrintError(msg string) {
	fmt.Printf("%s %s\n", Paint(ColRed, "✗ ERROR:"), msg)
}

func PrintWarning(msg string) {
	fmt.Printf("%s %s\n", Paint(ColYellow, "⚠ WARNING:"), msg)
}
