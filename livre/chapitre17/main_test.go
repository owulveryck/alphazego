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
		m.Add([]neural.Example{{Value: float64(i)}})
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
