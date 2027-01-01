package main

import (
	"math/rand"
	"testing"

	"github.com/owulveryck/alphazego/livre/chapitre09/decision"
	before "github.com/owulveryck/alphazego/livre/chapitre09/mcts"
	"github.com/owulveryck/alphazego/livre/chapitre09/tictactoe"
	"github.com/owulveryck/alphazego/livre/chapitre11/sharing"
	"github.com/owulveryck/alphazego/livre/chapitre12/mcts"
)

// Avec l'avis « finir au hasard », le nouveau moteur est exactement l'ancien : mêmes
// tirages, mêmes carnets, sur trois problèmes.
func TestSameAsBefore(t *testing.T) {
	table := NewTable(limit)
	for name, s := range map[string]decision.State{
		"morpion":          tictactoe.NewBoard(),
		"morpion à deux":   tictactoe.NewDouble(),
		"taquin":           table.Pick(8, rand.New(rand.NewSource(1))),
		"partage":          sharing.New(3),
		"morpion en cours": tictactoe.NewBoard().Play(0).Play(4).Play(1),
	} {
		old := before.Search(s, 2000, rand.New(rand.NewSource(1))).Children()
		now := mcts.Search(s, 2000, mcts.Random{Rng: rand.New(rand.NewSource(1)), Actors: []decision.ActorID{1, 2}}).Children()
		if len(old) != len(now) {
			t.Fatalf("%s : %d lignes, puis %d", name, len(old), len(now))
		}
		for i := range old {
			if old[i].Visits != now[i].Visits || old[i].Wins != now[i].Total {
				t.Errorf("%s, ligne %d : %v essais et %v points, puis %v et %v", name, i, old[i].Visits, old[i].Wins, now[i].Visits, now[i].Total)
			}
		}
	}
}

// Un avis qui compte l'argent : le moteur a enfin une préférence.
func ExampleShare() {
	Share(10000)
	// Output:
	// Le partage, une seule offre, 10000 essais :
	//  A garde  essais  moyenne pour A
	//      0 €      40            0.03
	//    100 €      51            0.11
	//    200 €      69            0.20
	//    300 €      99            0.28
	//    400 €     153            0.37
	//    500 €     267            0.45
	//    600 €     596            0.54
	//    700 €    7546            0.67
	//    800 €     708            0.56
	//    900 €     282            0.46
	//   1000 €     189            0.40
	// Choix : A propose : 700 € pour A, 300 € pour B
}

// Au partage, presque chaque essai arrive à une fin. Au taquin, aucun.
func ExampleEnds() {
	Ends(NewTable(limit), 16, 2000, 1)
	// Output:
	// Essais arrivés à une fin :
	// partage                     9989 sur 10000
	// cent taquins, à 16 coups       0 sur 200000
}

// Un avis parfait range tout avec 100 essais par coup, et par le chemin le plus
// court.
func ExamplePuzzles() {
	Puzzles(NewTable(limit), []opinion{
		{"places", 200, always(InPlace)},
		{"chemin", 200, always(Path)},
		{"parfait", 100, always(NewTable(limit).Perfect)},
	}, []int{4, 8, 24}, 10, 1)
	// Output:
	// Puzzles rangés sur 10 :
	// distance        4   8  24
	// places         10   5   0   (200 essais par coup)
	// chemin         10   8   0   (200 essais par coup)
	// parfait        10  10  10   (100 essais par coup)
}

// L'avis parfait ne se trompe jamais. Les deux autres se trompent parfois.
func TestJudge(t *testing.T) {
	table := NewTable(limit)
	for name, test := range map[string]struct {
		look     Glance
		min, max float64
	}{"places": {InPlace, 0.6, 0.8}, "chemin": {Path, 0.7, 0.95}, "hésitant": {table.Shaky(8, rand.New(rand.NewSource(1))), 0.65, 0.85}, "parfait": {table.Perfect, 1, 1}} {
		if got := table.Judge(test.look, 2000, rand.New(rand.NewSource(1))); got < test.min || got > test.max {
			t.Errorf("%s : %v", name, got)
		}
	}
}
