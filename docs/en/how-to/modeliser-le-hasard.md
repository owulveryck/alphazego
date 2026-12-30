# Model chance

A die, a breakdown, the answer of a person of whom you only know the habits: at those moments, no actor decides. This guide shows how to tell the search. For a complete example, follow [the tutorial on prices](../tutorials/quel-prix-proposer.md).

## Do you need chance, or an opponent?

The question to ask: **is the other side trying to make me lose?**

| The other side | How to represent it |
|---|---|
| Thinks, and chooses what suits them | One more actor. The search assumes that they play their best |
| Has habits that can be put into numbers | Chance, with probabilities |
| Is a die, the weather, a breakdown | Chance, with probabilities |

A seller treated as a perfect opponent would know everything about you and never make a mistake. A real seller has habits instead.

## 1. Separate the decision and chance

You need two kinds of situations: those where someone decides, and those where we wait for the draw. Example: roll a die one more time, or stop there. A 1 loses everything.

```go
const Player decision.ActorID = 1

type phase int

const (
	choosing phase = iota // the player decides
	rolling               // the die is in the air
	stopped               // the player has stopped
	rolled                // the die has landed
)

type Dice struct {
	points int
	phase  phase
}

func (d *Dice) CurrentActor() decision.ActorID {
	if d.phase == rolling {
		return decision.Nature // nobody decides
	}
	return Player
}

func (d *Dice) PreviousActor() decision.ActorID {
	if d.phase == rolled {
		return decision.Nature // the die led here
	}
	return Player
}
```

[`Evaluate`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.Evaluate) and [`ID`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.ID) are written as for any other problem.

## 2. Give the continuations and their probabilities

[`Probabilities`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#ChanceState.Probabilities) follows **the same order** as [`PossibleMoves`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.PossibleMoves), and adds up to 1. It returns `nil` when an actor decides.

```go
func (d *Dice) PossibleMoves() []decision.State {
	switch d.phase {
	case choosing:
		return []decision.State{
			&Dice{points: d.points, phase: stopped},
			&Dice{points: d.points, phase: rolling},
		}
	case rolling:
		return []decision.State{
			&Dice{points: 0, phase: rolled},            // a 1
			&Dice{points: d.points + 4, phase: rolled}, // from 2 to 6: 4 on average
		}
	}
	return nil // it is over
}

func (d *Dice) Probabilities() []float64 {
	if d.phase != rolling {
		return nil
	}
	return []float64{1.0 / 6, 5.0 / 6}
}
```

The five good faces are grouped into a single continuation. This is allowed as long as it does not change the decision, and it saves the search a lot of time.

`Dice` is now a [`decision.ChanceState`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#ChanceState). There is nothing to switch on: the search and self-play detect it.

## 3. Check

```go
func TestProbabilities(t *testing.T) {
	s := &Dice{points: 10, phase: rolling}
	p := decision.Chances(s)
	if len(p) != len(s.PossibleMoves()) {
		t.Fatalf("%d probabilities for %d continuations", len(p), len(s.PossibleMoves()))
	}
	sum := 0.0
	for _, x := range p {
		sum += x
	}
	if math.Abs(sum-1) > 1e-9 {
		t.Errorf("the sum is %v", sum)
	}
}
```

After a search, [`m.ExpandErrors()`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#MCTS.ExpandErrors) must be 0. Otherwise, a list of probabilities does not have the right length.

## Common mistakes

| Mistake | Consequence |
|---|---|
| Forgetting [`Nature`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#Nature) as the [`CurrentActor`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.CurrentActor) | The search believes that someone is choosing |
| Drawing at random in [`PossibleMoves`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.PossibleMoves) | The continuations change from one call to the next, and the results no longer make sense |
| Too many unlikely continuations | The trials are scattered: group what leads to the same decision |
| Believing that the probabilities are true | The search finds the best choice **for these probabilities**. If they are wrong, so is the advice ([measurement](../explanation/vendeur-inconnu.md)) |

## Learn more

- [Reference of `ChanceState`](../reference/interfaces-evaluator.md#chancestate-interface): what the search does at each step
- [Buying from a seller whose secret you don't know](../explanation/vendeur-inconnu.md): chance in MCTS
