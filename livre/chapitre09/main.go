// Le programme du chapitre 9 : le moteur demande au problème qui vient d'agir, au
// lieu de le deviner. On le met à l'épreuve sur un morpion où chacun pose deux
// signes à la suite.
package main

import (
	"flag"
	"fmt"
	"math/rand"
	"slices"

	"github.com/owulveryck/alphazego/livre/chapitre09/decision"
	"github.com/owulveryck/alphazego/livre/chapitre09/mcts"
	"github.com/owulveryck/alphazego/livre/chapitre09/tictactoe"
)

// guess fait jouer le nouveau moteur comme l'ancien, celui du chapitre 8, sans le
// modifier : à la question « qui vient d'agir ? », ce problème répond toujours
// « l'autre ».
type guess struct{ decision.State }

func (g guess) PreviousActor() decision.ActorID { return 3 - g.CurrentActor() }

func (g guess) PossibleMoves() []decision.State {
	moves := g.State.PossibleMoves()
	for i := range moves {
		moves[i] = guess{moves[i]}
	}
	return moves
}

// position est une situation où l'on peut se tromper, et ses coups parfaits.
type position struct {
	state decision.State
	best  []string // les ID des situations où mène un coup parfait
}

// Exam est l'arbitre du chapitre 7, avec la règle du chapitre 2 : l'acteur 1 garde
// la plus grande note, l'acteur 2 la plus petite. Elle ne suppose rien sur l'ordre
// des tours. Il retourne aussi la note du départ, vue par l'acteur 1.
func Exam(start decision.State) (exam []position, value int) {
	known := map[string]int{}
	var solve func(s decision.State) int
	solve = func(s decision.State) int {
		if value, ok := known[s.ID()]; ok {
			return value
		}
		value, best := 0, []string(nil)
		switch s.Evaluate() {
		case 1:
			value = 1
		case 2:
			value = -1
		}
		moves := s.PossibleMoves()
		for i, next := range moves {
			note := solve(next)
			better := note > value
			if s.CurrentActor() == 2 {
				better = note < value
			}
			if i == 0 || better {
				value, best = note, nil
			}
			if note == value {
				best = append(best, next.ID())
			}
		}
		if len(best) < len(moves) {
			exam = append(exam, position{s, best})
		}
		known[s.ID()] = value
		return value
	}
	value = solve(start)
	return exam, value
}

// Grade fait passer l'examen au moteur : la part de ses coups qui sont parfaits.
func Grade(exam []position, trials int, guessing bool, rng *rand.Rand) float64 {
	right := 0
	for _, p := range exam {
		s := p.state
		if guessing {
			s = guess{s}
		}
		if slices.Contains(p.best, mcts.Search(s, trials, rng).Best().State.ID()) {
			right++
		}
	}
	return float64(right) / float64(len(exam))
}

// Report compare l'ancien moteur, qui devine, et le nouveau, qui demande. Chaque
// ligne s'affiche dès qu'elle est prête.
func Report(name string, start decision.State, trials []int, seed int64) {
	exam, _ := Exam(start)
	fmt.Printf("%s, examen de %d plateaux :\nessais  il devine  il demande\n", name, len(exam))
	for _, n := range trials {
		fmt.Printf("%6d", n)
		for _, guessing := range []bool{true, false} {
			fmt.Printf("  %9.1f", 100*Grade(exam, n, guessing, rand.New(rand.NewSource(seed))))
		}
		fmt.Println()
	}
}

func main() {
	seed := flag.Int64("seed", 1, "graine du hasard")
	flag.Parse()
	Report("Morpion habituel", tictactoe.NewBoard(), []int{10, 30, 100, 300}, *seed)
	fmt.Println()
	Report("Morpion à deux signes", tictactoe.NewDouble(), []int{10, 30, 100, 300, 1000}, *seed)
}
