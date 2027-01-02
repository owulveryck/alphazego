package main

import (
	"math/rand"
	"testing"

	"github.com/owulveryck/alphazego/livre/chapitre09/decision"
	"github.com/owulveryck/alphazego/livre/chapitre09/tictactoe"
	"github.com/owulveryck/alphazego/livre/chapitre15/neural"
)

// Deux réseaux, cent parties. Chacun perd déjà moins contre le hasard.
func ExampleCompare() {
	Compare([]Method{
		{"La dernière partie seulement :", 0, 0},
		{"Avec la mémoire et des départs variés :", 5000, 7},
	}, []int{0, 100}, 1)
	// Output:
	//
	// La dernière partie seulement :
	// parties  plateaux  défaites  examen  avec 30 essais
	//       0         0       577    33.9           80.1
	//     100       320       270    55.0           79.4
	//
	// Avec la mémoire et des départs variés :
	// parties  plateaux  défaites  examen  avec 30 essais
	//       0         0       577    33.9           80.1
	//     100       294       275    55.3           89.0
}

// Une mémoire pleine perd ses plus anciennes leçons.
func TestMemory(t *testing.T) {
	m := Memory{size: 3}
	for i := range 5 {
		m.Add([]neural.Lesson{{Value: float64(i)}})
	}
	if len(m.lessons) != 3 || m.lessons[0].Value != 2 {
		t.Errorf("mémoire %v", m.lessons)
	}
	for _, lesson := range m.Draw(100, rand.New(rand.NewSource(1))) {
		if lesson.Value < 2 {
			t.Errorf("la leçon %v devrait être oubliée", lesson.Value)
		}
	}
}

// Un départ n'est jamais une partie finie, et va jusqu'à sept coups.
func TestOpening(t *testing.T) {
	rng, longest := rand.New(rand.NewSource(1)), 0
	for range 1000 {
		s := Opening(tictactoe.NewBoard(), 7, rng)
		if s.Evaluate() != decision.Undecided {
			t.Fatalf("partie finie : %s", s.ID())
		}
		longest = max(longest, 9-len(s.PossibleMoves()))
	}
	if longest != 7 {
		t.Errorf("le plus long départ a %d coups", longest)
	}
	if s := Opening(tictactoe.NewBoard(), 0, rng); len(s.PossibleMoves()) != 9 {
		t.Error("sans départ varié, la feuille est vide")
	}
}

func ExampleShow() {
	Show(NewLearner(Method{}, 1).net, tictactoe.NewBoard().Play(0))
	// Output:
	// case         2    3    4    5    6    7    8    9
	// instinct   19%   5%  10%  16%  15%  11%  17%   6%
	// valeur    croix 0.31, ronds 0.69
}

// Le programme entier : trois réseaux, 3 000 parties chacun. Avec la mémoire et les
// départs variés, le troisième trouve 97 coups parfaits sur 100.
func Example() {
	main()
	// Output:
	// Trois réseaux jouent contre eux-mêmes.
	//
	// 1. La dernière partie seulement, depuis la feuille vide :
	// parties  plateaux  défaites  examen  avec 30 essais
	//       0         0       577    33.9           80.1
	//     100       320       270    55.0           79.4
	//     500       823       191    59.1           83.0
	//    1000      1180        74    70.8           88.2
	//    3000      1797        24    81.5           93.5
	//
	// 2. Avec une mémoire de 5 000 leçons :
	// parties  plateaux  défaites  examen  avec 30 essais
	//       0         0       577    33.9           80.1
	//     100       305       203    52.5           84.0
	//     500       698        46    67.0           87.9
	//    1000      1055        25    75.8           91.7
	//    3000      1694         0    86.2           96.2
	//
	// 3. Avec la mémoire, et des départs variés :
	// parties  plateaux  défaites  examen  avec 30 essais
	//       0         0       577    33.9           80.1
	//     100       294       275    55.3           89.0
	//     500      1161        33    80.4           96.5
	//    1000      1813         7    90.7           98.2
	//    3000      3030         1    96.9           99.3
	//
	// Les croix ont pris le coin 1. Le troisième réseau, avant :
	// case         2    3    4    5    6    7    8    9
	// instinct   19%   5%  10%  16%  15%  11%  17%   6%
	// valeur    croix 0.31, ronds 0.69
	// Après 3 000 parties :
	// case         2    3    4    5    6    7    8    9
	// instinct    1%   2%   1%  84%   1%   7%   1%   4%
	// valeur    croix 0.64, ronds 0.36
	// Et le piège du chapitre 13 :
	// case         2    3    4    6    7    8
	// instinct   33%   6%  21%  15%  13%  12%
	// valeur    croix 0.40, ronds 0.60
}
