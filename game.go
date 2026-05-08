// Package connect4 provides the core domain logic for a Connect Four game.
package connect4

import "fmt"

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
	moves := make([]int, 0, boardCols)
	for c := 0; c < boardCols; c++ {
		if g.board[0][c] == None {
			moves = append(moves, c)
		}
	}
	return moves
}

// Drop attempts to place the current player's disc into the specified column.
// It returns an error if the column is out of bounds or already full.
func (g *Game) Drop(col int) error {
	if col < 0 || col >= boardCols {
		return fmt.Errorf("column %d out of bounds", col)
	}
	if g.board[0][col] != None {
		return fmt.Errorf("column %d is full", col)
	}
	for r := boardRows - 1; r >= 0; r-- {
		if g.board[r][col] == None {
			g.board[r][col] = g.CurrentPlayer()
			g.moves++
			return nil
		}
	}
	return fmt.Errorf("column %d is full", col)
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
