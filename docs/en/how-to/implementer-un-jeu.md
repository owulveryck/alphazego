# How to implement a new game for MCTS

This guide explains how to implement the [`decision.State`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State) interface to connect a game (or any sequential decision problem) to AlphaZeGo's MCTS engine.

## Prerequisites

- Basic knowledge of Go (structs, interfaces, slices)
- Having read the [documentation of the generic framework](../explanation/framework-generique.md)
- If you are a beginner, prefer the tutorial [Tic-tac-toe step by step](../tutorials/morpion-pas-a-pas.md)

## 1. Define the state struct

Your struct must contain all the information needed to describe a position of the game:

```go
type MyGame struct {
    cells      [N]uint8          // representation of the board
    actor      decision.ActorID  // actor whose turn it is
    lastAction int               // action that led to this state (for ActionRecorder)
}
```

**Optional**: the `lastAction` field is needed if you implement [`board.ActionRecorder`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board#ActionRecorder).

## 2. Implement `decision.State`

The [`State`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State) interface has 5 methods:

```go
type State interface {
    CurrentActor() ActorID
    PreviousActor() ActorID
    Evaluate() ActorID
    PossibleMoves() []State
    ID() string
}
```

### `CurrentActor()` and `PreviousActor()`

For a game with two alternating actors:

```go
func (g *MyGame) CurrentActor() decision.ActorID {
    return g.actor
}

func (g *MyGame) PreviousActor() decision.ActorID {
    return 3 - g.actor // alternation: 1↔2
}
```

For N actors in round-robin, adapt the logic (modulo, etc.).

### `Evaluate()`

Returns the winner's [`ActorID`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#ActorID), [`decision.Stalemate`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#Stalemate) for a draw, or [`decision.Undecided`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#Undecided) if the game is in progress:

```go
func (g *MyGame) Evaluate() decision.ActorID {
    // Check the winning conditions
    if g.victoire(1) {
        return decision.ActorID(1)
    }
    if g.victoire(2) {
        return decision.ActorID(2)
    }
    // Check for a draw (full board, etc.)
    if g.boardFull() {
        return decision.Stalemate
    }
    return decision.Undecided // game in progress
}
```

### `PossibleMoves()`

Returns a slice of `decision.State`, each element being a state after a legal move.

**Critical rule: never mutate the receiver.** Each child state must be an independent copy.

```go
func (g *MyGame) PossibleMoves() []decision.State {
    if g.Evaluate() != decision.Undecided {
        return nil // a finished game has no continuation
    }
    var moves []decision.State
    for i := 0; i < N; i++ {
        if g.cells[i] == 0 { // empty square
            // Copy the board
            next := &MyGame{
                actor:      3 - g.actor,
                lastAction: i,
            }
            copy(next.cells[:], g.cells[:])
            next.cells[i] = uint8(g.actor)
            moves = append(moves, next)
        }
    }
    return moves
}
```

### `ID()`

Returns a unique identifier for this state. Two identical states (same board, same actor) must return the same ID:

```go
func (g *MyGame) ID() string {
    id := make([]byte, N+1)
    copy(id, g.cells[:])
    id[N] = byte(g.actor)
    return string(id)
}
```

## 3. Implement `ActionRecorder` (optional)

If you want to be able to extract the action chosen by MCTS, implement [`board.ActionRecorder`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board#ActionRecorder):

```go
func (g *MyGame) LastAction() int {
    return g.lastAction
}
```

It is used through a type assertion:

```go
bestState := m.RunMCTS(game, 1000)
move := bestState.(board.ActionRecorder).LastAction()
```

## 4. Add `Play()` for human interaction

`Play()` is not in the [`State`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State) interface but is needed to let a human play:

```go
func (g *MyGame) Play(position uint8) error {
    if position >= N {
        return fmt.Errorf("position %d out of bounds (0-%d)", position, N-1)
    }
    if g.cells[position] != 0 {
        return fmt.Errorf("position %d already taken", position)
    }
    if g.Evaluate() != decision.Undecided {
        return fmt.Errorf("the game is over")
    }
    g.cells[position] = uint8(g.actor)
    g.lastAction = int(position)
    g.actor = 3 - g.actor
    return nil
}
```

## 5. Connect it to MCTS

```go
m := mcts.NewMCTS()
game := NewMyGame() // initial state

// Find the best move with 1000 iterations
bestState := m.RunMCTS(game, 1000)
move := bestState.(board.ActionRecorder).LastAction()

// Apply the move
game.Play(uint8(move))
```

## 6. Go further

| You want | What to do |
|---|---|
| The program to learn the game | [Train by self-play](entrainer-un-reseau.md) |
| To guide it with a neural network | [Plug in a neural network](integrer-reseau-neurones.md) |
| To guide it with what you know about the game | [Implement an Evaluator](implementer-evaluator.md) |
| A die, or a person whose answers are uncertain | [Model chance](modeliser-le-hasard.md) |

## Common mistakes

| Mistake | Consequence | Solution |
|--------|------------|----------|
| Mutating the board in [`PossibleMoves()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.PossibleMoves) | All the states share the same array | Always copy the board before changing it |
| Forgetting `lastAction` in `PossibleMoves()` | [`LastAction()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board#ActionRecorder.LastAction) returns 0 for every move | Set `lastAction: i` in each child state |
| Two situations with the same [`ID()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.ID) | During learning, the table confuses them | Include the current actor in the ID |
| [`Evaluate()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.Evaluate) does not detect the draw | The game never ends | Check for a full board / no moves left |
| `Play()` without validation | Silently inconsistent state | Validate the bounds, the occupied squares, the finished game |
