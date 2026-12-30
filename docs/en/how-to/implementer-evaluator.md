# Implement an Evaluator

An **evaluator** gives the search two opinions: which moves to try first (the *policy*), and what the situation is worth (the *value*). For example, in tic-tac-toe: "92% for the center, and the position is even". This guide shows how to write your own, with the [`mcts.Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#Evaluator) interface.

## Prerequisites

- Understand the role of the [`Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#Evaluator): [reference of the interfaces](../reference/interfaces-evaluator.md)
- Understand the differences between pure MCTS and AlphaZero: [From MCTS to AlphaZero](../explanation/de-mcts-a-alphazero.md)

## The interface

```go
// in mcts/evaluator.go
type Evaluator interface {
    Evaluate(state decision.State) (policy []float64, values map[decision.ActorID]float64)
}
```

The [`Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#Evaluator) is called by [`RunMCTS`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#MCTS.RunMCTS) at each node expansion. It receives a state and must return:

| Return value | Description | Constraints |
|--------|-------------|-------------|
| `policy` | Prior probability of each legal action | Same order as [`state.PossibleMoves()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.PossibleMoves), sum = 1.0 |
| `values` | Estimate of victory per actor | Key = [`ActorID`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#ActorID), value ∈ [-1, 1]. +1 = certain win, -1 = loss |

## Step 1: Define the structure

```go
package evaluator

import "github.com/owulveryck/alphazego/decision"

type MyEvaluator struct {
    // internal fields: loaded model, session, etc.
}
```

## Step 2: Implement Evaluate

The body of [`Evaluate`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#Evaluator.Evaluate) always follows the same pattern:

```go
func (e *MyEvaluator) Evaluate(state decision.State) ([]float64, map[decision.ActorID]float64) {
    // 1. Get the legal actions
    moves := state.PossibleMoves()
    n := len(moves)
    if n == 0 {
        return nil, map[decision.ActorID]float64{}
    }

    // 2. Compute the policy and the values per actor
    //    (specific to each implementation)
    policy := make([]float64, n)
    values := make(map[decision.ActorID]float64)
    // ... fill policy and values ...

    // 3. Normalize the policy (sum = 1)
    sum := 0.0
    for _, p := range policy {
        sum += p
    }
    for i := range policy {
        policy[i] /= sum
    }

    return policy, values
}
```

## Implementation examples

### Uniform evaluator (for tests)

Uniform policy and neutral value. Useful to check that the AlphaZero path works without a signal.

```go
type UniformEvaluator struct{}

func (u *UniformEvaluator) Evaluate(state decision.State) ([]float64, map[decision.ActorID]float64) {
    moves := state.PossibleMoves()
    n := len(moves)
    if n == 0 {
        return nil, map[decision.ActorID]float64{}
    }
    policy := make([]float64, n)
    for i := range policy {
        policy[i] = 1.0 / float64(n)
    }
    values := map[decision.ActorID]float64{
        state.CurrentActor():  0.0,
        state.PreviousActor(): 0.0,
    }
    return policy, values
}
```

### Rollout evaluator (for tactical tests)

Uniform policy, but the value is estimated by a random rollout. This provides a real signal to guide the tree. This evaluator is used in the integration tests (`mcts/puct_test.go`).

```go
type RolloutEvaluator struct{}

func (r *RolloutEvaluator) Evaluate(state decision.State) ([]float64, map[decision.ActorID]float64) {
    moves := state.PossibleMoves()
    n := len(moves)
    if n == 0 {
        return nil, map[decision.ActorID]float64{}
    }

    // Uniform policy
    policy := make([]float64, n)
    for i := range policy {
        policy[i] = 1.0 / float64(n)
    }

    // Values by random rollout
    currentState := state
    for currentState.Evaluate() == decision.Undecided {
        possibleMoves := currentState.PossibleMoves()
        currentState = possibleMoves[rand.Intn(len(possibleMoves))]
    }
    result := currentState.Evaluate()
    current := state.CurrentActor()
    previous := state.PreviousActor()
    values := make(map[decision.ActorID]float64)
    for _, actor := range []decision.ActorID{current, previous} {
        if result == actor {
            values[actor] = 1.0
        } else if result == decision.Stalemate {
            values[actor] = 0.0
        } else {
            values[actor] = -1.0
        }
    }
    return policy, values
}
```

### Evaluator with a simple rule

An evaluator can also contain what you know about the problem. This one prefers the center in tic-tac-toe, then the corners, and does not score the position:

```go
type CenterFirst struct{}

func (CenterFirst) Evaluate(state decision.State) ([]float64, map[decision.ActorID]float64) {
    weights := [9]float64{2, 1, 2, 1, 4, 1, 2, 1, 2} // the center is square 4
    moves := state.PossibleMoves()
    policy := make([]float64, len(moves))
    sum := 0.0
    for i, next := range moves {
        policy[i] = weights[next.(board.ActionRecorder).LastAction()]
        sum += policy[i]
    }
    for i := range policy {
        policy[i] /= sum
    }
    return policy, map[decision.ActorID]float64{
        state.CurrentActor():  0,
        state.PreviousActor(): 0,
    }
}
```

### A network from the project

Nothing to write: [`selfplay.NewNet`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#NewNet) and [`selfplay.NewActorNet`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#NewActorNet) are [`Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#Evaluator)s. See [Plug in a neural network](integrer-reseau-neurones.md).

### A network from elsewhere

For a network trained with another tool, you have to do the translation: rule out forbidden moves, put the probabilities back in the order of [`PossibleMoves`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.PossibleMoves), and give each actor a value. Here, `Predict` stands for the call to that tool.

```go
type External struct {
    // Predict returns one score per possible move of the game, and the value of
    // the position for the side to move, in [-1, 1].
    Predict func(features []float32) (scores []float64, value float64)
}

func (e *External) Evaluate(state decision.State) ([]float64, map[decision.ActorID]float64) {
    scores, value := e.Predict(state.(board.Tensorizable).Features())

    // Softmax over the permitted moves only. Subtracting the largest score avoids
    // an overflow in the exponential.
    moves := state.PossibleMoves()
    policy := make([]float64, len(moves))
    highest := math.Inf(-1)
    for i, next := range moves {
        policy[i] = scores[next.(board.ActionRecorder).LastAction()]
        highest = max(highest, policy[i])
    }
    sum := 0.0
    for i := range policy {
        policy[i] = math.Exp(policy[i] - highest)
        sum += policy[i]
    }
    for i := range policy {
        policy[i] /= sum
    }

    // Two actors, zero-sum: one's gain is the other's loss.
    return policy, map[decision.ActorID]float64{
        state.CurrentActor():  value,
        state.PreviousActor(): -value,
    }
}
```

## Using it with MCTS

```go
// Create the evaluator
eval := &MyEvaluator{...}

// Create the AlphaZero MCTS. 1.5 is cpuct, the curiosity of the search
m := mcts.NewAlphaMCTS(eval, 1.5)

// Play a move
bestState := m.RunMCTS(currentState, 800)
move := bestState.(board.ActionRecorder).LastAction()
```

## Scoring terminal states (optional)

By default, a terminal state is worth 1, 0 or -1 according to [`State.Evaluate()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.Evaluate). That is what a game needs. If "finished" does not mean "successful" (a wrong conclusion, a mediocre plan), also implement [`mcts.TerminalEvaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#TerminalEvaluator):

```go
func (e *MyEvaluator) EvaluateTerminal(state decision.State) map[decision.ActorID]float64 {
    if state.Evaluate() == decision.Stalemate {
        return nil // default value: 0
    }
    return map[decision.ActorID]float64{Player: e.score(state)} // in [-1, 1]
}
```

[`NewAlphaMCTS`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#NewAlphaMCTS) detects the method automatically. The result is kept per node, so an expensive call is not repeated at each visit. See `ExampleTerminalEvaluator` in `mcts/example_test.go`.

## Points to watch

### Evaluator errors

[`Evaluate`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#Evaluator.Evaluate) does not return an error. If the underlying call fails (network, LLM), return a neutral value (0). A value of -1 would mean "certain loss" and would abandon a branch that may be good.

### Order of the policy

`policy[i]` must correspond to `state.PossibleMoves()[i]`. If the network produces a vector over the whole action space (e.g. 9 squares for tic-tac-toe), it must be filtered and reordered to keep only the legal actions.

### Point of view of the values

The `values` map contains one value per actor. For a 2-actor zero-sum game, if the network returns a scalar `v` from the current actor's point of view, build: `{CurrentActor: v, PreviousActor: -v}`. For a 1-actor problem: `{Player: v}`. MCTS never flips the sign.

### Thread-safety

A search uses only one goroutine. But if you share an evaluator between several searches running at the same time, it must support several calls at once.

### Performance

`Evaluate` is called once per new situation: at most once per iteration, and never on a finished game. If the call is slow, as with a remote network or an LLM, it is what sets the duration of the search.

## Checking

Test the evaluator independently of MCTS:

```go
func TestMyEvaluator(t *testing.T) {
    eval := &MyEvaluator{...}
    state := tictactoe.NewTicTacToe()

    policy, values := eval.Evaluate(state)

    // Check the number of elements
    if len(policy) != len(state.PossibleMoves()) {
        t.Errorf("policy length mismatch")
    }

    // Check the normalization
    sum := 0.0
    for _, p := range policy {
        sum += p
    }
    if math.Abs(sum-1.0) > 1e-6 {
        t.Errorf("policy sum = %f, want 1.0", sum)
    }

    // Check the bounds of the values
    for actor, v := range values {
        if v < -1.0 || v > 1.0 {
            t.Errorf("value[%d] = %f, want [-1, 1]", actor, v)
        }
    }
}
```

Then test it with MCTS:

```go
func TestMyEvaluator_WithMCTS(t *testing.T) {
    eval := &MyEvaluator{...}
    m := mcts.NewAlphaMCTS(eval, 1.5)
    state := tictactoe.NewTicTacToe()

    result := m.RunMCTS(state, 100)
    if result == nil {
        t.Fatal("expected non-nil result")
    }
}
```
