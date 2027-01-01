// Le programme du chapitre 14 : le moteur joue contre lui-même, et recopie dans un
// cahier ce que la recherche a préféré et comment la partie a fini. À la partie
// suivante, c'est le cahier qui le conseille.
package main

import (
	"fmt"
	"math/rand"
	"sync"

	"github.com/owulveryck/alphazego/livre/chapitre09/decision"
	"github.com/owulveryck/alphazego/livre/chapitre09/tictactoe"
)

const (
	trials = 200  // les essais avant chaque coup, pendant l'apprentissage
	daring = 0.25 // la part de hasard mêlée au premier instinct
)

// Learners remplit un cahier par hasard, de 1 à n, avec le même nombre de parties. Ils
// apprennent en même temps.
func Learners(n, games int, daring float64) []*Table {
	tables := make([]*Table, n)
	var wg sync.WaitGroup
	for i := range tables {
		wg.Add(1)
		go func() {
			defer wg.Done()
			tables[i] = NewTable()
			Train(tictactoe.NewBoard(), tables[i], games, trials, daring, rand.New(rand.NewSource(int64(i+1))))
		}()
	}
	wg.Wait()
	return tables
}

// Beliefs montre ce que chaque cahier pense de la feuille vide.
func Beliefs(tables []*Table) {
	fmt.Println("hasard  pages  croix  ronds")
	for i, table := range tables {
		_, values := table.Evaluate(tictactoe.NewBoard())
		fmt.Printf("%6d  %5d   %.2f   %.2f\n", i+1, table.Len(), values[1], values[2])
	}
}

// Show montre la page du cahier sur un plateau.
func Show(table *Table, b tictactoe.Board) {
	policy, values := table.Evaluate(b)
	fmt.Print("case     ")
	for _, cell := range b.Moves() {
		fmt.Printf("%5d", cell+1)
	}
	fmt.Print("\ninstinct ")
	for _, part := range policy {
		fmt.Printf("%4.0f%%", 100*part)
	}
	fmt.Printf("\nvaleur    croix %.2f, ronds %.2f\n", values[1], values[2])
}

// Progress montre ce que sait un cahier, à mesure que les parties s'accumulent.
func Progress(games []int, seed int64) *Table {
	exam := Exam(tictactoe.NewBoard())
	fmt.Printf("L'examen : %d plateaux. Coups parfaits sur 100, sans recherche :\n", len(exam))
	fmt.Println("parties  pages  à l'examen  avec page  sans page  contre lui-même")
	table, rng, played := NewTable(), rand.New(rand.NewSource(seed)), 0
	for _, n := range games {
		Train(tictactoe.NewBoard(), table, n-played, trials, daring, rng)
		played = n
		var known, unknown []position
		for _, p := range exam {
			if table.Knows(p.state) {
				known = append(known, p)
			} else {
				unknown = append(unknown, p)
			}
		}
		fmt.Printf("%7d  %5d  %10d", n, table.Len(), len(known))
		if len(known) == 0 {
			fmt.Printf("  %9s", "-")
		} else {
			fmt.Printf("  %9.1f", Grade(known, Alone(table)))
		}
		names := map[decision.ActorID]string{1: "croix", 2: "ronds", decision.Stalemate: "nul"}
		end := Duel(Alone(table), Alone(table))
		fmt.Printf("  %9.1f  %15s\n", Grade(unknown, Alone(table)), names[end])
	}
	return table
}

// Duel joue une partie de morpion, et retourne son résultat.
func Duel(cross, circle func(decision.State) decision.State) decision.ActorID {
	var s decision.State = tictactoe.NewBoard()
	for s.Evaluate() == decision.Undecided {
		if s.CurrentActor() == 1 {
			s = cross(s)
		} else {
			s = circle(s)
		}
	}
	return s.Evaluate()
}

// Losses compte les défaites d'un joueur en 1 000 parties contre quelqu'un qui joue
// au hasard. Il a les croix une fois sur deux.
func Losses(play func(decision.State) decision.State, seed int64) int {
	rng := rand.New(rand.NewSource(seed))
	random := func(s decision.State) decision.State {
		moves := s.PossibleMoves()
		return moves[rng.Intn(len(moves))]
	}
	lost := 0
	for range 500 {
		if Duel(play, random) == 2 {
			lost++
		}
		if Duel(random, play) == 1 {
			lost++
		}
	}
	return lost
}

func main() {
	fmt.Println("Huit cahiers, 1 500 parties chacun, sans audace. Ce qu'ils pensent de la feuille vide :")
	timid := Learners(8, 1500, 0)
	Beliefs(timid)
	fmt.Println("\nLe cahier 3, quand les croix ont pris le coin 1 :")
	Show(timid[2], tictactoe.NewBoard().Play(0))

	fmt.Println("\nLes mêmes, avec un quart d'audace :")
	Beliefs(Learners(8, 1500, daring))

	fmt.Println("\nLe cahier 1, partie après partie.")
	table := Progress([]int{0, 10, 100, 500, 1500}, 1)
	fmt.Println("\nLe piège du chapitre 13, dans ce cahier :")
	Show(table, tictactoe.NewBoard().Play(0).Play(4).Play(8))

	fmt.Println("\nDéfaites en 1 000 parties contre le hasard :")
	blank := NewTable()
	fmt.Printf("cahier vide, seul         %4d\n", Losses(Alone(blank), 1))
	fmt.Printf("cahier rempli, seul       %4d\n", Losses(Alone(table), 1))
	fmt.Printf("cahier vide, 30 essais    %4d\n", Losses(Checked(blank, 30), 1))
	fmt.Printf("cahier rempli, 30 essais  %4d\n", Losses(Checked(table, 30), 1))
}
