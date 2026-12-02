package console

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"atomicgo.dev/keyboard"
	"atomicgo.dev/keyboard/keys"
	"golang.org/x/term"
)

func TestChoiceKeys(t *testing.T) {
	c := &choice{prompt: "Agent?", options: []string{"cursor", "claude"}, cursor: 0}
	view := c.render()
	if !strings.Contains(view, "Agent?\n") || !strings.Contains(view, "> cursor\n") || !strings.Contains(view, "  claude\n") {
		t.Fatalf("%q", view)
	}
	c.onKey(keys.Up)
	if c.cursor != 1 {
		t.Fatalf("wrap %d", c.cursor)
	}
	c.onKey(keys.Down)
	if c.cursor != 0 {
		t.Fatalf("down %d", c.cursor)
	}
	stop, cancel := c.onKey(keys.Escape)
	if !stop || !cancel {
		t.Fatal("esc")
	}
	stop, cancel = c.onKey(keys.Enter)
	if !stop || cancel {
		t.Fatal("enter")
	}
}

func TestRunChooseKeys(t *testing.T) {
	if term.IsTerminal(int(os.Stdin.Fd())) {
		t.Skip("real keyboard")
	}
	go func() {
		time.Sleep(50 * time.Millisecond)
		_ = keyboard.SimulateKeyPress(keys.Key{Code: keys.Down})
		_ = keyboard.SimulateKeyPress(keys.Key{Code: keys.Enter})
	}()
	got, err := runChoose("Scope?", []string{"workspace", "user"})
	if err != nil {
		t.Fatal(err)
	}
	if got != "user" {
		t.Fatalf("%q", got)
	}

	go func() {
		time.Sleep(50 * time.Millisecond)
		_ = keyboard.SimulateKeyPress(keys.Key{Code: keys.Escape})
	}()
	if _, err := runChoose("Agent?", []string{"cursor"}); !errors.Is(err, ErrSelectCancelled) {
		t.Fatal(err)
	}
}

func TestChooseWithoutTerminal(t *testing.T) {
	if term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd())) {
		t.Skip("stdin and stdout are a terminal")
	}
	if _, err := New().Choose("Agent?", []string{"cursor"}); err == nil {
		t.Fatal("expected unavailable input")
	}
}
