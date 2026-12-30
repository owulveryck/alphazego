# ActorID: type and conventions

## Type

### ActorID

```go
type ActorID int
```

A distinct type based on `int`. It is the number of a decider: for example, 1 for X and 2 for O in tic-tac-toe, or 1 for the buyer. It is also used as a result: [`Evaluate()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.Evaluate) directly returns the winner's [`ActorID`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#ActorID).

There is no separate `Result` type: the result IS the winner's identifier.

## Constants

| Constant | Value | Description |
|-----------|--------|-------------|
| [`Undecided`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#Undecided) | `0` | No player. Game in progress, or empty square. |
| [`Stalemate`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#Stalemate) | `-1` | Draw. The game is over without a winner. |
| [`Nature`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#Nature) | `-2` | Chance. Current actor of a state whose continuation is drawn at random, see [`ChanceState`](interfaces-evaluator.md#chancestate-interface). |

Positive numbers are free. Each problem names its own: for example [`tictactoe.Cross`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board/samples/tictactoe#Cross) (1) and [`tictactoe.Circle`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board/samples/tictactoe#Circle) (2), or [`haggling.Buyer`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/haggling#Buyer) (1).

### Why Stalemate = -1?

With a negative value, `Stalemate` can never collide with a player identifier (which is always positive). A game with 3, 4 or N players can use the identifiers 1, 2, 3, 4... with no risk of confusion with a draw.

## State methods returning an ActorID

```go
type State interface {
    CurrentActor() ActorID      // the player whose turn it is to act
    PreviousActor() ActorID     // the player who made the last move
    Evaluate() ActorID           // the winner, Undecided, or Stalemate
    // ...
}
```

### CurrentActor

Returns the player who must make the next decision. In the initial state, it is the first player.

### PreviousActor

Returns the player who made the move leading to this state. Lets the MCTS engine credit wins to the right player without knowing the turn logic.

For the initial state (no move played), the behavior is defined by the implementation.

### Evaluate

Returns:
- [`Undecided`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#Undecided) (0) if the game is in progress
- [`Stalemate`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#Stalemate) (-1) in case of a draw
- a positive [`ActorID`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#ActorID) if this player has won

## Use in MCTS

### Discrete backpropagation (pure MCTS, N players)

```go
playerWhoMovedHere := n.state.PreviousActor()
if result == playerWhoMovedHere {    // the winner == the one who moved here
    n.wins += 1
} else if result == decision.Stalemate {
    n.wins += 0.5
}
```

### Terminal value (AlphaZero, 2 players)

```go
playerWhoMovedHere := s.PreviousActor()
if result == playerWhoMovedHere {
    return -1.0   // loss for the current player
}
if result == decision.Stalemate {
    return 0.0
}
return 1.0        // win for the current player
```

## Implementation examples

### 2 players (tic-tac-toe)

```go
func (t *TicTacToe) CurrentActor() decision.ActorID {
    return t.PlayerTurn
}

func (t *TicTacToe) PreviousActor() decision.ActorID {
    return 3 - t.PlayerTurn   // strict alternation: 1↔2
}
```

### 3 players (round-robin)

```go
func (s *ThreePlayerGame) CurrentActor() decision.ActorID {
    return s.current   // values 10, 11, 12
}

func (s *ThreePlayerGame) PreviousActor() decision.ActorID {
    return s.previous  // the player who has just moved
}
```

### 1 player (planning)

```go
func (s *Planner) CurrentActor() decision.ActorID  { return 5 }
func (s *Planner) PreviousActor() decision.ActorID { return 5 }
```
