package mcts

import (
	"fmt"
	"math/rand"
	"testing"

	"github.com/owulveryck/alphazego/livre/chapitre09/decision"
	"github.com/owulveryck/alphazego/livre/chapitre09/tictactoe"
)

// La note d'un choix conseillé à 50 %, quand la page compte 100 essais. L'instinct
// pèse lourd au début, puis s'efface.
func Example_puct() {
	page := &Node{Visits: 100}
	for _, visits := range []float64{0, 4, 49} {
		n := &Node{Prior: 0.5, Visits: visits, Total: 0.6 * visits, parent: page}
		fmt.Printf("%2.0f essais : %.2f\n", visits, puct(n))
	}
	// Output:
	// 0 essais : 7.50
	//  4 essais : 2.10
	// 49 essais : 0.75
}

// stubborn conseille toujours le dernier coup, à 90 %, sans rien savoir du reste.
type stubborn struct{}

func (stubborn) Evaluate(s decision.State) ([]float64, map[decision.ActorID]float64) {
	n := len(s.PossibleMoves())
	policy := make([]float64, n)
	for i := range policy {
		policy[i] = 0.1 / float64(n-1)
	}
	if n > 0 {
		policy[n-1] = 0.9
	}
	return policy, map[decision.ActorID]float64{1: 0.5, 2: 0.5}
}

// Quand tout se vaut, le moteur suit l'instinct.
func ExampleSearch() {
	root := Search(tictactoe.NewBoard(), 100, stubborn{})
	for _, n := range root.Children() {
		fmt.Print(n.Visits, " ")
	}
	fmt.Println(root.Best().State.ID())
	// Output:
	// 0 0 0 0 0 0 0 0 99 ........X O1
}

// Une partie finie : il n'y a plus rien à tirer au sort.
func TestPlayout(t *testing.T) {
	won := tictactoe.NewBoard().Play(0).Play(3).Play(1).Play(4).Play(2)
	if v := Playout(won, []decision.ActorID{1, 2}, rand.New(rand.NewSource(1))); v[1] != 1 || v[2] != 0 {
		t.Error(v)
	}
}
