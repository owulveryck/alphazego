package main

import (
	"fmt"
	"sync"
	"testing"

	"github.com/owulveryck/alphazego/livre/chapitre23/sellers"
	"github.com/owulveryck/alphazego/livre/chapitre24/purchase"
)

// trained entraîne un vendeur, une seule fois pour tous les tests.
var trained = sync.OnceValue(func() *sellers.Net {
	study, _ := Read()
	return Train(study, 1)[0]
})

func Example_prices() {
	fmt.Println(prices([]int{1, 13}))
	// Output: 5, puis 65 %
}

// Avec la règle, la seconde offre a toujours été observée au moins 1 000 fois.
func TestKnown(t *testing.T) {
	_, seen := Read()
	levels, _ := purchase.Plan(purchase.New(purchase.Rules{Seller: trained().Predict, Known: seen.Known, Band: bike, Offers: 2}))
	second := sellers.Situation{Band: bike, Before: sellers.Refused, Level: levels[0], Offer: levels[1]}
	if seen[second] < 1000 {
		t.Errorf("conseil %v, observé %v fois", levels, seen[second])
	}
}

// Sans la règle, la recherche se précipite sur une suite presque jamais observée.
func ExampleTrap() {
	study, seen := Read()
	Trap([]*sellers.Net{trained()}, study, seen)
	// Output:
	// vendeur  conseil        économie annoncée   la seconde offre : observée  oui annoncé  oui observé
	//       1  5, puis 70 %              22.6 %                     37 fois         59 %         19 %
}

func ExampleOnce() {
	Once(trained())
	// Output:
	// offre à 30 % :  8.1 %
	// offre à 35 % :  8.7 %
	// offre à 40 % :  8.9 %
	// offre à 45 % :  8.7 %
	// offre à 50 % :  9.6 %
	// offre à 55 % :  8.5 %
	// offre à 60 % :  9.0 %
	// offre à 65 % :  8.7 %
	// offre à 70 % :  7.8 %
	// offre à 75 % :  7.6 %
	// offre à 80 % :  7.2 %
	// offre à 85 % :  6.1 %
	// offre à 90 % :  4.8 %
	// offre à 95 % :  2.6 %
}

func ExampleAdvice() {
	_, seen := Read()
	Advice(trained(), seen, 1)
	// Output:
	// prix affiché           1 offre               2 offres                   3 offres
	// moins de 20 $         50 % (26 %)
	// 20 à 100 $            50 % (18 %)
	// 100 à 500 $           50 % (12 %)
	// 500 à 2 000 $         50 % (10 %)
	// plus de 2 000 $       50 % ( 8 %)
}

func ExampleEngine() {
	_, seen := Read()
	Engine(purchase.New(purchase.Rules{Seller: trained().Predict, Known: seen.Known, Band: bike, Offers: 2}), []int{20000})
	// Output:
	// 20000 essais : il commence à 50 %, ce qui permet d'économiser 13.2 %, pour 13.2 % au mieux
}
