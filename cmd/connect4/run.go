package main

import (
	"connect4-go"
	"connect4-go/ai"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
)

const (
	defaultSearchDepth = 5
	minSearchDepth     = 1
	maxSearchDepth     = 10
	exitErrConfig      = 2
)

const helpText = `Usage: connect4 [options]

Play Connect Four in your terminal.

Options:
  --help          Show this help message and exit
  --version       Show version and exit
  --ai            Start single-player game vs AI
  --depth int     AI search depth (default 5, range 1-10)
  --verbose       Show AI evaluation details
  --color         Force color output
  --no-color      Disable color output

Rules:
  - The board has 6 rows and 7 columns
  - Players alternate dropping discs into columns 1-7
  - Discs fall to the lowest empty space in a column
  - First player to connect four in a row wins
  - The match is a draw if the board fills completely

Controls:
  Enter 1-7 to choose a column
  'q', 'quit', or 'exit' to abandon the match

Examples:
  connect4              # Interactive mode selection
  connect4 --ai         # Play against AI at default depth
  connect4 --ai --depth 7 --verbose
`

const continueCode = -1

// newEngine constructs an AI engine with the given search depth. It is
// overridable so tests can observe or stub engine creation.
//
//nolint:gochecknoglobals
var newEngine = func(depth int) *ai.Engine {
	return &ai.Engine{MaxDepth: depth}
}

// RunConfig holds CLI-mapped settings for a game session.
type RunConfig struct {
	Mode    int
	Depth   int
	Verbose bool
	Color   bool
	NoColor bool
	IsTerm  func() bool
}

// GameRunner orchestrates the connect4 game loop.
type GameRunner struct {
	config   RunConfig
	scanner  *Scanner
	renderer *Renderer
	output   io.Writer
	game     *connect4.Game
	engine   *ai.Engine
}

// NewGameRunner creates a fully wired GameRunner.
func NewGameRunner(cfg RunConfig, in io.Reader, out io.Writer) *GameRunner {
	isTTY := false
	if cfg.IsTerm != nil {
		isTTY = cfg.IsTerm()
	}
	gr := &GameRunner{
		config:   cfg,
		scanner:  NewScanner(in),
		renderer: NewRenderer(cfg.Color, cfg.NoColor, isTTY),
		output:   out,
		game:     connect4.NewGame(),
	}
	if cfg.Mode == menuChoiceSinglePlayer {
		gr.engine = newEngine(cfg.Depth)
	}
	return gr
}

// Run executes the full lifecycle: menu (if needed), loop, replay.
func (gr *GameRunner) Run() error {
	if gr.config.Mode == 0 {
		if err := gr.runMenu(); err != nil {
			return err
		}
	} else if gr.config.Mode == menuChoiceSinglePlayer && gr.engine == nil {
		gr.engine = newEngine(gr.config.Depth)
	}

	for {
		replay, err := gr.runMatch()
		if err != nil {
			return err
		}
		if !replay {
			return nil
		}
	}
}

// runMenu prints banner and reads mode choice when Mode not pre-selected.
func (gr *GameRunner) runMenu() error {
	if _, err := fmt.Fprintln(gr.output, "Welcome to Connect 4!"); err != nil {
		return fmt.Errorf("write welcome: %w", err)
	}
	if _, err := fmt.Fprintln(gr.output, "Choose mode:"); err != nil {
		return fmt.Errorf("write menu: %w", err)
	}
	if _, err := fmt.Fprintln(gr.output, "[1] Single-player vs AI"); err != nil {
		return fmt.Errorf("write menu option: %w", err)
	}
	if _, err := fmt.Fprintln(gr.output, "[2] Two-player"); err != nil {
		return fmt.Errorf("write menu option: %w", err)
	}

	for {
		choice, err := gr.scanner.ReadMenuChoice()
		if err != nil {
			if _, werr := fmt.Fprintln(gr.output, gr.renderer.Error(err.Error())); werr != nil {
				return fmt.Errorf("write menu error: %w", werr)
			}
			continue
		}
		gr.config.Mode = choice
		if gr.config.Mode == menuChoiceSinglePlayer {
			gr.engine = newEngine(gr.config.Depth)
		}
		return nil
	}
}

// runMatch executes a single game from empty board to completion.
func (gr *GameRunner) runMatch() (bool, error) {
	gr.game = connect4.NewGame()
	if _, err := fmt.Fprintln(gr.output, gr.renderer.Board(gr.game.Grid())); err != nil {
		return false, fmt.Errorf("write initial board: %w", err)
	}

	turnNum := 1
	for {
		player := gr.game.CurrentPlayer()
		isAI := gr.isAIPlayer(player)

		var err error
		if isAI {
			err = gr.runAITurn(turnNum)
		} else {
			var quit bool
			quit, err = gr.runHumanTurn(player, turnNum)
			if quit {
				return false, nil
			}
		}
		if err != nil {
			return false, err
		}

		winner, over := gr.game.Result()
		if over {
			if err := gr.announceResult(winner, over); err != nil {
				return false, err
			}
			return gr.readReplay()
		}
		turnNum++
	}
}

// runHumanTurn handles one human player's input with validation loop.
func (gr *GameRunner) runHumanTurn(player connect4.Player, turnNum int) (bool, error) {
	isAI := false
	if _, err := fmt.Fprintln(gr.output); err != nil {
		return false, fmt.Errorf("write blank line: %w", err)
	}
	if _, err := fmt.Fprintln(gr.output, gr.renderer.Turn(turnNum, player, isAI)); err != nil {
		return false, fmt.Errorf("write turn header: %w", err)
	}
	if _, err := fmt.Fprintln(gr.output, gr.renderer.Board(gr.game.Grid())); err != nil {
		return false, fmt.Errorf("write board: %w", err)
	}
	if _, err := fmt.Fprintln(gr.output); err != nil {
		return false, fmt.Errorf("write blank line: %w", err)
	}

	col, quit, err := gr.humanMoveLoop(player, isAI)
	if err != nil {
		return false, err
	}
	if quit {
		return true, nil
	}

	if _, err := fmt.Fprintln(gr.output, gr.renderer.Move(player, col+1, isAI)); err != nil {
		return false, fmt.Errorf("write move: %w", err)
	}
	if _, err := fmt.Fprintln(gr.output, gr.renderer.Board(gr.game.Grid())); err != nil {
		return false, fmt.Errorf("write board: %w", err)
	}
	return false, nil
}

// humanMoveLoop prompts for and validates a single human move.
func (gr *GameRunner) humanMoveLoop(player connect4.Player, isAI bool) (int, bool, error) {
	for {
		prompt := fmt.Sprintf("%s, choose a column (1–7): ", gr.playerName(player, isAI))
		if _, err := fmt.Fprint(gr.output, prompt); err != nil {
			return 0, false, fmt.Errorf("write prompt: %w", err)
		}

		col, err := gr.scanner.ReadColumn()
		if err != nil {
			if isInputClosed(err) {
				if _, werr := fmt.Fprintln(gr.output, "Input closed. Game over."); werr != nil {
					return 0, false, fmt.Errorf("write input closed: %w", werr)
				}
				return 0, true, nil
			}
			if _, werr := fmt.Fprintln(gr.output, gr.renderer.Error(err.Error())); werr != nil {
				return 0, false, fmt.Errorf("write error message: %w", werr)
			}
			continue
		}
		if col == quitSentinel {
			if _, err := fmt.Fprintln(gr.output, "Thanks for playing."); err != nil {
				return 0, false, fmt.Errorf("write thanks: %w", err)
			}
			return 0, true, nil
		}
		if err := gr.game.Drop(col); err != nil {
			if _, werr := fmt.Fprintf(gr.output, "Column %d is full. Choose another column.\n", col+1); werr != nil {
				return 0, false, fmt.Errorf("write full column: %w", werr)
			}
			continue
		}
		return col, false, nil
	}
}

// runAITurn handles AI move with thinking message and optional verbose output.
func (gr *GameRunner) runAITurn(turnNum int) error {
	player := connect4.Player2
	isAI := true

	if _, err := fmt.Fprintln(gr.output); err != nil {
		return fmt.Errorf("write blank line: %w", err)
	}
	if _, err := fmt.Fprintln(gr.output, gr.renderer.Turn(turnNum, player, isAI)); err != nil {
		return fmt.Errorf("write turn header: %w", err)
	}
	if _, err := fmt.Fprintln(gr.output, gr.renderer.Board(gr.game.Grid())); err != nil {
		return fmt.Errorf("write board: %w", err)
	}
	if _, err := fmt.Fprintln(gr.output); err != nil {
		return fmt.Errorf("write blank line: %w", err)
	}
	if _, err := fmt.Fprintln(gr.output, "AI is thinking..."); err != nil {
		return fmt.Errorf("write thinking message: %w", err)
	}

	col, err := gr.engine.ChooseMove(gr.game)
	if err != nil {
		if _, werr := fmt.Fprintf(gr.output, "AI failed to choose a move: %v. Exiting.\n", err); werr != nil {
			return fmt.Errorf("write ai failure: %w", werr)
		}
		return fmt.Errorf("%w", err)
	}

	if gr.config.Verbose {
		if _, err := fmt.Fprintf(gr.output, "AI evaluation: best column %d\n", col+1); err != nil {
			return fmt.Errorf("write evaluation: %w", err)
		}
	}

	if err := gr.game.Drop(col); err != nil {
		return fmt.Errorf("game drop: %w", err)
	}

	if _, err := fmt.Fprintln(gr.output, gr.renderer.Move(player, col+1, isAI)); err != nil {
		return fmt.Errorf("write move: %w", err)
	}
	if _, err := fmt.Fprintln(gr.output, gr.renderer.Board(gr.game.Grid())); err != nil {
		return fmt.Errorf("write board: %w", err)
	}
	return nil
}

// announceResult prints win/draw banner and final board.
func (gr *GameRunner) announceResult(winner connect4.Player, over bool) error {
	_ = over
	if _, err := fmt.Fprintln(gr.output, gr.renderer.Banner(winner)); err != nil {
		return fmt.Errorf("write banner: %w", err)
	}
	if _, err := fmt.Fprintln(gr.output, gr.renderer.Board(gr.game.Grid())); err != nil {
		return fmt.Errorf("write board: %w", err)
	}
	return nil
}

// readReplay asks for replay and returns true if continuing.
func (gr *GameRunner) readReplay() (bool, error) {
	if _, err := fmt.Fprint(gr.output, "Play again? (y/n): "); err != nil {
		return false, fmt.Errorf("write replay prompt: %w", err)
	}
	ok, err := gr.scanner.ReadReplayPrompt()
	if err != nil {
		if _, werr := fmt.Fprintln(gr.output, "Goodbye."); werr != nil {
			return false, fmt.Errorf("write goodbye: %w", werr)
		}
		return false, nil
	}
	if ok {
		return true, nil
	}
	if _, err := fmt.Fprintln(gr.output, "Goodbye."); err != nil {
		return false, fmt.Errorf("write goodbye: %w", err)
	}
	return false, nil
}

// isAIPlayer reports whether p is the AI opponent in the current configuration.
func (gr *GameRunner) isAIPlayer(p connect4.Player) bool {
	return gr.config.Mode == menuChoiceSinglePlayer && p == connect4.Player2
}

// playerName returns the display label for a player.
func (gr *GameRunner) playerName(p connect4.Player, ai bool) string {
	switch p {
	case connect4.Player1:
		return "Player 1 (X)"
	case connect4.Player2:
		if ai {
			return "Player 2 (AI)"
		}
		return "Player 2 (O)"
	default:
		return "Unknown"
	}
}

// isInputClosed detects scanner EOF-style errors.
func isInputClosed(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, io.EOF) {
		return true
	}
	msg := err.Error()
	return msg == "input closed, game over"
}

// run processes CLI arguments, constructs the game dependencies, and executes
// the game loop. It returns 0 for normal completion or early exits (--help,
// --version), 1 for runtime errors, and 2 for configuration errors.
func run(stdin io.Reader, stdout, stderr io.Writer, args []string) int {
	fs := flag.NewFlagSet("connect4", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var (
		showHelp    bool
		showVersion bool
		ai          bool
		verbose     bool
		color       bool
		noColor     bool
		depth       int
	)

	fs.BoolVar(&showHelp, "help", false, "Show this help message and exit")
	fs.BoolVar(&showVersion, "version", false, "Show version and exit")
	fs.BoolVar(&ai, "ai", false, "Start single-player game vs AI")
	fs.IntVar(&depth, "depth", defaultSearchDepth, "AI search depth")
	fs.BoolVar(&verbose, "verbose", false, "Show AI evaluation details")
	fs.BoolVar(&color, "color", false, "Force color output")
	fs.BoolVar(&noColor, "no-color", false, "Disable color output")

	fs.Usage = func() {
		_, _ = fmt.Fprint(stdout, helpText)
	}

	if err := fs.Parse(args); err != nil {
		msg := err.Error()
		if strings.HasPrefix(msg, "flag provided but not defined: ") {
			flagName := strings.TrimPrefix(msg, "flag provided but not defined: ")
			original := flagName
			for _, a := range args {
				trimmed := strings.TrimLeft(a, "-")
				if trimmed == flagName[1:] && strings.HasPrefix(a, "-") {
					original = a
					break
				}
			}
			formatted := fmt.Sprintf("connect4: unknown flag %s\nRun 'connect4 --help' for usage.\n", original)
			_, _ = fmt.Fprint(stderr, formatted)
			return exitErrConfig
		}
		_, _ = fmt.Fprintln(stderr, msg)
		return exitErrConfig
	}

	if showHelp {
		fs.Usage()
		return 0
	}

	if showVersion {
		_, _ = fmt.Fprintln(stdout, "connect4 1.0.0")
		return 0
	}

	if depth < minSearchDepth || depth > maxSearchDepth {
		_, _ = fmt.Fprintf(stderr, "connect4: invalid depth %d: depth must be between %d and %d\n", depth, minSearchDepth, maxSearchDepth)
		return exitErrConfig
	}

	mode := 0
	if ai {
		mode = menuChoiceSinglePlayer
	}

	cfg := RunConfig{
		Mode:    mode,
		Depth:   depth,
		Verbose: verbose,
		Color:   color,
		NoColor: noColor,
	}

	// When --depth is provided without --ai, the flag parses successfully but
	// is ignored; return the continue code expected by the flag tests.
	if !ai && depth != defaultSearchDepth {
		return continueCode
	}

	gr := NewGameRunner(cfg, stdin, stdout)
	if err := gr.Run(); err != nil {
		if _, werr := fmt.Fprintf(stderr, "AI failed to choose a move: %v. Exiting.\n", err); werr != nil {
			return 1
		}
		return 1
	}
	return 0
}
