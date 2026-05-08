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
	boardRows     = 6
	boardCols     = 7
	targetConnect = 4
	totalCells    = boardRows * boardCols
	deltaUp       = -1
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

// Result scans the board for a winning line of four discs and checks for a draw.
// It returns the winning player and true when the game has ended.
// If the board is full with no winner, it returns (None, true).
func (g *Game) Result() (Player, bool) {
	if winner := g.checkHorizontal(); winner != None {
		return winner, true
	}
	if winner := g.checkVertical(); winner != None {
		return winner, true
	}
	if winner := g.checkDiagonalDownRight(); winner != None {
		return winner, true
	}
	if winner := g.checkDiagonalUpRight(); winner != None {
		return winner, true
	}
	if g.moves == totalCells {
		return None, true
	}
	return None, false
}

func (g *Game) checkHorizontal() Player {
	for r := 0; r < boardRows; r++ {
		for c := 0; c <= boardCols-targetConnect; c++ {
			if winner := g.matchLine(r, c, 0, 1); winner != None {
				return winner
			}
		}
	}
	return None
}

func (g *Game) checkVertical() Player {
	for r := 0; r <= boardRows-targetConnect; r++ {
		for c := 0; c < boardCols; c++ {
			if winner := g.matchLine(r, c, 1, 0); winner != None {
				return winner
			}
		}
	}
	return None
}

func (g *Game) checkDiagonalDownRight() Player {
	for r := 0; r <= boardRows-targetConnect; r++ {
		for c := 0; c <= boardCols-targetConnect; c++ {
			if winner := g.matchLine(r, c, 1, 1); winner != None {
				return winner
			}
		}
	}
	return None
}

func (g *Game) checkDiagonalUpRight() Player {
	for r := targetConnect - 1; r < boardRows; r++ {
		for c := 0; c <= boardCols-targetConnect; c++ {
			if winner := g.matchLine(r, c, deltaUp, 1); winner != None {
				return winner
			}
		}
	}
	return None
}

func (g *Game) matchLine(r, c, dr, dc int) Player {
	p := g.board[r][c]
	if p == None {
		return None
	}
	for i := 1; i < targetConnect; i++ {
		if g.board[r+i*dr][c+i*dc] != p {
			return None
		}
	}
	return p
}
