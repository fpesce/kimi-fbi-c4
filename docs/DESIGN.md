# Project: connect4-go
> Build a connect 4 game in Go (CLI).

## 1. Plain English Business Problem
People want to play the classic two-player board game Connect Four on their computer using only the terminal. They need a simple way to alternate turns dropping colored discs into columns, see the board layout update after each move, and get clear feedback when someone connects four discs in a row or the board fills up completely. Some players also want to practice alone against a computer opponent that plays smart enough to be fun.

## 2. Plain English Solution Approach
Build a command-line program in Go that prints the game board as text and reads typed column numbers from the keyboard. The core of the program is a plain Go struct representing the board and whose turn it is. When a player types a column, the program checks if that column is full, places the disc in the lowest empty slot, and reprints the board. After every move, it scans the board horizontally, vertically, and diagonally to see if four matching discs line up or if every space is full. For single-player mode, the computer chooses moves using a limited-depth minimax search with alpha-beta pruning and a simple heuristic that counts threatening three-in-a-row patterns. The code is organized into a root package for the game rules, a subpackage for the search algorithm, and a small main package that handles text rendering and the input loop.

## 3. Alternatives Considered
1. Rejected a full perfect-game solver with transposition tables — adds ~50 MB of memory and several minutes of computation, which is excessive for a casual CLI game and far more complex to implement than necessary.
2. Rejected a purely random or first-available AI — provides no challenge to the player and ignores the well-known adversarial search techniques suited for perfect-information games.
3. Rejected Monte Carlo Tree Search — conceptually heavier and less deterministic than minimax for a small, fully observable board with no hidden state.
4. Rejected external terminal UI libraries (e.g., Bubble Tea, termbox) — standard fmt and bufio are sufficient for a static grid display; extra dependencies violate the stdlib-only preference.
5. Rejected a web or graphical interface — the brief explicitly asks for a command-line tool.

## 4. Architecture & Rules
## Package Layout
- `connect4` (root): domain types, board state, turn logic, win/draw detection.
- `connect4/ai`: depth-limited minimax with alpha-beta pruning and heuristic scoring.
- `cmd/connect4`: CLI renderer, input scanner, and main game loop.

## State Safety
- The board is a fixed `[6][7]Player` array; arrays are value types in Go, so returning it copies the entire state automatically.
- `ValidMoves` allocates and returns a new slice so external callers cannot mutate internal move lists.
- All mutable state lives inside a `*Game`; there are no package-level variables.

## Concurrency
None required. The game is strictly turn-based and single-threaded. Channels and mutexes are unnecessary because there is no shared state accessed concurrently.

## Coding Rules
1. Standard library only — use `fmt`, `bufio`, `os`, `strings`, `math`; no external frameworks.
2. Zero-value readiness — `var g connect4.Game` must start a valid match with Player1 to move.
3. No global mutable state — all state resides inside allocated structs.
4. Copy at boundaries — functions exposing internal slices must return copies, not references to internal buffers.
5. Error handling, not panics — invalid moves, parse errors, and AI failures return descriptive errors.
6. Flat code — avoid deep abstraction hierarchies; prefer concrete structs for the AI and renderer.
7. Define data before algorithms — pin down the `[6][7]Player` board and `Player` type before implementing win checking or search.
8. Measure before optimizing — keep win checking and scoring simple; do not introduce bitboard tricks unless profiling proves them necessary.
9. Document irreversible decisions — maintain an ADR explaining why depth-limited minimax was chosen over a full transposition-table solver.

## References
> Source: [wiki-searcher: Connect Four](http://127.0.0.1:9090/api/page/Connect%20Four)
> Source: [wiki-searcher: m,n,k-game](http://127.0.0.1:9090/api/page/m%2Cn%2Ck-game)
> Source: [wiki-searcher: Fhourstones](http://127.0.0.1:9090/api/page/Fhourstones)
> Source: [wiki-searcher: transposition table](http://127.0.0.1:9090/api/page/transposition%20table)
> Source: [wiki-searcher: alpha-beta pruning](http://127.0.0.1:9090/api/page/alpha-beta%20pruning)
> Source: [wiki-searcher: List of abstract strategy games](http://127.0.0.1:9090/api/page/List%20of%20abstract%20strategy%20games)
> Source: [wiki-searcher: minimax](http://127.0.0.1:9090/api/page/minimax)

## 5. API Design & Core Signatures
## Domain Package (connect4)

type Player int8

const (
    None Player = iota
    Player1
    Player2
)

// Reader is the minimal surface the AI needs.
type Reader interface {
    ValidMoves() []int
    CurrentPlayer() Player
    Grid() [6][7]Player
}

type Game struct { /* initialized zero-value is a fresh match */ }

func NewGame() *Game
func (g *Game) Drop(col int) error
func (g *Game) ValidMoves() []int
func (g *Game) CurrentPlayer() Player
func (g *Game) Result() (winner Player, over bool) // winner==None && over==true means draw
func (g *Game) Grid() [6][7]Player                // value copy of board

## AI Package (connect4/ai)

type Engine struct {
    MaxDepth int
}

func (e *Engine) ChooseMove(r connect4.Reader) (int, error)

## 6. UX & Interaction Flow
# User Experience Specification

## Interaction Loop
1. **Startup & Argument Parsing**
   - On launch, parse CLI arguments.
   - If `--help` or `--version` is passed, print the corresponding text and exit with code `0`.
   - If an unknown flag is provided, print an error to `stderr`, suggest `--help`, and exit with code `2`.
2. **Game Mode Selection**
   - If `--ai` is passed, start a single-player match immediately (Human as Player 1, AI as Player 2).
   - If no mode flag is provided, print a welcome banner and an interactive menu:
     ```
     Choose mode:
     [1] Single-player vs AI
     [2] Two-player
     ```
   - Read the choice, defaulting to two-player on empty input.
3. **Board Initialization**
   - Instantiate a zero-value `*connect4.Game` (Player 1 moves first).
   - Print the empty board with column headers `1` through `7`.
4. **Turn Cycle (Human)**
   - Print a blank line, a turn header (`Turn N — Player 1 (X)`), and the current board.
   - Prompt: `Player 1 (X), choose a column (1–7): `.
   - Read a line from stdin.
   - If input is `q`, `quit`, or `exit`, print `Thanks for playing.` and exit with code `0`.
   - Trim whitespace and attempt to parse as an integer.
   - If parsing fails, print: `Invalid input: "%s". Enter a number 1–7, or 'q' to quit.` and re-prompt without advancing the game state.
   - If the integer is outside 1–7, print: `Column must be between 1 and 7.` and re-prompt.
   - Call `Game.Drop(col)`. If it returns an error (column full), print: `Column %d is full. Choose another column.` and re-prompt.
   - On success, announce the move: `Player 1 (X) dropped in column %d.`
   - Reprint the board.
   - Call `Game.Result()`:
     - If `over == true` and `winner != None`, print a victory banner (e.g., `═══ PLAYER 1 WINS! ═══`), print the final board, and proceed to **Replay Prompt**.
     - If `over == true` and `winner == None`, print a draw banner (e.g., `═══ DRAW! ═══`), print the final board, and proceed to **Replay Prompt**.
5. **Turn Cycle (AI)**
   - If the game mode is single-player and the current player is the AI, print `AI is thinking...`.
   - If `--verbose` is enabled, print the AI engine’s chosen evaluation score and best line after search.
   - Call `ai.Engine.ChooseMove`. If it returns an error, print: `AI failed to choose a move: %v. Exiting.` and exit with code `1`.
   - Announce: `Player 2 (AI) chooses column %d.`
   - Apply the move, reprint the board, and evaluate `Result()` as above.
6. **Replay Prompt**
   - Once the game ends, prompt: `Play again? (y/n): `.
   - If the answer starts with `y` or `Y`, reset the board to a fresh zero-value `*Game` and return to step 3.
   - Otherwise, print `Goodbye.` and exit with code `0`.

## Terminal Output
- **Board Rendering**: Use a fixed ASCII grid with 6 rows and 7 columns.
  ```
  +---+---+---+---+---+---+---+
  |   |   |   |   |   |   |   |
  +---+---+---+---+---+---+---+
  |   |   |   |   |   |   |   |
  +---+---+---+---+---+---+---+
  |   |   |   |   |   |   |   |
  +---+---+---+---+---+---+---+
  |   |   |   |   |   |   |   |
  +---+---+---+---+---+---+---+
  |   |   |   |   |   |   |   |
  +---+---+---+---+---+---+---+
  |   |   | X |   |   | O |   |
  +---+---+---+---+---+---+---+
    1   2   3   4   5   6   7
  ```
- **Cell Tokens**: Empty cells contain three spaces (`   `). Player 1 uses ` X ` and Player 2 uses ` O `.
- **Turn Header**: `Turn %d — %s` where `%s` is either `Player 1 (X)`, `Player 2 (O)`, or `Player 2 (AI)`.
- **Move Announcement**: A single line immediately above the updated board stating who played where.
- **Spacing**: Exactly one blank line before the turn header and one blank line after the board.
- **Color Output** (when enabled and stdout is a TTY, or when `--color` is forced):
  - Player 1 token: bright blue (`\033[34;1m`).
  - Player 2 token: bright yellow (`\033[33;1m`).
  - Banner text: bold default (`\033[1m`).
  - Error text: bright red (`\033[31;1m`).
  - Reset sequence (`\033[0m`) after every colored segment.
  - If `--no-color` is set or stdout is not a TTY, emit pure monochrome text.

## CLI Arguments
| Flag | Description |
|------|-------------|
| `--help` | Print usage, rules, controls, and examples; exit `0`. |
| `--version` | Print the program version; exit `0`. |
| `--ai` | Start a single-player game immediately (Human vs AI). |
| `--depth int` | Set the AI search depth (default `5`, valid range `1`–`10`). Only respected when `--ai` is present. |
| `--color` | Force ANSI color output even when stdout is not a TTY. |
| `--no-color` | Disable ANSI color output unconditionally. |
| `--verbose` | Emit additional AI evaluation details during the computer’s turn. |

## Error Messages
- **Unknown flag**: `connect4: unknown flag %s\nRun 'connect4 --help' for usage.` (exit `2`).
- **Invalid input (non-numeric)**: `Invalid input: "%s". Enter a number 1–7, or 'q' to quit.`
- **Out of range**: `Column must be between 1 and 7.`
- **Full column**: `Column %d is full. Choose another column.`
- **AI failure**: `AI failed to choose a move: %v. Exiting.` (exit `1`).
- **EOF / input closed**: `Input closed. Game over.` (exit `0`).
- **Replay parse failure**: If replay prompt input cannot be read, treat as `n` and exit gracefully.

## Accessibility
- **Glyph-First Discrimination**: Player tokens are distinct characters (`X` vs `O`). Color is purely ornamental and never the sole means of conveying player identity.
- **Color-Blind Safe Palette**: The default colored theme uses blue and yellow to avoid the most common forms of color-vision deficiency (red–green confusion).
- **Screen-Reader Hints**:
  - Every board print is preceded by a plain-text sentence describing the last action (e.g., "Player 1 dropped in column 3."), so the grid does not have to be parsed audibly to follow the game.
  - Column headers are printed as numbers on their own line, aligned under each column.
  - No cursor movement or terminal clearing sequences are used; output is strictly append-only, preserving natural readback order.
- **Motion & Flashing**: The interface is static. There are no spinners, animations, or blinking elements. The "AI is thinking..." message is a single line of plain text.
- **Monochrome Fallback**: `--no-color` is supported for users with light sensitivity or Braille terminals.

## References
> Source: [wiki-searcher: Connect Four](http://127.0.0.1:9090/api/page/Connect%20Four)
> Source: [wiki-searcher: m,n,k-game](http://127.0.0.1:9090/api/page/m%2Cn%2Ck-game)
> Source: [wiki-searcher: Fhourstones](http://127.0.0.1:9090/api/page/Fhourstones)
> Source: [wiki-searcher: transposition table](http://127.0.0.1:9090/api/page/transposition%20table)
> Source: [wiki-searcher: alpha-beta pruning](http://127.0.0.1:9090/api/page/alpha-beta%20pruning)
> Source: [wiki-searcher: List of abstract strategy games](http://127.0.0.1:9090/api/page/List%20of%20abstract%20strategy%20games)
> Source: [wiki-searcher: minimax](http://127.0.0.1:9090/api/page/minimax)


## 7. Research Context
## Game Rules & Mechanics
The standard board uses 7 columns and 6 rows. A dropped disc falls to the lowest open space in that column. A player wins by forming a horizontal, vertical, or diagonal line of four discs. The game is a draw if all 42 spaces fill without a winner. Connect Four is a perfect-information, two-player contest with alternating turns and no randomness. Game state is fully visible to both players at all times, so the CLI only needs to render a public board and accept sequential input.

## Game State & Representation
- Board: 2D array [6][7] of int (0=empty, 1=player1, 2=player2)
- CurrentPlayer: int (1 or 2)
- ValidMoves: []int (column indices 0..6 where top row is empty)
- Winner: int (0=none, 1=player1, 2=player2, 3=draw)

## AI & Search Strategy
A complete Connect-4 solver fits in under 500 lines of ANSI-C or Java. The benchmark requires about 50 MB of memory. Solving the entire game takes roughly ten minutes on contemporary PCs.

## Algorithms & APIs
```
function alphabeta(node, depth, alpha, beta, maximizingPlayer):
  if depth == 0 or node is terminal:
    return heuristic_value(node)
  if maximizingPlayer:
    value = -infinity
    for each child of node:
      value = max(value, alphabeta(child, depth - 1, alpha, beta, false))
      if value >= beta:
        break (* beta cutoff *)
      alpha = max(alpha, value)
    return value
  else:
    value = +infinity
    for each child of node:
      value = min(value, alphabeta(child, depth - 1, alpha, beta, true))
      if value <= alpha:
        break (* alpha cutoff *)
      beta = min(beta, value)
    return value
```

```
function heuristic_value(board, player):
  score = 0
  score += evaluate_windows(board, player, 3) * 100
  score += evaluate_windows(board, player, 2) * 10
  score -= evaluate_windows(board, opponent(player), 3) * 100
  return score

function evaluate_windows(board, player, count):
  total = 0
  for each window of 4 consecutive cells in rows, cols, diagonals:
    player_count = number of cells == player in window
    empty_count = number of cells == 0 in window
    if player_count == count and empty_count == 4 - count:
      total += 1
  return total
```

## References
> Source: [wiki-searcher: Connect Four](http://127.0.0.1:9090/api/page/Connect%20Four)
> Source: [wiki-searcher: m,n,k-game](http://127.0.0.1:9090/api/page/m%2Cn%2Ck-game)
> Source: [wiki-searcher: Fhourstones](http://127.0.0.1:9090/api/page/Fhourstones)
> Source: [wiki-searcher: transposition table](http://127.0.0.1:9090/api/page/transposition%20table)
> Source: [wiki-searcher: alpha-beta pruning](http://127.0.0.1:9090/api/page/alpha-beta%20pruning)
> Source: [wiki-searcher: List of abstract strategy games](http://127.0.0.1:9090/api/page/List%20of%20abstract%20strategy%20games)
> Source: [wiki-searcher: minimax](http://127.0.0.1:9090/api/page/minimax)

## 8. File Enumeration
- go.mod
- docs/adr/001-minimax-over-solver.md
- types.go
- game.go
- game_test.go
- ai/engine.go
- ai/engine_test.go
- cmd/connect4/main.go
- cmd/connect4/run.go
- cmd/connect4/run_test.go
- cmd/connect4/render.go
- cmd/connect4/render_test.go
- cmd/connect4/input.go
- cmd/connect4/input_test.go
