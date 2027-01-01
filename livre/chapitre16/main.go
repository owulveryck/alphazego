// Le programme du chapitre 16 : un réseau apprend les pages du cahier, puis passe
// l'examen sur des plateaux dont le cahier n'a jamais entendu parler.
package main

import (
	"fmt"
	"math/rand"
	"slices"

	"github.com/owulveryck/alphazego/livre/chapitre09/decision"
	"github.com/owulveryck/alphazego/livre/chapitre09/tictactoe"
	"github.com/owulveryck/alphazego/livre/chapitre13/mcts"
	"github.com/owulveryck/alphazego/livre/chapitre14/selfplay"
	"github.com/owulveryck/alphazego/livre/chapitre15/evaluator"
	"github.com/owulveryck/alphazego/livre/chapitre15/neural"
)

const (
	neurons = 64  // les neurones de la première rangée
	batch   = 32  // les leçons montrées avant chaque correction
	rate    = 0.1 // la taille d'une correction
)

// Study montre toutes les leçons, dans un ordre tiré au sort, et corrige le réseau après
// chaque paquet de 32.
func Study(net *evaluator.Net, lessons []neural.Example, rng *rand.Rand) {
	lessons = slices.Clone(lessons)
	rng.Shuffle(len(lessons), func(i, j int) {
		lessons[i], lessons[j] = lessons[j], lessons[i]
	})
	for some := range slices.Chunk(lessons, batch) {
		net.Network.Learn(some, rate)
	}
}

// Cram montre chaque leçon plusieurs fois de suite, puis passe à la suivante et n'y
// revient jamais.
func Cram(net *evaluator.Net, lessons []neural.Example, times int) {
	for i := range lessons {
		for range times {
			net.Network.Learn(lessons[i:i+1], rate)
		}
	}
}

// Report fait passer l'examen à un joueur, un tas après l'autre.
func Report(name string, heaps [3][]selfplay.Position, play func(decision.State) decision.State) {
	fmt.Printf("%-24s", name)
	for _, heap := range heaps {
		fmt.Printf("  %9.1f", selfplay.Grade(heap, play))
	}
	fmt.Println()
}

// Show montre l'instinct d'un évaluateur, sur la feuille.
func Show(name string, eval mcts.Evaluator, b tictactoe.Board) {
	policy, _ := eval.Evaluate(b)
	fmt.Println(name)
	moves := b.Moves()
	for cell := range 9 {
		if i := slices.Index(moves, cell); i >= 0 {
			fmt.Printf("%4.0f%%", 100*policy[i])
		} else {
			fmt.Printf("%5s", b.ID()[cell:cell+1])
		}
		if cell%3 == 2 {
			fmt.Println()
		}
	}
}

func main() {
	start := tictactoe.NewBoard()
	table, rng := selfplay.NewTable(), rand.New(rand.NewSource(1))
	selfplay.Train(start, table, 1500, 200, 0.25, rng) // le cahier 1 du chapitre 14
	boards := Boards(start)
	lessons := Lessons(table, boards)
	heaps := Sort(selfplay.Exam(start), table, boards)

	fmt.Printf("Le cahier a %d pages. Le réseau les apprend.\n", len(lessons))
	fmt.Println("Coups parfaits sur 100, à l'examen :")
	fmt.Println("                          avec page  une autre face  nouveaux")
	fmt.Printf("plateaux                  %9d  %9d  %9d\n", len(heaps[0]), len(heaps[1]), len(heaps[2]))
	Report("le cahier", heaps, selfplay.Alone(table))
	net, passes := evaluator.New(neurons, rng), 0
	for _, n := range []int{0, 1, 10, 50, 200} {
		for ; passes < n; passes++ {
			Study(net, lessons, rng)
		}
		Report(fmt.Sprintf("le réseau, %3d passages", n), heaps, selfplay.Alone(net))
	}

	fmt.Println("\nAvec 30 essais de recherche :")
	Report("sans conseil", heaps, selfplay.Checked(selfplay.NewTable(), 30))
	Report("le cahier", heaps, selfplay.Checked(table, 30))
	Report("le réseau", heaps, selfplay.Checked(net, 30))

	fmt.Println("\nLes mêmes leçons, 200 fois chacune, mais l'une après l'autre :")
	crammed := evaluator.New(neurons, rng)
	Cram(crammed, lessons, 200)
	Report("le réseau bachoteur", heaps, selfplay.Alone(crammed))

	page := start.Play(2).Play(1).Play(3)   // croix en 3 et 4, rond en 2
	mirror := start.Play(0).Play(1).Play(5) // les mêmes, dans un miroir
	fmt.Println()
	Show("Le cahier, sur une page :", table, page)
	Show("Le cahier, sur la même, vue dans un miroir :", table, mirror)
	Show("Le réseau, sur la feuille dans le miroir :", net, mirror)
}
