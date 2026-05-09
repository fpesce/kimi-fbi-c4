// Package main provides the command-line Connect Four game.
package main

import (
	"connect4-go"
	"fmt"
	"strings"
)

// Renderer handles ASCII visualization of a Connect Four board.
type Renderer struct{}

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
			tok, ok := tokens[p]
			if !ok {
				tok = unknownToken
			}
			fmt.Fprintf(&b, "%s|", tok)
		}
		fmt.Fprintln(&b)
	}

	fmt.Fprintln(&b, separator)
	fmt.Fprint(&b, "  1   2   3   4   5   6   7")

	return b.String()
}
