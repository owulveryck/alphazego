# Go interfaces for the neural network

Specification of the interfaces in `decision/state.go`, `decision/board/board.go` and `mcts/evaluator.go` for AlphaZeGo's MCTS.

## State interface

[`State`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State) is the central interface of the framework. It represents a state in a sequential decision problem with one or more actors. Defined in `decision/state.go`.

```go
type State interface {
    // CurrentActor returns the actor whose turn it is to act.
    CurrentActor() ActorID
    // PreviousActor returns the actor who took the action leading to this state.
    PreviousActor() ActorID
    // Evaluate returns the outcome of the problem: Undecided (in progress), Stalemate, or the winning ActorID.
    Evaluate() ActorID
    // PossibleMoves returns all the states that can be reached from the current state.
    PossibleMoves() []State
    // ID returns a unique identifier for this state.
    ID() string
}
```

[`PreviousActor()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.PreviousActor) lets the MCTS engine know who took the last action without knowing the turn logic (2 alternating actors, N actors in round-robin, etc.).

## ChanceState interface

[`ChanceState`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#ChanceState) is an interface that complements [`State`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State), defined in `decision/state.go`, for problems where part of what follows is drawn at random: a die, or the answer of a person of whom we only know the habits.

```go
type ChanceState interface {
    State
    // Probabilities returns the probability of each state of PossibleMoves,
    // in the same order and adding up to 1, or nil if an actor decides.
    Probabilities() []float64
}
```

In a state drawn at random, [`CurrentActor()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.CurrentActor) returns [`Nature`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#Nature), and so does the [`PreviousActor()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.PreviousActor) of the states that follow. A single type can represent both kinds of states.

| Where | What changes in a state drawn at random |
|---|---|
| Selection | The child visited is the one furthest behind its probability: the largest `p × (N + 1) - n`, where `N` is the node's visits and `n` the child's. Nothing is drawn, so the search remains reproducible |
| Evaluation | The [`Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#Evaluator) is never called. The search continues until a state where an actor decides, or an end |
| [`WithBestMoveBackup`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#WithBestMoveBackup) | The value is the average of the visited children, weighted by their probability |
| Pure MCTS | The rollouts draw the continuation according to the probabilities |
| [`selfplay`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay) | The continuation is drawn at random. No example is kept, and `Nature` has no payoff |

[`decision.Chances(s)`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#Chances) returns the probabilities of any state, or `nil` if an actor decides. [`decision.Draw`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#Draw) draws a continuation.

## Boarder interface

[`Boarder`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board#Boarder) combines [`decision.State`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State) and [`ActionRecorder`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board#ActionRecorder) to represent a complete board game state. Defined in `decision/board/board.go`.

```go
type Boarder interface {
    decision.State
    ActionRecorder
}
```

## ActionRecorder interface

[`ActionRecorder`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board#ActionRecorder) is an interface that complements [`State`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State), defined in `decision/board/board.go`. It is not used by the MCTS engine but by the caller, to extract the action chosen.

```go
type ActionRecorder interface {
    // LastAction returns the action that was taken to reach this state.
    LastAction() int
}
```

The return type is `int` (not `uint8`) to support action spaces larger than 256 (19x19 Go: 362, chess: ~4672).

Typical use:

```go
bestState := m.RunMCTS(currentState, 1000)
move := bestState.(board.ActionRecorder).LastAction()
```

## Evaluator interface

The [`Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#Evaluator) is the entry point between MCTS and the neural network. It is defined in `mcts/evaluator.go` (package [`mcts`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts)).

```go
// Evaluator provides an evaluation of a position.
// It is used by MCTS to replace the random rollouts (values)
// and to guide exploration (policy).
type Evaluator interface {
    // Evaluate takes a state and returns:
    //   - policy: prior probability of each legal action,
    //     in the same order as state.PossibleMoves()
    //   - values: estimate of victory per actor, in [-1, 1]
    //
    // The elements of policy must add up to 1.
    // Illegal actions must not appear in policy.
    Evaluate(state decision.State) (policy []float64, values map[decision.ActorID]float64)
}
```

### Contract

- `policy` has exactly [`len(state.PossibleMoves())`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.PossibleMoves) elements, in the same order
- `sum(policy) = 1.0` (normalized probability distribution)
- `values[actorID] ∈ [-1, 1]` for each actor of the problem
- The map must contain at least [`CurrentActor()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.CurrentActor) and [`PreviousActor()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.PreviousActor)
- The implementation must be **thread-safe** if MCTS is parallelized

### Implementation example (uniform evaluation, for tests)

```go
type RandomEvaluator struct{}

func (r *RandomEvaluator) Evaluate(state decision.State) ([]float64, map[decision.ActorID]float64) {
    moves := state.PossibleMoves()
    n := len(moves)
    policy := make([]float64, n)
    for i := range policy {
        policy[i] = 1.0 / float64(n) // uniform distribution
    }
    values := map[decision.ActorID]float64{
        state.CurrentActor():  0.0,
        state.PreviousActor(): 0.0,
    }
    return policy, values
}
```

## TerminalEvaluator interface (optional)

An [`Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#Evaluator) can also implement [`TerminalEvaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#TerminalEvaluator), defined in `mcts/evaluator.go`, to give terminal states a graded score.

```go
type TerminalEvaluator interface {
    Evaluator
    // EvaluateTerminal returns the value of a terminal state for each
    // actor, in [-1, 1]. nil = default value.
    EvaluateTerminal(state decision.State) map[decision.ActorID]float64
}
```

Without this interface, a terminal state is worth 1 for the actor named by [`State.Evaluate()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.Evaluate), -1 for the others and 0 in case of [`Stalemate`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#Stalemate).

### Contract

- Called only in AlphaZero mode, on a state where `Evaluate() != Undecided`
- Called only once per node: the result (including `nil`) is kept for the following visits
- `values[actorID] ∈ [-1, 1]`, same convention as [`Evaluator.Evaluate`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#Evaluator.Evaluate)
- `nil`: the engine applies the default value

An [`Undecided`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#Undecided) state with no possible move (a failure in generating the moves, for example) is not terminal: the engine does not submit it to [`EvaluateTerminal`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#TerminalEvaluator.EvaluateTerminal) and gives it a neutral value.

Implementations: [`negotiation.Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/negotiation#Evaluator) and [`haggling.Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/haggling#Evaluator) (what each side gains at the end), [`reasoning.Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/reasoning#Evaluator) (conclusions scored by the Judge) and `wardley.Evaluator` (final maps).

## Tensorizable interface

[`Tensorizable`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board#Tensorizable) is implemented by states that can describe themselves with numbers, a [tensor](glossaire.md#tensor), for a neural network. Defined in `decision/board/board.go`.

```go
// Tensorizable is implemented by game states that can be converted
// into a tensor for evaluation by a neural network.
type Tensorizable interface {
    // Features returns the state of the game as a flattened tensor.
    // The expected format is [C * H * W] in row-major order,
    // where C is the number of channels (feature planes),
    // H the height and W the width of the board.
    //
    // Example for tic-tac-toe: [3 * 3 * 3] = 27 float32
    //   Plane 0: positions of the current actor (binary)
    //   Plane 1: positions of the opponent (binary)
    //   Plane 2: indicator of the current actor (constant)
    Features() []float32

    // FeatureShape returns the dimensions of the tensor [C, H, W].
    FeatureShape() [3]int

    // ActionSize returns the total number of possible actions in the game
    // (not only the legal actions in the current state).
    // Tic-tac-toe: 9, 19x19 Go: 362 (361 + pass).
    ActionSize() int
}
```

### Contract

- [`len(Features())`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board#Tensorizable.Features) == `C * H * W` (consistent with [`FeatureShape()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board#Tensorizable.FeatureShape))
- `Features()` does not change the state
- [`ActionSize()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board#Tensorizable.ActionSize) is a constant of the game, not of the current state

### Example for tic-tac-toe

```go
func (t *TicTacToe) Features() []float32 {
    features := make([]float32, 3*3*3) // [3][3][3]
    current := t.CurrentActor()
    opponent := 3 - current

    for i := 0; i < 9; i++ {
        if t.board[i] == current {
            features[i] = 1.0         // Plane 0: current actor
        }
        if t.board[i] == opponent {
            features[9+i] = 1.0       // Plane 1: opponent
        }
    }

    // Plane 2: indicator of the current actor
    val := float32(0.0)
    if current == tictactoe.Cross {
        val = 1.0
    }
    for i := 18; i < 27; i++ {
        features[i] = val
    }

    return features
}

func (t *TicTacToe) FeatureShape() [3]int {
    return [3]int{3, 3, 3} // 3 channels, 3x3
}

func (t *TicTacToe) ActionSize() int {
    return 9
}
```

## Using MCTS

### Pure MCTS

```go
m := mcts.NewMCTS()
bestState := m.RunMCTS(currentState, 1000)
move := bestState.(board.ActionRecorder).LastAction()
```

### MCTS with an Evaluator (AlphaZero style)

```go
m := mcts.NewAlphaMCTS(evaluator, 1.5)
bestState := m.RunMCTS(currentState, 800)
move := bestState.(board.ActionRecorder).LastAction()
```

The second argument, 1.5, is [`cpuct`](glossaire.md#cpuct), the curiosity setting: the larger it is, the more the search tries moves that have been explored little.

In AlphaZero mode, selection uses PUCT (with the priors of the policy network) instead of UCB1, and the network's values per actor replace the random rollouts. The internal details (nodes, PUCT, backpropagation) are encapsulated in the [`mcts`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts) package and are not exposed.

## Choosing a network implementation in Go

The project has its own network, the [`neural`](https://pkg.go.dev/github.com/owulveryck/alphazego/neural) package, written in pure Go. It is enough for all the problems in the repository: see [Plug in a neural network](../how-to/integrer-reseau-neurones.md). For a much larger network, trained with another tool, here are the possibilities:

| Option | Advantages | Drawbacks |
|---|---|---|
| **ONNX Runtime** (`onnxruntime_go`) | Fast, model trained in Python | C dependency, complex cross-compilation |
| **Gorgonia** | Native Go, no CGo | Less mature, evolving API |
| **gRPC to Python** | Full decoupling, Python ecosystem | Network latency, more complex deployment |
| **TensorFlow Go** | Official, from Google | Go bindings poorly maintained |

### Recommendation

For a large network: **ONNX Runtime**.

1. Train the network in Python (PyTorch)
2. Export it to ONNX: `torch.onnx.export(model, ...)`
3. Load it in Go with `onnxruntime_go`
4. Implement [`Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#Evaluator) around the ONNX runtime

The `Evaluator` encapsulates the details of the runtime. MCTS only knows the interface.

## References

- Package `github.com/yalue/onnxruntime_go` -- Go bindings for ONNX Runtime
- Package `gorgonia.org/gorgonia` -- Native Go deep learning framework
- ONNX format specification -- https://onnx.ai/
