# Step 1: Core Domain Package
Implement the root connect4 package: define Player constants, the Reader interface, and the Game struct with zero-value readiness. Implement board state manipulation (Drop, ValidMoves, CurrentPlayer, Grid) and win/draw detection (Result). Enforce state safety by returning value copies at boundaries and descriptive errors for invalid or out-of-turn moves.

# Step 2: AI Engine Package
Implement the connect4/ai package: define the Engine struct with configurable MaxDepth and a ChooseMove method that operates against the connect4.Reader interface. Implement depth-limited minimax search with alpha-beta pruning and a heuristic scorer that evaluates three-in-a-row threats, two-in-a-row potential, and opponent blocking. Return errors for search failures rather than panicking.

# Step 3: Terminal Renderer and Color Support
Implement the cmd/connect4 rendering layer: ASCII board grid generation with 6 rows and 7 columns, column headers 1–7, empty / X / O cell tokens, turn headers, move announcements, victory banners, and draw banners. Implement ANSI color support with bright blue for Player 1, bright yellow for Player 2, bold banners, and red errors; respect --color, --no-color, and TTY detection; always provide a monochrome fallback.

# Step 4: Input Scanner and Game Loop
Implement the cmd/connect4 input and orchestration layer: parse all CLI flags (--help, --version, --ai, --depth, --verbose, --color, --no-color), print the interactive mode menu when no mode is selected, and drive the turn-based game loop. Handle human input validation and re-prompting (including quit commands, non-numeric input, out-of-range columns, and full columns), AI turn delegation with "AI is thinking..." feedback and optional verbose evaluation output, result evaluation after each drop, and the replay prompt with graceful EOF handling. Emit every UX-specified error message and maintain append-only, screen-reader-friendly output.

# Step 5: Main Entry Point and Integration Wiring
Implement cmd/connect4/main.go to instantiate a zero-value *connect4.Game, configure the ai.Engine based on --depth, initialize the renderer and input scanner, and delegate to the game loop. Ensure the program exits with status 0 on normal completion or help/version, status 2 on unknown flags, and status 1 on AI failure.