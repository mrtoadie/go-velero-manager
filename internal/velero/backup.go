// internal/velero/backup.go
package velero

import (
	"fmt"
	"os/exec"
	"regexp"
	"sort"
	"strings"
	"time"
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

// Velero runs in this namespace by default
const VeleroNamespace = "velero"

func executeCommand(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	output, err := cmd.CombinedOutput()
	return string(output), err
}

// parseCreatedTime handles the date formats the velero CLI emits
func parseCreatedTime(s string) time.Time {
	layouts := []string{
		"2006-01-02 15:04:05 -0700 MST",
		"2006-01-02 15:04:05 -0700",
		"2006-01-02 15:04:05 MST",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t
		}
	}
	return time.Time{}
}

func FetchBackups(namespaceFilter string) ([]Backup, error) {
	args := []string{"backup", "get", "-n", VeleroNamespace}

	// Optional namespace filter
	if namespaceFilter != "" && namespaceFilter != "all" {
		args = append(args, "--selector", "velero.io/backup-storage-labels.namespace="+namespaceFilter)
	}

	output, err := executeCommand("velero", args...)
	if err != nil {
		return nil, fmt.Errorf("velero command failed: %w, output: %s", err, output)
	}

	lines := strings.Split(strings.TrimSpace(output), "\n")
	var backups []Backup

	re := regexp.MustCompile(`^(\S+)\s+(Completed|Failed|Partial|Pending)\s+(\d+)\s+(\d+)\s+(\d{4}-\d{2}-\d{2}\s+\d{2}:\d{2}:\d{2}\s+[+-]\d{4}\s+\w+)\s+(\d+d|\d+h|\d+m|<none>)`)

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

		var errors, warnings int
		fmt.Sscanf(matches[3], "%d", &errors)
		fmt.Sscanf(matches[4], "%d", &warnings)

		backups = append(backups, Backup{
			Name:        matches[1],
			Status:      matches[2],
			Errors:      errors,
			Warnings:    warnings,
			Created:     matches[5],
			CreatedTime: parseCreatedTime(matches[5]),
			Expires:     matches[6],
		})
	}

	// Newest first; entries with an unparsable date end up last
	sort.Slice(backups, func(i, j int) bool {
		return backups[i].CreatedTime.After(backups[j].CreatedTime)
	})

	return backups, nil
}

func CreateManualBackup(name, namespace, excludes string) error {
	args := []string{"backup", "create", name, "-n", VeleroNamespace}

	// "all" is the default and needs no flag
	if namespace != "" && namespace != "all" {
		args = append(args, "--include-namespaces="+namespace)
	}
	if excludes != "" {
		args = append(args, "--exclude-namespaces="+excludes)
	}

	output, err := executeCommand("velero", args...)
	if err != nil {
		return fmt.Errorf("backup create failed: %w, output: %s", err, output)
	}

	return nil
}

func DeleteBackups(names []string) map[string]bool {
	results := make(map[string]bool)

	for _, name := range names {
		args := []string{"backup", "delete", name, "--confirm", "-n", VeleroNamespace}
		if _, err := executeCommand("velero", args...); err != nil {
			results[name] = false
		} else {
			results[name] = true
		}
	}

	return results
}

// DescribeBackup returns the full `velero backup describe` output for one backup
func DescribeBackup(name string) (string, error) {
	output, err := executeCommand("velero", "backup", "describe", name, "--details", "-n", VeleroNamespace)
	if err != nil {
		return "", fmt.Errorf("backup describe failed: %w, output: %s", err, output)
	}
	return output, nil
}

// BackupLogs returns the velero log output for one backup
func BackupLogs(name string) (string, error) {
	output, err := executeCommand("velero", "backup", "logs", name, "-n", VeleroNamespace)
	if err != nil {
		return "", fmt.Errorf("backup logs failed: %w, output: %s", err, output)
	}
	return output, nil
}
