// Package main provides the command-line Connect Four game.
package main

import (
	"connect4-go"
	"fmt"
	"strings"
)

const (
	ansiReset  = "\033[0m"
	ansiBold   = "\033[1m"
	ansiRed    = "\033[31;1m"
	ansiBlue   = "\033[34;1m"
	ansiYellow = "\033[33;1m"
)

// Renderer handles ASCII visualization of a Connect Four board.
type Renderer struct {
	useColor bool
}

// NewRenderer creates a Renderer with color settings determined by CLI flags and TTY detection.
// Precedence: noColor disables color; forceColor enables it; otherwise color follows isTTY.
func NewRenderer(forceColor, noColor, isTTY bool) *Renderer {
	useColor := false
	switch {
	case noColor:
		useColor = false
	case forceColor:
		useColor = true
	default:
		useColor = isTTY
	}
	return &Renderer{useColor: useColor}
}

// Board returns an ASCII string representation of the provided grid.
func (r *Renderer) Board(grid [6][7]connect4.Player) string {
	var b strings.Builder

	const separator = "+---+---+---+---+---+---+---+"
	const unknownToken = "   "

	tokens := map[connect4.Player]string{
		connect4.None:    "   ",
		connect4.Player1: " X ",
		connect4.Player2: " O ",
	}

	for row := range grid {
		fmt.Fprintln(&b, separator)

		fmt.Fprint(&b, "|")
		for _, p := range grid[row] {
			rawTok, ok := tokens[p]
			if !ok {
				rawTok = unknownToken
			}
			tok := rawTok
			switch p {
			case connect4.Player1:
				tok = r.colorize(ansiBlue, rawTok)
			case connect4.Player2:
				tok = r.colorize(ansiYellow, rawTok)
			}
			fmt.Fprintf(&b, "%s|", tok)
		}
		fmt.Fprintln(&b)
	}

	fmt.Fprintln(&b, separator)
	fmt.Fprint(&b, "  1   2   3   4   5   6   7")

	return b.String()
}

// playerName returns the display name for a player, optionally labeling Player 2 as AI.
func playerName(p connect4.Player, ai bool) string {
	switch p {
	case connect4.Player1:
		return "Player 1 (X)"
	case connect4.Player2:
		if ai {
			return "Player 2 (AI)"
		}
		return "Player 2 (O)"
	default:
		return ""
	}
}

// Turn returns a turn header string.
func (r *Renderer) Turn(turn int, p connect4.Player, ai bool) string {
	return fmt.Sprintf("Turn %d — %s", turn, playerName(p, ai))
}

// Move returns a move announcement string.
func (r *Renderer) Move(p connect4.Player, col int, ai bool) string {
	name := playerName(p, ai)
	if ai {
		return fmt.Sprintf("%s chooses column %d.", name, col)
	}
	return fmt.Sprintf("%s dropped in column %d.", name, col)
}

// Banner returns an endgame banner for the given winner, or an empty string for unknown players.
func (r *Renderer) Banner(winner connect4.Player) string {
	var text string
	switch winner {
	case connect4.Player1:
		text = "═══ PLAYER 1 WINS! ═══"
	case connect4.Player2:
		text = "═══ PLAYER 2 WINS! ═══"
	case connect4.None:
		text = "═══ DRAW! ═══"
	default:
		return ""
	}
	return r.colorize(ansiBold, text)
}

// Error returns the given message styled as an error when color is enabled.
func (r *Renderer) Error(msg string) string {
	return r.colorize(ansiRed, msg)
}

// colorize wraps text with the given ANSI code when useColor is enabled.
// If text is empty, it returns an empty string without escape sequences.
func (r *Renderer) colorize(code, text string) string {
	if !r.useColor || text == "" {
		return text
	}
	return code + text + ansiReset
}
