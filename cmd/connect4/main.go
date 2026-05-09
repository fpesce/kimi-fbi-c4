package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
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

// ParseFlags processes command-line arguments and returns a populated RunConfig.
// The second return value is true when the program should exit with code 0
// (--help or --version). The third return value is a non-nil error for fatal
// misconfigurations such as unknown flags or invalid depth.
func ParseFlags(args []string, stdout, stderr io.Writer, isTerm func() bool) (RunConfig, bool, error) {
	fs := flag.NewFlagSet("connect4", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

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

	if err := fs.Parse(args[1:]); err != nil {
		msg := err.Error()
		if strings.HasPrefix(msg, "flag provided but not defined: ") {
			flagName := strings.TrimPrefix(msg, "flag provided but not defined: ")
			original := flagName
			for _, a := range args[1:] {
				trimmed := strings.TrimLeft(a, "-")
				if trimmed == flagName[1:] && strings.HasPrefix(a, "-") {
					original = a
					break
				}
			}
			formatted := fmt.Sprintf("connect4: unknown flag %s\nRun 'connect4 --help' for usage.", original)
			_, _ = fmt.Fprint(stderr, formatted)
			return RunConfig{}, false, errors.New(formatted)
		}
		_, _ = fmt.Fprint(stderr, msg)
		return RunConfig{}, false, errors.New(msg)
	}

	mode := 0
	if ai {
		mode = menuChoiceSinglePlayer
	}

	noColorSet := false
	colorSet := false
	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "no-color":
			noColorSet = true
		case "color":
			colorSet = true
		}
	})
	if noColorSet {
		noColor = true
		color = false
	} else if colorSet {
		color = true
		noColor = false
	}

	cfg := RunConfig{
		Mode:    mode,
		Depth:   depth,
		Verbose: verbose,
		Color:   color,
		NoColor: noColor,
		IsTerm:  isTerm,
	}

	if showHelp {
		fs.Usage()
		return cfg, true, nil
	}

	if showVersion {
		_, _ = fmt.Fprintln(stdout, "connect4 1.0.0")
		return cfg, true, nil
	}

	if depth < minSearchDepth || depth > maxSearchDepth {
		msg := fmt.Sprintf("connect4: invalid depth %d: must be between %d and %d\n", depth, minSearchDepth, maxSearchDepth)
		_, _ = fmt.Fprint(stderr, msg)
		return RunConfig{}, false, errors.New(msg)
	}

	return cfg, false, nil
}

func isStdoutTerminal() bool {
	if fi, err := os.Stdout.Stat(); err == nil {
		return (fi.Mode() & os.ModeCharDevice) == os.ModeCharDevice
	}
	return false
}

const continueCode = -1

// realMain contains the core application logic so it can be tested without
// calling os.Exit. It returns an integer exit code: 0 for success, 1 for
// runtime errors, and 2 for configuration or flag errors.
func realMain(args []string, in io.Reader, out, errOut io.Writer, isTerm func() bool) int {
	cfg, exit0, err := ParseFlags(args, out, errOut, isTerm)
	if exit0 {
		return 0
	}
	if err != nil {
		return exitErrConfig
	}

	runner := NewGameRunner(cfg, in, out)
	if err := runner.Run(); err != nil {
		_, _ = fmt.Fprintln(errOut, err)
		return 1
	}
	return 0
}

func main() {
	os.Exit(realMain(os.Args, os.Stdin, os.Stdout, os.Stderr, isStdoutTerminal))
}
