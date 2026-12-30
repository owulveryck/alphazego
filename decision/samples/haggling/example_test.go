package haggling_test

import (
	"fmt"
	"log"
	"math/rand"

	"github.com/owulveryck/alphazego/decision/samples/haggling"
)

// La meilleure première offre dépend du vendeur : plus basse si elle l'influence
// (l'ancrage), plus haute s'il se vexe facilement.
func ExampleSolver() {
	first := func(change func(*haggling.Params)) {
		p := haggling.DefaultParams()
		change(&p)
		start, err := haggling.New(p)
		if err != nil {
			log.Fatal(err)
		}
		offer, _ := haggling.NewSolver().Best(start)
		fmt.Println(offer)
	}
	first(func(p *haggling.Params) { p.Anchoring = 0 })
	first(func(p *haggling.Params) { p.Anchoring = 0.3 })
	first(func(p *haggling.Params) { p.Anchoring, p.Offense = 0.3, 1 })
	// Output:
	// l'acheteur offre 60 %
	// l'acheteur offre 45 %
	// l'acheteur offre 60 %
}

// Chaque réponse du vendeur en dit un peu plus sur son prix minimum : le conseil est
// recalculé à chaque fois.
func ExampleHaggling_Observe() {
	start, err := haggling.New(haggling.DefaultParams())
	if err != nil {
		log.Fatal(err)
	}
	solver := haggling.NewSolver()
	for _, answer := range []float64{0.85, 0.75} {
		offer, _ := solver.Best(start)
		fmt.Println(offer)
		start, _ = offer.Observe(answer)
		fmt.Println(start)
	}
	offer, _ := solver.Best(start)
	fmt.Println(offer)
	// Output:
	// l'acheteur offre 45 %
	// le vendeur demande 85 %
	// l'acheteur offre 50 %
	// le vendeur demande 75 %
	// l'acheteur offre 55 %
}

// Une négociation passée s'écrit sur une ligne : le prix affiché, puis les offres et
// les réponses.
func ExampleParseRecord() {
	r, err := haggling.ParseRecord("1000 600 900 700 oui")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("offres :", r.Offers)
	fmt.Println("contre-offres :", r.Asks)
	fmt.Println("dernière offre acceptée :", r.Accepted)
	// Output:
	// offres : [0.6 0.7]
	// contre-offres : [0.9]
	// dernière offre acceptée : true
}

// Deux vendeurs ont reçu les mêmes offres. L'un discute, l'autre s'en va : le profil
// en déduit leurs habitudes, et la première offre conseillée s'adapte.
func ExampleProfile() {
	p := haggling.DefaultParams()
	p.MaxOffers = 3
	advise := func(name string, past ...string) {
		rng := rand.New(rand.NewSource(1))
		profile, err := haggling.NewProfile(p, haggling.Population(500, rng), rng)
		if err != nil {
			log.Fatal(err)
		}
		for _, line := range past {
			r, err := haggling.ParseRecord(line)
			if err != nil {
				log.Fatal(err)
			}
			for range 5 { // la même chose cinq fois
				if err := profile.Learn(r); err != nil {
					log.Fatal(err)
				}
			}
		}
		start, err := haggling.NewAgainst(p, profile.Candidates(24))
		if err != nil {
			log.Fatal(err)
		}
		offer, _ := haggling.NewSolver().Best(start)
		first, _ := offer.Offer()
		offense, _, _ := profile.Estimate(func(b haggling.Habits) float64 { return b.Offense })
		fmt.Printf("%s : facile à vexer %v, commencer à 50 %% ou moins %v\n", name, offense > 0.5, first <= 0.5)
	}
	advise("il discute", "1000 400 850 600 750", "1000 500 850 650 oui")
	advise("il s'en va", "1000 400 non", "1000 500 non", "1000 700 850 750 oui")
	// Output:
	// il discute : facile à vexer false, commencer à 50 % ou moins true
	// il s'en va : facile à vexer true, commencer à 50 % ou moins false
}

// Le résultat moyen d'une règle toute faite, sans rien simuler.
func ExampleExpected() {
	start, err := haggling.New(haggling.DefaultParams())
	if err != nil {
		log.Fatal(err)
	}
	for name, strategy := range map[string]haggling.Strategy{
		"meilleure": haggling.NewSolver().Strategy,
		"Voss":      haggling.Voss(0.75),
		"moitié":    haggling.SplitDifference(0.5),
	} {
		o := haggling.Expected(start, strategy)
		fmt.Printf("%s : économie %.1f %%, vente %.0f %%\n", name, 100*o.Saving, 100*o.Deal)
	}
	// Unordered output:
	// meilleure : économie 16.5 %, vente 54 %
	// Voss : économie 14.9 %, vente 61 %
	// moitié : économie 14.5 %, vente 66 %
}
