package ui

import (
	"os"

	"github.com/charmbracelet/huh"
)

func run(f huh.Field) error {
	return huh.NewForm(huh.NewGroup(f)).
		WithAccessible(os.Getenv("ACCESSIBLE") != "").
		Run()
}

func Confirm(title string) (bool, error) {
	ok := true
	err := run(huh.NewConfirm().Title(title).Value(&ok))
	return ok, err
}

func Pick(title string, options []string) (string, error) {
	var v string
	err := run(huh.NewSelect[string]().Title(title).Options(huh.NewOptions(options...)...).Value(&v))
	return v, err
}
