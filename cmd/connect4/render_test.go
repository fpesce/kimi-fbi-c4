package main

import (
	"connect4-go"
	"strings"
	"testing"
)

const (
	numRows = 6
	numCols = 7
)

const (
	topRow    = 0
	bottomRow = numRows - 1
	leftCol   = 0
	rightCol  = numCols - 1
)

const (
	tokenEmpty   = "   "
	tokenPlayer1 = " X "
	tokenPlayer2 = " O "
)

const (
	separatorLine = "+---+---+---+---+---+---+---+"
	footerLine    = "  1   2   3   4   5   6   7"
)

func newEmptyGrid() [numRows][numCols]connect4.Player {
	return [numRows][numCols]connect4.Player{}
}

// TestRenderer_Board_EmptyGrid verifies the exact ASCII output for a completely empty board.
func TestRenderer_Board_EmptyGrid(t *testing.T) {
	r := &Renderer{}
	grid := newEmptyGrid()

	const want = "" +
		"+---+---+---+---+---+---+---+\n" +
		"|   |   |   |   |   |   |   |\n" +
		"+---+---+---+---+---+---+---+\n" +
		"|   |   |   |   |   |   |   |\n" +
		"+---+---+---+---+---+---+---+\n" +
		"|   |   |   |   |   |   |   |\n" +
		"+---+---+---+---+---+---+---+\n" +
		"|   |   |   |   |   |   |   |\n" +
		"+---+---+---+---+---+---+---+\n" +
		"|   |   |   |   |   |   |   |\n" +
		"+---+---+---+---+---+---+---+\n" +
		"|   |   |   |   |   |   |   |\n" +
		"+---+---+---+---+---+---+---+\n" +
		"  1   2   3   4   5   6   7"

	got := r.Board(grid)
	if got != want {
		t.Errorf("Board() empty grid mismatch\nwant:\n%s\ngot:\n%s", want, got)
	}
}

// TestRenderer_Board_Player1BottomLeft asserts that Player1 in the bottom-left cell
// renders as the X token.
func TestRenderer_Board_Player1BottomLeft(t *testing.T) {
	r := &Renderer{}
	grid := newEmptyGrid()
	grid[bottomRow][leftCol] = connect4.Player1

	got := r.Board(grid)
	lines := strings.Split(got, "\n")

	dataRowIdx := 1 + 2*bottomRow
	if len(lines) <= dataRowIdx {
		t.Fatalf("expected at least %d lines, got %d", dataRowIdx+1, len(lines))
	}
	row := lines[dataRowIdx]
	wantPrefix := "| X |"
	if !strings.HasPrefix(row, wantPrefix) {
		t.Errorf("expected row to start with %q, got %q", wantPrefix, row)
	}
}

// TestRenderer_Board_Player2TopRight asserts that Player2 in the top-right cell
// renders as the O token.
func TestRenderer_Board_Player2TopRight(t *testing.T) {
	r := &Renderer{}
	grid := newEmptyGrid()
	grid[topRow][rightCol] = connect4.Player2

	got := r.Board(grid)
	lines := strings.Split(got, "\n")

	dataRowIdx := 1 + 2*topRow
	if len(lines) <= dataRowIdx {
		t.Fatalf("expected at least %d lines, got %d", dataRowIdx+1, len(lines))
	}
	row := lines[dataRowIdx]
	wantSuffix := "| O |"
	if !strings.HasSuffix(row, wantSuffix) {
		t.Errorf("expected row to end with %q, got %q", wantSuffix, row)
	}
}

// TestRenderer_Board_MixedTokens fills a variety of cells and asserts that every
// token is padded with a single space on each side and that borders aren't corrupted.
func TestRenderer_Board_MixedTokens(t *testing.T) {
	r := &Renderer{}
	grid := newEmptyGrid()

	const midRow = 2
	const midCol = 3
	const penultCol = numCols - 2

	grid[topRow][leftCol] = connect4.Player1
	grid[topRow][rightCol] = connect4.Player2
	grid[midRow][midCol] = connect4.Player1
	grid[bottomRow][penultCol] = connect4.Player2

	got := r.Board(grid)
	lines := strings.Split(got, "\n")

	cases := []struct {
		rowIdx int
		want   string
	}{
		{1 + 2*topRow, "| X |   |   |   |   |   | O |"},
		{1 + 2*midRow, "|   |   |   | X |   |   |   |"},
		{1 + 2*bottomRow, "|   |   |   |   |   | O |   |"},
	}

	for _, tc := range cases {
		if len(lines) <= tc.rowIdx {
			t.Fatalf("expected at least %d lines, got %d", tc.rowIdx+1, len(lines))
		}
		if lines[tc.rowIdx] != tc.want {
			t.Errorf("row line %d: want %q, got %q", tc.rowIdx, tc.want, lines[tc.rowIdx])
		}
	}
}

// TestRenderer_Board_PlayerNoneIsEmpty ensures that connect4.None always renders
// as an empty three-space cell.
func TestRenderer_Board_PlayerNoneIsEmpty(t *testing.T) {
	r := &Renderer{}
	grid := newEmptyGrid()

	grid[0][0] = connect4.Player1
	grid[0][1] = connect4.None
	grid[0][2] = connect4.Player2

	got := r.Board(grid)
	lines := strings.Split(got, "\n")

	row := lines[1]
	want := "| X |   | O |   |   |   |   |"
	if row != want {
		t.Errorf("want %q, got %q", want, row)
	}
}

// TestRenderer_Board_RowAndColumnCounts verifies structural dimensions:
// exactly 6 data rows plus separator rows and 7 column headers.
func TestRenderer_Board_RowAndColumnCounts(t *testing.T) {
	r := &Renderer{}
	grid := newEmptyGrid()
	got := r.Board(grid)
	lines := strings.Split(got, "\n")

	const expectedLineCount = numRows*2 + 2
	if len(lines) != expectedLineCount {
		t.Fatalf("expected %d lines, got %d", expectedLineCount, len(lines))
	}

	// Verify separator lines appear at even indices.
	for i := 0; i < numRows+1; i++ {
		idx := i * 2
		if lines[idx] != separatorLine {
			t.Errorf("separator index %d: want %q, got %q", idx, separatorLine, lines[idx])
		}
	}

	// Verify each data row contains exactly 7 cells.
	for i := 0; i < numRows; i++ {
		idx := 1 + i*2
		cells := strings.Split(lines[idx], "|")
		if len(cells) != numCols+2 {
			t.Errorf("data row %d: expected %d vertical-bar segments, got %d", i, numCols+2, len(cells))
		}
		for col := 1; col <= numCols; col++ {
			cell := cells[col]
			if cell != tokenEmpty {
				t.Errorf("data row %d col %d: expected empty token %q, got %q", i, col-1, tokenEmpty, cell)
			}
		}
	}

	footerIdx := len(lines) - 1
	if lines[footerIdx] != footerLine {
		t.Errorf("footer: want %q, got %q", footerLine, lines[footerIdx])
	}
}

// TestRenderer_Board_NeverPanics exercises arbitrary Player int8 values (including
// out-of-range casts) and asserts Board never panics, falling back to empty-cell
// rendering for unknown values.
func TestRenderer_Board_NeverPanics(t *testing.T) {
	r := &Renderer{}

	const int8Min = -128
	const int8Max = 127

	var v int8 = int8Min
	for {
		p := connect4.Player(v)
		var grid [numRows][numCols]connect4.Player
		for row := 0; row < numRows; row++ {
			for col := 0; col < numCols; col++ {
				grid[row][col] = p
			}
		}

		func() {
			defer func() {
				if rec := recover(); rec != nil {
					t.Errorf("panicked for Player value %d: %v", v, rec)
				}
			}()
			_ = r.Board(grid)
		}()

		if v == int8Max {
			break
		}
		v++
	}
}
