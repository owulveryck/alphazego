package haggling_test

import (
	"fmt"
	"log"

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
