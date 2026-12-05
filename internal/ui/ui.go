package ui

import "github.com/charmbracelet/huh"

func Confirm(title string) (bool, error) {
	ok := true
	err := huh.NewConfirm().Title(title).Value(&ok).Run()
	return ok, err
}

func Pick(title string, options []string) (string, error) {
	var v string
	err := huh.NewSelect[string]().Title(title).Options(huh.NewOptions(options...)...).Value(&v).Run()
	return v, err
}
