package mcts

import (
	"fmt"
	"math/rand"

	"github.com/owulveryck/alphazego/livre/chapitre09/decision"
	"github.com/owulveryck/alphazego/livre/chapitre09/tictactoe"
)

// center est un avis très simple sur le morpion : tenir le centre, c'est bien.
type center struct{}

func (center) Values(s decision.State) map[decision.ActorID]float64 {
	switch s.ID()[4] {
	case 'X':
		return map[decision.ActorID]float64{1: 0.9, 2: 0.1}
	case 'O':
		return map[decision.ActorID]float64{1: 0.1, 2: 0.9}
	}
	return map[decision.ActorID]float64{1: 0.5, 2: 0.5}
}

// Le moteur suit l'avis qu'on lui donne : il joue au centre.
func ExampleSearch() {
	root := Search(tictactoe.NewBoard(), 500, center{})
	fmt.Println(root.Best().State.ID(), "parmi", len(root.Children()), "coups")
	// Output:
	// ....X.... O1 parmi 9 coups
}

// Une partie finie : l'avis au hasard n'a plus rien à tirer au sort.
func ExampleRandom() {
	won := tictactoe.NewBoard().Play(0).Play(3).Play(1).Play(4).Play(2)
	random := Random{Rng: rand.New(rand.NewSource(1)), Actors: []decision.ActorID{1, 2}}
	fmt.Println(random.Values(won))
	// Output:
	// map[1:1]
}
