// internal/velero/schedule.go
package velero

import (
	"fmt"
	"strings"
)

type Schedule struct {
	Name      string
	Cron      string
	Template  string
	Namespace string
	Status    string
}

func FetchSchedules() ([]Schedule, error) {
	output, err := executeCommand("velero", "schedule", "get", "-n", VeleroNamespace)
	if err != nil {
		return nil, err
	}

	var schedules []Schedule
	lines := strings.Split(strings.TrimSpace(output), "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "NAME") || strings.HasPrefix(line, "<none>") {
			continue
		}

		parts := strings.Fields(line)
		if len(parts) >= 4 {
			schedules = append(schedules, Schedule{
				Name:     parts[0],
				Cron:     parts[1],
				Template: parts[2],
				Status:   parts[3],
			})
		}
	}

	return schedules, nil
}

func CreateSchedule(name, cron, namespace, includes string) error {
	args := []string{"schedule", "create", name, "--schedule=" + cron, "-n", VeleroNamespace}

	if includes != "" {
		args = append(args, "--include-namespaces="+includes)
	}

	output, err := executeCommand("velero", args...)
	if err != nil {
		fmt.Printf("[DEBUG] CreateSchedule args: %v\n", args)
		fmt.Printf("[DEBUG] CreateSchedule output: %s\n", output)
		return err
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
