package connect4

import "testing"

// TestPlayerZeroValue verifies that the zero value of Player is None.
func TestPlayerZeroValue(t *testing.T) {
	var p Player
	if p != None {
		t.Errorf("expected zero value Player to be None, got %v", p)
	}
}

// TestPlayerConstantsDistinct verifies that Player constants are unique.
func TestPlayerConstantsDistinct(t *testing.T) {
	if None == Player1 {
		t.Error("None and Player1 must be distinct constants")
	}
	if None == Player2 {
		t.Error("None and Player2 must be distinct constants")
	}
	if Player1 == Player2 {
		t.Error("Player1 and Player2 must be distinct constants")
	}
}

// TestGameImplementsReader verifies that Game satisfies the Reader interface.
func TestGameImplementsReader(_ *testing.T) {
	var _ Reader = (*Game)(nil)
}

// TestZeroValueCurrentPlayer asserts that a zero-value Game starts with Player1.
func TestZeroValueCurrentPlayer(t *testing.T) {
	var g Game
	if got := g.CurrentPlayer(); got != Player1 {
		t.Errorf("zero-value Game CurrentPlayer() = %v, want %v", got, Player1)
	}
}

// TestZeroValueGridEmpty asserts that a zero-value Game board is entirely None.
func TestZeroValueGridEmpty(t *testing.T) {
	var g Game
	grid := g.Grid()
	for r := 0; r < boardRows; r++ {
		for c := 0; c < boardCols; c++ {
			if grid[r][c] != None {
				t.Errorf("grid[%d][%d] = %v, want None", r, c, grid[r][c])
			}
		}
	}
}

// TestGridReturnsCopy asserts that mutating the returned grid does not affect the Game.
func TestGridReturnsCopy(t *testing.T) {
	var g Game
	grid1 := g.Grid()
	grid1[0][0] = Player1

	grid2 := g.Grid()
	if grid2[0][0] != None {
		t.Errorf("Grid() second call grid[0][0] = %v, want None", grid2[0][0])
	}
}

// TestNewGameReturnsFresh asserts that NewGame returns a non-nil fresh Game.
func TestNewGameReturnsFresh(t *testing.T) {
	g := NewGame()
	if g == nil {
		t.Fatal("NewGame() returned nil")
	}
	if got := g.CurrentPlayer(); got != Player1 {
		t.Errorf("NewGame() CurrentPlayer() = %v, want %v", got, Player1)
	}
	grid := g.Grid()
	for r := 0; r < boardRows; r++ {
		for c := 0; c < boardCols; c++ {
			if grid[r][c] != None {
				t.Errorf("NewGame() grid[%d][%d] = %v, want None", r, c, grid[r][c])
			}
		}
	}
}

// TestIndependentInstances asserts that distinct Game instances do not share state.
func TestIndependentInstances(t *testing.T) {
	g1 := NewGame()
	g2 := NewGame()
	if g1 == g2 {
		t.Fatal("NewGame() returned identical pointers; instances share state")
	}

	grid1 := g1.Grid()
	grid1[0][0] = Player1

	grid2 := g2.Grid()
	if grid2[0][0] != None {
		t.Errorf("g2 grid affected by g1 mutation: grid2[0][0] = %v, want None", grid2[0][0])
	}
}

// TestDropPlacesDiscAtBottom verifies that dropping into an empty column
// places the current player's disc in the lowest row.
func TestDropPlacesDiscAtBottom(t *testing.T) {
	var g Game
	if err := g.Drop(0); err != nil {
		t.Fatalf("unexpected error on first drop: %v", err)
	}
	grid := g.Grid()
	if grid[boardRows-1][0] != Player1 {
		t.Errorf("expected Player1 at bottom row, got %v", grid[boardRows-1][0])
	}
}

// TestDropAlternatesPlayer verifies that a valid drop switches the current
// player and that two drops return to the starting player.
func TestDropAlternatesPlayer(t *testing.T) {
	var g Game
	if got := g.CurrentPlayer(); got != Player1 {
		t.Fatalf("expected starter to be Player1, got %v", got)
	}
	if err := g.Drop(0); err != nil {
		t.Fatalf("unexpected error on first drop: %v", err)
	}
	if got := g.CurrentPlayer(); got != Player2 {
		t.Errorf("after one drop: expected Player2, got %v", got)
	}
	if err := g.Drop(1); err != nil {
		t.Fatalf("unexpected error on second drop: %v", err)
	}
	if got := g.CurrentPlayer(); got != Player1 {
		t.Errorf("after two drops: expected Player1, got %v", got)
	}
}

// TestDropStacksCorrectly verifies that successive drops in the same
// column fill rows from the bottom up, and that an overfill returns an error.
func TestDropStacksCorrectly(t *testing.T) {
	var g Game
	for i := 0; i < boardRows; i++ {
		if err := g.Drop(0); err != nil {
			t.Fatalf("drop %d: unexpected error: %v", i+1, err)
		}
		grid := g.Grid()
		wantRow := boardRows - 1 - i
		if grid[wantRow][0] == None {
			t.Errorf("drop %d: expected disc at row %d, got None", i+1, wantRow)
		}
	}
	if err := g.Drop(0); err == nil {
		t.Fatal("expected error when dropping into a full column, got nil")
	}
}

// TestDropOutOfBounds verifies that dropping outside the valid column
// range returns an error and leaves the game state untouched.
func TestDropOutOfBounds(t *testing.T) {
	const colOutOfBoundsNeg = -1
	const colOutOfBoundsPos = boardCols

	var g Game
	before := g.Grid()
	beforePlayer := g.CurrentPlayer()

	if err := g.Drop(colOutOfBoundsNeg); err == nil {
		t.Errorf("expected error for column %d, got nil", colOutOfBoundsNeg)
	}
	if player := g.CurrentPlayer(); player != beforePlayer {
		t.Errorf("column %d: player changed to %v, want %v", colOutOfBoundsNeg, player, beforePlayer)
	}
	if grid := g.Grid(); grid != before {
		t.Errorf("column %d: board state should remain unchanged after error", colOutOfBoundsNeg)
	}

	if err := g.Drop(colOutOfBoundsPos); err == nil {
		t.Errorf("expected error for column %d, got nil", colOutOfBoundsPos)
	}
	if player := g.CurrentPlayer(); player != beforePlayer {
		t.Errorf("column %d: player changed to %v, want %v", colOutOfBoundsPos, player, beforePlayer)
	}
	if grid := g.Grid(); grid != before {
		t.Errorf("column %d: board state should remain unchanged after error", colOutOfBoundsPos)
	}
}

// TestDropFullColumn verifies that dropping into an already full column
// returns a descriptive error.
func TestDropFullColumn(t *testing.T) {
	var g Game
	for i := 0; i < boardRows; i++ {
		if err := g.Drop(0); err != nil {
			t.Fatalf("setup drop %d: unexpected error: %v", i+1, err)
		}
	}
	if err := g.Drop(0); err == nil {
		t.Fatal("expected error for full column, got nil")
	}
}

// TestDropErrorDoesNotAdvanceState verifies that any error from Drop
// leaves CurrentPlayer and Grid exactly as they were before the call.
func TestDropErrorDoesNotAdvanceState(t *testing.T) {
	const invalidCol = -1

	var g Game
	beforeGrid := g.Grid()
	beforePlayer := g.CurrentPlayer()

	// Trigger an out-of-bounds error.
	_ = g.Drop(invalidCol)

	if got := g.CurrentPlayer(); got != beforePlayer {
		t.Errorf("CurrentPlayer() = %v after error, want %v", got, beforePlayer)
	}
	if got := g.Grid(); got != beforeGrid {
		t.Error("Grid() changed after an erroring Drop call")
	}
}

// TestValidMovesEmptyBoard verifies that all columns are available on a
// fresh board.
func TestValidMovesEmptyBoard(t *testing.T) {
	var g Game
	got := g.ValidMoves()
	expected := make([]int, boardCols)
	for i := range expected {
		expected[i] = i
	}
	if len(got) != len(expected) {
		t.Fatalf("len(ValidMoves()) = %d, want %d", len(got), len(expected))
	}
	for i, v := range expected {
		if got[i] != v {
			t.Errorf("ValidMoves()[%d] = %d, want %d", i, got[i], v)
		}
	}
}

// TestValidMovesExcludesFull verifies that a completely filled column
// is omitted from the returned slice.
func TestValidMovesExcludesFull(t *testing.T) {
	var g Game
	for i := 0; i < boardRows; i++ {
		if err := g.Drop(0); err != nil {
			t.Fatalf("setup drop %d: unexpected error: %v", i+1, err)
		}
	}
	got := g.ValidMoves()
	for _, col := range got {
		if col == 0 {
			t.Error("full column 0 should not appear in ValidMoves")
		}
	}
	if len(got) != boardCols-1 {
		t.Errorf("len(ValidMoves()) = %d, want %d", len(got), boardCols-1)
	}
}

// TestValidMovesReturnsCopy verifies that mutating the slice returned
// by ValidMoves does not affect the result of subsequent calls.
func TestValidMovesReturnsCopy(t *testing.T) {
	const sentinel = -1

	var g Game
	m1 := g.ValidMoves()
	if len(m1) == 0 {
		t.Fatal("expected non-empty ValidMoves on empty board")
	}
	m1[0] = sentinel
	m2 := g.ValidMoves()
	if m2[0] == sentinel {
		t.Error("mutating a previous ValidMoves slice affected a new call's result")
	}
}

// TestValidMovesOrder verifies that columns are listed in strictly
// ascending order.
func TestValidMovesOrder(t *testing.T) {
	var g Game
	moves := g.ValidMoves()
	for i := 1; i < len(moves); i++ {
		if moves[i] <= moves[i-1] {
			t.Errorf("ValidMoves() not ascending: moves[%d]=%d <= moves[%d]=%d", i, moves[i], i-1, moves[i-1])
		}
	}
}
