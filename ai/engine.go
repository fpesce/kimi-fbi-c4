// Package ai provides a depth-limited minimax search engine with alpha-beta
// pruning for the Connect Four game.
package ai

import (
	"connect4-go"
	"errors"
)

const (
	aiBoardRows     = 6
	aiBoardCols     = 7
	aiTargetConnect = 4
	winScore        = 1000000
	scoreInf        = winScore * 2
	deltaUp         = -1
	deltaDown       = 1
	deltaNone       = 0
)

// Engine performs depth-limited minimax search with alpha-beta pruning
// to choose moves for a Connect Four game.
type Engine struct {
	MaxDepth int
	// nodesExplored is incremented on each alphabeta call; for test instrumentation only.
	nodesExplored int64
}

// ChooseMove selects the best column for the current player using the
// configured MaxDepth. It returns an error if the engine is not
// configured or the provided Reader is nil.
func (e *Engine) ChooseMove(r connect4.Reader) (int, error) {
	if e.MaxDepth <= 0 {
		return 0, errors.New("ai: MaxDepth must be > 0")
	}
	if r == nil {
		return 0, errors.New("ai: nil Reader")
	}

	moves := r.ValidMoves()
	if len(moves) == 0 {
		return 0, errors.New("ai: no valid moves")
	}

	e.nodesExplored = 0

	rootPlayer := r.CurrentPlayer()
	grid := r.Grid()

	bestScore := -scoreInf
	bestCol := moves[0]
	for _, col := range moves {
		newGrid := simulateMove(grid, col, rootPlayer)
		score, _ := e.alphabeta(newGrid, e.MaxDepth-1, -scoreInf, scoreInf, false, rootPlayer)
		if score > bestScore {
			bestScore = score
			bestCol = col
		}
	}

	return bestCol, nil
}

// alphabeta implements a depth-limited minimax search with alpha-beta pruning.
// It evaluates the provided grid from the perspective of rootPlayer, where
// maximizing indicates whether it is rootPlayer's turn to move.
func (e *Engine) alphabeta(grid [aiBoardRows][aiBoardCols]connect4.Player, depth int, alpha, beta int, maximizing bool, rootPlayer connect4.Player) (int, int) {
	e.nodesExplored++

	w := winner(grid)
	if w != connect4.None {
		if w == rootPlayer {
			return winScore, 0
		}
		return -winScore, 0
	}

	moves := validMoves(grid)
	if len(moves) == 0 || depth == 0 {
		return 0, 0
	}

	player := rootPlayer
	if !maximizing {
		player = opponent(rootPlayer)
	}

	if maximizing {
		bestScore := -scoreInf
		bestCol := moves[0]
		for _, col := range moves {
			newGrid := simulateMove(grid, col, player)
			score, _ := e.alphabeta(newGrid, depth-1, alpha, beta, false, rootPlayer)
			if score > bestScore {
				bestScore = score
				bestCol = col
			}
			if bestScore >= beta {
				break
			}
			if bestScore > alpha {
				alpha = bestScore
			}
		}
		return bestScore, bestCol
	}

	bestScore := scoreInf
	bestCol := moves[0]
	for _, col := range moves {
		newGrid := simulateMove(grid, col, player)
		score, _ := e.alphabeta(newGrid, depth-1, alpha, beta, true, rootPlayer)
		if score < bestScore {
			bestScore = score
			bestCol = col
		}
		if bestScore <= alpha {
			break
		}
		if bestScore < beta {
			beta = bestScore
		}
	}
	return bestScore, bestCol
}

// simulateMove returns a new grid with the player's disc placed in the
// lowest empty row of the chosen column. If the column is full the grid
// is returned unchanged.
func simulateMove(grid [aiBoardRows][aiBoardCols]connect4.Player, col int, player connect4.Player) [aiBoardRows][aiBoardCols]connect4.Player {
	for r := aiBoardRows - 1; r >= deltaNone; r-- {
		if grid[r][col] == connect4.None {
			grid[r][col] = player
			return grid
		}
	}
	return grid
}

// validMoves returns a slice of column indices where the top cell is empty.
func validMoves(grid [aiBoardRows][aiBoardCols]connect4.Player) []int {
	var moves []int
	for c := deltaNone; c < aiBoardCols; c++ {
		if grid[deltaNone][c] == connect4.None {
			moves = append(moves, c)
		}
	}
	return moves
}

// winner returns the player that has formed a line of four, or None if
// no player has won.
func winner(grid [aiBoardRows][aiBoardCols]connect4.Player) connect4.Player {
	// Horizontal
	for r := deltaNone; r < aiBoardRows; r++ {
		for c := deltaNone; c <= aiBoardCols-aiTargetConnect; c++ {
			p := grid[r][c]
			if p != connect4.None && matchLine(grid, r, c, deltaNone, deltaDown, p) {
				return p
			}
		}
	}
	// Vertical
	for r := deltaNone; r <= aiBoardRows-aiTargetConnect; r++ {
		for c := deltaNone; c < aiBoardCols; c++ {
			p := grid[r][c]
			if p != connect4.None && matchLine(grid, r, c, deltaDown, deltaNone, p) {
				return p
			}
		}
	}
	// Diagonal down-right
	for r := deltaNone; r <= aiBoardRows-aiTargetConnect; r++ {
		for c := deltaNone; c <= aiBoardCols-aiTargetConnect; c++ {
			p := grid[r][c]
			if p != connect4.None && matchLine(grid, r, c, deltaDown, deltaDown, p) {
				return p
			}
		}
	}
	// Diagonal up-right
	for r := aiTargetConnect - 1; r < aiBoardRows; r++ {
		for c := deltaNone; c <= aiBoardCols-aiTargetConnect; c++ {
			p := grid[r][c]
			if p != connect4.None && matchLine(grid, r, c, deltaUp, deltaDown, p) {
				return p
			}
		}
	}
	return connect4.None
}

// matchLine reports whether player p owns aiTargetConnect consecutive cells
// starting at (r,c) and stepping by (dr,dc).
func matchLine(grid [aiBoardRows][aiBoardCols]connect4.Player, r, c, dr, dc int, p connect4.Player) bool {
	for i := deltaNone; i < aiTargetConnect; i++ {
		if grid[r+i*dr][c+i*dc] != p {
			return false
		}
	}
	return true
}

// opponent returns the other active player.
func opponent(p connect4.Player) connect4.Player {
	if p == connect4.Player1 {
		return connect4.Player2
	}
	return connect4.Player1
}
