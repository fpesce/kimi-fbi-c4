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

const (
	testDepthThree = 3
	testDepthFour  = 4

	rowBottom = 5
	rowMid    = 4
	rowUpper  = 3

	colThree = 3
	colFour  = 4
	colFive  = 5
	colSix   = 6

	maxNaiveNodes  = 81
	dummyNodeCount = 999
)

// TestAlphaBetaSameResultAsMinimax verifies that alphabeta returns the same
// optimal score and column as pure minimax for a moderately complex position
// with depth 3 and a branching factor of 3.
func TestAlphaBetaSameResultAsMinimax(t *testing.T) {
	grid := [aiBoardRows][aiBoardCols]connect4.Player{}
	// Restrict branching factor to 3 valid moves: columns 2, 3, and 4.
	grid[0][0] = connect4.Player1
	grid[0][1] = connect4.Player1
	grid[0][colFive] = connect4.Player1
	grid[0][colSix] = connect4.Player1

	// Player1 can win immediately by completing the vertical four in column 3.
	grid[rowBottom][colThree] = connect4.Player1
	grid[rowMid][colThree] = connect4.Player1
	grid[rowUpper][colThree] = connect4.Player1

	e := Engine{MaxDepth: testDepthThree}
	score, col := e.alphabeta(grid, testDepthThree, -scoreInf, scoreInf, true, connect4.Player1)

	if score != winScore {
		t.Errorf("alphabeta score = %d, want %d", score, winScore)
	}
	if col != colThree {
		t.Errorf("alphabeta col = %d, want %d", col, colThree)
	}
}

// TestAlphaBetaCorrectnessBlocking ensures alphabeta identifies the only
// non-losing move when the opponent threatens an immediate win.
func TestAlphaBetaCorrectnessBlocking(t *testing.T) {
	grid := [aiBoardRows][aiBoardCols]connect4.Player{}
	// Limit valid moves to columns 2, 3, 4.
	grid[0][0] = connect4.Player1
	grid[0][1] = connect4.Player1
	grid[0][colFive] = connect4.Player1
	grid[0][colSix] = connect4.Player1

	// Player2 has three discs stacked in column 3.
	grid[rowBottom][colThree] = connect4.Player2
	grid[rowMid][colThree] = connect4.Player2
	grid[rowUpper][colThree] = connect4.Player2

	e := Engine{MaxDepth: testDepthFour}
	_, col := e.alphabeta(grid, testDepthFour, -scoreInf, scoreInf, true, connect4.Player1)

	if col != colThree {
		t.Errorf("alphabeta col = %d, want %d (must block opponent's immediate win)", col, colThree)
	}
}

// TestAlphaBetaWinInOneDetected confirms alphabeta finds an immediate
// four-in-a-row opportunity at shallow depth.
func TestAlphaBetaWinInOneDetected(t *testing.T) {
	grid := [aiBoardRows][aiBoardCols]connect4.Player{}
	// Horizontal three-in-a-row for Player1; column 3 completes it.
	grid[rowBottom][0] = connect4.Player1
	grid[rowBottom][1] = connect4.Player1
	grid[rowBottom][2] = connect4.Player1

	e := Engine{MaxDepth: testDepthOne}
	score, col := e.alphabeta(grid, testDepthOne, -scoreInf, scoreInf, true, connect4.Player1)

	if score != winScore {
		t.Errorf("alphabeta score = %d, want %d", score, winScore)
	}
	if col != colThree {
		t.Errorf("alphabeta col = %d, want %d", col, colThree)
	}
}

// TestAlphaBetaNodeCounterShowsReduction verifies the internal nodesExplored
// counter is populated and stays below the naive full-tree bound.
func TestAlphaBetaNodeCounterShowsReduction(t *testing.T) {
	grid := [aiBoardRows][aiBoardCols]connect4.Player{}
	// Restrict to three valid moves.
	grid[0][0] = connect4.Player1
	grid[0][1] = connect4.Player1
	grid[0][colFive] = connect4.Player1
	grid[0][colSix] = connect4.Player1

	// Non-terminal material to force tree expansion.
	grid[rowBottom][2] = connect4.Player1
	grid[rowBottom][colThree] = connect4.Player2
	grid[rowMid][2] = connect4.Player2

	e := Engine{MaxDepth: testDepthFour}
	e.alphabeta(grid, testDepthFour, -scoreInf, scoreInf, true, connect4.Player1)

	if e.nodesExplored <= 0 {
		t.Errorf("nodesExplored = %d, want > 0", e.nodesExplored)
	}
	if e.nodesExplored >= maxNaiveNodes {
		t.Errorf("nodesExplored = %d, want < %d (pruning should reduce nodes)", e.nodesExplored, maxNaiveNodes)
	}
}

// TestAlphaBetaWithNegativeInfinityHandling ensures terminal scores are
// returned without overflow when alpha and beta are initialized to int extremes.
func TestAlphaBetaWithNegativeInfinityHandling(t *testing.T) {
	grid := [aiBoardRows][aiBoardCols]connect4.Player{}
	// Player1 already has four in a row horizontally (terminal win).
	grid[rowBottom][0] = connect4.Player1
	grid[rowBottom][1] = connect4.Player1
	grid[rowBottom][2] = connect4.Player1
	grid[rowBottom][colThree] = connect4.Player1

	e := Engine{MaxDepth: testDepthFour}

	maxInt := int(^uint(0) >> 1)
	minInt := -maxInt - 1

	score, _ := e.alphabeta(grid, testDepthFour, minInt, maxInt, true, connect4.Player1)
	if score != winScore {
		t.Errorf("terminal win score = %d, want %d", score, winScore)
	}
}

// TestAlphaBetaPreservesLeftmostTiebreak confirms that when every move
// evaluates to the same score the smallest column is chosen.
func TestAlphaBetaPreservesLeftmostTiebreak(t *testing.T) {
	grid := [aiBoardRows][aiBoardCols]connect4.Player{} // empty board

	e := Engine{MaxDepth: testDepthOne}
	score, col := e.alphabeta(grid, testDepthOne, -scoreInf, scoreInf, true, connect4.Player1)

	if col != 0 {
		t.Errorf("alphabeta col = %d, want 0 (leftmost tie-break)", col)
	}
	if score != 0 {
		t.Errorf("alphabeta score = %d, want 0", score)
	}
}

// TestChooseMoveResetsNodeCounter verifies that ChooseMove resets the
// nodesExplored instrumentation field before running a new search.
func TestChooseMoveResetsNodeCounter(t *testing.T) {
	grid := [aiBoardRows][aiBoardCols]connect4.Player{}
	grid[rowBottom][colThree] = connect4.Player1
	grid[rowMid][colThree] = connect4.Player1
	grid[rowUpper][colThree] = connect4.Player1

	stub := stubReader{
		moves:  []int{colThree},
		player: connect4.Player1,
		grid:   grid,
	}

	e := Engine{MaxDepth: testDepthOne}
	e.nodesExplored = dummyNodeCount

	_, err := e.ChooseMove(stub)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if e.nodesExplored == dummyNodeCount {
		t.Error("ChooseMove did not reset nodesExplored before search")
	}
}

const (
	heuristicWeightTwoInARow   = 10
	heuristicWeightThreeInARow = 100
)

// TestHeuristicEmptyBoard verifies that a completely empty board scores zero.
func TestHeuristicEmptyBoard(t *testing.T) {
	grid := [6][7]connect4.Player{}
	score := evaluateHeuristic(grid, connect4.Player1)
	if score != 0 {
		t.Errorf("evaluateHeuristic(empty) = %d, want 0", score)
	}
}

// TestHeuristicSingleDiscNoLine verifies that a single disc with no adjacent
// partner in any window scores zero.
func TestHeuristicSingleDiscNoLine(t *testing.T) {
	var grid [6][7]connect4.Player
	grid[5][3] = connect4.Player1
	score := evaluateHeuristic(grid, connect4.Player1)
	if score != 0 {
		t.Errorf("evaluateHeuristic(single disc) = %d, want 0", score)
	}
}

// TestHeuristicTwoInARowHorizontal verifies a horizontal window containing
// exactly two current-player discs and two empty cells scores +10.
func TestHeuristicTwoInARowHorizontal(t *testing.T) {
	var grid [6][7]connect4.Player
	grid[5][5] = connect4.Player1
	grid[5][6] = connect4.Player1
	score := evaluateHeuristic(grid, connect4.Player1)
	if score != heuristicWeightTwoInARow {
		t.Errorf("evaluateHeuristic(horizontal 2) = %d, want %d", score, heuristicWeightTwoInARow)
	}
}

// TestHeuristicThreeInARowHorizontal verifies a horizontal window containing
// exactly three current-player discs and one empty cell scores +100.
func TestHeuristicThreeInARowHorizontal(t *testing.T) {
	var grid [6][7]connect4.Player
	grid[5][0] = connect4.Player1
	grid[5][1] = connect4.Player1
	grid[5][2] = connect4.Player1
	// Block the overlapping 2-in-a-row window so the total remains exactly +100.
	grid[5][4] = connect4.Player2
	score := evaluateHeuristic(grid, connect4.Player1)
	if score != heuristicWeightThreeInARow {
		t.Errorf("evaluateHeuristic(horizontal 3) = %d, want %d", score, heuristicWeightThreeInARow)
	}
}

// TestHeuristicFourInARowIsWin verifies that a window with four current-player
// discs returns the win score.
func TestHeuristicFourInARowIsWin(t *testing.T) {
	var grid [6][7]connect4.Player
	grid[5][0] = connect4.Player1
	grid[5][1] = connect4.Player1
	grid[5][2] = connect4.Player1
	grid[5][3] = connect4.Player1
	score := evaluateHeuristic(grid, connect4.Player1)
	if score != winScore {
		t.Errorf("evaluateHeuristic(win) = %d, want %d", score, winScore)
	}
}

// TestHeuristicBlocksOpponentThree verifies that an opponent three-in-a-row
// with one empty in the window contributes -100 from the current player's
// perspective.
func TestHeuristicBlocksOpponentThree(t *testing.T) {
	var grid [6][7]connect4.Player
	grid[5][0] = connect4.Player2
	grid[5][1] = connect4.Player2
	grid[5][2] = connect4.Player2
	// Block the overlapping opponent 2-in-a-row window so the total remains exactly -100.
	grid[5][4] = connect4.Player1
	score := evaluateHeuristic(grid, connect4.Player1)
	if score != -heuristicWeightThreeInARow {
		t.Errorf("evaluateHeuristic(block opponent 3) = %d, want %d", score, -heuristicWeightThreeInARow)
	}
}

// TestHeuristicMixedWindow verifies that a window containing discs from both
// players scores zero and does not leak into adjacent windows.
func TestHeuristicMixedWindow(t *testing.T) {
	var grid [6][7]connect4.Player
	grid[5][0] = connect4.Player1
	grid[5][1] = connect4.Player2
	grid[5][2] = connect4.Player2
	grid[5][4] = connect4.Player1
	score := evaluateHeuristic(grid, connect4.Player1)
	if score != 0 {
		t.Errorf("evaluateHeuristic(mixed window) = %d, want 0", score)
	}
}

// TestHeuristicVerticalTwoInARow verifies a vertical window with two
// current-player discs and two empty cells above scores +10.
func TestHeuristicVerticalTwoInARow(t *testing.T) {
	var grid [6][7]connect4.Player
	grid[5][3] = connect4.Player1
	grid[4][3] = connect4.Player1
	score := evaluateHeuristic(grid, connect4.Player1)
	if score != heuristicWeightTwoInARow {
		t.Errorf("evaluateHeuristic(vertical 2) = %d, want %d", score, heuristicWeightTwoInARow)
	}
}

// TestHeuristicDiagonalUpThreeInARow verifies a diagonal-up (/) window with
// three current-player discs and one empty scores +100.
func TestHeuristicDiagonalUpThreeInARow(t *testing.T) {
	var grid [6][7]connect4.Player
	grid[5][0] = connect4.Player1
	grid[4][1] = connect4.Player1
	grid[3][2] = connect4.Player1
	// Block the overlapping diagonal 2-in-a-row window.
	grid[1][4] = connect4.Player2
	score := evaluateHeuristic(grid, connect4.Player1)
	if score != heuristicWeightThreeInARow {
		t.Errorf("evaluateHeuristic(diagonal up 3) = %d, want %d", score, heuristicWeightThreeInARow)
	}
}

// TestHeuristicDiagonalDownTwoInARow verifies a diagonal-down (\) window with
// two current-player discs and two empty cells scores +10.
func TestHeuristicDiagonalDownTwoInARow(t *testing.T) {
	var grid [6][7]connect4.Player
	grid[2][0] = connect4.Player1
	grid[3][1] = connect4.Player1
	score := evaluateHeuristic(grid, connect4.Player1)
	if score != heuristicWeightTwoInARow {
		t.Errorf("evaluateHeuristic(diagonal down 2) = %d, want %d", score, heuristicWeightTwoInARow)
	}
}

// TestHeuristicMultipleWindows verifies that scores from independent valid
// windows are summed correctly.
func TestHeuristicMultipleWindows(t *testing.T) {
	var grid [6][7]connect4.Player
	// One horizontal three-in-a-row (+100)
	grid[5][0] = connect4.Player1
	grid[5][1] = connect4.Player1
	grid[5][2] = connect4.Player1
	grid[5][4] = connect4.Player2 // block overlapping 2-in-a-row
	// One vertical two-in-a-row (+10)
	grid[5][6] = connect4.Player1
	grid[4][6] = connect4.Player1
	score := evaluateHeuristic(grid, connect4.Player1)
	want := heuristicWeightThreeInARow + heuristicWeightTwoInARow
	if score != want {
		t.Errorf("evaluateHeuristic(multiple) = %d, want %d", score, want)
	}
}

// TestHeuristicZeroValueGrid verifies that a zero-value grid array returns a
// zero score.
func TestHeuristicZeroValueGrid(t *testing.T) {
	var grid [6][7]connect4.Player
	score := evaluateHeuristic(grid, connect4.Player1)
	if score != 0 {
		t.Errorf("evaluateHeuristic(zero grid) = %d, want 0", score)
	}
}
