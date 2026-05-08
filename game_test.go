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
