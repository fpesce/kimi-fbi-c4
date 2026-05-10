package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const (
	expectedExitHelpOK    = 0
	expectedExitConfigErr = 2
)

// TestMainGoIsThinWrapper verifies that main.go has been reduced to the
// minimal entry-point wrapper and no longer contains flag-parsing or game
// construction logic.
func TestMainGoIsThinWrapper(t *testing.T) {
	src, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatalf("reading main.go: %v", err)
	}
	content := string(src)

	unwanted := []string{
		"func ParseFlags",
		"func realMain",
		"func isStdoutTerminal",
		"defaultSearchDepth",
		"minSearchDepth",
		"maxSearchDepth",
		"exitErrConfig",
		"continueCode",
		"helpText",
	}
	for _, s := range unwanted {
		if strings.Contains(content, s) {
			t.Errorf("main.go contains %q; should be stripped from entry point", s)
		}
	}

	if !strings.Contains(content, "os.Exit(run(os.Stdin, os.Stdout, os.Stderr, os.Args[1:]))") {
		t.Error("main.go must delegate to run with os.Args[1:] in a thin wrapper main()")
	}
}

// TestBinarySmoke builds the connect4 binary and verifies CLI smoke tests:
// --help exits 0 and an unknown flag exits with the configuration error code.
//
//nolint:gosec
func TestBinarySmoke(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("skipping binary smoke test on windows")
	}

	tmpDir := t.TempDir()
	bin := filepath.Join(tmpDir, "connect4")

	build := exec.Command("go", "build", "-o", bin, ".")
	build.Dir = "."
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("building binary: %v\n%s", err, out)
	}

	helpCmd := exec.Command(bin, "--help")
	helpCmd.Stdout = &bytes.Buffer{}
	helpCmd.Stderr = &bytes.Buffer{}
	if err := helpCmd.Run(); err != nil {
		t.Fatalf("--help should exit %d, got error: %v", expectedExitHelpOK, err)
	}

	badCmd := exec.Command(bin, "--badflag")
	badCmd.Stdout = &bytes.Buffer{}
	badCmd.Stderr = &bytes.Buffer{}
	err := badCmd.Run()
	if err == nil {
		t.Fatalf("--badflag should exit %d, got success", expectedExitConfigErr)
	}
	exitErr := &exec.ExitError{}
	ok := errors.As(err, &exitErr)
	if !ok {
		t.Fatalf("--badflag returned non-exit error: %v", err)
	}
	if exitErr.ExitCode() != expectedExitConfigErr {
		t.Fatalf("--badflag exited %d, want %d", exitErr.ExitCode(), expectedExitConfigErr)
	}
}
