// internal/ui/form.go
package ui

import (
	"github.com/charmbracelet/huh"
)

func ShowMainMenu() (string, error) {
	var choice string

	err := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("VELERO MANAGER - Main Menu").
				Description("Choose an action:").
				Options(
					huh.NewOption("○ List backups", "list"),
					huh.NewOption("○ Create manual backup", "manual"),
					huh.NewOption("○ Create schedule", "schedule"),
					huh.NewOption("○ List schedules", "schedules-list"),
					huh.NewOption("○ Backup details", "detail"),
					huh.NewOption("○ Delete backups", "delete"),
					huh.NewOption("○ Quit", "exit"),
				).
				Value(&choice),
		).WithTheme(huh.ThemeBase16()),
	).Run()

	return choice, err
}

func InputField(title, description, placeholder string) (string, error) {
	var value string

	err := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title(title).
				Description(description).
				Placeholder(placeholder).
				Value(&value),
		).WithTheme(huh.ThemeBase16()),
	).Run()

	return value, err
}

func SelectField(title, description string, options []huh.Option[string]) (string, error) {
	var value string

	err := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title(title).
				Description(description).
				Options(options...).
				Value(&value),
		).WithTheme(huh.ThemeBase16()),
	).Run()

	return value, err
}

func ConfirmField(title string) (bool, error) {
	var confirmed bool

	err := huh.NewForm(
		huh.NewGroup(
			huh.NewConfirm().
				Title(title).
				Value(&confirmed),
		).WithTheme(huh.ThemeBase16()),
	).Run()

	return confirmed, err
}

func MultiSelectField[T comparable](title string, options []huh.Option[T]) ([]T, error) {
	var values []T

	err := huh.NewForm(
		huh.NewGroup(
			huh.NewMultiSelect[T]().
				Title(title).
				Options(options...).
				Value(&values).
				Limit(0),
		).WithTheme(huh.ThemeBase16()),
	).Run()

	return values, err
}
