package main

import (
	"bytes"
	"connect4-go"
	"connect4-go/ai"
	"errors"
	"strings"
	"testing"
)

const aiTestDepth = 5

// TestRun_AIFailure verifies that AI engine errors propagate as fatal exit-code-1
// failures, while human input errors remain retry loops that never produce exit 1.
func TestRun_AIFailure(t *testing.T) {
	t.Parallel()

	t.Run("first-move AI failure", func(t *testing.T) {
		origNewEngine := newEngine
		defer func() { newEngine = origNewEngine }()

		newEngine = func(int) *ai.Engine {
			return &ai.Engine{
				MaxDepth: aiTestDepth,
				MoveFunc: func(connect4.Reader) (int, error) {
					return 0, errors.New("search error")
				},
			}
		}

		stdin := strings.NewReader("1\n")
		stdout := &bytes.Buffer{}
		stderr := &bytes.Buffer{}

		got := run(stdin, stdout, stderr, []string{"--ai"})
		if got != 1 {
			t.Errorf("expected exit code 1, got %d", got)
		}

		const want = "AI failed to choose a move: search error. Exiting.\n"
		if gotStderr := stderr.String(); gotStderr != want {
			t.Errorf("stderr: got %q, want %q", gotStderr, want)
		}
	})

	t.Run("late-game AI failure", func(t *testing.T) {
		origNewEngine := newEngine
		defer func() { newEngine = origNewEngine }()

		callCount := 0
		newEngine = func(int) *ai.Engine {
			return &ai.Engine{
				MaxDepth: aiTestDepth,
				MoveFunc: func(connect4.Reader) (int, error) {
					callCount++
					if callCount == 1 {
						return 0, nil
					}
					return 0, errors.New("search error")
				},
			}
		}

		stdin := strings.NewReader("1\n2\n")
		stdout := &bytes.Buffer{}
		stderr := &bytes.Buffer{}

		got := run(stdin, stdout, stderr, []string{"--ai"})
		if got != 1 {
			t.Errorf("expected exit code 1, got %d", got)
		}

		out := stdout.String()
		if !strings.Contains(out, "Player 1") {
			t.Error("expected prior human moves to be printed")
		}

		const wantErr = "AI failed to choose a move: search error. Exiting.\n"
		if gotStderr := stderr.String(); gotStderr != wantErr {
			t.Errorf("stderr: got %q, want %q", gotStderr, wantErr)
		}

		if strings.Contains(out, "WINS") || strings.Contains(out, "DRAW") {
			t.Error("expected no victory or draw banner after AI error")
		}
	})

	t.Run("human errors do not trigger exit 1", func(t *testing.T) {
		origNewEngine := newEngine
		defer func() { newEngine = origNewEngine }()

		newEngine = func(int) *ai.Engine {
			return &ai.Engine{
				MaxDepth: aiTestDepth,
				MoveFunc: func(connect4.Reader) (int, error) {
					return 0, nil
				},
			}
		}

		stdin := strings.NewReader("abc\nq\n")
		stdout := &bytes.Buffer{}
		stderr := &bytes.Buffer{}

		got := run(stdin, stdout, stderr, []string{"--ai"})
		if got != 0 {
			t.Errorf("expected exit code 0, got %d", got)
		}
		if got == 1 {
			t.Error("human input errors must not cause exit status 1")
		}
	})
}
