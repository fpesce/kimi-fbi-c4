# Step 5: Main Entry Point and Integration Wiring
Implement cmd/connect4/main.go to instantiate a zero-value *connect4.Game, configure the ai.Engine based on --depth, initialize the renderer and input scanner, and delegate to the game loop. Ensure the program exits with status 0 on normal completion or help/version, status 2 on unknown flags, and status 1 on AI failure.
