package main

import (
	"bytes"
	"strings"
	"testing"
)

const (
	defaultDepth  = 5
	testDepthLow  = 3
	testDepthHigh = 7
	maxDepth      = 10
)

// TestParseFlags_NoArgs verifies that parsing with only the program name yields
// the default configuration suitable for interactive menu mode.
func TestParseFlags_NoArgs(t *testing.T) {
	t.Parallel()

	args := []string{"connect4"}
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}

	cfg, exit0, err := ParseFlags(args, stdout, stderr, func() bool { return false })
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if exit0 {
		t.Fatal("expected exit0=false, got true")
	}
	if cfg.Mode != 0 {
		t.Errorf("Mode: got %d, want 0", cfg.Mode)
	}
	if cfg.Depth != defaultDepth {
		t.Errorf("Depth: got %d, want %d", cfg.Depth, defaultDepth)
	}
	if cfg.Verbose {
		t.Error("expected Verbose=false")
	}
	if cfg.Color {
		t.Error("expected Color=false")
	}
	if cfg.NoColor {
		t.Error("expected NoColor=false")
	}
}

// TestParseFlags_Help verifies that --help produces usage information and
// signals an exit-zero condition.
func TestParseFlags_Help(t *testing.T) {
	t.Parallel()

	args := []string{"connect4", "--help"}
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}

	cfg, exit0, err := ParseFlags(args, stdout, stderr, func() bool { return false })
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if !exit0 {
		t.Fatal("expected exit0=true for --help")
	}

	help := stdout.String()
	if help == "" {
		t.Fatal("expected help text in stdout, got empty")
	}

	required := []string{
		"Usage:",
		"Options:",
		"--help",
		"--ai",
		"--depth",
		"Rules:",
		"connect four",
		"6",
		"7",
		"Controls:",
		"1-7",
		"q",
		"quit",
		"exit",
		"Examples:",
		"connect4",
	}
	for _, s := range required {
		if !strings.Contains(help, s) {
			t.Errorf("help text missing expected content: %q", s)
		}
	}

	// Config is mostly irrelevant when exiting early, but should be safe.
	if cfg.Depth != defaultDepth {
		t.Errorf("Depth: got %d, want %d", cfg.Depth, defaultDepth)
	}
}

// TestParseFlags_Version verifies that --version prints version text and
// requests an exit-zero condition.
func TestParseFlags_Version(t *testing.T) {
	t.Parallel()

	args := []string{"connect4", "--version"}
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}

	_, exit0, err := ParseFlags(args, stdout, stderr, func() bool { return false })
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if !exit0 {
		t.Fatal("expected exit0=true for --version")
	}

	version := stdout.String()
	if !strings.Contains(version, "connect4") {
		t.Errorf("expected version text to contain 'connect4', got: %q", version)
	}
}

// TestParseFlags_AI verifies that --ai pre-selects single-player mode with the
// default search depth.
func TestParseFlags_AI(t *testing.T) {
	t.Parallel()

	args := []string{"connect4", "--ai"}
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}

	cfg, exit0, err := ParseFlags(args, stdout, stderr, func() bool { return false })
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if exit0 {
		t.Fatal("expected exit0=false")
	}
	if cfg.Mode != menuChoiceSinglePlayer {
		t.Errorf("Mode: got %d, want %d (single-player)", cfg.Mode, menuChoiceSinglePlayer)
	}
	if cfg.Depth != defaultDepth {
		t.Errorf("Depth: got %d, want %d", cfg.Depth, defaultDepth)
	}
}

// TestParseFlags_DepthValid verifies that --depth accepts values inside the
// supported range using both spaced and equals syntax.
func TestParseFlags_DepthValid(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		args  []string
		depth int
	}{
		{"depth 1", []string{"connect4", "--ai", "--depth", "1"}, 1},
		{"depth 5", []string{"connect4", "--ai", "--depth", "5"}, 5},
		{"depth 10", []string{"connect4", "--ai", "--depth", "10"}, 10},
		{"depth equals 3", []string{"connect4", "--ai", "--depth=3"}, testDepthLow},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			stdout := &bytes.Buffer{}
			stderr := &bytes.Buffer{}

			cfg, exit0, err := ParseFlags(tt.args, stdout, stderr, func() bool { return false })
			if err != nil {
				t.Fatalf("expected no error, got: %v", err)
			}
			if exit0 {
				t.Fatal("expected exit0=false")
			}
			if cfg.Depth != tt.depth {
				t.Errorf("Depth: got %d, want %d", cfg.Depth, tt.depth)
			}
		})
	}
}

// TestParseFlags_DepthInvalid verifies that out-of-range or non-numeric depth
// values produce a terminal error.
func TestParseFlags_DepthInvalid(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		args []string
	}{
		{"zero", []string{"connect4", "--ai", "--depth", "0"}},
		{"too high", []string{"connect4", "--ai", "--depth", "11"}},
		{"negative", []string{"connect4", "--ai", "--depth", "-1"}},
		{"non-numeric", []string{"connect4", "--ai", "--depth", "abc"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			stdout := &bytes.Buffer{}
			stderr := &bytes.Buffer{}

			_, _, err := ParseFlags(tt.args, stdout, stderr, func() bool { return false })
			if err == nil {
				t.Fatal("expected error for invalid depth, got nil")
			}
			if stderr.Len() == 0 {
				t.Error("expected error message written to stderr")
			}
		})
	}
}

// TestParseFlags_Verbose verifies that the --verbose flag is recognized.
func TestParseFlags_Verbose(t *testing.T) {
	t.Parallel()

	args := []string{"connect4", "--ai", "--verbose"}
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}

	cfg, exit0, err := ParseFlags(args, stdout, stderr, func() bool { return false })
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if exit0 {
		t.Fatal("expected exit0=false")
	}
	if !cfg.Verbose {
		t.Error("expected Verbose=true")
	}
}

// TestParseFlags_Color verifies color-control flag parsing and precedence.
func TestParseFlags_Color(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		args        []string
		wantColor   bool
		wantNoColor bool
	}{
		{"color only", []string{"connect4", "--color"}, true, false},
		{"no-color only", []string{"connect4", "--no-color"}, false, true},
		{"both color then no-color", []string{"connect4", "--color", "--no-color"}, false, true},
		{"both no-color then color", []string{"connect4", "--no-color", "--color"}, false, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			stdout := &bytes.Buffer{}
			stderr := &bytes.Buffer{}

			cfg, exit0, err := ParseFlags(tt.args, stdout, stderr, func() bool { return false })
			if err != nil {
				t.Fatalf("expected no error, got: %v", err)
			}
			if exit0 {
				t.Fatal("expected exit0=false")
			}
			if cfg.Color != tt.wantColor {
				t.Errorf("Color: got %v, want %v", cfg.Color, tt.wantColor)
			}
			if cfg.NoColor != tt.wantNoColor {
				t.Errorf("NoColor: got %v, want %v", cfg.NoColor, tt.wantNoColor)
			}
		})
	}
}

// TestParseFlags_UnknownFlag verifies that unrecognized flags surface a clear
// error message and do not trigger an exit-zero condition.
func TestParseFlags_UnknownFlag(t *testing.T) {
	t.Parallel()

	args := []string{"connect4", "--fast"}
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}

	_, exit0, err := ParseFlags(args, stdout, stderr, func() bool { return false })
	if err == nil {
		t.Fatal("expected error for unknown flag, got nil")
	}
	if exit0 {
		t.Fatal("expected exit0=false for unknown flag")
	}

	wantMsg := "connect4: unknown flag --fast\nRun 'connect4 --help' for usage."
	if !strings.Contains(err.Error(), wantMsg) {
		t.Errorf("expected error to contain %q, got: %q", wantMsg, err.Error())
	}
	if !strings.Contains(stderr.String(), wantMsg) {
		t.Errorf("expected stderr to contain %q, got: %q", wantMsg, stderr.String())
	}
}

// TestParseFlags_CombinedFlags verifies that multiple flags compose correctly
// regardless of order.
func TestParseFlags_CombinedFlags(t *testing.T) {
	t.Parallel()

	t.Run("standard order", func(t *testing.T) {
		t.Parallel()
		stdout := &bytes.Buffer{}
		stderr := &bytes.Buffer{}

		args := []string{"connect4", "--ai", "--depth", "7", "--verbose", "--color"}
		cfg, exit0, err := ParseFlags(args, stdout, stderr, func() bool { return false })
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}
		if exit0 {
			t.Fatal("expected exit0=false")
		}
		if cfg.Mode != menuChoiceSinglePlayer {
			t.Errorf("Mode: got %d, want %d", cfg.Mode, menuChoiceSinglePlayer)
		}
		if cfg.Depth != testDepthHigh {
			t.Errorf("Depth: got %d, want %d", cfg.Depth, testDepthHigh)
		}
		if !cfg.Verbose {
			t.Error("expected Verbose=true")
		}
		if !cfg.Color {
			t.Error("expected Color=true")
		}
		if cfg.NoColor {
			t.Error("expected NoColor=false")
		}
	})

	t.Run("reversed order", func(t *testing.T) {
		t.Parallel()
		stdout := &bytes.Buffer{}
		stderr := &bytes.Buffer{}

		args := []string{"connect4", "--depth", "3", "--ai"}
		cfg, exit0, err := ParseFlags(args, stdout, stderr, func() bool { return false })
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}
		if exit0 {
			t.Fatal("expected exit0=false")
		}
		if cfg.Mode != menuChoiceSinglePlayer {
			t.Errorf("Mode: got %d, want %d", cfg.Mode, menuChoiceSinglePlayer)
		}
		if cfg.Depth != testDepthLow {
			t.Errorf("Depth: got %d, want %d", cfg.Depth, testDepthLow)
		}
	})
}

// TestParseFlags_TTYDetection verifies that the IsTerm callback is preserved
// inside the returned configuration so downstream code can derive color settings.
func TestParseFlags_TTYDetection(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		isTerm   bool
		wantTerm bool
	}{
		{"tty", true, true},
		{"no tty", false, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			args := []string{"connect4"}
			stdout := &bytes.Buffer{}
			stderr := &bytes.Buffer{}
			isTerm := func() bool { return tt.isTerm }

			cfg, _, err := ParseFlags(args, stdout, stderr, isTerm)
			if err != nil {
				t.Fatalf("expected no error, got: %v", err)
			}
			if cfg.IsTerm == nil {
				t.Fatal("expected IsTerm callback to be set, got nil")
			}
			if got := cfg.IsTerm(); got != tt.wantTerm {
				t.Errorf("IsTerm(): got %v, want %v", got, tt.wantTerm)
			}
		})
	}
}
