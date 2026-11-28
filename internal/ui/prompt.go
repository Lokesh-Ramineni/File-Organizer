package ui

import (
	"errors"
	"os"
	"strings"

	"github.com/charmbracelet/huh"
)

// ErrCancelled is returned when the user quits the prompt (Ctrl+C / Esc).
var ErrCancelled = errors.New("cancelled")

const manualOption = "\x00manual"

func PickFolder(folders []string) (string, error) {
	home, _ := os.UserHomeDir()

	opts := make([]huh.Option[string], 0, len(folders)+1)
	for _, f := range folders {
		label := f
		if home != "" && strings.HasPrefix(f, home) {
			label = "~" + strings.TrimPrefix(f, home) // shorter display
		}
		opts = append(opts, huh.NewOption(label, f))
	}
	opts = append(opts, huh.NewOption("Enter a path manually...", manualOption))

	var choice string
	err := huh.NewSelect[string]().
		Title("Which folder do you want to organize?").
		Description("Type / to filter, Enter to select").
		Options(opts...).
		Height(14).
		Filtering(true).
		Value(&choice).
		Run()
	if err != nil {
		if errors.Is(err, huh.ErrUserAborted) {
			return "", ErrCancelled
		}
		return "", err
	}

	if choice != manualOption {
		return choice, nil
	}

	var typed string
	err = huh.NewInput().
		Title("Folder path").
		Value(&typed).
		Run()
	if err != nil {
		if errors.Is(err, huh.ErrUserAborted) {
			return "", ErrCancelled
		}
		return "", err
	}
	return strings.TrimSpace(typed), nil
}

// Confirm asks a yes/no question.
func Confirm(msg string) (bool, error) {
	var ok bool
	err := huh.NewConfirm().
		Title(msg).
		Affirmative("Yes, move them").
		Negative("No").
		Value(&ok).
		Run()
	if err != nil {
		if errors.Is(err, huh.ErrUserAborted) {
			return false, ErrCancelled
		}
		return false, err
	}
	return ok, nil
}
