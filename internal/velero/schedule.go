// internal/velero/schedule.go
package velero

import (
	"encoding/json"
	"fmt"
)

type Schedule struct {
	Name       string
	Status     string
	Schedule   string
	Created    string
	TTL        string
	LastBackup string
}

type scheduleList struct {
	Items []struct {
		Metadata struct {
			Name              string `json:"name"`
			CreationTimestamp string `json:"creationTimestamp"`
		} `json:"metadata"`
		Spec struct {
			Schedule string `json:"schedule"`
			Template struct {
				TTL string `json:"ttl"`
			} `json:"template"`
		} `json:"spec"`
		Status struct {
			Phase      string `json:"phase"`
			LastBackup string `json:"lastBackup"`
		} `json:"status"`
	} `json:"items"`
}

func FetchSchedules() ([]Schedule, error) {
	output, err := executeCommand("velero", "schedule", "get", "-n", VeleroNamespace, "-o", "json")
	if err != nil {
		return nil, fmt.Errorf("velero schedule get failed: %w, output: %s", err, output)
	}

	var list scheduleList
	if err := json.Unmarshal([]byte(output), &list); err != nil {
		return nil, fmt.Errorf("could not parse schedule list: %w", err)
	}

	schedules := make([]Schedule, 0, len(list.Items))
	for _, it := range list.Items {
		status := it.Status.Phase
		if status == "" {
			status = "Pending"
		}
		schedules = append(schedules, Schedule{
			Name:       it.Metadata.Name,
			Status:     status,
			Schedule:   it.Spec.Schedule,
			Created:    it.Metadata.CreationTimestamp,
			TTL:        it.Spec.Template.TTL,
			LastBackup: it.Status.LastBackup,
		})
	}
	return schedules, nil
}

func CreateSchedule(name, cron, namespace string) error {
	args := []string{"schedule", "create", name, "--schedule=" + cron, "-n", VeleroNamespace}

	if namespace != "" && namespace != "all" {
		args = append(args, "--include-namespaces="+namespace)
	}

	output, err := executeCommand("velero", args...)
	if err != nil {
		return fmt.Errorf("schedule create failed: %w, output: %s", err, output)
	}

	return nil
}

func PauseSchedule(name string) error {
	_, err := executeCommand("velero", "schedule", "pause", name, "-n", VeleroNamespace)
	return err
}

func ResumeSchedule(name string) error {
	_, err := executeCommand("velero", "schedule", "resume", name, "-n", VeleroNamespace)
	return err
}

func DeleteSchedule(name string) error {
	_, err := executeCommand("velero", "schedule", "delete", name, "--confirm", "-n", VeleroNamespace)
	return err
}
