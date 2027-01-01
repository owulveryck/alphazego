// Le programme du chapitre 11 : le moteur du chapitre 9 partage 1 000 € entre deux
// personnes. Il ne sait pas dire ce que vaut un accord, et cela se voit.
package main

import (
	"flag"
	"fmt"
	"math/rand"
	"slices"

	"github.com/owulveryck/alphazego/livre/chapitre09/decision"
	"github.com/owulveryck/alphazego/livre/chapitre09/mcts"
	"github.com/owulveryck/alphazego/livre/chapitre11/sharing"
)

// duel est une fausse bonne idée : déclarer gagnant celui qui obtient le plus.
type duel struct{ sharing.Deal }

func (d duel) PossibleMoves() []decision.State {
	moves := d.Deal.PossibleMoves()
	for i, next := range moves {
		moves[i] = duel{next.(sharing.Deal)}
	}
	return moves
}

func (d duel) Evaluate() decision.ActorID {
	if d.Deal.Evaluate() == decision.Undecided {
		return decision.Undecided
	}
	switch a, b := d.Gains(); {
	case a > b:
		return sharing.A
	case b > a:
		return sharing.B
	}
	return decision.Stalemate
}

// backwards donne les mêmes choix au moteur, dans l'ordre inverse.
type backwards struct{ sharing.Deal }

func (r backwards) PossibleMoves() []decision.State {
	moves := r.Deal.PossibleMoves()
	for i, next := range moves {
		moves[i] = backwards{next.(sharing.Deal)}
	}
	slices.Reverse(moves)
	return moves
}

// Trials montre la première page du carnet : les essais consacrés à chaque offre.
func Trials(start decision.State, trials int, rng *rand.Rand) {
	fmt.Println(" A garde  essais  part des points")
	for _, n := range mcts.Search(start, trials, rng).Children() {
		a := n.State.(interface{ OnTable() int }).OnTable()
		fmt.Printf("%6d €  %6.0f  %13.0f %%\n", a, n.Visits, 100*n.Wins/n.Visits)
	}
}

// Play laisse le moteur jouer les deux personnes, et raconte.
func Play(s decision.State, trials int, rng *rand.Rand) {
	for s.Evaluate() == decision.Undecided {
		s = mcts.Search(s, trials, rng).Best().State
		fmt.Println(" ", s)
	}
}

// Compare montre, pour chaque règle, le carnet du moteur et ce qu'il en fait.
func Compare(trials int, seed int64) {
	for _, test := range []struct {
		name  string
		start decision.State
	}{
		{"Un accord est un match nul", sharing.New(1)},
		{"Les mêmes offres, dans l'ordre inverse", backwards{sharing.New(1)}},
		{"Celui qui obtient le plus a gagné", duel{sharing.New(1)}},
	} {
		fmt.Printf("%s, une seule offre, %d essais :\n", test.name, trials)
		Trials(test.start, trials, rand.New(rand.NewSource(seed)))
		fmt.Println("Ce que cela donne :")
		Play(test.start, trials, rand.New(rand.NewSource(seed)))
		fmt.Println()
	}
}

func main() {
	trials := flag.Int("n", 10000, "nombre d'essais avant chaque choix")
	seed := flag.Int64("seed", 1, "graine du hasard")
	flag.Parse()
	Compare(*trials, *seed)
}
