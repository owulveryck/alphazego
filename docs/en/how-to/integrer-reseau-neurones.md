# Plug in a neural network

This guide shows how to connect a neural network to your problem, so that it guides the search. It assumes that your problem already implements [`decision.State`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State) ([how to do it](implementer-un-jeu.md)).

The network receives numbers and answers with numbers. So you have to translate in both directions: the situation on the way in, the moves on the way out.

## 1. Turn the situation into numbers

Implement [`board.Tensorizable`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board#Tensorizable):

```go
// Features describes the situation, from the point of view of the side to move.
func (g *MyGame) Features() []float32 {
	f := make([]float32, 2*N)
	for i, c := range g.cells {
		switch decision.ActorID(c) {
		case g.CurrentActor():
			f[i] = 1 // my pieces
		case g.PreviousActor():
			f[N+i] = 1 // the other side's
		}
	}
	return f
}

// FeatureShape gives the shape of these numbers: [planes, rows, columns].
func (g *MyGame) FeatureShape() [3]int { return [3]int{2, 1, N} }

// ActionSize is the total number of different moves, permitted or not.
func (g *MyGame) ActionSize() int { return N }
```

Three rules:

- **From the point of view of the side to move.** "My pieces" and "their pieces", rather than "X" and "O": the network learns only once what is useful to both.
- **Between 0 and 1, or between -1 and 1.** A price of 1,000 next to a square worth 1 would drown out everything else. Divide by the maximum.
- **Always the same length**, whatever the situation.

## 2. Number the moves

The network has one output per move. [`board.ActionRecorder`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board#ActionRecorder) says which one corresponds to each continuation:

```go
// LastAction returns the move that led here, from 0 to ActionSize()-1.
func (g *MyGame) LastAction() int { return g.lastAction }
```

The same move must keep the same number in every situation. Forbidden moves are ruled out automatically: their probability is zero.

## 3. Create the network

```go
rng := rand.New(rand.NewSource(1))
network, err := neural.New(len(start.Features()), []int{64}, start.ActionSize(), 1, rng)
if err != nil {
	log.Fatal(err)
}
net := selfplay.NewNet(network)
```

One layer of 64 neurons is enough for tic-tac-toe. For a richer problem, try `[]int{64, 64}`.

The **value** is what the network thinks of the situation, from -1 (lost) to 1 (won). How many are needed, and with which function?

| Your problem | Values | Function |
|---|---|---|
| A single actor | 1 | [`selfplay.NewNet`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#NewNet) |
| Two alternating actors, where one's gain is the other's loss | 1 | `selfplay.NewNet` |
| Any other case, such as a negotiation | One per actor | [`selfplay.NewActorNet(network, A, B)`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#NewActorNet) |

## 4. Use it in the search

```go
m := mcts.NewAlphaMCTS(net, 1.5)
best := m.RunMCTS(start, 200)
```

The number 1.5 is [`cpuct`](../reference/glossaire.md#cpuct), the curiosity of the search. It is the usual value.

The program works right away, but it plays badly: the weights are drawn at random. What remains is to [train it](entrainer-un-reseau.md).

## 5. Check

```go
func TestNetwork(t *testing.T) {
	policy, values := net.Evaluate(start)
	if len(policy) != len(start.PossibleMoves()) {
		t.Errorf("%d probabilities for %d moves", len(policy), len(start.PossibleMoves()))
	}
	if _, ok := values[start.CurrentActor()]; !ok {
		t.Error("the value of the side to move is missing")
	}
	seen := map[int]bool{}
	for _, next := range start.PossibleMoves() {
		action := next.(board.ActionRecorder).LastAction()
		if action < 0 || action >= start.ActionSize() || seen[action] {
			t.Errorf("move number %d is impossible, or duplicated", action)
		}
		seen[action] = true
	}
}
```

## Using a network made elsewhere

The [`neural`](https://pkg.go.dev/github.com/owulveryck/alphazego/neural) package is small and has no convolution. For a network trained with another tool, write your own [`mcts.Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#Evaluator): [Implement an Evaluator](implementer-evaluator.md#a-network-from-elsewhere).

## Learn more

- [From MCTS to AlphaZero](../explanation/de-mcts-a-alphazero.md): what the network changes in the search
- [A network and its gradients](../explanation/reseau-et-gradients.md): what happens inside
- [Reference of the interfaces](../reference/interfaces-evaluator.md)
