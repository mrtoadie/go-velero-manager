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

// Velero läuft standardmäßig in diesem Namespace
const VeleroNamespace = "velero"

func executeCommand(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	output, err := cmd.CombinedOutput()
	return string(output), err
}

func FetchBackups(namespaceFilter string) ([]Backup, error) {
	args := []string{"backup", "get", "-n", VeleroNamespace}

	// Wenn spezifischer Namespace gefiltert werden soll
	if namespaceFilter != "" && namespaceFilter != "all" {
		args = append(args, "--selector", "velero.io/backup-storage-labels.namespace="+namespaceFilter)
	}

	output, err := executeCommand("velero", args...)
	if err != nil {
		fmt.Printf("[DEBUG] velero args: %v\n", args)
		fmt.Printf("[DEBUG] velero output: %s\n", output)
		return nil, fmt.Errorf("velero command failed: %w, output: %s", err, output)
	}

	lines := strings.Split(strings.TrimSpace(output), "\n")
	var backups []Backup

	re := regexp.MustCompile(`^(\S+)\s+(Completed|Failed|Partial|Pending)\s+(\d+)\s+(\d+)\s+(\d{4}-\d{2}-\d{2}\s+\d{2}:\d{2}:\d{2}\s+[+-]\d{4}\s+\w+)\s+(\d+d|\d+h|\d+m|<none>)`)

	for idx, line := range lines {
		line = strings.TrimSpace(line)

		if line == "" ||
			strings.HasPrefix(line, "NAME") ||
			strings.HasPrefix(line, "<none>") ||
			strings.HasPrefix(line, "SELECTOR") {
			continue
		}

		matches := re.FindStringSubmatch(line)
		if matches == nil {
			fmt.Printf("[DEBUG Zeile %d] Kein Match für: %s\n", idx, line)
			continue
		}

		var errors, warnings int
		fmt.Sscanf(matches[3], "%d", &errors)
		fmt.Sscanf(matches[4], "%d", &warnings)

		createdTime, err := time.Parse("2006-01-02 15:04:05 -0700 MST", matches[5])
		if err != nil {
			createdTime, err = time.Parse("2006-01-02 15:04:05 -0700 MST", matches[5])
			if err != nil {
				fmt.Printf("[DEBUG] Konnte Datum parsen für %s: %v (%s)\n", matches[1], err, matches[5])
				continue
			}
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

	fmt.Printf("[DEBUG] FetchBackups returned %d backups\n", len(backups))
	return backups, nil
}

func CreateManualBackup(name, namespace, includes, excludes string) error {
	args := []string{"backup", "create", name, "-n", VeleroNamespace}

	if includes != "" {
		args = append(args, "--include-namespaces="+includes)
	}
	if excludes != "" {
		args = append(args, "--exclude-namespaces="+excludes)
	}

	output, err := executeCommand("velero", args...)
	if err != nil {
		fmt.Printf("[DEBUG] CreateBackup args: %v\n", args)
		fmt.Printf("[DEBUG] CreateBackup output: %s\n", output)
		return fmt.Errorf("backup create failed: %w, output: %s", err, output)
	}

	return nil
}

func DeleteBackups(names []string) map[string]bool {
	results := make(map[string]bool)

	for _, name := range names {
		args := []string{"backup", "delete", name, "--confirm", "-n", VeleroNamespace}
		output, err := executeCommand("velero", args...)
		if err != nil {
			fmt.Printf("[DEBUG] Delete %s failed: %v, output: %s\n", name, err, output)
			results[name] = false
		} else {
			results[name] = true
		}
	}

	return results
}
