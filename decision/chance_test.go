package decision_test

import (
	"fmt"
	"testing"

	"github.com/owulveryck/alphazego/decision"
)

// coin est une pièce truquée : pile trois fois sur quatre.
type coin struct{ side string }

func (c coin) CurrentActor() decision.ActorID  { return decision.Nature }
func (c coin) PreviousActor() decision.ActorID { return 1 }
func (c coin) ID() string                      { return c.side }
func (c coin) Evaluate() decision.ActorID {
	if c.side == "" {
		return decision.Undecided
	}
	return decision.Stalemate
}
func (c coin) PossibleMoves() []decision.State {
	return []decision.State{coin{"pile"}, coin{"face"}}
}
func (c coin) Probabilities() []float64 { return []float64{0.75, 0.25} }

// Une pièce truquée : personne ne choisit la suite, mais on connaît ses chances.
func ExampleChanceState() {
	var s decision.State = coin{}
	for i, p := range decision.Chances(s) {
		fmt.Printf("%s : %.0f %%\n", s.PossibleMoves()[i].ID(), 100*p)
	}

	// Un état où un acteur décide n'a pas de probabilités.
	fmt.Println(decision.Chances(&simpleState{}) == nil)
	// Output:
	// pile : 75 %
	// face : 25 %
	// true
}

func ExampleDraw() {
	chances := []float64{0.75, 0.25}
	fmt.Println(decision.Draw(chances, 0.10), decision.Draw(chances, 0.80))
	// Output: 0 1
}

func TestDraw_Bounds(t *testing.T) {
	for _, c := range []struct {
		probabilities []float64
		u             float64
		want          int
	}{
		{[]float64{0, 0.5, 0.5, 0}, 0, 1},           // jamais une probabilité nulle, même au début
		{[]float64{0, 0.5, 0.5, 0}, 0.5, 2},         // borne exclue
		{[]float64{0, 0.5, 0.5, 0}, 0.9999, 2},      // ni à la fin
		{[]float64{0.3, 0.3, 0.3999, 0}, 0.9999, 2}, // somme un peu inférieure à 1
	} {
		if got := decision.Draw(c.probabilities, c.u); got != c.want {
			t.Errorf("Draw(%v, %v) = %d, %d attendu", c.probabilities, c.u, got, c.want)
		}
	}
}
