package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

const quitSentinel = -1

const (
	menuChoiceSinglePlayer = 1
	menuChoiceTwoPlayer    = 2
)

const (
	minColumn = 1
	maxColumn = 7
)

// Scanner reads and validates user input from an io.Reader.
type Scanner struct {
	reader *bufio.Reader
}

// NewScanner creates a Scanner that reads from r.
// If r is nil, it uses an empty reader so subsequent reads return EOF.
func NewScanner(r io.Reader) *Scanner {
	if r == nil {
		r = strings.NewReader("")
	}
	return &Scanner{reader: bufio.NewReader(r)}
}

// readLine reads a single line, returning "", io.EOF on close.
func (s *Scanner) readLine() (string, error) {
	if s == nil || s.reader == nil {
		return "", io.EOF
	}
	line, err := s.reader.ReadString('\n')
	if err != nil {
		if err == io.EOF {
			line = strings.TrimSuffix(line, "\r")
			return line, io.EOF
		}
		return "", fmt.Errorf("read failed: %w", err)
	}
	line = strings.TrimSuffix(line, "\n")
	line = strings.TrimSuffix(line, "\r")
	return line, nil
}

// ReadMenuChoice returns 1 for AI mode, 2 for two-player, or error.
func (s *Scanner) ReadMenuChoice() (int, error) {
	if s == nil {
		return 0, fmt.Errorf("scanner is nil")
	}
	line, err := s.readLine()
	if err != nil && !errors.Is(err, io.EOF) {
		return 0, err
	}
	line = strings.TrimSpace(line)
	if line == "" {
		return menuChoiceTwoPlayer, nil
	}
	if line == "1" {
		return menuChoiceSinglePlayer, nil
	}
	if line == "2" {
		return menuChoiceTwoPlayer, nil
	}
	return 0, fmt.Errorf("invalid choice: %s, enter 1 or 2", line)
}

// ReadColumn returns 0-6 for valid columns, quitSentinel (-1) for quit commands, or error.
// Does NOT validate against board state (full columns handled by caller).
func (s *Scanner) ReadColumn() (int, error) {
	if s == nil {
		return 0, fmt.Errorf("scanner is nil")
	}
	line, err := s.readLine()
	if err != nil {
		if errors.Is(err, io.EOF) {
			return 0, fmt.Errorf("input closed. game over: %w", io.EOF)
		}
		return 0, err
	}
	line = strings.TrimSpace(line)
	lower := strings.ToLower(line)
	if lower == "q" || lower == "quit" || lower == "exit" {
		return quitSentinel, nil
	}
	n, err := strconv.Atoi(line)
	if err != nil {
		return 0, fmt.Errorf("invalid input: \"%s\". enter a number 1–7, or 'q' to quit", line)
	}
	if n < minColumn || n > maxColumn {
		return 0, fmt.Errorf("column must be between %d and %d", minColumn, maxColumn)
	}
	return n - 1, nil
}

// ReadReplayPrompt returns true if player wants to replay.
// Treats EOF as false with specific error caller can ignore.
func (s *Scanner) ReadReplayPrompt() (bool, error) {
	if s == nil {
		return false, fmt.Errorf("scanner is nil")
	}
	line, err := s.readLine()
	if err != nil {
		if errors.Is(err, io.EOF) {
			return false, fmt.Errorf("input closed, game over")
		}
		return false, err
	}
	line = strings.TrimSpace(line)
	if len(line) > 0 && (line[0] == 'y' || line[0] == 'Y') {
		return true, nil
	}
	return false, nil
}
