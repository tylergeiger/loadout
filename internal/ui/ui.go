package ui

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/charmbracelet/huh"
	"golang.org/x/term"
)

var (
	stdin = bufio.NewReader(os.Stdin)
	// huh's accessible mode re-buffers os.Stdin per prompt, which loses piped
	// input; use our own plain prompts whenever stdin isn't an interactive tty.
	plain = os.Getenv("ACCESSIBLE") != "" || !term.IsTerminal(int(os.Stdin.Fd()))
)

func Confirm(title string) (bool, error) {
	if !plain {
		ok := true
		err := huh.NewForm(huh.NewGroup(huh.NewConfirm().Title(title).Value(&ok))).Run()
		return ok, err
	}
	fmt.Printf("%s [Y/n] ", title)
	line, err := stdin.ReadString('\n')
	if err != nil {
		return false, err
	}
	s := strings.ToLower(strings.TrimSpace(line))
	return s == "" || s == "y" || s == "yes", nil
}

func Pick(title string, options []string) (string, error) {
	if !plain {
		var v string
		err := huh.NewForm(huh.NewGroup(
			huh.NewSelect[string]().Title(title).Options(huh.NewOptions(options...)...).Value(&v),
		)).Run()
		return v, err
	}
	fmt.Println(title)
	for i, o := range options {
		fmt.Printf("%d. %s\n", i+1, o)
	}
	for {
		fmt.Printf("Enter a number between 1 and %d: ", len(options))
		line, err := stdin.ReadString('\n')
		if err != nil {
			return "", err
		}
		if n, err := strconv.Atoi(strings.TrimSpace(line)); err == nil && n >= 1 && n <= len(options) {
			return options[n-1], nil
		}
	}
}
