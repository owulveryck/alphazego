package main

import (
	"fmt"
	"math/rand"
	"testing"

	"github.com/owulveryck/alphazego/livre/chapitre09/tictactoe"
	"github.com/owulveryck/alphazego/livre/chapitre14/selfplay"
	"github.com/owulveryck/alphazego/livre/chapitre15/evaluator"
)

// Un plateau et son image dans un miroir ont le même nom de famille.
func ExampleFamily() {
	page := tictactoe.NewBoard().Play(2).Play(1).Play(3)
	mirror := tictactoe.NewBoard().Play(0).Play(1).Play(5)
	other := tictactoe.NewBoard().Play(0).Play(1).Play(4)
	fmt.Println(Family(page) == Family(mirror), Family(page) == Family(other))
	// Output: true false
}

// Le morpion a 4 520 plateaux où l'on peut encore jouer, et 627 familles.
func ExampleBoards() {
	families := map[string]bool{}
	boards := Boards(tictactoe.NewBoard())
	for _, s := range boards {
		families[Family(s)] = true
	}
	fmt.Println(len(boards), "plateaux,", len(families), "familles")
	// Output: 4520 plateaux, 627 familles
}

// Chaque page devient une leçon, et chaque plateau de l'examen va dans un seul tas.
func TestSort(t *testing.T) {
	start, table := tictactoe.NewBoard(), selfplay.NewTable()
	selfplay.Train(start, table, 50, 50, 0.25, rand.New(rand.NewSource(1)))
	boards := Boards(start)
	if lessons := Lessons(table, boards); len(lessons) != table.Len() {
		t.Errorf("%d leçons pour %d pages", len(lessons), table.Len())
	}
	heaps := Sort(selfplay.Exam(start), table, boards)
	if n := len(heaps[0]) + len(heaps[1]) + len(heaps[2]); n != 3191 {
		t.Errorf("%d plateaux à l'examen", n)
	}
	for _, p := range heaps[0] {
		if !table.Knows(p.State) {
			t.Errorf("%s n'a pas de page", p.State.ID())
		}
	}
}

// Une case prise montre son signe.
func ExampleShow() {
	Show("Un cahier vide :", selfplay.NewTable(), tictactoe.NewBoard().Play(0).Play(4).Play(8))
	// Output:
	// Un cahier vide :
	//     X  17%  17%
	//   17%    O  17%
	//   17%  17%    X
}

// Une fois le réseau entraîné, environ 27 neurones sur 64 réagissent à un plateau, et
// presque jamais les mêmes : les 4 520 plateaux donnent 4 520 combinaisons sur un
// processeur ARM, et 4 518 sur un processeur Intel ou AMD.
func TestEveryBoardHasItsOwnCombination(t *testing.T) {
	start := tictactoe.NewBoard()
	table, rng := selfplay.NewTable(), rand.New(rand.NewSource(1))
	selfplay.Train(start, table, 1500, 200, 0.25, rng)
	boards := Boards(start)
	net := evaluator.New(neurons, rng)
	lessons := Lessons(table, boards)
	for range 200 {
		Study(net, lessons, rng)
	}
	active, combinations := 0, map[[neurons]bool]bool{}
	for _, board := range boards {
		var combination [neurons]bool
		for i, neuron := range net.Network.Hidden {
			if neuron.Sum(evaluator.Inputs(board)) > 0 {
				combination[i] = true
				active++
			}
		}
		combinations[combination] = true
	}
	if mean := active / len(boards); mean < 20 || mean > 35 {
		t.Errorf("%d neurones réagissent en moyenne, on en attendait environ 27", mean)
	}
	if len(boards) != 4520 || len(combinations) < 4500 {
		t.Errorf("%d combinaisons pour %d plateaux", len(combinations), len(boards))
	}
}
