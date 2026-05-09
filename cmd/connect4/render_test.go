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

// TestRenderer_Turn_Player1 verifies the turn header for Player 1.
func TestRenderer_Turn_Player1(t *testing.T) {
	r := &Renderer{}
	got := r.Turn(1, connect4.Player1, false)
	want := "Turn 1 — Player 1 (X)"
	if got != want {
		t.Errorf("Turn(1, Player1, false) = %q, want %q", got, want)
	}
}

// TestRenderer_Turn_Player2Human verifies the turn header for a human Player 2.
func TestRenderer_Turn_Player2Human(t *testing.T) {
	r := &Renderer{}
	got := r.Turn(2, connect4.Player2, false)
	want := "Turn 2 — Player 2 (O)"
	if got != want {
		t.Errorf("Turn(2, Player2, false) = %q, want %q", got, want)
	}
}

// TestRenderer_Turn_Player2AI verifies the turn header when Player 2 is the AI.
func TestRenderer_Turn_Player2AI(t *testing.T) {
	const turnNum = 3
	r := &Renderer{}
	got := r.Turn(turnNum, connect4.Player2, true)
	want := "Turn 3 — Player 2 (AI)"
	if got != want {
		t.Errorf("Turn(%d, Player2, true) = %q, want %q", turnNum, got, want)
	}
}

// TestRenderer_Turn_LargeTurnNumber ensures large turn numbers format correctly.
func TestRenderer_Turn_LargeTurnNumber(t *testing.T) {
	const largeTurn = 42
	r := &Renderer{}
	got := r.Turn(largeTurn, connect4.Player1, false)
	want := "Turn 42 — Player 1 (X)"
	if got != want {
		t.Errorf("Turn(%d, Player1, false) = %q, want %q", largeTurn, got, want)
	}
}

// TestRenderer_Move_Player1Human verifies the move announcement for a human Player 1.
func TestRenderer_Move_Player1Human(t *testing.T) {
	const col = 3
	r := &Renderer{}
	got := r.Move(connect4.Player1, col, false)
	want := "Player 1 (X) dropped in column 3."
	if got != want {
		t.Errorf("Move(Player1, %d, false) = %q, want %q", col, got, want)
	}
}

// TestRenderer_Move_Player2Human verifies the move announcement for a human Player 2.
func TestRenderer_Move_Player2Human(t *testing.T) {
	r := &Renderer{}
	got := r.Move(connect4.Player2, numCols, false)
	want := "Player 2 (O) dropped in column 7."
	if got != want {
		t.Errorf("Move(Player2, %d, false) = %q, want %q", numCols, got, want)
	}
}

// TestRenderer_Move_Player2AI verifies the move announcement for an AI Player 2.
func TestRenderer_Move_Player2AI(t *testing.T) {
	const col = 4
	r := &Renderer{}
	got := r.Move(connect4.Player2, col, true)
	want := "Player 2 (AI) chooses column 4."
	if got != want {
		t.Errorf("Move(Player2, %d, true) = %q, want %q", col, got, want)
	}
}

// TestRenderer_Move_ColumnBoundary verifies columns 1 and 7 render correctly.
func TestRenderer_Move_ColumnBoundary(t *testing.T) {
	r := &Renderer{}
	cases := []struct {
		p    connect4.Player
		col  int
		ai   bool
		want string
	}{
		{connect4.Player1, 1, false, "Player 1 (X) dropped in column 1."},
		{connect4.Player2, numCols, false, "Player 2 (O) dropped in column 7."},
	}

	for _, tc := range cases {
		got := r.Move(tc.p, tc.col, tc.ai)
		if got != tc.want {
			t.Errorf("Move(%v, %d, %v) = %q, want %q", tc.p, tc.col, tc.ai, got, tc.want)
		}
	}
}

// TestRenderer_Banner_Player1Wins verifies the victory banner for Player 1.
func TestRenderer_Banner_Player1Wins(t *testing.T) {
	r := &Renderer{}
	got := r.Banner(connect4.Player1)
	want := "═══ PLAYER 1 WINS! ═══"
	if got != want {
		t.Errorf("Banner(Player1) = %q, want %q", got, want)
	}
}

// TestRenderer_Banner_Player2Wins verifies the victory banner for Player 2.
func TestRenderer_Banner_Player2Wins(t *testing.T) {
	r := &Renderer{}
	got := r.Banner(connect4.Player2)
	want := "═══ PLAYER 2 WINS! ═══"
	if got != want {
		t.Errorf("Banner(Player2) = %q, want %q", got, want)
	}
}

// TestRenderer_Banner_Draw verifies the banner text for a draw outcome.
func TestRenderer_Banner_Draw(t *testing.T) {
	r := &Renderer{}
	got := r.Banner(connect4.None)
	want := "═══ DRAW! ═══"
	if got != want {
		t.Errorf("Banner(None) = %q, want %q", got, want)
	}
}

// TestRenderer_Banner_InvalidPlayer ensures unexpected player values return an empty string without panicking.
func TestRenderer_Banner_InvalidPlayer(t *testing.T) {
	r := &Renderer{}
	func() {
		defer func() {
			if rec := recover(); rec != nil {
				t.Errorf("Banner panicked for invalid player: %v", rec)
			}
		}()
		const invalidPlayer = connect4.Player(99)
		got := r.Banner(invalidPlayer)
		if got != "" {
			t.Errorf("Banner(%v) = %q, want empty string", invalidPlayer, got)
		}
	}()
}

const (
	testAnsiReset  = "\033[0m"
	testAnsiBold   = "\033[1m"
	testAnsiRed    = "\033[31;1m"
	testAnsiBlue   = "\033[34;1m"
	testAnsiYellow = "\033[33;1m"
)

// TestRenderer_Board_ColorDisabled asserts that disabling color produces no escape codes.
func TestRenderer_Board_ColorDisabled(t *testing.T) {
	r := &Renderer{useColor: false}
	grid := newEmptyGrid()
	grid[bottomRow][leftCol] = connect4.Player1
	grid[topRow][rightCol] = connect4.Player2

	got := r.Board(grid)
	if strings.Contains(got, testAnsiReset) || strings.Contains(got, testAnsiBold) ||
		strings.Contains(got, testAnsiRed) || strings.Contains(got, testAnsiBlue) ||
		strings.Contains(got, testAnsiYellow) || strings.Contains(got, "\x1b") {
		t.Errorf("Board() with useColor=false contains escape sequences:\n%s", got)
	}
}

// TestRenderer_Board_Player1BrightBlue asserts Player1 token is wrapped in bright blue.
func TestRenderer_Board_Player1BrightBlue(t *testing.T) {
	r := &Renderer{useColor: true}
	grid := newEmptyGrid()
	grid[bottomRow][leftCol] = connect4.Player1

	got := r.Board(grid)
	wantToken := testAnsiBlue + tokenPlayer1 + testAnsiReset
	if !strings.Contains(got, wantToken) {
		t.Errorf("Board() missing bright blue token %q in:\n%s", wantToken, got)
	}
}

// TestRenderer_Board_Player2BrightYellow asserts Player2 token is wrapped in bright yellow.
func TestRenderer_Board_Player2BrightYellow(t *testing.T) {
	r := &Renderer{useColor: true}
	grid := newEmptyGrid()
	grid[topRow][rightCol] = connect4.Player2

	got := r.Board(grid)
	wantToken := testAnsiYellow + tokenPlayer2 + testAnsiReset
	if !strings.Contains(got, wantToken) {
		t.Errorf("Board() missing bright yellow token %q in:\n%s", wantToken, got)
	}
}

// TestRenderer_Board_EmptyCellsNoColor ensures empty cells are never wrapped in color codes.
func TestRenderer_Board_EmptyCellsNoColor(t *testing.T) {
	r := &Renderer{useColor: true}
	grid := newEmptyGrid()
	grid[0][0] = connect4.Player1
	grid[0][1] = connect4.None
	grid[0][2] = connect4.Player2

	got := r.Board(grid)

	badPatterns := []string{
		testAnsiBlue + tokenEmpty + testAnsiReset,
		testAnsiYellow + tokenEmpty + testAnsiReset,
		testAnsiBold + tokenEmpty + testAnsiReset,
		testAnsiRed + tokenEmpty + testAnsiReset,
	}
	for _, p := range badPatterns {
		if strings.Contains(got, p) {
			t.Errorf("Board() contains color-wrapped empty cell %q", p)
		}
	}
}

// TestRenderer_Banner_BoldWhenEnabled asserts banners are wrapped in bold when color is on.
func TestRenderer_Banner_BoldWhenEnabled(t *testing.T) {
	r := &Renderer{useColor: true}
	got := r.Banner(connect4.Player1)
	want := testAnsiBold + "═══ PLAYER 1 WINS! ═══" + testAnsiReset
	if got != want {
		t.Errorf("Banner(Player1) = %q, want %q", got, want)
	}
}

// TestRenderer_Banner_NoBoldWhenDisabled asserts banners have no bold codes when color is off.
func TestRenderer_Banner_NoBoldWhenDisabled(t *testing.T) {
	r := &Renderer{useColor: false}
	got := r.Banner(connect4.Player2)
	if strings.Contains(got, testAnsiBold) {
		t.Errorf("Banner(Player2) contains bold code when disabled: %q", got)
	}
}

// TestRenderer_Error_RedWhenEnabled asserts Error wraps the message in bright red.
func TestRenderer_Error_RedWhenEnabled(t *testing.T) {
	r := &Renderer{useColor: true}
	const msg = "bad input"
	got := r.Error(msg)
	want := testAnsiRed + msg + testAnsiReset
	if got != want {
		t.Errorf("Error(%q) = %q, want %q", msg, got, want)
	}
}

// TestRenderer_Error_NoRedWhenDisabled asserts Error returns raw text when color is off.
func TestRenderer_Error_NoRedWhenDisabled(t *testing.T) {
	r := &Renderer{useColor: false}
	const msg = "bad input"
	got := r.Error(msg)
	if got != msg {
		t.Errorf("Error(%q) = %q, want %q", msg, got, msg)
	}
}

// TestRenderer_ResetNeverMissing verifies that every colored segment is reset before
// a structural boundary (border or newline).
func TestRenderer_ResetNeverMissing(t *testing.T) {
	start := "\033["
	reset := testAnsiReset

	assertResets := func(t *testing.T, s string) {
		t.Helper()
		i := 0
		for {
			idx := strings.Index(s[i:], start)
			if idx == -1 {
				break
			}
			pos := i + idx
			if strings.HasPrefix(s[pos:], reset) {
				i = pos + len(reset)
				continue
			}
			resetIdx := strings.Index(s[pos:], reset)
			if resetIdx == -1 {
				t.Fatalf("color code at %d not closed with reset in %q", pos, s)
			}
			segment := s[pos : pos+resetIdx]
			if strings.Contains(segment, "|") || strings.Contains(segment, "\n") {
				t.Errorf("color code not reset before boundary in segment %q", segment)
			}
			i = pos + 1
		}
	}

	// Board with multiple colored tokens.
	rBoard := &Renderer{useColor: true}
	grid := newEmptyGrid()
	grid[0][0] = connect4.Player1
	grid[0][1] = connect4.None
	grid[0][2] = connect4.Player2
	grid[bottomRow][rightCol] = connect4.Player1
	boardOut := rBoard.Board(grid)
	assertResets(t, boardOut)

	// Banner.
	rBanner := &Renderer{useColor: true}
	bannerOut := rBanner.Banner(connect4.Player1)
	if !strings.HasSuffix(bannerOut, reset) {
		t.Errorf("Banner(Player1) missing trailing reset: %q", bannerOut)
	}

	// Error.
	rErr := &Renderer{useColor: true}
	errOut := rErr.Error("some error")
	if !strings.HasSuffix(errOut, reset) {
		t.Errorf("Error missing trailing reset: %q", errOut)
	}
}

// TestRenderer_ColorizeEmptyString ensures the internal helper returns empty for empty input.
func TestRenderer_ColorizeEmptyString(t *testing.T) {
	r := &Renderer{useColor: true}
	got := r.colorize(testAnsiBlue, "")
	if got != "" {
		t.Errorf("colorize(%q, \"\") = %q, want empty string", testAnsiBlue, got)
	}
}

// TestNewRenderer_NoFlags_TTYTrue verifies color is enabled when no flags are set and stdout is a TTY.
func TestNewRenderer_NoFlags_TTYTrue(t *testing.T) {
	r := NewRenderer(false, false, true)
	if !r.useColor {
		t.Error("expected useColor true when TTY is true and no flags are set")
	}
}

// TestNewRenderer_NoFlags_TTYFalse verifies color is disabled when no flags are set and stdout is not a TTY.
func TestNewRenderer_NoFlags_TTYFalse(t *testing.T) {
	r := NewRenderer(false, false, false)
	if r.useColor {
		t.Error("expected useColor false when TTY is false and no flags are set")
	}
}

// TestNewRenderer_ForceColor verifies --color forces color on even if TTY is false.
func TestNewRenderer_ForceColor(t *testing.T) {
	r := NewRenderer(true, false, false)
	if !r.useColor {
		t.Error("expected useColor true when forceColor is true")
	}
}

// TestNewRenderer_ForceColorWithTTY verifies color is on when both forceColor and TTY are true.
func TestNewRenderer_ForceColorWithTTY(t *testing.T) {
	r := NewRenderer(true, false, true)
	if !r.useColor {
		t.Error("expected useColor true when forceColor and TTY are both true")
	}
}

// TestNewRenderer_NoColorOverridesForce verifies --no-color always disables color, even if forceColor is true.
func TestNewRenderer_NoColorOverridesForce(t *testing.T) {
	r := NewRenderer(true, true, true)
	if r.useColor {
		t.Error("expected useColor false when noColor overrides forceColor")
	}
}

// TestNewRenderer_NoColorOverridesTTY verifies --no-color disables color even on a TTY.
func TestNewRenderer_NoColorOverridesTTY(t *testing.T) {
	r := NewRenderer(false, true, true)
	if r.useColor {
		t.Error("expected useColor false when noColor overrides TTY")
	}
}

// TestNewRenderer_ZeroValueSafe ensures a zero-value Renderer defaults to monochrome.
func TestNewRenderer_ZeroValueSafe(t *testing.T) {
	var r Renderer
	if r.useColor {
		t.Error("expected zero-value Renderer to have useColor == false")
	}
}

// TestNewRenderer_PropagatesToBoard asserts that constructor color settings propagate to Board output.
func TestNewRenderer_PropagatesToBoard(t *testing.T) {
	grid := newEmptyGrid()
	grid[bottomRow][leftCol] = connect4.Player1

	rOn := NewRenderer(false, false, true)
	boardOn := rOn.Board(grid)
	if !strings.Contains(boardOn, testAnsiBlue) {
		t.Errorf("expected Board with color enabled to contain bright blue code %q", testAnsiBlue)
	}

	rOff := NewRenderer(false, true, true)
	boardOff := rOff.Board(grid)
	if strings.Contains(boardOff, testAnsiBlue) {
		t.Error("expected Board with color disabled to omit bright blue code")
	}
}

// TestNewRenderer_PropagatesToBannerAndError asserts that constructor color settings propagate to Banner and Error output.
func TestNewRenderer_PropagatesToBannerAndError(t *testing.T) {
	rOn := NewRenderer(false, false, true)
	bannerOn := rOn.Banner(connect4.Player1)
	if !strings.Contains(bannerOn, testAnsiBold) {
		t.Errorf("expected Banner with color enabled to contain bold code %q", testAnsiBold)
	}
	errOn := rOn.Error("fail")
	if !strings.Contains(errOn, testAnsiRed) {
		t.Errorf("expected Error with color enabled to contain red code %q", testAnsiRed)
	}

	rOff := NewRenderer(false, true, true)
	bannerOff := rOff.Banner(connect4.Player1)
	if strings.Contains(bannerOff, testAnsiBold) {
		t.Error("expected Banner with color disabled to omit bold code")
	}
	errOff := rOff.Error("fail")
	if strings.Contains(errOff, testAnsiRed) {
		t.Error("expected Error with color disabled to omit red code")
	}
}
