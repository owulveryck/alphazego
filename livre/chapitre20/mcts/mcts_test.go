package mcts_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/owulveryck/alphazego/livre/chapitre09/decision"
	"github.com/owulveryck/alphazego/livre/chapitre20/mcts"
)

// bet est un pari : garder 40 €, ou lancer une pièce truquée qui rapporte 100 € une fois
// sur quatre.
type bet struct{ stage string }

func (b bet) CurrentActor() decision.ActorID {
	if b.stage == "pièce" {
		return 2
	}
	return 1
}

func (b bet) PreviousActor() decision.ActorID {
	if b.stage == "gagné" || b.stage == "perdu" {
		return 2
	}
	return 1
}

func (b bet) PossibleMoves() []decision.State {
	switch b.stage {
	case "":
		return []decision.State{bet{"garder"}, bet{"pièce"}}
	case "pièce":
		return []decision.State{bet{"gagné"}, bet{"perdu"}}
	}
	return nil
}

func (b bet) Probabilities() []float64 {
	if b.stage == "pièce" {
		return []float64{0.25, 0.75}
	}
	return nil
}

func (b bet) Evaluate() decision.ActorID {
	if len(b.PossibleMoves()) == 0 {
		return decision.Stalemate
	}
	return decision.Undecided
}

func (b bet) ID() string { return b.stage }

// money compte ce que rapporte le pari.
type money struct{}

func (money) Evaluate(s decision.State) ([]float64, map[decision.ActorID]float64) {
	return []float64{0.5, 0.5}, map[decision.ActorID]float64{1: map[string]float64{"garder": 0.4, "gagné": 1}[s.ID()]}
}

// La pièce vaut 25 € en moyenne : mieux vaut garder 40 €.
func ExampleSearch() {
	root := mcts.Search(bet{}, 1000, money{})
	fmt.Println(root.Best().State.ID())
	fmt.Printf("la pièce vaut %.2f\n", root.Children()[1].Gains[1])
	// Output:
	// garder
	// la pièce vaut 0.25
}

// Les suites tirées au sort reçoivent des essais selon leurs chances.
func TestChances(t *testing.T) {
	coin := mcts.Search(bet{"pièce"}, 1001, money{})
	if won := coin.Children()[0]; math.Abs(won.Visits-250) > 1 {
		t.Errorf("gagné : %v essais sur 1000", won.Visits)
	}
}
