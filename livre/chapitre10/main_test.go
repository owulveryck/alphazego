package main

import (
	"fmt"
	"math/rand"
	"testing"

	"github.com/owulveryck/alphazego/livre/chapitre10/taquin"
)

// Un puzzle de 3 sur 2, mélangé par 40 glissements : le moteur le range, sans rien
// savoir du taquin.
func ExampleSolve() {
	rng := rand.New(rand.NewSource(1))
	p := taquin.New(2, 3, limit).Shuffle(40, rng)
	fmt.Print(p)
	p = Solve(p, 2000, rng)
	fmt.Printf("%srangé : %v, en %d coups\n", p, p.Solved(), p.Played())
	// Output:
	//   4  .  3
	//   2  1  5
	//   1  2  3
	//   4  5  .
	// rangé : true, en 6 coups
}

// Combien de puzzles à chaque distance ? Le 3 sur 2 en a 360 en tout, et le plus
// difficile demande 21 coups.
func ExampleByDistance() {
	levels, total := ByDistance(2, 3), 0
	for _, level := range levels {
		total += len(level)
	}
	fmt.Println("puzzles :", total)
	fmt.Println("la plus grande distance :", len(levels)-1)
	fmt.Println("à un seul coup :", len(levels[1]))
	// Output:
	// puzzles : 360
	// la plus grande distance : 21
	// à un seul coup : 2
}

// Les mêmes mesures qu'au chapitre, sur quelques petits puzzles.
func ExampleSizes() {
	Sizes([][2]int{{2, 3}}, 4, 500, 1)
	Distances(ByDistance(2, 3)[:9], 4, 500, 1)
	// Output:
	// taille  15 glissements  40 glissements  100 glissements
	//  3 x 2               4               4                4
	// distance  essais au hasard qui réussissent  rangés  coups joués
	//        4                          28.661 %       4            4
	//        8                           7.941 %       4            8
}

// Plus le puzzle est loin d'être rangé, plus un essai au hasard a de mal.
func TestLuck(t *testing.T) {
	levels, rng := ByDistance(3, 3), rand.New(rand.NewSource(1))
	if len(levels) != 32 {
		t.Errorf("%d distances, 32 attendues", len(levels))
	}
	near, far := Luck(levels[4][0], 5000, rng), Luck(levels[12][0], 5000, rng)
	if near < 0.05 || far > 0.01 {
		t.Errorf("chance de près %v, de loin %v", near, far)
	}
}

func TestCount(t *testing.T) {
	levels := ByDistance(3, 3)
	pick := func(rng *rand.Rand) taquin.Puzzle { return levels[4][rng.Intn(len(levels[4]))] }
	if solved, moves := Count(5, 1000, 1, pick); solved != 5 || moves < 4 {
		t.Errorf("%d rangés sur 5, en %v coups", solved, moves)
	}
}
