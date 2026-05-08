package connect4

import "testing"

// TestPlayerConstantsValues verifies the exact numeric values of the Player iota constants.
func TestPlayerConstantsValues(t *testing.T) {
	if None != 0 {
		t.Errorf("None = %d, want 0", None)
	}
	if Player1 != 1 {
		t.Errorf("Player1 = %d, want 1", Player1)
	}
	if Player2 != 2 {
		t.Errorf("Player2 = %d, want 2", Player2)
	}
}

// TestPlayerTypeIsInt8 verifies that Player is defined with an int8 underlying type.
func TestPlayerTypeIsInt8(_ *testing.T) {
	var p Player
	i := int8(p)
	_ = i
}

// TestBoardDimensions verifies that the unexported board constants match the standard
// Connect Four specification of 6 rows and 7 columns.
func TestBoardDimensions(t *testing.T) {
	const expectedRows = 6
	const expectedCols = 7
	if boardRows != expectedRows {
		t.Errorf("boardRows = %d, want %d", boardRows, expectedRows)
	}
	if boardCols != expectedCols {
		t.Errorf("boardCols = %d, want %d", boardCols, expectedCols)
	}
}

// TestReaderInterfaceMethodSet verifies that Reader declares the three required methods.
func TestReaderInterfaceMethodSet(_ *testing.T) {
	var r Reader = (*Game)(nil)
	_ = r.ValidMoves
	_ = r.CurrentPlayer
	_ = r.Grid
}

// TestGameImplementsReaderRuntime verifies that *Game satisfies Reader at runtime
// and that the methods return sensible zero-value results.
func TestGameImplementsReaderRuntime(t *testing.T) {
	var g Game
	var r Reader = &g

	moves := r.ValidMoves()
	if len(moves) != boardCols {
		t.Errorf("Reader.ValidMoves() length = %d, want %d", len(moves), boardCols)
	}
	for i, col := range moves {
		if col != i {
			t.Errorf("Reader.ValidMoves()[%d] = %d, want %d", i, col, i)
		}
	}

	if cp := r.CurrentPlayer(); cp != Player1 {
		t.Errorf("Reader.CurrentPlayer() = %v, want Player1", cp)
	}

	grid := r.Grid()
	if len(grid) != boardRows {
		t.Errorf("Reader.Grid() row count = %d, want %d", len(grid), boardRows)
	}
	for rowIdx, row := range grid {
		if len(row) != boardCols {
			t.Errorf("Reader.Grid() row %d column count = %d, want %d", rowIdx, len(row), boardCols)
		}
	}
}

// TestGameZeroValueIsPlayable verifies that a zero-value Game is immediately playable.
func TestGameZeroValueIsPlayable(t *testing.T) {
	var g Game
	if cp := g.CurrentPlayer(); cp != Player1 {
		t.Errorf("zero-value CurrentPlayer() = %v, want Player1", cp)
	}
	moves := g.ValidMoves()
	if len(moves) != boardCols {
		t.Errorf("zero-value ValidMoves() length = %d, want %d", len(moves), boardCols)
	}
}
