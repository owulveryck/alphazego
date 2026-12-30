# The MCTS algorithm (Monte Carlo Tree Search)

## Intuition

Imagine you are choosing a restaurant in a city you don't know. You could:

1. **Exploit**: go back to the best restaurant you already know
2. **Explore**: try an unknown restaurant that might be better

MCTS solves exactly this dilemma, applied to the moves of a game. The algorithm gradually builds a **search tree** by balancing exploration and exploitation.

This tree is made of situations, called **nodes**. At the top, the **root** is the current position. Each possible move leads to a **child**. For example, after a first move in tic-tac-toe, the root has 8 children, one per free square, which in turn have 7 children each. The other technical words are in [The words of the project](../reference/glossaire.md).

## The four phases

An **iteration** is one trial: a sequence of moves imagined, then scored. Each one goes through four phases:

```
     Selection          Expansion        Simulation      Backpropagation
        │                  │                │                  │
        v                  v                v                  v
   ┌────●────┐        ┌────●────┐     ┌────●────┐        ┌────●────┐
   │  / | \  │        │  / | \  │     │  / | \  │        │  / | \  │
   │ ●  ●  ● │        │ ●  ●  ● │     │ ●  ●  ● │        │ ●  ●  ● │
   │    |    │        │    |    │     │    |    │        │    ↑    │
   │    ●    │        │    ●──► │     │    ●    │        │    ●    │
   │ (choose │        │ (add    │     │    |    │        │    ↑    │
   │  the    │        │  one    │     │    ●    │        │    ●    │
   │  path)  │        │  child) │     │    |    │        │ (pass   │
   │         │        │         │     │    ●    │        │  the    │
   │         │        │         │     │ (play   │        │  result │
   │         │        │         │     │  at     │        │  up)    │
   └─────────┘        └─────────┘     │  random)│        └─────────┘
                                      └─────────┘
```

### 1. Selection

Starting from the root, we go down the tree, choosing at each node the child with the best **UCB1** score (see [the formulas](../reference/formules.md)). We continue as long as the node is **fully expanded** (all its legal moves have already been tried) and **not terminal** (the game is not over).

UCB1 adds the average obtained and a bonus for what has been tried little. For example, after 100 trials, a move with a 40% success rate tried 10 times comes before a move at 60% tried 60 times: we know too little about it to rule it out.

In the code (`mcts/mcts.go`):

```go
node := root
for !node.isTerminal() && node.isFullyExpanded() {
    node = node.selectChildUCB()
}
```

### 2. Expansion

When we reach a node that is not fully expanded, we add **a single** child, for a move not yet explored.

In the code (`mcts/expand.go`):

```go
func (node *mctsNode) expand() *mctsNode {
    // Find the first move not yet expanded
    // Create a new child node
    // Add it to node.children
    return child
}
```

Why only one child at a time? To avoid wasting time exploring useless branches. We go deeper where it looks promising.

### 3. Simulation (Rollout)

From the newly created node, we play **random moves** until the end of the game. This is the Monte Carlo method, named after the casino: a value is estimated by random draws. For example, if we win 70 of these games out of 100, the position is probably good.

In the code (`mcts/simulate.go`):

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

The random rollout is the **main weakness** of pure MCTS. For tic-tac-toe (9 squares), rollouts are short and informative. For Go (361 intersections, games of 200+ moves), a random rollout is essentially noise. This is where neural networks come in (see [AlphaGo and neural networks](alphago-et-reseaux-de-neurones.md)).

### 4. Backpropagation (passing the result up)

The result of the simulation is **propagated up** the tree, from the simulated node to the root. Each node on the way updates:

- `visits += 1`
- `wins += 1` if the player who made the move leading to this node won
- `wins += 0.5` in case of a draw

**A critical subtlety**: at each node, [`CurrentActor()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.CurrentActor) is the actor **whose turn it is to act**, not the one who made the move. The actor who made the move leading to this node is [`PreviousActor()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.PreviousActor). The wins must be credited to the latter.

In the code (`mcts/backpropagate.go`):

```go
actorWhoMovedHere := n.state.PreviousActor()
if result == actorWhoMovedHere {
    n.wins += 1
} else if result == decision.Stalemate {
    n.wins += 0.5
}
```

## Why it converges

With enough iterations, MCTS ends up finding the best move, the **minimax** one: the move that leaves the opponent the least chance, assuming they always give their best answer. For example, in tic-tac-toe, two minimax players always draw. Here is why:

1. UCB1 guarantees that each branch is visited **infinitely often** (exploration)
2. But promising branches are visited **exponentially more** (exploitation)
3. The more a branch is explored, the more its trials focus on the good moves of both players: its average gets closer to the true value

In practice, perfect convergence is not needed: a few thousand iterations are enough for tic-tac-toe, a few million for Go.

## Complexity

- **Time**: O(iterations x rollout_depth) per move
- **Memory**: O(number of nodes in the tree) -- grows in proportion to the iterations
- **Key advantage**: MCTS is **anytime** -- it can be stopped at any moment and still give a reasonable answer. The more time it gets, the better the answer.

## Limits of pure MCTS

| Problem | Cause | AlphaGo's solution |
|---|---|---|
| Random rollouts = noise on large boards | Games too long, space too vast | A network says who will win, without playing on (**value**) |
| Uniform exploration of moves | All legal moves are treated equally | A network says which moves to try first (**policy**) |
| No learning between games | Each search starts from scratch | The network learns by playing against itself (**self-play**) |

## References

- Kocsis & Szepesvari, "Bandit based Monte-Carlo Planning", ECML 2006 -- Introduction of UCT (UCB1 applied to trees)
- Coulom, "Efficient Selectivity and Backup Operators in Monte-Carlo Tree Search", CG 2006 -- First application of MCTS to Go
- Browne et al., "A Survey of Monte Carlo Tree Search Methods", IEEE 2012 -- The reference survey
