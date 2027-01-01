package main

import (
	"fmt"

	"github.com/owulveryck/alphazego/livre/chapitre09/decision"
	"github.com/owulveryck/alphazego/livre/chapitre09/tictactoe"
	"github.com/owulveryck/alphazego/livre/chapitre14/selfplay"
)

// Un cahier vide ne sait rien, et le dit. Une page retient la moyenne des exemples.
func ExampleTable() {
	table := selfplay.NewTable()
	// Les croix ont les cases 1 et 2, les ronds 4 et 5 : aux croix.
	b := tictactoe.NewBoard().Play(0).Play(3).Play(1).Play(4)
	Show(table, b)
	won := map[decision.ActorID]float64{1: 1}
	lost := map[decision.ActorID]float64{2: 1}
	table.Learn([]selfplay.Example{{State: b, Policy: []float64{0.9, 0.1, 0, 0, 0}, Values: won}})
	table.Learn([]selfplay.Example{{State: b, Policy: []float64{0.7, 0.3, 0, 0, 0}, Values: lost}})
	Show(table, b)
	fmt.Println("pages :", table.Len())
	// Output:
	// case         3    6    7    8    9
	// instinct   20%  20%  20%  20%  20%
	// valeur    croix 0.50, ronds 0.50
	// case         3    6    7    8    9
	// instinct   80%  20%   0%   0%   0%
	// valeur    croix 0.50, ronds 0.50
	// pages : 1
}

// Quelques parties suffisent pour que le cahier batte un cahier vide.
func ExampleProgress() {
	table := Progress([]int{0, 100}, 1)
	fmt.Println("moins de défaites qu'un cahier vide :", selfplay.Losses(selfplay.Alone(table), 1) < selfplay.Losses(selfplay.Alone(selfplay.NewTable()), 1))
	fmt.Println("encore moins avec 30 essais :", selfplay.Losses(selfplay.Checked(table, 30), 1) < selfplay.Losses(selfplay.Alone(table), 1))
	// Output:
	// L'examen : 3191 plateaux. Coups parfaits sur 100, sans recherche :
	// parties  pages  à l'examen  avec page  sans page  contre lui-même
	//       0      0           0          -       41.4            croix
	//     100    422         282       93.6       42.0            croix
	// moins de défaites qu'un cahier vide : true
	// encore moins avec 30 essais : true
}

// Après 200 parties, ces cahiers croient encore que les croix ont l'avantage.
func ExampleBeliefs() {
	Beliefs(Learners(3, 200, daring))
	// Output:
	// hasard  pages  croix  ronds
	//      1    643   0.65   0.35
	//      2    577   0.60   0.40
	//      3    688   0.71   0.29
}
