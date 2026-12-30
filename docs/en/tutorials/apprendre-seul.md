# Tutorial: a network learns tic-tac-toe on its own

In this tutorial, a neural network starts from scratch. Nobody shows it a good game: it plays against itself. At first, it loses 740 games out of 1,000 against a player who plays at random. About ten seconds later, it no longer loses any.

This is AlphaZero's method, on a game small enough for a laptop.

## Prerequisites

Go 1.26 or later, and an empty folder:

```bash
mkdir learn && cd learn
go mod init learn
go get github.com/owulveryck/alphazego
```

All the code goes into a single file, `main.go`. At each step, there is code to add: the functions above `main`, the rest at the end of `main`. The command `goimports -w main.go` adds the missing imports.

## Step 1: a network that knows nothing

X has just taken a corner. O must answer in the center: anywhere else, X can force a win. Let's ask the network what it thinks.

```go
package main

import (
	"fmt"
	"log"
	"math/rand"

	"github.com/owulveryck/alphazego/decision"
	"github.com/owulveryck/alphazego/decision/board"
	"github.com/owulveryck/alphazego/decision/board/samples/tictactoe"
	"github.com/owulveryck/alphazego/mcts"
	"github.com/owulveryck/alphazego/neural"
	"github.com/owulveryck/alphazego/selfplay"
)

// show prints the chance that the evaluator gives to each square.
func show(eval mcts.Evaluator, state decision.State) {
	policy, _ := eval.Evaluate(state)
	var cells [9]string
	for i := range cells {
		cells[i] = "  X "
	}
	for i, next := range state.PossibleMoves() {
		cells[next.(board.ActionRecorder).LastAction()] = fmt.Sprintf("%2.0f %%", 100*policy[i])
	}
	for row := 0; row < 9; row += 3 {
		fmt.Println(cells[row], cells[row+1], cells[row+2])
	}
	fmt.Println()
}

func main() {
	rng := rand.New(rand.NewSource(1))

	// 27 inputs, 64 neurons, 9 possible moves, 1 value
	network, err := neural.New(27, []int{64}, 9, 1, rng)
	if err != nil {
		log.Fatal(err)
	}
	net := selfplay.NewNet(network)

	corner := tictactoe.NewTicTacToe()
	if err := corner.Play(0); err != nil { // X takes a corner
		log.Fatal(err)
	}
	show(net, corner)
}
```

```bash
go run .
```

```
  X  16 % 10 %
11 % 11 % 15 %
11 % 15 % 11 %
```

(Your numbers may differ a little depending on the computer.)

The center has an 11% chance, no more and no less than the other squares. That is normal: the weights of the network were drawn at random.

## Step 2: measure its level

To know whether the network improves, we need an opponent that does not change. Let's take the simplest one: a player who plays at random. The network plays O, so it goes second.

Add above `main`:

```go
// player chooses a move.
type player func(decision.State) decision.State

// atRandom plays any permitted move.
func atRandom(rng *rand.Rand) player {
	return func(s decision.State) decision.State {
		moves := s.PossibleMoves()
		return moves[rng.Intn(len(moves))]
	}
}

// instinct plays the network's favorite move, without thinking.
func instinct(eval mcts.Evaluator) player {
	return func(s decision.State) decision.State {
		policy, _ := eval.Evaluate(s)
		best := 0
		for i := range policy {
			if policy[i] > policy[best] {
				best = i
			}
		}
		return s.PossibleMoves()[best]
	}
}

// losses counts O's losses over 1,000 games.
func losses(x, o player) int {
	lost := 0
	for range 1000 {
		var s decision.State = tictactoe.NewTicTacToe()
		for s.Evaluate() == decision.Undecided {
			if s.CurrentActor() == tictactoe.Cross {
				s = x(s)
			} else {
				s = o(s)
			}
		}
		if s.Evaluate() == tictactoe.Cross {
			lost++
		}
	}
	return lost
}
```

And at the end of `main`:

```go
opponent := atRandom(rand.New(rand.NewSource(2)))
fmt.Println("losses:", losses(opponent, instinct(net)))
```

```
losses: 740
```

740 losses out of 1,000, against an opponent who does not think.

## Step 3: have it play against itself

At the end of `main`:

```go
learner, err := selfplay.NewMemory(net, selfplay.DefaultMemoryConfig(), rng)
if err != nil {
	log.Fatal(err)
}
trainer, err := selfplay.NewTrainer(learner, selfplay.DefaultConfig(), rng)
if err != nil {
	log.Fatal(err)
}
openings := selfplay.RandomOpenings(tictactoe.NewTicTacToe(), 7)
for played := 500; played <= 2000; played += 500 {
	if err := trainer.TrainFrom(openings, 500); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("after %4d games, losses: %d\n", played, losses(opponent, instinct(net)))
}
```

```
after  500 games, losses: 20
after 1000 games, losses: 4
after 1500 games, losses: 0
after 2000 games, losses: 0
```

This is **self-play**. Three objects do the work:

- **[`Trainer`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Trainer)** plays the games. Before each move, it explores 200 possible continuations, guided by the network. The search plays better than the network alone: so it acts as its teacher.
- **[`Memory`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Memory)** keeps the last 5,000 situations. The network revises varied games, not only the last one.
- **[`RandomOpenings`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#RandomOpenings)** starts each game with a few random moves, from 0 to 7. The network thus discovers situations that good players avoid.

## Step 4: look at what it has understood

At the end of `main`:

```go
show(net, corner)
```

```
  X   1 %  2 %
 3 % 87 %  1 %
 2 %  1 %  2 %
```

The network now plays in the center, with 87% confidence. Nobody told it that this was the right answer.

## Step 5: let it think

The network gives an instinct. The search can use it to explore a few continuations before playing. At the end of `main`:

```go
search := mcts.NewAlphaMCTS(net, 1.5).Search(corner, 30)
for i, next := range search.Moves {
	fmt.Printf("square %d: %2.0f trials\n", next.(board.ActionRecorder).LastAction(), search.Visits[i])
}
```

```
square 1:  0 trials
square 2:  0 trials
square 3:  1 trials
square 4: 28 trials
square 5:  0 trials
square 6:  0 trials
square 7:  0 trials
square 8:  0 trials
```

The number 1.5 is called [`cpuct`](../reference/glossaire.md#cpuct): it is the curiosity of the search. The larger it is, the more the search tries moves we know little about.

Out of 30 trials, 28 go to the center, square 4. The search wastes almost no time elsewhere: that is the whole point of the instinct.

## What you have built

- A network that suggests a move
- A search that checks and corrects this suggestion
- A loop where the search teaches the network, game after game

This program contains no tic-tac-toe strategy: only the rules, in [`tictactoe`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board/samples/tictactoe).

## To continue

- [The words of the project](../reference/glossaire.md): policy, prior, gradient, each with an example
- [Train a network on your problem](../how-to/entrainer-un-reseau.md)
- [Save a network and load it back](../how-to/enregistrer-un-reseau.md), so that you don't have to relearn everything each time
- [Self-play](../explanation/auto-jeu.md): why it works, and what happens without the memory or without the varied starts
