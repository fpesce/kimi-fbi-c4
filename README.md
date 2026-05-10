# connect4-go

A command-line implementation of the classic two-player Connect Four board game written in Go. The program renders the game board as ASCII art in the terminal, supports hot-seat multiplayer between two human players, and provides a single-player mode against an AI opponent. Players alternate turns dropping colored discs into columns by typing numbers 1–7, and the game automatically detects horizontal, vertical, or diagonal four-in-a-row victories, or declares a draw if all 42 spaces fill.

## Note from github owner:

This is a PoC of entirely autonomously produced code with just the following prompt:
"Build a connect 4 game in Go (CLI)."
model used: Kimi k2.6

## Architecture

The project is divided into three packages. The root `connect4` package defines the core domain model: a fixed `[6][7]Player` board array, the active player, and the complete rule set for valid moves, disc placement, and win/draw detection. The `connect4/ai` subpackage implements a depth-limited minimax search algorithm with alpha-beta pruning that evaluates positions using a heuristic based on threatening three-in-a-row patterns and advantageous two-in-a-row shapes. The `cmd/connect4` package handles all presentation concerns: printing the ASCII board with optional ANSI color output, scanning keyboard input, and driving the main game loop that coordinates mode selection, turn taking, and replay prompts.

Several architectural trade-offs keep the codebase lean and maintainable. A perfect-game solver backed by transposition tables was rejected because its ~50 MB memory requirement and multi-minute computation time are excessive for a casual CLI tool. Monte Carlo Tree Search was also passed over in favor of the more deterministic minimax approach for this small, fully observable state space. External terminal UI libraries were avoided to keep the project strictly standard-library. State safety is guaranteed by value-copying the fixed-size board at boundaries and returning freshly allocated move slices so external callers cannot mutate internal buffers. All mutable state is encapsulated inside allocated structs; there are no package-level variables. Invalid moves and parse errors are surfaced as descriptive values rather than panics.

## Getting Started

### Build
```bash
make build
```

### Test
```bash
make test
```

### Lint
```bash
make lint
```

## References
> Source: [wiki-searcher: Connect Four](http://127.0.0.1:9090/api/page/Connect%20Four)
> Source: [wiki-searcher: m,n,k-game](http://127.0.0.1:9090/api/page/m%2Cn%2Ck-game)
> Source: [wiki-searcher: Fhourstones](http://127.0.0.1:9090/api/page/Fhourstones)
> Source: [wiki-searcher: transposition table](http://127.0.0.1:9090/api/page/transposition%20table)
> Source: [wiki-searcher: alpha-beta pruning](http://127.0.0.1:9090/api/page/alpha-beta%20pruning)
> Source: [wiki-searcher: List of abstract strategy games](http://127.0.0.1:9090/api/page/List%20of%20abstract%20strategy%20games)
> Source: [wiki-searcher: minimax](http://127.0.0.1:9090/api/page/minimax)
