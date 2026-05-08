// Package connect4 provides the core domain logic for a Connect Four game.
package connect4

// Player represents a participant in a Connect Four game.
type Player int8

const (
	// None indicates an empty cell or no player.
	None Player = iota
	// Player1 represents the first player.
	Player1
	// Player2 represents the second player.
	Player2
)

const (
	boardRows = 6
	boardCols = 7
)

// Reader is the minimal read-only surface the AI package consumes.
type Reader interface {
	ValidMoves() []int
	CurrentPlayer() Player
	Grid() [boardRows][boardCols]Player
}

// Game represents the mutable state of a Connect Four match.
// The zero value is a fresh match with Player1 to move.
type Game struct {
	board [boardRows][boardCols]Player
	moves int
}

// NewGame creates and returns a pointer to a fresh Game.
func NewGame() *Game {
	return &Game{}
}

// ValidMoves returns a new slice containing the columns available for play.
func (g *Game) ValidMoves() []int {
	return nil
}

// CurrentPlayer returns the player whose turn it is.
func (g *Game) CurrentPlayer() Player {
	if g.moves%2 == 0 {
		return Player1
	}
	return Player2
}

// Grid returns a value copy of the board.
func (g *Game) Grid() [boardRows][boardCols]Player {
	return g.board
}
