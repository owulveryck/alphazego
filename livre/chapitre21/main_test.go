package main

import (
	"math"
	"math/rand"
	"testing"

	"github.com/owulveryck/alphazego/livre/chapitre20/haggling"
)

var truth = haggling.Habits{Concession: 0.4, Influence: 0.2, Impatience: 0.05, Offense: 0.75}

func ExampleShow() {
	Show(truth, Everything, []int{0, 10}, 1)
	// Output:
	// discussions          concession         influence        impatience          vexation
	//           0       0.20 ( 25 %)     0.00 ( 25 %)     0.00 ( 25 %)     0.00 ( 20 %)
	//          10       0.40 (100 %)     0.20 ( 50 %)     0.15 ( 49 %)     0.25 ( 29 %)
	// la vérité         0.40             0.20             0.05             0.75
}

// Apprendre son passé fait mieux acheter, et 100 discussions valent mieux que 3.
func TestMeasure(t *testing.T) {
	scores, firsts := Measure(Everything, []int{0, 3, 100}, 6)
	if !(scores[0] < scores[1] && scores[1] < scores[2] && scores[2] <= 100+1e-9) {
		t.Errorf("notes %v, offres %v", scores, firsts)
	}
}

// Les chances font toujours 1, et la vérité n'est jamais écartée.
func TestLearn(t *testing.T) {
	p := Imagine()
	for _, past := range Past(truth, 30, Everything, rand.New(rand.NewSource(1))) {
		p.Learn(past)
	}
	sum, real := 0.0, 0.0
	for i, chance := range p.Chances {
		sum += chance
		if p.Habits[i] == truth {
			real = chance
		}
	}
	if math.Abs(sum-1) > 1e-9 || real < 1.0/float64(len(p.Chances)) {
		t.Errorf("somme %v, vérité %v", sum, real)
	}
	few := p.Likely(5)
	sum = 0
	for _, chance := range few.Chances {
		sum += chance
	}
	if len(few.Habits) != 5 || math.Abs(sum-1) > 1e-9 {
		t.Errorf("les plus probables : %v", few)
	}
}

// Les mémoires partielles ne gardent que ce qu'elles annoncent.
func TestPast(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	for _, s := range Past(truth, 50, OnlyDeals, rng) {
		if !s.Bought() {
			t.Errorf("%s n'est pas une vente", s.ID())
		}
	}
	for _, s := range Past(truth, 50, OnlyHigh, rng) {
		if s.Talk().First < 750 {
			t.Errorf("%s commence trop bas", s.ID())
		}
	}
}
