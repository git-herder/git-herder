package console

import (
	"fmt"
	"os"
	"strings"

	"atomicgo.dev/keyboard"
	"atomicgo.dev/keyboard/keys"
	"github.com/pterm/pterm"
	"golang.org/x/term"
)

// Choose задаёт один вопрос и принимает ровно один ответ.
// Enter берёт подсвеченную строку. ESC отменяет выбор.
// Нет терминала на stdin или stdout — ошибка, список не открывается.
func (u *UI) Choose(prompt string, options []string) (string, error) {
	if !term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stdout.Fd())) {
		return "", fmt.Errorf("interactive input is not available")
	}
	if len(options) == 0 {
		return "", fmt.Errorf("no options")
	}
	return runChoose(prompt, options)
}

// choice — однозначный список без галочек.
type choice struct {
	prompt  string
	options []string
	cursor  int
}

func (c *choice) onKey(code keys.KeyCode) (stop, cancel bool) {
	switch code {
	case keys.Escape, keys.CtrlC:
		return true, true
	case keys.Enter:
		return true, false
	case keys.Up:
		if c.cursor <= 0 {
			c.cursor = len(c.options) - 1
		} else {
			c.cursor--
		}
	case keys.Down:
		if c.cursor >= len(c.options)-1 {
			c.cursor = 0
		} else {
			c.cursor++
		}
	}
	return false, false
}

func (c *choice) render() string {
	var b strings.Builder
	b.WriteString(c.prompt)
	b.WriteByte('\n')
	for i, opt := range c.options {
		mark := " "
		if i == c.cursor {
			mark = ">"
		}
		fmt.Fprintf(&b, "%s %s\n", mark, opt)
	}
	return b.String()
}

func runChoose(prompt string, options []string) (string, error) {
	c := &choice{prompt: prompt, options: options}
	area, err := pterm.DefaultArea.Start(c.render())
	if err != nil {
		return "", err
	}
	defer func() { _ = area.Stop() }()
	var cancelled bool
	err = keyboard.Listen(func(key keys.Key) (bool, error) {
		stop, cancel := c.onKey(key.Code)
		cancelled = cancel
		if !stop {
			area.Update(c.render())
		}
		return stop, nil
	})
	if err != nil {
		return "", err
	}
	if cancelled {
		return "", ErrSelectCancelled
	}
	return c.options[c.cursor], nil
}
