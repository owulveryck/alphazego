package main

import (
	"math"
	"testing"

	"github.com/owulveryck/alphazego/livre/chapitre09/tictactoe"
)

// Sans instinct, la nouvelle formule trouve la même offre que UCB1, avec moins
// d'essais perdus.
func ExampleShare() {
	Share(10000)
	// Output:
	// Le partage, une seule offre, 10000 essais :
	//  A garde  essais  moyenne pour A
	//      0 €      21            0.05
	//    100 €      24            0.12
	//    200 €      28            0.20
	//    300 €      34            0.28
	//    400 €      42            0.35
	//    500 €      55            0.43
	//    600 €      77            0.49
	//    700 €    9505            0.67
	//    800 €      90            0.52
	//    900 €      67            0.47
	//   1000 €      56            0.43
	// Choix : A propose : 700 € pour A, 300 € pour B
}

// L'habitude conseille les coins, qui perdent. La recherche s'en aperçoit.
func ExampleNotebook() {
	Notebook(tictactoe.NewBoard().Play(0).Play(4).Play(8), Habit, []int{10, 1000}, 1)
	// Output:
	// case             2     3     4     6     7     8
	// instinct       12%   25%   12%   12%   25%   12%
	//    10 essais     0     1     0     0     8     0
	//  1000 essais   234    40   230   229    40   226
}

// Un examen court : quelques essais suffisent à dépasser l'instinct seul.
func ExampleReport() {
	exam, _ := Exam(tictactoe.NewBoard())
	Report(exam, []int{10, 30}, 1)
	// Output:
	// Examen du morpion, 3191 plateaux. Coups parfaits sur 100 :
	//                      seul     10     30 essais
	// UCB1                    -   81.1   92.9
	// sans instinct           -   75.5   93.9
	// habitude             54.4   79.3   92.2
	// habitude + gain      78.6   88.4   96.6
	// à l'envers           27.9   59.4   83.3
}

// Un instinct est une liste de parts : une par case libre, et la somme fait 1.
func TestInstincts(t *testing.T) {
	exam, value := Exam(tictactoe.NewBoard())
	if value != 0 {
		t.Errorf("le morpion bien joué finit par un match nul, pas %d", value)
	}
	for name, instinct := range map[string]Instinct{"aucun": None, "habitude": Habit, "gain": Alert, "envers": Reverse} {
		for _, p := range exam {
			b := p.state.(tictactoe.Board)
			policy, sum := instinct(b), 0.0
			for _, part := range policy {
				sum += part
			}
			if len(policy) != len(b.Moves()) || math.Abs(sum-1) > 1e-9 {
				t.Fatalf("%s : %v pour %v", name, policy, b.Moves())
			}
		}
	}
}

// Un mauvais conseil coûte cher avec 10 essais, et ne coûte plus rien avec 300.
func ExampleAgain() {
	trap := tictactoe.NewBoard().Play(0).Play(4).Play(8)
	exam, _ := Exam(tictactoe.NewBoard())
	Again(find(exam, trap), []int{10, 300}, 1)
	// Output:
	// Le même plateau, 1000 fois. Coups parfaits sur 100 :
	//                10   300 essais
	// habitude       19   100
	// aucun          68   100
}
