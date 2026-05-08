# Step 1: Core Domain Package
Implement the root connect4 package: define Player constants, the Reader interface, and the Game struct with zero-value readiness. Implement board state manipulation (Drop, ValidMoves, CurrentPlayer, Grid) and win/draw detection (Result). Enforce state safety by returning value copies at boundaries and descriptive errors for invalid or out-of-turn moves.
