package main

import (
	"fmt"
	"math"
	"math/rand"
	"strings"
	"testing"
)

// B a une moins bonne moyenne, mais on le connaît trop mal pour l'écarter.
func Example_ucb1() {
	a := Record{visits: 60, good: 36}
	b := Record{visits: 10, good: 4}
	fmt.Printf("A : %.2f\n", ucb1(a, 100, math.Sqrt2))
	fmt.Printf("B : %.2f\n", ucb1(b, 100, math.Sqrt2))
	// Output:
	// A : 0.99
	// B : 1.36
}

func TestReport(t *testing.T) {
	var out strings.Builder
	Report(&out, 100, 10, math.Sqrt2, 1)
	for _, want := range []string{"100 soirées", "chacun son tour", "le meilleur connu", "UCB1"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("%q manque dans :\n%s", want, out.String())
		}
	}
}

// Avant la première soirée, il n'y a rien à préférer.
func TestFavoriteEmpty(t *testing.T) {
	if got := favorite(make([]Record, 3)); got != 0 {
		t.Errorf("favorite = %d, et non 0", got)
	}
}

// Un restaurant jamais essayé passe avant tous les autres.
func TestUnknownFirst(t *testing.T) {
	notebook := []Record{{visits: 5, good: 5}, {}, {visits: 1, good: 1}}
	for name, choose := range map[string]Strategy{
		"chacun son tour": inTurn, "le meilleur connu": bestSoFar, "UCB1": optimist(math.Sqrt2),
	} {
		if got := choose(notebook); got != 1 {
			t.Errorf("%s choisit %d, et non 1", name, got)
		}
	}
}

// Sans curiosité, UCB1 est exactement « le meilleur connu ».
func TestNoCuriosity(t *testing.T) {
	for seed := int64(0); seed < 20; seed++ {
		a := Stay(Street, optimist(0), 300, rand.New(rand.NewSource(seed)))
		b := Stay(Street, bestSoFar, 300, rand.New(rand.NewSource(seed)))
		for i := range a {
			if a[i] != b[i] {
				t.Fatalf("graine %d, restaurant %d : %v et %v", seed, i, a[i], b[i])
			}
		}
	}
}

// C'est ce qu'affirme le chapitre : UCB1 trouve le meilleur presque toujours,
// « le meilleur connu » une fois sur deux.
func TestFindsBest(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	if _, found := Measure(optimist(math.Sqrt2), 1000, 500, rng); found < 0.95 {
		t.Errorf("UCB1 trouve le meilleur dans %.2f des séjours", found)
	}
	if _, found := Measure(bestSoFar, 1000, 500, rng); found > 0.6 {
		t.Errorf("le meilleur connu le trouve dans %.2f des séjours", found)
	}
}
