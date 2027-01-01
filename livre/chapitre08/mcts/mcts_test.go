package mcts

import (
	"fmt"
	"math/rand"

	"github.com/owulveryck/alphazego/livre/chapitre08/decision"
)

// stairs est un problème qui n'a rien d'un plateau : deux personnes montent un
// escalier de dix marches, une ou deux à la fois. Celle qui arrive en haut gagne.
type stairs struct {
	step int
	who  decision.ActorID
}

func (s stairs) CurrentActor() decision.ActorID { return s.who }

func (s stairs) PossibleMoves() (moves []decision.State) {
	for up := 1; up <= 2 && s.step+up <= 10; up++ {
		moves = append(moves, stairs{s.step + up, 3 - s.who})
	}
	return moves
}

func (s stairs) Evaluate() decision.ActorID {
	if s.step == 10 {
		return 3 - s.who
	}
	return decision.Undecided
}

func (s stairs) ID() string { return fmt.Sprint(s.step, s.who) }

// Le même moteur joue à un autre jeu, sans changement. Le bon coup est de monter
// d'une marche : il en reste neuf, et l'on peut toujours en laisser un multiple de
// trois à l'autre.
func ExampleSearch() {
	root := Search(stairs{who: 1}, 1000, rand.New(rand.NewSource(1)))
	fmt.Println("lignes du carnet :", len(root.Children()))
	fmt.Println("marche conseillée :", root.Best().State.(stairs).step)
	// Output:
	// lignes du carnet : 2
	// marche conseillée : 1
}
