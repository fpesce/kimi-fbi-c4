package ai

import (
	"connect4-go"
	"errors"
	"testing"
)

const (
	testDepth = 5
	testCol0  = 0
	testCol1  = 1
	testCol2  = 2
	testCol3  = 3
	testCol4  = 4
	testCol5  = 5
	testCol6  = 6
)

// mockReader is a test double implementing connect4.Reader.
type mockReader struct {
	grid          [aiBoardRows][aiBoardCols]connect4.Player
	currentPlayer connect4.Player
	moves         []int
}

// ValidMoves returns the configured move slice.
func (m *mockReader) ValidMoves() []int {
	return m.moves
}

// CurrentPlayer returns the configured player.
func (m *mockReader) CurrentPlayer() connect4.Player {
	return m.currentPlayer
}

// Grid returns the configured board grid.
func (m *mockReader) Grid() [aiBoardRows][aiBoardCols]connect4.Player {
	return m.grid
}

// TestEngine_ChooseMove_NilReader verifies that a nil reader produces an error.
func TestEngine_ChooseMove_NilReader(t *testing.T) {
	t.Parallel()

	e := &Engine{MaxDepth: testDepth}
	_, err := e.ChooseMove(nil)
	if err == nil {
		t.Fatal("expected error for nil reader, got nil")
	}
}

// TestEngine_ChooseMove_InvalidDepth verifies that non-positive depth is rejected.
func TestEngine_ChooseMove_InvalidDepth(t *testing.T) {
	t.Parallel()

	e := &Engine{MaxDepth: 0}
	m := &mockReader{
		moves:         []int{testCol0, testCol1, testCol2, testCol3, testCol4, testCol5, testCol6},
		currentPlayer: connect4.Player1,
	}
	_, err := e.ChooseMove(m)
	if err == nil {
		t.Fatal("expected error for MaxDepth <= 0, got nil")
	}
}

// TestEngine_ChooseMove_NoValidMoves verifies that an empty move list produces an error.
func TestEngine_ChooseMove_NoValidMoves(t *testing.T) {
	t.Parallel()

	e := &Engine{MaxDepth: testDepth}
	m := &mockReader{
		moves:         []int{},
		currentPlayer: connect4.Player1,
	}
	_, err := e.ChooseMove(m)
	if err == nil {
		t.Fatal("expected error when no valid moves exist, got nil")
	}
}

// TestEngine_ChooseMove_TerminalPosition verifies that ChooseMove errors when the game is already over.
func TestEngine_ChooseMove_TerminalPosition(t *testing.T) {
	t.Parallel()

	// Horizontal four-in-a-row for Player1 on row 0.
	var g [aiBoardRows][aiBoardCols]connect4.Player
	for c := testCol0; c < aiTargetConnect; c++ {
		g[aiBoardRows-1][c] = connect4.Player1
	}

	e := &Engine{MaxDepth: testDepth}
	m := &mockReader{
		grid:          g,
		moves:         []int{testCol4, testCol5, testCol6},
		currentPlayer: connect4.Player2,
	}
	_, err := e.ChooseMove(m)
	if err == nil {
		t.Fatal("expected error for terminal position, got nil")
	}
}

// TestEngine_ChooseMove_MoveFuncErrorPropagated verifies that MoveFunc errors are returned unchanged.
func TestEngine_ChooseMove_MoveFuncErrorPropagated(t *testing.T) {
	t.Parallel()

	wantErr := errors.New("search error")
	e := &Engine{
		MaxDepth: testDepth,
		MoveFunc: func(connect4.Reader) (int, error) {
			return 0, wantErr
		},
	}
	m := &mockReader{
		moves:         []int{testCol0, testCol1, testCol2},
		currentPlayer: connect4.Player1,
	}
	gotCol, gotErr := e.ChooseMove(m)
	if gotCol != 0 {
		t.Errorf("expected column 0, got %d", gotCol)
	}
	if !errors.Is(gotErr, wantErr) {
		t.Fatalf("expected exact error %v, got %v", wantErr, gotErr)
	}
}

// TestEngine_ChooseMove_DelegatesToMoveFunc verifies that a successful MoveFunc result is passed through.
func TestEngine_ChooseMove_DelegatesToMoveFunc(t *testing.T) {
	t.Parallel()

	e := &Engine{
		MaxDepth: testDepth,
		MoveFunc: func(connect4.Reader) (int, error) {
			return testCol3, nil
		},
	}
	m := &mockReader{
		moves:         []int{testCol0, testCol1, testCol2, testCol3},
		currentPlayer: connect4.Player1,
	}
	col, err := e.ChooseMove(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if col != testCol3 {
		t.Errorf("expected column %d, got %d", testCol3, col)
	}
}

// TestValidMoves verifies that validMoves returns only columns with space in the top row.
func TestValidMoves(t *testing.T) {
	t.Parallel()

	var g [aiBoardRows][aiBoardCols]connect4.Player
	moves := validMoves(g)
	if len(moves) != aiBoardCols {
		t.Fatalf("expected %d valid moves on empty board, got %d", aiBoardCols, len(moves))
	}

	// Fill column 0 from bottom to top.
	for r := aiBoardRows - 1; r >= deltaNone; r-- {
		g[r][testCol0] = connect4.Player1
	}
	moves = validMoves(g)
	for _, c := range moves {
		if c == testCol0 {
			t.Fatal("expected full column 0 to be excluded from valid moves")
		}
	}
}

// TestSimulateMove verifies disc placement and full-column rejection.
func TestSimulateMove(t *testing.T) {
	t.Parallel()

	var g [aiBoardRows][aiBoardCols]connect4.Player
	newGrid, err := simulateMove(g, testCol3, connect4.Player1)
	if err != nil {
		t.Fatalf("unexpected error on empty column: %v", err)
	}
	if newGrid[aiBoardRows-1][testCol3] != connect4.Player1 {
		t.Error("expected disc to land in bottom row")
	}

	// Fill the column.
	for r := aiBoardRows - 1; r >= deltaNone; r-- {
		g[r][testCol0] = connect4.Player1
	}
	_, err = simulateMove(g, testCol0, connect4.Player2)
	if err == nil {
		t.Fatal("expected error when simulating move on full column")
	}
}

// TestWinnerHorizontal detects a horizontal four-in-a-row.
func TestWinnerHorizontal(t *testing.T) {
	t.Parallel()

	var g [aiBoardRows][aiBoardCols]connect4.Player
	for c := testCol0; c < aiTargetConnect; c++ {
		g[aiBoardRows-1][c] = connect4.Player1
	}
	if w := winner(g); w != connect4.Player1 {
		t.Errorf("expected Player1 to win horizontally, got %v", w)
	}
}

// TestWinnerVertical detects a vertical four-in-a-row.
func TestWinnerVertical(t *testing.T) {
	t.Parallel()

	var g [aiBoardRows][aiBoardCols]connect4.Player
	for r := aiBoardRows - 1; r >= aiBoardRows-aiTargetConnect; r-- {
		g[r][testCol0] = connect4.Player2
	}
	if w := winner(g); w != connect4.Player2 {
		t.Errorf("expected Player2 to win vertically, got %v", w)
	}
}

// TestWinnerDiagonalDownRight detects a diagonal down-right four-in-a-row.
func TestWinnerDiagonalDownRight(t *testing.T) {
	t.Parallel()

	var g [aiBoardRows][aiBoardCols]connect4.Player
	for i := testCol0; i < aiTargetConnect; i++ {
		g[aiBoardRows-1-i][i] = connect4.Player1
	}
	if w := winner(g); w != connect4.Player1 {
		t.Errorf("expected Player1 to win diagonal down-right, got %v", w)
	}
}

// TestWinnerDiagonalUpRight detects a diagonal up-right four-in-a-row.
func TestWinnerDiagonalUpRight(t *testing.T) {
	t.Parallel()

	var g [aiBoardRows][aiBoardCols]connect4.Player
	for i := testCol0; i < aiTargetConnect; i++ {
		g[i][i] = connect4.Player2
	}
	if w := winner(g); w != connect4.Player2 {
		t.Errorf("expected Player2 to win diagonal up-right, got %v", w)
	}
}

// TestWinnerNone verifies no winner on an empty board.
func TestWinnerNone(t *testing.T) {
	t.Parallel()

	var g [aiBoardRows][aiBoardCols]connect4.Player
	if w := winner(g); w != connect4.None {
		t.Errorf("expected no winner on empty board, got %v", w)
	}
}

// TestIsTerminalWin verifies isTerminal reports a win.
func TestIsTerminalWin(t *testing.T) {
	t.Parallel()

	var g [aiBoardRows][aiBoardCols]connect4.Player
	for c := testCol0; c < aiTargetConnect; c++ {
		g[aiBoardRows-1][c] = connect4.Player1
	}
	w, over := isTerminal(g)
	if !over {
		t.Fatal("expected terminal true for win")
	}
	if w != connect4.Player1 {
		t.Errorf("expected winner Player1, got %v", w)
	}
}

// TestIsTerminalDraw verifies isTerminal reports a draw when the board is full.
func TestIsTerminalDraw(t *testing.T) {
	t.Parallel()

	var g [aiBoardRows][aiBoardCols]connect4.Player
	for r := deltaNone; r < aiBoardRows; r++ {
		for c := deltaNone; c < aiBoardCols; c++ {
			if (r+c)%2 == 0 {
				g[r][c] = connect4.Player1
			} else {
				g[r][c] = connect4.Player2
			}
		}
	}
	w, over := isTerminal(g)
	if !over {
		t.Fatal("expected terminal true for full board")
	}
	if w != connect4.None {
		t.Errorf("expected no winner for draw, got %v", w)
	}
}

// TestEvaluateHeuristicPrefersCenter verifies that the heuristic assigns a non-zero score to an empty board from Player1's perspective.
func TestEvaluateHeuristicPrefersCenter(t *testing.T) {
	t.Parallel()

	var g [aiBoardRows][aiBoardCols]connect4.Player
	score := evaluateHeuristic(g, connect4.Player1)
	if score == 0 {
		t.Error("expected non-zero heuristic for empty board (center control)")
	}
}

// TestEvaluateHeuristicDetectsThreeInARow verifies that a three-in-a-row with one open end scores higher than a two-in-a-row.
func TestEvaluateHeuristicDetectsThreeInARow(t *testing.T) {
	t.Parallel()

	var twoInRow [aiBoardRows][aiBoardCols]connect4.Player
	twoInRow[aiBoardRows-1][testCol0] = connect4.Player1
	twoInRow[aiBoardRows-1][testCol1] = connect4.Player1

	var threeInRow [aiBoardRows][aiBoardCols]connect4.Player
	threeInRow[aiBoardRows-1][testCol0] = connect4.Player1
	threeInRow[aiBoardRows-1][testCol1] = connect4.Player1
	threeInRow[aiBoardRows-1][testCol2] = connect4.Player1

	scoreTwo := evaluateHeuristic(twoInRow, connect4.Player1)
	scoreThree := evaluateHeuristic(threeInRow, connect4.Player1)
	if scoreThree <= scoreTwo {
		t.Errorf("expected three-in-a-row score %d > two-in-a-row score %d", scoreThree, scoreTwo)
	}
}

// TestOpponentSwitching verifies opponent returns the other player.
func TestOpponentSwitching(t *testing.T) {
	t.Parallel()

	if opponent(connect4.Player1) != connect4.Player2 {
		t.Error("expected opponent of Player1 to be Player2")
	}
	if opponent(connect4.Player2) != connect4.Player1 {
		t.Error("expected opponent of Player2 to be Player1")
	}
}

// TestEngine_ChooseMove_SelectsWinningMove verifies the engine picks an immediate winning column.
func TestEngine_ChooseMove_SelectsWinningMove(t *testing.T) {
	t.Parallel()

	// Player1 has three in a row at the bottom; column 3 completes it.
	var g [aiBoardRows][aiBoardCols]connect4.Player
	bottom := aiBoardRows - 1
	g[bottom][testCol0] = connect4.Player1
	g[bottom][testCol1] = connect4.Player1
	g[bottom][testCol2] = connect4.Player1

	e := &Engine{MaxDepth: testDepth}
	m := &mockReader{
		grid:          g,
		moves:         []int{testCol0, testCol1, testCol2, testCol3, testCol4, testCol5, testCol6},
		currentPlayer: connect4.Player1,
	}
	col, err := e.ChooseMove(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if col != testCol3 {
		t.Errorf("expected engine to choose winning column %d, got %d", testCol3, col)
	}
}
