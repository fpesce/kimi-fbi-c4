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
	// MoveFunc is an optional override used by tests to stub ChooseMove.
	MoveFunc func(connect4.Reader) (int, error)
	// nodesExplored is incremented on each alphabeta call; for test instrumentation only.
	nodesExplored int64
}

// ChooseMove selects the best column for the current player using the
// configured MaxDepth. It returns an error if the engine is not
// configured or the provided Reader is nil.
func (e *Engine) ChooseMove(r connect4.Reader) (int, error) {
	if e.MoveFunc != nil {
		return e.MoveFunc(r)
	}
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

	if _, over := isTerminal(r.Grid()); over {
		return 0, errors.New("ai: game is already over")
	}

	e.nodesExplored = 0

	rootPlayer := r.CurrentPlayer()
	_, col := e.alphabeta(r.Grid(), e.MaxDepth, -scoreInf, scoreInf, true, rootPlayer)
	if col < 0 || col >= aiBoardCols {
		return 0, errors.New("ai: no valid moves")
	}
	return col, nil
}

// alphabeta implements a depth-limited minimax search with alpha-beta pruning.
// It evaluates the provided grid from the perspective of rootPlayer, where
// maximizing indicates whether it is rootPlayer's turn to move.
func (e *Engine) alphabeta(grid [aiBoardRows][aiBoardCols]connect4.Player, depth int, alpha, beta int, maximizing bool, rootPlayer connect4.Player) (int, int) {
	e.nodesExplored++

	w, over := isTerminal(grid)
	if over {
		return terminalScore(w, rootPlayer), 0
	}

	if depth == 0 {
		return evaluateHeuristic(grid, rootPlayer), 0
	}

	moves := validMoves(grid)
	if len(moves) == 0 {
		return evaluateHeuristic(grid, rootPlayer), 0
	}

	player := rootPlayer
	if !maximizing {
		player = opponent(rootPlayer)
	}

	if maximizing {
		return e.maximize(grid, depth, alpha, beta, player, rootPlayer, moves)
	}
	return e.minimize(grid, depth, alpha, beta, player, rootPlayer, moves)
}

// terminalScore returns the minimax score for a finished position from
// rootPlayer's perspective.
func terminalScore(winner, rootPlayer connect4.Player) int {
	if winner == rootPlayer {
		return winScore
	}
	if winner == connect4.None {
		return 0
	}
	return -winScore
}

// maximize runs the maximizing loop of the alphabeta search.
func (e *Engine) maximize(grid [aiBoardRows][aiBoardCols]connect4.Player, depth, alpha, beta int, player, rootPlayer connect4.Player, moves []int) (int, int) {
	bestScore := -scoreInf
	bestCol := moves[0]
	for _, col := range moves {
		newGrid, err := simulateMove(grid, col, player)
		if err != nil {
			continue
		}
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

// minimize runs the minimizing loop of the alphabeta search.
func (e *Engine) minimize(grid [aiBoardRows][aiBoardCols]connect4.Player, depth, alpha, beta int, player, rootPlayer connect4.Player, moves []int) (int, int) {
	bestScore := scoreInf
	bestCol := moves[0]
	for _, col := range moves {
		newGrid, err := simulateMove(grid, col, player)
		if err != nil {
			continue
		}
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
// lowest empty row of the chosen column. If the column is full an error
// is returned and the grid is returned unchanged.
func simulateMove(grid [aiBoardRows][aiBoardCols]connect4.Player, col int, player connect4.Player) ([aiBoardRows][aiBoardCols]connect4.Player, error) {
	for r := aiBoardRows - 1; r >= deltaNone; r-- {
		if grid[r][col] == connect4.None {
			grid[r][col] = player
			return grid, nil
		}
	}
	return grid, errors.New("ai: column is full")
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

// isTerminal reports whether the game has ended. It returns the winner,
// or None if the game is a draw, and a boolean that is true when the
// game is over.
func isTerminal(grid [aiBoardRows][aiBoardCols]connect4.Player) (connect4.Player, bool) {
	if len(validMoves(grid)) == 0 {
		return connect4.None, true
	}
	w := winner(grid)
	if w != connect4.None {
		return w, true
	}
	return connect4.None, false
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

const (
	weightTwoInARow   = 10
	weightThreeInARow = 100
)

// windowFits reports whether a window of length aiTargetConnect starting at
// (r,c) and stepping by (dr,dc) stays inside the board bounds.
func windowFits(r, c, dr, dc int) bool {
	endR := r + (aiTargetConnect-1)*dr
	endC := c + (aiTargetConnect-1)*dc
	return endR >= 0 && endR < aiBoardRows && endC >= 0 && endC < aiBoardCols
}

// countWindow tallies the contents of a single aiTargetConnect-length window.
func countWindow(grid [aiBoardRows][aiBoardCols]connect4.Player, r, c, dr, dc int, player, opp connect4.Player) (playerCount, emptyCount, oppCount int) {
	for i := 0; i < aiTargetConnect; i++ {
		switch grid[r+i*dr][c+i*dc] {
		case player:
			playerCount++
		case connect4.None:
			emptyCount++
		case opp:
			oppCount++
		}
	}
	return
}

// scorePlayerDirection sums heuristic points for windows along one direction
// that favor the current player. It returns winScore immediately if a
// four-in-a-row is found.
func scorePlayerDirection(grid [aiBoardRows][aiBoardCols]connect4.Player, dr, dc int, player, opp connect4.Player) int {
	var score int
	for r := 0; r < aiBoardRows; r++ {
		for c := 0; c < aiBoardCols; c++ {
			if !windowFits(r, c, dr, dc) {
				continue
			}
			playerCount, emptyCount, oppCount := countWindow(grid, r, c, dr, dc, player, opp)
			if oppCount > 0 {
				continue
			}
			if playerCount == aiTargetConnect {
				return winScore
			}
			if playerCount == aiTargetConnect-1 && emptyCount == 1 {
				score += weightThreeInARow
			} else if playerCount == 2 && emptyCount == 2 {
				score += weightTwoInARow
			}
		}
	}
	return score
}

// scoreOpponentDirection sums heuristic penalties for opponent threats along
// one direction.
func scoreOpponentDirection(grid [aiBoardRows][aiBoardCols]connect4.Player, dr, dc int, player, opp connect4.Player) int {
	var score int
	for r := 0; r < aiBoardRows; r++ {
		for c := 0; c < aiBoardCols; c++ {
			if !windowFits(r, c, dr, dc) {
				continue
			}
			playerCount, emptyCount, oppCount := countWindow(grid, r, c, dr, dc, player, opp)
			if playerCount > 0 {
				continue
			}
			if oppCount == aiTargetConnect-1 && emptyCount == 1 {
				score -= weightThreeInARow
			}
		}
	}
	return score
}

// evaluateHeuristic returns a heuristic score for the supplied grid from the
// perspective of player. Positive values favor the player; negative values favor
// the opponent.
func evaluateHeuristic(grid [aiBoardRows][aiBoardCols]connect4.Player, player connect4.Player) int {
	if player == connect4.None {
		return 0
	}

	opp := opponent(player)

	score := 0
	const centerDivisor = 2
	centerCol := aiBoardCols / centerDivisor
	for r := deltaNone; r < aiBoardRows; r++ {
		if grid[r][centerCol] != opp {
			score++
		}
	}

	score += scorePlayerDirection(grid, deltaNone, deltaDown, player, opp)
	if score == winScore {
		return winScore
	}
	score += scorePlayerDirection(grid, deltaDown, deltaNone, player, opp)
	if score == winScore {
		return winScore
	}
	score += scorePlayerDirection(grid, deltaDown, deltaDown, player, opp)
	if score == winScore {
		return winScore
	}
	score += scorePlayerDirection(grid, deltaDown, deltaUp, player, opp)
	if score == winScore {
		return winScore
	}

	score += scoreOpponentDirection(grid, deltaNone, deltaDown, player, opp)
	score += scoreOpponentDirection(grid, deltaDown, deltaNone, player, opp)
	score += scoreOpponentDirection(grid, deltaDown, deltaDown, player, opp)
	score += scoreOpponentDirection(grid, deltaDown, deltaUp, player, opp)

	return score
}
