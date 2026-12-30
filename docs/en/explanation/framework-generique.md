# A generic decision framework, not a game engine

## The intuition

MCTS is often presented as an algorithm for board games. Historically that is true -- it was invented for Go. But the idea is useful in many other cases. (The technical words are in [The words of the project](../reference/glossaire.md).)

What MCTS really does:

1. **Explore a tree** of possible decisions
2. **Estimate the quality** of each path (by simulation or evaluation)
3. **Balance** going deeper into promising paths and trying new ones

This mechanism works for **any problem** where:

- **Sequential decisions** are made (one after the other)
- Each decision leads to an identifiable **state**
- The possible **choices can be listed** at each step
- The quality of a state can be **evaluated** (even roughly)

For example, buying a bike: you offer a price, the seller answers, you offer again (decisions one after the other). "I offered €550, they ask €850" is a state. The possible next offers can be counted. And at the end, you know how much you saved.

## The State interface: a minimal contract

The [`decision.State`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State) interface captures exactly these four properties:

```go
type State interface {
    CurrentActor() ActorID    // Which agent must act?
    PreviousActor() ActorID   // Which agent took the last action?
    Evaluate() ActorID        // Is the state terminal? With what outcome?
    PossibleMoves() []State   // Which states can be reached?
    ID() string               // Unique identifier of this state
}
```

The names are generic (`Actor`, `Moves`) and each method has a meaning that adapts to any domain:

| Method | Board game | Negotiation | Medical diagnosis | Musical composition |
|---------|---------------|-------------|-------------------|---------------------|
| [`CurrentActor()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.CurrentActor) | Active player | Party making an offer | Decider (patient/doctor) | Composer/critic |
| [`PreviousActor()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.PreviousActor) | Previous player | Party that just made an offer | Last decider | Last contributor |
| [`Evaluate()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.Evaluate) | Win/draw/in progress | Agreement/deadlock/in progress | Recovery/failure/in progress | Piece finished/in progress |
| [`PossibleMoves()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.PossibleMoves) | Legal moves | Possible offers | Tests/treatments | Possible notes/chords |
| [`ID()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.ID) | Board position | State of the negotiation | Patient file | Score in progress |

## Tic-tac-toe as the reference implementation

Tic-tac-toe ([`decision/board/samples/tictactoe`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board/samples/tictactoe)) is not the framework -- it is **one** implementation of [`State`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State):

```
decision/
├── state.go              ← the generic contract (State, ActorID)
└── board/
    ├── board.go           ← the board abstractions (Boarder, ActionRecorder, Tensorizable)
    └── samples/tictactoe/
        └── ttt.go         ← a concrete implementation for tic-tac-toe
```

To solve another problem, you only need to implement `State` with the logic of your domain. The MCTS engine ([`mcts/`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts)) works with any implementation.

## Examples of problems that can be modeled

### Treatment planning

```
State = the patient's state (symptoms, current treatments, test results)
CurrentActor() = the decider (alternating doctor/disease as the opponent)
PossibleMoves() = tests that can be ordered, available treatments
Evaluate() = recovery, worsening, or in progress
ID() = hash of the current medical file
```

The opponent here is the disease: we pretend that it "chooses" the patient's worst reactions. MCTS then looks for the treatment that holds up best. If the chances of each reaction are known, it is better to [draw them at random](../how-to/modeliser-le-hasard.md).

### Negotiation

```
State = state of the offers and counter-offers
CurrentActor() = which party is negotiating
PossibleMoves() = possible proposals (concede, demand, bluff)
Evaluate() = agreement reached, breakdown, or in progress
ID() = hash of the offer history
```

The project really does this, between [two parties who think](negociation.md) and against [a seller who has habits](vendeur-inconnu.md).

### Text/code generation

```
State = text generated so far + context
CurrentActor() = the generator (or alternating generator/critic)
PossibleMoves() = possible tokens or blocks of code
Evaluate() = quality of the final text (consistency, correctness)
ID() = hash of the current text
```

This is the idea behind current reasoning models: instead of generating text token by token, a tree of possibilities is explored and the most promising path is chosen.

## From two agents to N agents

### The abstraction: `PreviousActor()`

The MCTS engine does not need to know the number of actors. It needs to know **who took the action leading to a given state**. That is the role of [`PreviousActor()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.PreviousActor):

```go
type State interface {
    CurrentActor() ActorID    // Who must act now?
    PreviousActor() ActorID   // Who acted to get here?
    Evaluate() ActorID        // Is the state terminal?
    PossibleMoves() []State   // Which states can be reached?
    ID() string               // Unique identifier
}
```

Each implementation of [`State`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State) contains its own turn logic:

| Number of actors | Logic of `PreviousActor()` |
|-------------------|-------------------------------|
| 2 actors (tic-tac-toe) | `3 - CurrentActor()` |
| 3 actors (round-robin) | `(CurrentActor() + 1) % 3 + 1` (the previous one) |
| 1 actor (planning) | Always the same agent |

When the search knows the result of a trial, it records it at each step of the path: this is **backpropagation**. `PreviousActor()` tells it who each win belongs to. ("Round-robin" means taking turns: A, B, C, then A again.)

### The pure MCTS path: N actors right away

Backpropagation works for N actors: at each node, it checks whether the final result matches the agent who took the action (`result == PreviousActor()`). If so, it credits a win. Otherwise, it credits nothing (or 0.5 for a draw).

### The AlphaZero path: one value per actor

The evaluator gives a value to each actor, for example `{A: 0.8, B: 0.2}`. So nothing forces one side's gain to be the other's loss, and the number of actors is free.

### The constraint on constants

[`Evaluate()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.Evaluate) directly returns an [`ActorID`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#ActorID): the winner if the problem is solved, [`Undecided`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#Undecided) (0) if it is in progress, or [`Stalemate`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#Stalemate) (-1) in case of a draw. There is no separate `Result` type. For a problem with 3+ actors, just use distinct `ActorID`s (3, 4, ...). Negative values are reserved, so no confusion is possible.

### Use cases by number of agents

- **1 agent**: planning, composition, optimization. The single agent explores a tree of decisions with no opponent.
- **2 agents** (reference case): games (tic-tac-toe, Go, chess), bilateral negotiations, adversarial verification.
- **N agents**: multilateral negotiations, multiplayer games, multi-actor simulations.

## The Evaluator as a "domain oracle"

The [`Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#Evaluator) interface abstracts the way the quality of a state is estimated:

```go
type Evaluator interface {
    Evaluate(state decision.State) (policy []float64, values map[decision.ActorID]float64)
}
```

The **policy** says which moves to try first, and the **values** what each side can hope for. For example: "92% for the center, and the position is even".

In pure MCTS, the estimate is made by random simulation: the game is finished at random (*rollout*). With AlphaZero, a neural network acts as the oracle. But the evaluator can be **anything**:

- A statistical model
- A simple expert rule, such as "the center first"
- A language model
- A set of business rules
- Even a human in the loop

The Evaluator is where **domain knowledge** is injected. MCTS provides the search mechanism; the Evaluator provides the intuition.

## Summary

```
Generic framework            Concrete implementation
─────────────────            ─────────────────────
decision.State               tictactoe.TicTacToe
mcts.Evaluator               selfplay.Table, selfplay.Net, reasoning.Evaluator, ...
board.Tensorizable           tictactoe.Features(), ...
mcts.MCTS                    (engine, domain-agnostic)
```

The key idea: **MCTS knows nothing about tic-tac-toe**. It knows how to explore a tree, balance exploration and exploitation, and propagate results. The domain is entirely contained in the implementation of [`State`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State) and [`Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#Evaluator).
