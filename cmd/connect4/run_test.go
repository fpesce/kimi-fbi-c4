package main

import (
	"bytes"
	"connect4-go/ai"
	"fmt"
	"strings"
	"testing"
)

const (
	testDepthLow  = 3
	testDepthHigh = 7
)

// requireString fails the test if haystack does not contain needle.
func requireString(t *testing.T, haystack, needle, label string) {
	t.Helper()
	if !strings.Contains(haystack, needle) {
		t.Errorf("%s missing expected content %q: got %q", label, needle, haystack)
	}
}

// TestParseFlagsRun_NoArgs verifies default configuration when only the program
// name is supplied.
func TestParseFlagsRun_NoArgs(t *testing.T) {
	t.Parallel()

	args := []string{"connect4"}
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}

	cfg, exit0, err := ParseFlags(args, stdout, stderr, func() bool { return false })
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if exit0 {
		t.Fatal("expected exit0=false")
	}
	if cfg.Mode != 0 {
		t.Errorf("Mode: got %d, want 0", cfg.Mode)
	}
	if cfg.Depth != defaultSearchDepth {
		t.Errorf("Depth: got %d, want %d", cfg.Depth, defaultSearchDepth)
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

// TestParseFlagsRun_Help verifies that --help prints usage text and signals an
// exit-zero condition.
func TestParseFlagsRun_Help(t *testing.T) {
	t.Parallel()

	args := []string{"connect4", "--help"}
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}

	_, exit0, err := ParseFlags(args, stdout, stderr, func() bool { return false })
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if !exit0 {
		t.Fatal("expected exit0=true for --help")
	}

	help := stdout.String()
	requireString(t, help, "Usage:", "help text")
	requireString(t, help, "Options:", "help text")
	requireString(t, help, "--help", "help text")
	requireString(t, help, "--ai", "help text")
	requireString(t, help, "--depth", "help text")
	requireString(t, help, "Rules:", "help text")
	requireString(t, help, "connect four", "help text")
	requireString(t, help, "Controls:", "help text")
	requireString(t, help, "1-7", "help text")
	requireString(t, help, "q", "help text")
	requireString(t, help, "quit", "help text")
	requireString(t, help, "exit", "help text")
	requireString(t, help, "Examples:", "help text")
	requireString(t, help, "connect4", "help text")
}

// TestParseFlagsRun_Version verifies that --version prints the version and
// requests an exit-zero condition.
func TestParseFlagsRun_Version(t *testing.T) {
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
	requireString(t, version, "connect4", "version text")
	requireString(t, version, "1.0.0", "version text")
}

// TestParseFlagsRun_AI verifies that --ai pre-selects single-player mode with
// the default search depth.
func TestParseFlagsRun_AI(t *testing.T) {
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
		t.Errorf("Mode: got %d, want %d", cfg.Mode, menuChoiceSinglePlayer)
	}
	if cfg.Depth != defaultSearchDepth {
		t.Errorf("Depth: got %d, want %d", cfg.Depth, defaultSearchDepth)
	}
}

// TestParseFlagsRun_DepthValid verifies that --depth accepts values inside the
// supported range using both spaced and equals syntax.
func TestParseFlagsRun_DepthValid(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		args  []string
		depth int
	}{
		{"minimum depth", []string{"connect4", "--ai", "--depth", fmt.Sprint(minSearchDepth)}, minSearchDepth},
		{"default depth explicit", []string{"connect4", "--ai", "--depth", fmt.Sprint(defaultSearchDepth)}, defaultSearchDepth},
		{"maximum depth", []string{"connect4", "--ai", "--depth", fmt.Sprint(maxSearchDepth)}, maxSearchDepth},
		{"equals syntax", []string{"connect4", "--ai", fmt.Sprintf("--depth=%d", testDepthLow)}, testDepthLow},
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

// TestParseFlagsRun_DepthInvalid verifies that out-of-range or non-numeric
// depth values produce a terminal error.
func TestParseFlagsRun_DepthInvalid(t *testing.T) {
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

// TestParseFlagsRun_Verbose verifies that the --verbose flag is recognized.
func TestParseFlagsRun_Verbose(t *testing.T) {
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

// TestParseFlagsRun_Color verifies color-control flag parsing and precedence.
func TestParseFlagsRun_Color(t *testing.T) {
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

// TestParseFlagsRun_UnknownFlag verifies that unrecognized flags surface a clear
// error message and do not trigger an exit-zero condition.
func TestParseFlagsRun_UnknownFlag(t *testing.T) {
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

// TestParseFlagsRun_CombinedFlags verifies that multiple flags compose correctly
// regardless of order.
func TestParseFlagsRun_CombinedFlags(t *testing.T) {
	t.Parallel()

	t.Run("standard order", func(t *testing.T) {
		t.Parallel()
		stdout := &bytes.Buffer{}
		stderr := &bytes.Buffer{}

		args := []string{"connect4", "--ai", "--depth", fmt.Sprint(testDepthHigh), "--verbose", "--color"}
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

		args := []string{"connect4", "--depth", fmt.Sprint(testDepthLow), "--ai"}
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

// TestParseFlagsRun_TTYDetection verifies that the IsTerm callback is preserved
// inside the returned configuration so downstream code can derive color settings.
func TestParseFlagsRun_TTYDetection(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		isTerm   bool
		wantTerm bool
	}{
		{"tty true", true, true},
		{"tty false", false, false},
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

// TestRun_Dependencies verifies that run constructs and configures the game,
// engine, renderer, and scanner correctly before entering the game loop.
func TestRun_Dependencies(t *testing.T) {
	t.Run("zero-value game starts with Player 1", func(t *testing.T) {
		stdin := strings.NewReader("q\n")
		stdout := &bytes.Buffer{}
		stderr := &bytes.Buffer{}

		code := run(stdin, stdout, stderr, []string{})
		if code != 0 {
			t.Errorf("expected exit code 0, got %d", code)
		}
		requireString(t, stdout.String(), "Player 1 (X)", "stdout")
	})

	t.Run("ai depth wiring custom", func(t *testing.T) {
		var capturedDepth int
		origNewEngine := newEngine
		newEngine = func(depth int) *ai.Engine {
			capturedDepth = depth
			return &ai.Engine{MaxDepth: depth}
		}
		defer func() { newEngine = origNewEngine }()

		stdin := strings.NewReader("q\n")
		stdout := &bytes.Buffer{}
		stderr := &bytes.Buffer{}

		code := run(stdin, stdout, stderr, []string{"--ai", "--depth", fmt.Sprint(testDepthLow)})
		if code != 0 {
			t.Errorf("expected exit code 0, got %d", code)
		}
		if capturedDepth != testDepthLow {
			t.Errorf("expected engine MaxDepth %d, got %d", testDepthLow, capturedDepth)
		}
	})

	t.Run("ai depth wiring default", func(t *testing.T) {
		var capturedDepth int
		origNewEngine := newEngine
		newEngine = func(depth int) *ai.Engine {
			capturedDepth = depth
			return &ai.Engine{MaxDepth: depth}
		}
		defer func() { newEngine = origNewEngine }()

		stdin := strings.NewReader("q\n")
		stdout := &bytes.Buffer{}
		stderr := &bytes.Buffer{}

		code := run(stdin, stdout, stderr, []string{"--ai"})
		if code != 0 {
			t.Errorf("expected exit code 0, got %d", code)
		}
		if capturedDepth != defaultSearchDepth {
			t.Errorf("expected default engine MaxDepth %d, got %d", defaultSearchDepth, capturedDepth)
		}
	})

	t.Run("renderer color forced on", func(t *testing.T) {
		// Select two-player mode, drop a disc so the board contains a token,
		// then quit. Color must appear in the board rendering.
		stdin := strings.NewReader("2\n1\nq\n")
		stdout := &bytes.Buffer{}
		stderr := &bytes.Buffer{}

		code := run(stdin, stdout, stderr, []string{"--color"})
		if code != 0 {
			t.Errorf("expected exit code 0, got %d", code)
		}
		out := stdout.String()
		hasColor := strings.Contains(out, ansiBlue) || strings.Contains(out, ansiYellow)
		if !hasColor {
			t.Error("expected ANSI color codes in stdout when --color is set")
		}
	})

	t.Run("renderer color forced off", func(t *testing.T) {
		// Select two-player mode, drop a disc so the board contains a token,
		// then quit. No color codes may appear even though a token is present.
		stdin := strings.NewReader("2\n1\nq\n")
		stdout := &bytes.Buffer{}
		stderr := &bytes.Buffer{}

		code := run(stdin, stdout, stderr, []string{"--no-color"})
		if code != 0 {
			t.Errorf("expected exit code 0, got %d", code)
		}
		out := stdout.String()
		if strings.Contains(out, "\033[") {
			t.Error("expected no ANSI color codes in stdout when --no-color is set")
		}
	})

	t.Run("scanner reads from stdin", func(t *testing.T) {
		stdin := strings.NewReader("q\nextra line\n")
		stdout := &bytes.Buffer{}
		stderr := &bytes.Buffer{}

		code := run(stdin, stdout, stderr, []string{})
		if code != 0 {
			t.Errorf("expected exit code 0, got %d", code)
		}
	})
}

// TestRun_GameLoop verifies the end-to-end game loop for human wins, quit,
// EOF, replay continuation, and replay decline, ensuring all normal paths
// return exit code 0.
func TestRun_GameLoop(t *testing.T) {
	t.Parallel()

	t.Run("human win exit 0", func(t *testing.T) {
		t.Parallel()
		// Select two-player mode, then alternate columns 1 and 2 to stack a
		// vertical four for Player 1, finally decline replay.
		stdin := strings.NewReader(fmt.Sprintf("%d\n1\n2\n1\n2\n1\n2\n1\nn\n", menuChoiceTwoPlayer))
		stdout := &bytes.Buffer{}
		stderr := &bytes.Buffer{}

		code := run(stdin, stdout, stderr, []string{})
		if code != 0 {
			t.Errorf("expected exit code 0, got %d", code)
		}
		out := stdout.String()
		requireString(t, out, "═══ PLAYER 1 WINS! ═══", "stdout")
		requireString(t, out, "+---+---+---+---+---+---+---+", "stdout")
		requireString(t, out, "Player 1 (X) dropped in column 1", "stdout")
	})

	t.Run("quit mid-game exit 0", func(t *testing.T) {
		t.Parallel()
		// --ai skips the menu so the first human turn receives 'q'.
		stdin := strings.NewReader("q\n")
		stdout := &bytes.Buffer{}
		stderr := &bytes.Buffer{}

		code := run(stdin, stdout, stderr, []string{"--ai"})
		if code != 0 {
			t.Errorf("expected exit code 0, got %d", code)
		}
		requireString(t, stdout.String(), "Thanks for playing.", "stdout")
	})

	t.Run("EOF exit 0", func(t *testing.T) {
		t.Parallel()
		stdin := &bytes.Buffer{}
		stdout := &bytes.Buffer{}
		stderr := &bytes.Buffer{}

		code := run(stdin, stdout, stderr, []string{})
		if code != 0 {
			t.Errorf("expected exit code 0, got %d", code)
		}
		requireString(t, stdout.String(), "Input closed. Game over.", "stdout")
	})

	t.Run("replay and re-quit", func(t *testing.T) {
		t.Parallel()
		stdin := strings.NewReader(fmt.Sprintf("%d\n1\n2\n1\n2\n1\n2\n1\ny\nq\n", menuChoiceTwoPlayer))
		stdout := &bytes.Buffer{}
		stderr := &bytes.Buffer{}

		code := run(stdin, stdout, stderr, []string{})
		if code != 0 {
			t.Errorf("expected exit code 0, got %d", code)
		}
		out := stdout.String()
		if strings.Count(out, "Turn 1 — Player 1 (X)") < 2 {
			t.Errorf("expected turn header at least twice, got %d occurrences", strings.Count(out, "Turn 1 — Player 1 (X)"))
		}
	})

	t.Run("replay decline", func(t *testing.T) {
		t.Parallel()
		stdin := strings.NewReader(fmt.Sprintf("%d\n1\n2\n1\n2\n1\n2\n1\nn\n", menuChoiceTwoPlayer))
		stdout := &bytes.Buffer{}
		stderr := &bytes.Buffer{}

		code := run(stdin, stdout, stderr, []string{})
		if code != 0 {
			t.Errorf("expected exit code 0, got %d", code)
		}
		requireString(t, stdout.String(), "Goodbye.", "stdout")
	})
}
