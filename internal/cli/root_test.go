package cli

import (
	"fmt"
	"os"
	"testing"
)

func TestNewRootCommand(t *testing.T) {
	root, err := NewRootCommand()
	if err != nil {
		t.Fatal(err)
	}
	if root.Use != "githerd" {
		t.Fatalf("use=%q", root.Use)
	}
	if root.Version == "" {
		t.Fatal("missing version")
	}
}

func TestExitCodeFromError(t *testing.T) {
	if ExitCodeFromError(nil) != 0 {
		t.Fatal()
	}
	if ExitCodeFromError(errExit1(os.ErrInvalid)) != 1 {
		t.Fatal()
	}
	if ExitCodeFromError(fmt.Errorf("unknown flag: --no-such")) != 2 {
		t.Fatal("unknown flag")
	}
	if ExitCodeFromError(fmt.Errorf("unknown shorthand flag: 'Z' in -Z")) != 2 {
		t.Fatal("unknown shorthand")
	}
}
