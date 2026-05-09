package main

import (
	"strings"
	"testing"
)

const (
	modeSinglePlayer = 1
	modeTwoPlayer    = 2
)

const (
	colIndex0 = 0
	colIndex3 = 3
	colIndex4 = 4
	colIndex6 = 6
)

// TestNewScanner verifies the constructor accepts valid readers and defends against nil.
func TestNewScanner(t *testing.T) {
	t.Run("valid strings reader", func(t *testing.T) {
		s := NewScanner(strings.NewReader("1\n"))
		if s == nil {
			t.Fatal("expected non-nil Scanner")
		}
		got, err := s.ReadMenuChoice()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != modeSinglePlayer {
			t.Errorf("got mode %d, want %d", got, modeSinglePlayer)
		}
	})

	t.Run("nil reader does not panic and reads EOF", func(t *testing.T) {
		s := NewScanner(nil)
		if s == nil {
			t.Fatal("expected non-nil Scanner even with nil reader")
		}
		_, err := s.ReadColumn()
		if err == nil {
			t.Error("expected error reading from scanner created with nil reader")
		}
	})
}

// TestScanner_ReadMenuChoice covers valid, trimmed, empty, and invalid menu selections.
func TestScanner_ReadMenuChoice(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    int
		wantErr string
	}{
		{
			name:  "choice 1 single player",
			input: "1\n",
			want:  modeSinglePlayer,
		},
		{
			name:  "choice 2 two player",
			input: "2\n",
			want:  modeTwoPlayer,
		},
		{
			name:  "empty line defaults to two player",
			input: "\n",
			want:  modeTwoPlayer,
		},
		{
			name:  "EOF defaults to two player",
			input: "",
			want:  modeTwoPlayer,
		},
		{
			name:  "whitespace trimmed choice 1",
			input: "  1  \n",
			want:  modeSinglePlayer,
		},
		{
			name:    "invalid choice 3",
			input:   "3\n",
			wantErr: "invalid choice: 3, enter 1 or 2",
		},
		{
			name:    "invalid non-numeric abc",
			input:   "abc\n",
			wantErr: "invalid choice: abc, enter 1 or 2",
		},
		{
			name:    "invalid choice 0",
			input:   "0\n",
			wantErr: "invalid choice: 0, enter 1 or 2",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewScanner(strings.NewReader(tt.input))
			got, err := s.ReadMenuChoice()
			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("expected error %q, got nil", tt.wantErr)
				}
				if err.Error() != tt.wantErr {
					t.Errorf("got error %q, want %q", err.Error(), tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("got mode %d, want %d", got, tt.want)
			}
		})
	}
}

// TestScanner_ReadColumn_valid covers successful column parsing and all quit variants.
func TestScanner_ReadColumn_valid(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantCol int
	}{
		{name: "column 4", input: "4\n", wantCol: colIndex3},
		{name: "column 1", input: "1\n", wantCol: colIndex0},
		{name: "column 7", input: "7\n", wantCol: colIndex6},
		{name: "whitespace trimmed column 5", input: "  5  \n", wantCol: colIndex4},
		{name: "quit q", input: "q\n", wantCol: quitSentinel},
		{name: "quit quit", input: "quit\n", wantCol: quitSentinel},
		{name: "quit exit", input: "exit\n", wantCol: quitSentinel},
		{name: "quit uppercase Q", input: "Q\n", wantCol: quitSentinel},
		{name: "quit uppercase QUIT", input: "QUIT\n", wantCol: quitSentinel},
		{name: "quit mixed Exit", input: "Exit\n", wantCol: quitSentinel},
		{name: "quit with whitespace", input: "  q  \n", wantCol: quitSentinel},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewScanner(strings.NewReader(tt.input))
			got, err := s.ReadColumn()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.wantCol {
				t.Errorf("got column %d, want %d", got, tt.wantCol)
			}
		})
	}
}

// TestScanner_ReadColumn_invalidInput covers malformed, non-numeric, and out-of-range input.
func TestScanner_ReadColumn_invalidInput(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr string
	}{
		{
			name:    "non-numeric abc",
			input:   "abc\n",
			wantErr: `invalid input: "abc", enter a number 1–7, or 'q' to quit`,
		},
		{
			name:    "non-numeric decimal",
			input:   "1.5\n",
			wantErr: `invalid input: "1.5", enter a number 1–7, or 'q' to quit`,
		},
		{
			name:    "non-numeric dash",
			input:   "-\n",
			wantErr: `invalid input: "-", enter a number 1–7, or 'q' to quit`,
		},
		{
			name:    "out of range 0",
			input:   "0\n",
			wantErr: "column must be between 1 and 7",
		},
		{
			name:    "out of range 8",
			input:   "8\n",
			wantErr: "column must be between 1 and 7",
		},
		{
			name:    "out of range -1",
			input:   "-1\n",
			wantErr: "column must be between 1 and 7",
		},
		{
			name:    "out of range 100",
			input:   "100\n",
			wantErr: "column must be between 1 and 7",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewScanner(strings.NewReader(tt.input))
			got, err := s.ReadColumn()
			if err == nil {
				t.Fatalf("expected error %q, got col %d", tt.wantErr, got)
			}
			if err.Error() != tt.wantErr {
				t.Errorf("got error %q, want %q", err.Error(), tt.wantErr)
			}
		})
	}
}

// TestScanner_ReadColumn_EOF verifies graceful handling of immediate and mid-line EOF.
func TestScanner_ReadColumn_EOF(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "immediate EOF", input: ""},
		{name: "EOF after partial line", input: "3"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewScanner(strings.NewReader(tt.input))
			_, err := s.ReadColumn()
			if err == nil {
				t.Fatal("expected error on EOF")
			}
			want := "input closed, game over"
			if err.Error() != want {
				t.Errorf("got error %q, want %q", err.Error(), want)
			}
		})
	}
}

// TestScanner_ReadColumn_noBoardState confirms ReadColumn does not consult board state.
func TestScanner_ReadColumn_noBoardState(t *testing.T) {
	// ReadColumn accepts no board parameter; any syntactically valid column is returned.
	s := NewScanner(strings.NewReader("1\n"))
	got, err := s.ReadColumn()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != colIndex0 {
		t.Errorf("got %d, want %d", got, colIndex0)
	}
}

// TestScanner_ReadReplayPrompt covers affirmative, negative, trimmed, and EOF responses.
func TestScanner_ReadReplayPrompt(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    bool
		wantErr string
	}{
		{name: "lowercase y", input: "y\n", want: true},
		{name: "uppercase Y", input: "Y\n", want: true},
		{name: "word yes", input: "yes\n", want: true},
		{name: "lowercase n", input: "n\n", want: false},
		{name: "uppercase N", input: "N\n", want: false},
		{name: "word no", input: "no\n", want: false},
		{name: "whitespace yes", input: " yes \n", want: true},
		{
			name:    "EOF means no replay",
			input:   "",
			want:    false,
			wantErr: "input closed, game over",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewScanner(strings.NewReader(tt.input))
			got, err := s.ReadReplayPrompt()
			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("expected error %q, got nil", tt.wantErr)
				}
				if err.Error() != tt.wantErr {
					t.Errorf("got error %q, want %q", err.Error(), tt.wantErr)
				}
				if got != tt.want {
					t.Errorf("got %v, want %v", got, tt.want)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

// TestScanner_NilReceiver ensures exported methods do not panic when called on a nil *Scanner.
func TestScanner_NilReceiver(t *testing.T) {
	var s *Scanner

	t.Run("ReadMenuChoice", func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("ReadMenuChoice panicked: %v", r)
			}
		}()
		_, err := s.ReadMenuChoice()
		if err == nil {
			t.Error("expected non-nil error on nil receiver")
		}
	})

	t.Run("ReadColumn", func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("ReadColumn panicked: %v", r)
			}
		}()
		_, err := s.ReadColumn()
		if err == nil {
			t.Error("expected non-nil error on nil receiver")
		}
	})

	t.Run("ReadReplayPrompt", func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("ReadReplayPrompt panicked: %v", r)
			}
		}()
		_, err := s.ReadReplayPrompt()
		if err == nil {
			t.Error("expected non-nil error on nil receiver")
		}
	})
}
