// Le programme du chapitre 13 : le moteur écoute un instinct pour choisir où regarder,
// puis vérifie. On mesure ce que vaut l'instinct seul, et ce que la recherche y ajoute.
package main

import (
	"flag"
	"fmt"
	"math/rand"
	"slices"
	"sync"

	"github.com/owulveryck/alphazego/livre/chapitre09/decision"
	before "github.com/owulveryck/alphazego/livre/chapitre09/mcts"
	"github.com/owulveryck/alphazego/livre/chapitre09/tictactoe"
	"github.com/owulveryck/alphazego/livre/chapitre11/sharing"
	"github.com/owulveryck/alphazego/livre/chapitre13/mcts"
)

// Share montre le carnet du partage à une seule offre, sans instinct.
func Share(trials int) {
	root := mcts.Search(sharing.New(1), trials, Money{})
	fmt.Printf("Le partage, une seule offre, %d essais :\n A garde  essais  moyenne pour A\n", trials)
	for _, n := range root.Children() {
		fmt.Printf("%6d €  %6.0f  %14.2f\n", n.State.(sharing.Deal).OnTable(), n.Visits, n.Total/n.Visits)
	}
	fmt.Println("Choix :", root.Best().State)
}

// Notebook montre ce que devient l'instinct sur un plateau, quand les essais
// s'accumulent.
func Notebook(b tictactoe.Board, instinct Instinct, trials []int, seed int64) {
	fmt.Print("case        ")
	for _, cell := range b.Moves() {
		fmt.Printf("%6d", cell+1)
	}
	fmt.Print("\ninstinct    ")
	for _, p := range instinct(b) {
		fmt.Printf("%5.0f%%", 100*p)
	}
	fmt.Println()
	for _, n := range trials {
		fmt.Printf("%5d essais", n)
		root := mcts.Search(b, n, Player{instinct, rand.New(rand.NewSource(seed))})
		for _, child := range root.Children() {
			fmt.Printf("%6.0f", child.Visits)
		}
		fmt.Println()
	}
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

// Alone fait passer l'examen à l'instinct seul : il joue la case qu'il préfère, la
// première à égalité. Personne ne vérifie.
func Alone(exam []position, instinct Instinct) float64 {
	return grade(exam, func(b tictactoe.Board) decision.State {
		policy := instinct(b)
		return b.PossibleMoves()[slices.Index(policy, slices.Max(policy))]
	})
}

// Checked fait passer l'examen à l'instinct, vérifié par la recherche.
func Checked(exam []position, instinct Instinct, trials int, seed int64) float64 {
	player := Player{instinct, rand.New(rand.NewSource(seed))}
	return grade(exam, func(b tictactoe.Board) decision.State {
		return mcts.Search(b, trials, player).Best().State
	})
}

// Again refait 1 000 fois le même choix, avec d'autres tirages, et montre combien de
// fois sur 100 le moteur trouve un coup parfait, avec et sans l'habitude.
func Again(p position, trials []int, seed int64) {
	fmt.Print("Le même plateau, 1000 fois. Coups parfaits sur 100 :\n           ")
	for _, n := range trials {
		fmt.Printf("%6d", n)
	}
	fmt.Println(" essais")
	same := slices.Repeat([]position{p}, 1000)
	fmt.Print("habitude   ")
	for _, n := range trials {
		fmt.Printf("%6.0f", Checked(same, Habit, n, seed))
	}
	fmt.Print("\naucun      ")
	for _, n := range trials {
		fmt.Printf("%6.0f", Checked(same, None, n, seed))
	}
	fmt.Println()
}

// Before fait passer l'examen au moteur du chapitre 9, avec UCB1.
func Before(exam []position, trials int, seed int64) float64 {
	rng := rand.New(rand.NewSource(seed))
	return grade(exam, func(b tictactoe.Board) decision.State {
		return before.Search(b, trials, rng).Best().State
	})
}

// find retrouve un plateau dans l'examen, avec ses coups parfaits.
func find(exam []position, b tictactoe.Board) position {
	return exam[slices.IndexFunc(exam, func(p position) bool { return p.state.ID() == b.ID() })]
}

// grade retourne la part de coups parfaits, sur 100.
func grade(exam []position, play func(tictactoe.Board) decision.State) float64 {
	right := 0
	for _, p := range exam {
		if slices.Contains(p.best, play(p.state.(tictactoe.Board)).ID()) {
			right++
		}
	}
	return 100 * float64(right) / float64(len(exam))
}

// Report compare les instincts, seuls puis vérifiés. Les examens d'une ligne passent
// en même temps.
func Report(exam []position, trials []int, seed int64) {
	fmt.Printf("Examen du morpion, %d plateaux. Coups parfaits sur 100 :\n%-18s   seul", len(exam), "")
	for _, n := range trials {
		fmt.Printf("%7d", n)
	}
	fmt.Println(" essais")
	for _, line := range []struct {
		name     string
		instinct Instinct
	}{{"UCB1", nil}, {"sans instinct", None}, {"habitude", Habit}, {"habitude + gain", Alert}, {"à l'envers", Reverse}} {
		fmt.Printf("%-18s", line.name)
		if line.instinct == nil || line.name == "sans instinct" {
			fmt.Printf("%7s", "-")
		} else {
			fmt.Printf("%7.1f", Alone(exam, line.instinct))
		}
		grades := make([]float64, len(trials))
		var wg sync.WaitGroup
		for i, n := range trials {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if line.instinct == nil {
					grades[i] = Before(exam, n, seed)
				} else {
					grades[i] = Checked(exam, line.instinct, n, seed)
				}
			}()
		}
		wg.Wait()
		for _, g := range grades {
			fmt.Printf("%7.1f", g)
		}
		fmt.Println()
	}
}

func main() {
	seed := flag.Int64("seed", 1, "graine du hasard")
	flag.Parse()

	Share(10000)
	fmt.Println("\nLes croix tiennent les coins 1 et 9, les ronds le centre. Aux ronds :")
	trap := tictactoe.NewBoard().Play(0).Play(4).Play(8)
	Notebook(trap, Habit, []int{10, 30, 100, 1000}, *seed)
	fmt.Println()
	exam, _ := Exam(tictactoe.NewBoard())
	Again(find(exam, trap), []int{10, 30, 100, 300}, *seed)
	fmt.Println()
	Report(exam, []int{10, 30, 100, 300, 1000}, *seed)
}
