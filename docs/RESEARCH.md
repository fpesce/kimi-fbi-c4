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