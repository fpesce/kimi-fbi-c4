// Package ai provides a depth-limited minimax search engine with alpha-beta
// pruning for the Connect Four game.
package ai

import (
	"connect4-go"
	"errors"
)

// Engine performs depth-limited minimax search with alpha-beta pruning
// to choose moves for a Connect Four game.
type Engine struct {
	MaxDepth int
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
	// TODO: implement minimax
	return 0, errors.New("ai: not yet implemented")
}
