package ai

import (
	"connect4-go"
	"testing"
)

const (
	testDepthFive       = 5
	testDepthOne        = 1
	testDepthTwo        = 2
	invalidDepthNegOne  = -1
	invalidDepthNegFive = -5
)

// stubReader implements connect4.Reader with pre-canned state for testing the
// minimax engine without relying on a real *Game.
type stubReader struct {
	moves  []int
	player connect4.Player
	grid   [6][7]connect4.Player
}

func (s stubReader) ValidMoves() []int {
	return s.moves
}

func (s stubReader) CurrentPlayer() connect4.Player {
	return s.player
}

func (s stubReader) Grid() [6][7]connect4.Player {
	return s.grid
}

// TestEngineZeroValue verifies that a zero-value Engine has MaxDepth equal to
// zero and that calling ChooseMove returns an error.
func TestEngineZeroValue(t *testing.T) {
	var e Engine
	if e.MaxDepth != 0 {
		t.Errorf("zero-value Engine.MaxDepth = %d, want 0", e.MaxDepth)
	}

	_, err := e.ChooseMove(nil)
	if err == nil {
		t.Error("expected error from zero-value Engine.ChooseMove, got nil")
	}
}

// TestNewEngineWithDepth5 verifies that an Engine correctly stores a positive
// MaxDepth value.
func TestNewEngineWithDepth5(t *testing.T) {
	e := Engine{MaxDepth: testDepthFive}
	if e.MaxDepth != testDepthFive {
		t.Errorf("Engine.MaxDepth = %d, want %d", e.MaxDepth, testDepthFive)
	}
}

// TestChooseMoveRequiresNonZeroDepth verifies that ChooseMove returns an error
// when the Engine is configured with zero or negative MaxDepth.
func TestChooseMoveRequiresNonZeroDepth(t *testing.T) {
	tests := []struct {
		name  string
		depth int
	}{
		{"zero depth", 0},
		{"negative depth", invalidDepthNegOne},
		{"large negative depth", invalidDepthNegFive},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := Engine{MaxDepth: tt.depth}
			_, err := e.ChooseMove(nil)
			if err == nil {
				t.Errorf("expected error when MaxDepth is %d, got nil", tt.depth)
			}
		})
	}
}

// TestChooseMoveRequiresValidReader verifies that ChooseMove returns an error
// when passed a nil connect4.Reader.
func TestChooseMoveRequiresValidReader(t *testing.T) {
	e := Engine{MaxDepth: testDepthOne}
	_, err := e.ChooseMove(nil)
	if err == nil {
		t.Error("expected error when Reader is nil, got nil")
	}
}

// TestEngineDoesNotPanicOnNilReader ensures that ChooseMove returns an error
// rather than panicking when provided a nil Reader.
func TestEngineDoesNotPanicOnNilReader(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("ChooseMove panicked with nil Reader: %v", r)
		}
	}()

	e := Engine{MaxDepth: testDepthOne}
	_, err := e.ChooseMove(nil)
	if err == nil {
		t.Error("expected error when Reader is nil, got nil")
	}
}

// TestMinimaxSingleMoveWin verifies that ChooseMove selects the only available
// column when that move produces an immediate win for the current player.
func TestMinimaxSingleMoveWin(t *testing.T) {
	// Column 3 has three Player1 discs stacked from the bottom with an empty
	// space directly above. Dropping in column 3 completes a vertical four.
	grid := [6][7]connect4.Player{
		{connect4.None, connect4.None, connect4.None, connect4.None, connect4.None, connect4.None, connect4.None},
		{connect4.None, connect4.None, connect4.None, connect4.None, connect4.None, connect4.None, connect4.None},
		{connect4.None, connect4.None, connect4.None, connect4.None, connect4.None, connect4.None, connect4.None},
		{connect4.None, connect4.None, connect4.None, connect4.Player1, connect4.None, connect4.None, connect4.None},
		{connect4.None, connect4.None, connect4.None, connect4.Player1, connect4.None, connect4.None, connect4.None},
		{connect4.None, connect4.None, connect4.None, connect4.Player1, connect4.None, connect4.None, connect4.None},
	}

	e := Engine{MaxDepth: testDepthOne}
	stub := stubReader{
		moves:  []int{3},
		player: connect4.Player1,
		grid:   grid,
	}

	col, err := e.ChooseMove(stub)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if col != 3 {
		t.Errorf("ChooseMove = %d, want 3", col)
	}
}

// TestMinimaxAvoidsImmediateLoss verifies that at depth 2 the engine avoids a
// move that lets the opponent win on the very next turn.
func TestMinimaxAvoidsImmediateLoss(t *testing.T) {
	// Columns 0 and 1 have space at the top. Column 1 contains three Player2
	// discs stacked from the bottom; if Player1 does not block it now, Player2
	// can play there next and win vertically.
	grid := [6][7]connect4.Player{
		{connect4.None, connect4.None, connect4.None, connect4.None, connect4.None, connect4.None, connect4.None},
		{connect4.None, connect4.None, connect4.None, connect4.None, connect4.None, connect4.None, connect4.None},
		{connect4.None, connect4.None, connect4.None, connect4.None, connect4.None, connect4.None, connect4.None},
		{connect4.None, connect4.Player2, connect4.None, connect4.None, connect4.None, connect4.None, connect4.None},
		{connect4.Player1, connect4.Player2, connect4.None, connect4.None, connect4.None, connect4.None, connect4.None},
		{connect4.Player1, connect4.Player2, connect4.None, connect4.None, connect4.None, connect4.None, connect4.None},
	}

	e := Engine{MaxDepth: testDepthTwo}
	stub := stubReader{
		moves:  []int{0, 1},
		player: connect4.Player1,
		grid:   grid,
	}

	col, err := e.ChooseMove(stub)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if col != 1 {
		t.Errorf("ChooseMove = %d, want 1 (must block opponent's immediate win)", col)
	}
}

// TestMinimaxPrefersWinOverBlock verifies that the engine chooses an immediate
// winning move rather than merely blocking the opponent's threat.
func TestMinimaxPrefersWinOverBlock(t *testing.T) {
	// Column 0 has three Player1 discs from the bottom; playing there wins
	// vertically. Column 1 has three Player2 discs from the bottom; playing
	// there only blocks. The engine must prefer the win.
	grid := [6][7]connect4.Player{
		{connect4.None, connect4.None, connect4.None, connect4.None, connect4.None, connect4.None, connect4.None},
		{connect4.None, connect4.None, connect4.None, connect4.None, connect4.None, connect4.None, connect4.None},
		{connect4.None, connect4.None, connect4.None, connect4.None, connect4.None, connect4.None, connect4.None},
		{connect4.Player1, connect4.Player2, connect4.None, connect4.None, connect4.None, connect4.None, connect4.None},
		{connect4.Player1, connect4.Player2, connect4.None, connect4.None, connect4.None, connect4.None, connect4.None},
		{connect4.Player1, connect4.Player2, connect4.None, connect4.None, connect4.None, connect4.None, connect4.None},
	}

	e := Engine{MaxDepth: testDepthTwo}
	stub := stubReader{
		moves:  []int{0, 1},
		player: connect4.Player1,
		grid:   grid,
	}

	col, err := e.ChooseMove(stub)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if col != 0 {
		t.Errorf("ChooseMove = %d, want 0 (must prefer immediate win over block)", col)
	}
}

// TestMinimaxDrawScenario verifies that when only one move remains and it
// results in a full board with no winner, ChooseMove still returns that column
// without error.
func TestMinimaxDrawScenario(t *testing.T) {
	// Every cell is filled except the top of column 3. Filling it produces a
	// full board with no four-in-a-row for either player.
	grid := [6][7]connect4.Player{
		{connect4.Player1, connect4.Player2, connect4.Player1, connect4.None, connect4.Player1, connect4.Player2, connect4.Player1},
		{connect4.Player1, connect4.Player2, connect4.Player1, connect4.Player2, connect4.Player1, connect4.Player2, connect4.Player1},
		{connect4.Player2, connect4.Player1, connect4.Player2, connect4.Player1, connect4.Player2, connect4.Player1, connect4.Player2},
		{connect4.Player2, connect4.Player1, connect4.Player2, connect4.Player1, connect4.Player2, connect4.Player1, connect4.Player2},
		{connect4.Player1, connect4.Player2, connect4.Player1, connect4.Player2, connect4.Player1, connect4.Player2, connect4.Player1},
		{connect4.Player1, connect4.Player2, connect4.Player1, connect4.Player2, connect4.Player1, connect4.Player2, connect4.Player1},
	}

	e := Engine{MaxDepth: testDepthOne}
	stub := stubReader{
		moves:  []int{3},
		player: connect4.Player1,
		grid:   grid,
	}

	col, err := e.ChooseMove(stub)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if col != 3 {
		t.Errorf("ChooseMove = %d, want 3", col)
	}
}

// TestMinimaxNoValidMoves verifies that ChooseMove returns a descriptive error
// when the reader reports no available columns.
func TestMinimaxNoValidMoves(t *testing.T) {
	// Completely full board; no moves remain.
	grid := [6][7]connect4.Player{
		{connect4.Player1, connect4.Player2, connect4.Player1, connect4.Player2, connect4.Player1, connect4.Player2, connect4.Player1},
		{connect4.Player1, connect4.Player2, connect4.Player1, connect4.Player2, connect4.Player1, connect4.Player2, connect4.Player1},
		{connect4.Player2, connect4.Player1, connect4.Player2, connect4.Player1, connect4.Player2, connect4.Player1, connect4.Player2},
		{connect4.Player2, connect4.Player1, connect4.Player2, connect4.Player1, connect4.Player2, connect4.Player1, connect4.Player2},
		{connect4.Player1, connect4.Player2, connect4.Player1, connect4.Player2, connect4.Player1, connect4.Player2, connect4.Player1},
		{connect4.Player1, connect4.Player2, connect4.Player1, connect4.Player2, connect4.Player1, connect4.Player2, connect4.Player1},
	}

	e := Engine{MaxDepth: testDepthOne}
	stub := stubReader{
		moves:  []int{},
		player: connect4.Player1,
		grid:   grid,
	}

	_, err := e.ChooseMove(stub)
	if err == nil {
		t.Fatal("expected error for no valid moves, got nil")
	}
	want := "ai: no valid moves"
	if err.Error() != want {
		t.Errorf("error = %q, want %q", err.Error(), want)
	}
}

// TestMinimaxDepth0Behavior verifies that with MaxDepth 1 on an empty board
// the search evaluates only immediate children (heuristic 0) and deterministically
// returns the leftmost column.
func TestMinimaxDepth0Behavior(t *testing.T) {
	grid := [6][7]connect4.Player{} // entirely empty

	e := Engine{MaxDepth: testDepthOne}
	stub := stubReader{
		moves:  []int{0, 1, 2, 3, 4, 5, 6},
		player: connect4.Player1,
		grid:   grid,
	}

	col, err := e.ChooseMove(stub)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if col != 0 {
		t.Errorf("ChooseMove = %d, want 0 (leftmost tie-break at depth 0)", col)
	}
}
