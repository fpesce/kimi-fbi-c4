package main

import (
	"errors"
	"io"
	"strings"
	"testing"
)

// TestNewScanner verifies that NewScanner handles a nil reader gracefully.
func TestNewScanner(t *testing.T) {
	t.Parallel()
	s := NewScanner(nil)
	if s == nil {
		t.Fatal("NewScanner(nil) should not return nil")
	}
	_, err := s.readLine()
	if !errors.Is(err, io.EOF) {
		t.Fatalf("expected EOF, got %v", err)
	}
}

// TestScanner_ReadMenuChoice validates mode selection parsing.
func TestScanner_ReadMenuChoice(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		input   string
		want    int
		wantErr string
	}{
		{"empty defaults to two player", "\n", menuChoiceTwoPlayer, ""},
		{"choice 1", "1\n", menuChoiceSinglePlayer, ""},
		{"choice 2", "2\n", menuChoiceTwoPlayer, ""},
		{"whitespace trimmed", "  1  \n", menuChoiceSinglePlayer, ""},
		{"invalid choice", "3\n", 0, "invalid choice: 3, enter 1 or 2"},
		{"non-numeric", "abc\n", 0, "invalid choice: abc, enter 1 or 2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewScanner(strings.NewReader(tt.input))
			got, err := s.ReadMenuChoice()
			if tt.wantErr != "" {
				if err == nil || err.Error() != tt.wantErr {
					t.Errorf("expected error %q, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}

// TestScanner_ReadColumn_Valid validates successful column input parsing.
func TestScanner_ReadColumn_Valid(t *testing.T) {
	t.Parallel()
	tests := []struct {
		input string
		want  int
	}{
		{"1\n", 0},
		{"7\n", 6},
		{"  4  \n", 3},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			s := NewScanner(strings.NewReader(tt.input))
			got, err := s.ReadColumn()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}

// TestScanner_ReadColumn_Quit validates quit command parsing.
func TestScanner_ReadColumn_Quit(t *testing.T) {
	t.Parallel()
	tests := []string{"q\n", "quit\n", "exit\n", " Q \n", "EXIT\n"}
	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			s := NewScanner(strings.NewReader(input))
			got, err := s.ReadColumn()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != quitSentinel {
				t.Errorf("got %d, want quitSentinel (%d)", got, quitSentinel)
			}
		})
	}
}

// TestScanner_ReadColumn_Invalid validates rejection of non-numeric input.
func TestScanner_ReadColumn_Invalid(t *testing.T) {
	t.Parallel()
	tests := []struct {
		input   string
		wantErr string
	}{
		{"abc\n", `invalid input: "abc". enter a number 1–7, or 'q' to quit`},
		{"-\n", `invalid input: "-". enter a number 1–7, or 'q' to quit`},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			s := NewScanner(strings.NewReader(tt.input))
			_, err := s.ReadColumn()
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if err.Error() != tt.wantErr {
				t.Errorf("got error %q, want %q", err.Error(), tt.wantErr)
			}
		})
	}
}

// TestScanner_ReadColumn_OutOfRange validates rejection of columns outside 1-7.
func TestScanner_ReadColumn_OutOfRange(t *testing.T) {
	t.Parallel()
	tests := []struct {
		input   string
		wantErr string
	}{
		{"0\n", "column must be between 1 and 7"},
		{"8\n", "column must be between 1 and 7"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			s := NewScanner(strings.NewReader(tt.input))
			_, err := s.ReadColumn()
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if err.Error() != tt.wantErr {
				t.Errorf("got error %q, want %q", err.Error(), tt.wantErr)
			}
		})
	}
}

// TestScanner_ReadColumn_EOF validates EOF handling.
func TestScanner_ReadColumn_EOF(t *testing.T) {
	t.Parallel()
	t.Run("immediate EOF", func(t *testing.T) {
		s := NewScanner(strings.NewReader(""))
		_, err := s.ReadColumn()
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		const want = "input closed. game over: EOF"
		if err.Error() != want {
			t.Errorf("got error %q, want %q", err.Error(), want)
		}
	})
	t.Run("EOF after partial line", func(t *testing.T) {
		s := NewScanner(strings.NewReader("partial"))
		_, err := s.ReadColumn()
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		const want = "input closed. game over: EOF"
		if err.Error() != want {
			t.Errorf("got error %q, want %q", err.Error(), want)
		}
	})
}

// TestScanner_ReadReplayPrompt validates replay prompt parsing.
func TestScanner_ReadReplayPrompt(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"yes y", "y\n", true},
		{"yes Y", "Y\n", true},
		{"yes yes", "yes\n", true},
		{"no n", "n\n", false},
		{"empty", "\n", false},
		{"no NO", "NO\n", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewScanner(strings.NewReader(tt.input))
			got, err := s.ReadReplayPrompt()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}

	t.Run("EOF", func(t *testing.T) {
		s := NewScanner(strings.NewReader(""))
		got, err := s.ReadReplayPrompt()
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if got {
			t.Error("expected false on EOF")
		}
	})
}
