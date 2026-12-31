package mcts

import (
	"fmt"
	"math/rand"

	"github.com/owulveryck/alphazego/livre/chapitre09/decision"
)

// stairs est un problème qui n'a rien d'un plateau : plusieurs personnes montent le
// même escalier de dix marches, une ou deux à la fois, chacune son tour. Celle qui
// arrive en haut gagne.
type stairs struct {
	step   int
	people decision.ActorID // combien elles sont
	who    decision.ActorID // celle dont c'est le tour, à partir de 1
}

func (s stairs) CurrentActor() decision.ActorID { return s.who }

func (s stairs) PreviousActor() decision.ActorID { return (s.who+s.people-2)%s.people + 1 }

func (s stairs) PossibleMoves() (moves []decision.State) {
	for up := 1; up <= 2 && s.step+up <= 10; up++ {
		moves = append(moves, stairs{s.step + up, s.people, s.who%s.people + 1})
	}
	return moves
}

func (s stairs) Evaluate() decision.ActorID {
	if s.step == 10 {
		return s.PreviousActor()
	}
	return decision.Undecided
}

func (s stairs) ID() string { return fmt.Sprint(s.step, s.who) }

// Le même moteur, avec une, deux ou trois personnes, à deux marches du haut. Seule,
// on arrive de toute façon. À deux ou à trois, il faut monter les deux marches, sinon
// la suivante gagne.
func ExampleSearch() {
	for people := range decision.ActorID(3) {
		start := stairs{step: 8, people: people + 1, who: people + 1}
		best := Search(start, 1000, rand.New(rand.NewSource(1))).Best()
		fmt.Printf("%d : marche %d, %.0f %% de points\n", people+1, best.State.(stairs).step, 100*best.Wins/best.Visits)
	}
	// Output:
	// 1 : marche 9, 100 % de points
	// 2 : marche 10, 100 % de points
	// 3 : marche 10, 100 % de points
}
