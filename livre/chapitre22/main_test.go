package main

import (
	"fmt"
	"testing"
)

func ExampleCheck() {
	Check([]float64{0.5}, 0.65, 4, 2000)
	// Output:
	// Ce que rapporte une offre, par rapport à 65 %, en points du prix affiché :
	// on compare                       50 %      |
	// tous les acheteurs            +8.2 ± 0.9  |
	// le même exemplaire            -7.2 ± 1.3  |
	// des exemplaires identiques    +2.4 ± 0.9  |
	// la vérité                     +3.4 ± 0.1  |
}

func ExampleMean() {
	mean, margin := Mean([]float64{1, 2, 3})
	fmt.Printf("%.1f ± %.2f\n", mean, margin)
	// Output: 2.0 ± 0.58
}

// Un petit carnet écrit à la main : dans le groupe 1, offrir 50 % rapporte 0,1 de moins.
func TestGap(t *testing.T) {
	records := []Record{
		{Seller: 1, First: true, Offer: 0.5, Saved: 0.1}, {Seller: 1, First: true, Offer: 0.65, Saved: 0.2},
		{Seller: 2, First: true, Offer: 0.5, Saved: 0.5}, // seul : rien à comparer
		{Seller: 1, First: false, Offer: 0.65, Saved: 1}, // pas le premier acheteur
	}
	if got := Gap(records, Twins, 0.5, 0.65); got < -0.1-1e-9 || got > -0.1+1e-9 {
		t.Errorf("écart %v", got)
	}
}

// Le même hasard redonne le même marché, et personne n'économise plus que son offre.
func TestTrade(t *testing.T) {
	a, b := World{Sellers: 200, Seed: 1}.Trade(), World{Sellers: 200, Seed: 1}.Trade()
	if len(a) != len(b) || a[10] != b[10] {
		t.Error("deux marchés différents")
	}
	for _, r := range a {
		if r.Saved < 0 || r.Saved > 1-r.Offer+1e-9 || Everyone(r) != 0 || SameItem(r) != r.Item {
			t.Errorf("offre %+v", r)
		}
	}
}
