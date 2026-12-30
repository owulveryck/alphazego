# From pure MCTS to AlphaZero

[MCTS](mcts.md) explores sequences of moves at random. AlphaZero adds an **instinct** to it: a neural network that says at a glance which moves look good and who will probably win. This page shows what changes in the code.

Four words come up everywhere:

| Word | What it is | For example |
|---|---|---|
| [**Policy**](../reference/glossaire.md#policy) | The network's opinion on the moves: a chance for each one | 92% for the center, 2% for a corner |
| [**Prior**](../reference/glossaire.md#prior) | The chance a move receives this way, before any search | The center starts with 0.92 |
| [**Value**](../reference/glossaire.md#value) | The network's opinion on the position, from -1 (lost) to 1 (won) | 0 at the start of a tic-tac-toe game |
| [**Rollout**](../reference/glossaire.md#rollout) | A game finished at random, which AlphaZero does without | |

## Overview of the changes

| Phase | Pure MCTS ([`NewMCTS`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#NewMCTS)) | AlphaZero ([`NewAlphaMCTS`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#NewAlphaMCTS)) |
|---|---|---|
| **Selection** | UCB1 | PUCT (with the prior from the policy network) |
| **Expansion** | Adds 1 child, no prior | Evaluates the node with the NN, stores the priors |
| **Simulation** | Random rollout to a terminal state | **Removed** -- the NN's value replaces the rollout |
| **Backpropagation** | Propagates the result (win/loss/draw) | Propagates the **values** per actor (map[ActorID]float64) |

## Change 1: PUCT replaces UCB1

### Current UCB1

Selection in the tree uses UCB1 (see [the formulas](../reference/formules.md)):

```
UCB1(s, a) = Q(s, a) + C × √(ln N(parent) / N(s, a))
```

The exploration term `√(ln N(parent) / N(s, a))` treats **all moves equally**: a brilliant move and an absurd one are explored with the same initial priority.

Current code (`mcts/ucb1.go`):

```go
avgReward := n.wins / float64(n.visits)
ucbValue := avgReward + C*math.Sqrt(math.Log(float64(n.parent.visits))/float64(n.visits))
```

### PUCT in AlphaZero

In words: the average obtained, plus a bonus. The bonus is large for a move the network recommends, and shrinks with each trial. A [worked example](../reference/formules.md#puct-polynomial-upper-confidence-trees) shows it.

PUCT (Polynomial Upper Confidence Trees, a variant from Rosin 2011, adapted by Silver et al. 2017) replaces the exploration term with a term **biased by the policy network**:

```
PUCT(s, a) = Q(s, a) + C_puct × P(s, a) × √N(parent) / (1 + N(s, a))
                                  ↑
                          prior from the policy network
```

Key differences:

1. **`P(s, a)`**: the prior probability of move `a` according to the policy network. A move the network finds promising is explored first.
2. **`√N(parent)` instead of `√(ln N(parent))`**: faster growth, more aggressive exploration.
3. **`C_puct`**: the curiosity setting, `cpuct` in the code. When it is small, the search insists on what works. When it is large, it follows the network's advice more, even for moves tried little. The usual value is 1.5.
4. **`1 + N(s, a)` in the denominator**: the `+1` ensures a finite score even for unvisited nodes (instead of +inf in UCB1). The initial score of an unvisited node is `C_puct × P(s, a) × √N(parent)`, proportional to its prior.

**Consequence**: nodes are no longer explored in an arbitrary order. The network gives an "intuition" that focuses the search on relevant moves. In Go, there are about 250 possible moves each turn: the search seriously looks at only a few dozen of them.

### Unvisited nodes

With UCB1, an unvisited node has an **infinite** score, forcing the algorithm to try each move at least once.

With PUCT, an unvisited node has a score **proportional to its prior**. A move with a prior of 0.01 may never be explored if other moves with priors of 0.3 keep looking promising. The network thus rules out entire branches, without anyone having decided it.

## Change 2: Expansion guided by the network

### Current expansion

Without an evaluator, `mcts/expand.go` adds a child about which nothing is known:

```go
child := &mctsNode{
    state:    move,
    parent:   node,
    children: []*mctsNode{},
}
```

The node starts with `wins = 0`, `visits = 0`, and will be selected only thanks to the infinite UCB1 score.

### AlphaZero expansion

When the search reaches a new situation, at the end of a branch, the neural network is called **only once** to get the priors and the values per actor:

```
(policy, values) = NeuralNetwork(state)
```

Then **all the children** are created, each with its prior:

```go
policy, values := evaluator.Evaluate(node.state)
possibleMoves := node.state.PossibleMoves()

for i, move := range possibleMoves {
    child := &mctsNode{
        state: move,
        parent: node,
        prior: policy[i],  // ← new field
    }
    node.children = append(node.children, child)
}
```

Then `values` is backpropagated directly (no rollout).

**Why create all the children at once?** Because the network is called only once per expansion and returns the priors for **all** the moves. There is no reason to add them one by one.

## Change 3: No more rollout

### Without a network

`mcts/simulate.go` plays random moves until the end:

```go
func (node *mctsNode) simulate() decision.ActorID {
    currentState := node.state
    for currentState.Evaluate() == decision.Undecided {
        possibleMoves := currentState.PossibleMoves()
        currentState = possibleMoves[rand.Intn(len(possibleMoves))]
    }
    return currentState.Evaluate()
}
```

For tic-tac-toe (max depth 9), this is fast and reasonably informative. For Go, a random rollout of 200 moves gives almost no useful information.

### Replaced by the value network

In AlphaZero, `simulate()` disappears entirely. The value `v` returned by the network during expansion is used directly for backpropagation:

```go
// Before (pure MCTS):
result := nodeToSimulate.simulate()       // random rollout → decision.ActorID
nodeToSimulate.backpropagate(result)

// After (AlphaZero):
// The network already returned 'values' during expansion
nodeToSimulate.backpropagateValue(values)  // map[ActorID]float64
```

**Note on the original AlphaGo** (2016): it used a **mix** of the two:

```
v_final = λ × v_network + (1 - λ) × v_rollout
```

with `λ = 0.5`. AlphaGo Zero (2017) showed that the rollout adds nothing when the network is good enough, and removed it.

## Change 4: Backpropagating continuous values

### Without a network

Pure MCTS propagates a simple result ([`decision.ActorID`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#ActorID): the winner, or [`Stalemate`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#Stalemate)):

```go
func (n *mctsNode) backpropagate(result decision.ActorID) {
    for n := node; n != nil; n = n.parent {
        n.visits++
        actorWhoMovedHere := n.state.PreviousActor()
        if result == actorWhoMovedHere {
            n.wins += 1
        } else if result == decision.Stalemate {
            n.wins += 0.5
        }
    }
}
```

### AlphaZero backpropagation

The [`Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#Evaluator) returns a **map of values per actor** (`map[ActorID]float64`). Each node directly picks the value of the actor who made the move leading to this node:

```go
func (node *mctsNode) backpropagateValue(values map[decision.ActorID]float64) {
    for n := node; n != nil; n = n.parent {
        n.visits++
        n.wins += values[n.state.PreviousActor()]
    }
}
```

This approach works for any number of actors (1, 2, N), even if one side's gain is not the other's loss, as in [negotiation](negociation.md). `Q(child) = wins/visits` is the value from the point of view of the actor who made the move leading to this node, which is what PUCT needs in order to select the moves that favor the actor who is choosing.

For terminal nodes (when the network is not called), `backpropagateTerminal()` computes the value on the fly for each actor:

```go
func (node *mctsNode) backpropagateTerminal() {
    result := node.outcome() // Evaluate(), or Stalemate if no move is possible
    for n := node; n != nil; n = n.parent {
        n.visits++
        actor := n.state.PreviousActor()
        if result == actor {
            n.wins += 1.0
        } else if result != decision.Stalemate {
            n.wins += -1.0
        }
    }
}
```

This rule assumes that the outcome is binary. For problems where a state can be finished without being successful (LLM reasoning, strategy), the evaluator can implement [`mcts.TerminalEvaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#TerminalEvaluator): its score in [-1, 1] then replaces the value computed above.

## Summary: one AlphaZero iteration

```
1. SELECTION
   node = root
   while node.is_fully_expanded() and not node.is_terminal():
       node = argmax(child: Q(child) + C × P(child) × √N(parent) / (1 + N(child)))
                                         └── PUCT instead of UCB1

2. EXPANSION + EVALUATION (merged, a single network call)
   if not node.is_terminal():
       policy, values = neural_network(node.state)    ← single network call
       for each legal move:
           create child with prior = policy[move]      ← expandAll(policy)

3. NO SIMULATION
   (the network's values replace the rollout)

4. BACKPROPAGATION
   n = node
   while n != nil:
       n.visits += 1
       n.wins += values[n.state.PreviousActor()]       ← lookup by actor
       n = n.parent
```

## Cost of a network call vs a rollout

A call to the neural network is **much more expensive** than a random rollout (milliseconds vs microseconds). But:

1. The network is called **once per expansion**, not once per iteration
2. Its prediction is **much more informative** than a random rollout
3. On a graphics card (GPU), many positions can be evaluated at the same time, in batches

AlphaGo Zero used ~1,600 MCTS iterations per move, with a network evaluated on 4 TPUs, Google processors made for this computation. The information/computation ratio is largely in the network's favor.

## References

- Rosin, "Multi-armed bandits with episode context", Annals of Mathematics and AI 61, 2011 -- The original PUCT
- Silver et al., "Mastering the game of Go without human knowledge", Nature 550, 2017 -- PUCT applied in AlphaGo Zero
- See also [the formulas](../reference/formules.md) for the mathematical derivations
