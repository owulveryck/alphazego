package evaluator

import (
	"fmt"
	"math"
	"math/rand"
	"testing"

	"github.com/owulveryck/alphazego/livre/chapitre09/decision"
	"github.com/owulveryck/alphazego/livre/chapitre09/tictactoe"
	"github.com/owulveryck/alphazego/livre/chapitre14/selfplay"
	"github.com/owulveryck/alphazego/livre/chapitre15/neural"
)

// Les croix sont en 1, les ronds en 5. Aux croix : « moi », ce sont les croix.
func ExampleInputs() {
	x := Inputs(tictactoe.NewBoard().Play(0).Play(4))
	fmt.Println("à moi   ", x[:9])
	fmt.Println("à l'autre", x[9:18])
	fmt.Println("vide    ", x[18:])
	// Output:
	// à moi    [1 0 0 0 0 0 0 0 0]
	// à l'autre [0 0 0 0 1 0 0 0 0]
	// vide     [0 1 1 1 0 1 1 1 1]
}

// Le réseau répond au moteur dans la forme attendue, et finit par retenir une leçon.
func TestNet(t *testing.T) {
	net := New(64, rand.New(rand.NewSource(1)))
	b := tictactoe.NewBoard().Play(0).Play(4).Play(8)
	want := selfplay.Lesson{
		State:  b,
		Policy: []float64{0.25, 0, 0.25, 0.25, 0, 0.25},
		Values: map[decision.ActorID]float64{1: 0.6, 2: 0.4},
	}
	for range 2000 {
		net.Network.Learn([]neural.Lesson{Translate(want)}, 0.1)
	}
	policy, values := net.Evaluate(b)
	for i := range policy {
		if math.Abs(policy[i]-want.Policy[i]) > 0.01 {
			t.Errorf("instinct %.2f", policy)
		}
	}
	if math.Abs(values[1]-0.6) > 0.01 || math.Abs(values[1]+values[2]-1) > 1e-9 {
		t.Errorf("valeurs %v", values)
	}
}

// Une partie finie donne son résultat, sans demander au réseau.
func TestNet_finished(t *testing.T) {
	net := New(4, rand.New(rand.NewSource(1)))
	b := tictactoe.NewBoard().Play(0).Play(3).Play(1).Play(4).Play(2)
	if policy, values := net.Evaluate(b); policy != nil || values[1] != 1 || values[2] != 0 {
		t.Errorf("%v %v", policy, values)
	}
}
