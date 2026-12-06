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
				Title("VELERO MANAGER - Hauptmenü").
				Description("Wähle eine Aktion:").
				Options(
					huh.NewOption("📋 Backup-Liste anzeigen", "list"),
					huh.NewOption("➕ Manuelles Backup erstellen", "manual"),
					huh.NewOption("⏰ Schedule erstellen", "schedule"),
					huh.NewOption("📅 Schedules anzeigen", "schedules-list"),
					huh.NewOption("❌ Backups löschen", "delete"),
					huh.NewOption("❌ Beenden", "exit"),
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
