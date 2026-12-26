// internal/velero/detail.go
package velero

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Problem is one distinct error/warning message from the backup logs
type Problem struct {
	Message string
	Count   int
}

type BackupDetail struct {
	Name             string
	Phase            string
	FailureReason    string
	ValidationErrors []string
	Errors           int
	Warnings         int
	Started          time.Time
	Completed        time.Time
	Expires          time.Time
	StorageLocation  string
	IncludedNS       []string
	ExcludedNS       []string
	ItemsTotal       int
	ItemsBackedUp    int
}

// FetchBackupDetail reads the Backup custom resource as JSON — no text parsing
func FetchBackupDetail(name string) (*BackupDetail, error) {
	output, err := executeCommand("kubectl", "get", "backups.velero.io", name,
		"-n", VeleroNamespace, "-o", "json")
	if err != nil {
		return nil, fmt.Errorf("kubectl get backup failed: %w, output: %s", err, output)
	}

	var raw struct {
		Spec struct {
			StorageLocation    string   `json:"storageLocation"`
			IncludedNamespaces []string `json:"includedNamespaces"`
			ExcludedNamespaces []string `json:"excludedNamespaces"`
		} `json:"spec"`
		Status struct {
			Phase               string    `json:"phase"`
			FailureReason       string    `json:"failureReason"`
			ValidationErrors    []string  `json:"validationErrors"`
			Errors              int       `json:"errors"`
			Warnings            int       `json:"warnings"`
			StartTimestamp      time.Time `json:"startTimestamp"`
			CompletionTimestamp time.Time `json:"completionTimestamp"`
			Expiration          time.Time `json:"expiration"`
			Progress            struct {
				TotalItems    int `json:"totalItems"`
				ItemsBackedUp int `json:"itemsBackedUp"`
			} `json:"progress"`
		} `json:"status"`
	}

	if err := json.Unmarshal([]byte(output), &raw); err != nil {
		return nil, fmt.Errorf("could not parse backup %s: %w", name, err)
	}

	return &BackupDetail{
		Name:             name,
		Phase:            raw.Status.Phase,
		FailureReason:    raw.Status.FailureReason,
		ValidationErrors: raw.Status.ValidationErrors,
		Errors:           raw.Status.Errors,
		Warnings:         raw.Status.Warnings,
		Started:          raw.Status.StartTimestamp,
		Completed:        raw.Status.CompletionTimestamp,
		Expires:          raw.Status.Expiration,
		StorageLocation:  raw.Spec.StorageLocation,
		IncludedNS:       raw.Spec.IncludedNamespaces,
		ExcludedNS:       raw.Spec.ExcludedNamespaces,
		ItemsTotal:       raw.Status.Progress.TotalItems,
		ItemsBackedUp:    raw.Status.Progress.ItemsBackedUp,
	}, nil
}

var logMsgRe = regexp.MustCompile(`msg="((?:[^"\\]|\\.)*)"`)

// FetchBackupProblems condenses the backup log into deduplicated,
// frequency-sorted error and warning messages
func FetchBackupProblems(name string) (errs, warns []Problem, err error) {
	output, err := executeCommand("velero", "backup", "logs", name, "-n", VeleroNamespace)
	if err != nil {
		return nil, nil, fmt.Errorf("backup logs failed: %w", err)
	}

	errCounts := map[string]int{}
	warnCounts := map[string]int{}

	for _, line := range strings.Split(output, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		var target map[string]int
		switch {
		case strings.Contains(trimmed, "level=error"):
			target = errCounts
		case strings.Contains(trimmed, "level=warning"):
			target = warnCounts
		default:
			continue
		}

		msg := trimmed
		if m := logMsgRe.FindStringSubmatch(trimmed); m != nil {
			msg = m[1]
		}
		target[msg]++
	}

	return sortedProblems(errCounts), sortedProblems(warnCounts), nil
}

func sortedProblems(counts map[string]int) []Problem {
	out := make([]Problem, 0, len(counts))
	for msg, n := range counts {
		out = append(out, Problem{Message: msg, Count: n})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Message < out[j].Message
	})
	return out
}
