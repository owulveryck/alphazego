# Tutorial: what price should you offer?

An item is listed at €100. You are allowed three offers. Which one should you make first?

In this tutorial, you build a program that answers this question. There is no thinking opponent, as in tic-tac-toe, but a seller of whom we only know the habits. So their answers are **drawn at random**.

The habits come from real negotiations: they are the shares of eBay sellers who immediately accept a first offer, [measured on 28 million negotiations](../explanation/vraies-negociations.md).

## Prerequisites

Having followed [Tic-tac-toe step by step](morpion-pas-a-pas.md), or knowing the [`decision.State`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State) interface. In an empty folder:

```bash
mkdir price && cd price
go mod init price
go get github.com/owulveryck/alphazego
```

All the code goes into `main.go`. The command `goimports -w main.go` adds the missing imports.

## Step 1: describe the negotiation

The buyer makes an offer, the seller accepts or refuses. After a refusal, the buyer offers more, if any offers are left.

```go
package main

import (
	"fmt"

	"github.com/owulveryck/alphazego/decision"
	"github.com/owulveryck/alphazego/mcts"
	"github.com/owulveryck/alphazego/selfplay"
)

const Buyer decision.ActorID = 1

// The possible offers, as a percentage of the listed price, and the share of the
// sellers who accept each one.
var (
	offers = []int{50, 55, 60, 65, 70, 75, 80, 85, 90}
	accept = []float64{0.20, 0.20, 0.27, 0.33, 0.36, 0.44, 0.50, 0.54, 0.58}
)

// Deal is a negotiation in progress.
type Deal struct {
	left     int    // offers still allowed
	last     int    // position of the last offer in offers, -1 at first
	waiting  bool   // the seller must answer
	accepted bool   // they said yes
	history  string // everything that has happened
}
```

## Step 2: who decides?

This is the difference with tic-tac-toe. When the buyer is waiting for an answer, nobody decides: the current actor is [`decision.Nature`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#Nature), chance.

```go
func (d *Deal) CurrentActor() decision.ActorID {
	if d.waiting {
		return decision.Nature
	}
	return Buyer
}

// PreviousActor returns the one who led to this situation.
func (d *Deal) PreviousActor() decision.ActorID {
	if d.waiting || d.last < 0 {
		return Buyer
	}
	return decision.Nature
}

// Evaluate: the negotiation is over if the seller accepts, or if no offer
// is left.
func (d *Deal) Evaluate() decision.ActorID {
	switch {
	case d.accepted:
		return Buyer
	case !d.waiting && d.left == 0:
		return decision.Stalemate
	}
	return decision.Undecided
}

func (d *Deal) ID() string { return d.history }
```

## Step 3: the possible continuations

An offer leads to a wait. A wait leads to a yes or a no. As in tic-tac-toe, each continuation is a new value: we never change `d`.

```go
func (d *Deal) PossibleMoves() []decision.State {
	if d.Evaluate() != decision.Undecided {
		return nil
	}
	if d.waiting {
		return []decision.State{
			&Deal{left: d.left, last: d.last, accepted: true, history: d.history + " yes"},
			&Deal{left: d.left, last: d.last, history: d.history + " no"},
		}
	}
	var moves []decision.State
	for i := d.last + 1; i < len(offers); i++ { // always more than the time before
		moves = append(moves, &Deal{
			left: d.left - 1, last: i, waiting: true,
			history: fmt.Sprintf("%s %d", d.history, offers[i]),
		})
	}
	return moves
}

// Probabilities gives the chances of a yes, then of a no: the same order as
// PossibleMoves. It returns nil when the buyer is the one to decide.
func (d *Deal) Probabilities() []float64 {
	if !d.waiting {
		return nil
	}
	return []float64{accept[d.last], 1 - accept[d.last]}
}
```

With [`Probabilities`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#ChanceState.Probabilities), `Deal` is a [`decision.ChanceState`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#ChanceState). The search notices it on its own.

## Step 4: what an agreement is worth

In tic-tac-toe, winning is worth 1. Here, paying €90 instead of €100 is not as good as paying €60. So the end must be scored: an agreement is worth what is saved, and a failure is worth 0.

```go
// Savings scores the end of the negotiation. Uniform says that all offers are
// equal at first: the program has no preconceived idea.
type Savings struct{ selfplay.Uniform }

func (Savings) EvaluateTerminal(s decision.State) map[decision.ActorID]float64 {
	d := s.(*Deal)
	if !d.accepted {
		return nil // no agreement: 0
	}
	return map[decision.ActorID]float64{Buyer: 1 - float64(offers[d.last])/100}
}
```

## Step 5: ask for advice

The program looks for the best offer, we assume that the seller refuses, and we start again.

```go
func main() {
	for left := 1; left <= 3; left++ {
		var s decision.State = &Deal{left: left, last: -1}
		search := mcts.NewAlphaMCTS(Savings{}, 1.5, mcts.WithBestMoveBackup())
		for s.Evaluate() == decision.Undecided {
			s = search.RunMCTS(s, 20000) // the best offer
			s = s.PossibleMoves()[1]     // the seller refuses it
		}
		fmt.Printf("%d offer(s):%s\n", left, s.ID())
	}
}
```

```bash
go run .
```

```
1 offer(s): 65 no
2 offer(s): 50 no 65 no
3 offer(s): 50 no 60 no 65 no
```

With a single offer, it recommends €65. With three, it starts at €50, then goes up. **The more tries you have ahead of you, the lower you can start.**

Two settings appear in [`NewAlphaMCTS`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#NewAlphaMCTS):

- **1.5** is [`cpuct`](../reference/glossaire.md#cpuct), the curiosity of the search: the larger it is, the more the search tries offers we know little about.
- **[`WithBestMoveBackup`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#WithBestMoveBackup)** says that a situation is worth the best of the possible offers, and not their average. For example, if the offers bring €5, €8 and €11, the situation is worth €11, since the last one will be chosen. It is the right choice here, because the scores are exact.

## Step 6: check by hand

With a single offer, the average saving is the chance of an agreement multiplied by what is gained:

| Offer | Chance of agreement | Saving if agreed | Average saving |
|---|---|---|---|
| €50 | 20% | €50 | €10.00 |
| €60 | 27% | €40 | €10.80 |
| **€65** | **33%** | **€35** | **€11.55** |
| €70 | 36% | €30 | €10.80 |
| €80 | 50% | €20 | €10.00 |

The program found the right line. With three offers, the same calculation gives €25.39 for 50, 60, then €65, the best of all possible plans.

## What this model leaves out

It assumes that after a refusal, the seller reacts to the next offer as to a first one. In reality, a seller who has just refused €50 no longer has the same chances of accepting €60. They can also answer with another price, or not answer at all.

This tutorial shows how to **state** the problem. Its offers are not buying advice.

## To continue

- [Model chance](../how-to/modeliser-le-hasard.md): the rules to follow, and the common mistakes
- [Prepare a purchase](../how-to/preparer-un-achat.md): the complete program, with counter-offers and a seller who can take offense
- [A network that answers like a real seller](../explanation/vendeur-appris.md): replacing the table with what a network learned from 33 million answers
