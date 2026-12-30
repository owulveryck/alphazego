// Commande sellers : mesure combien de négociations passées il faut connaître pour
// bien négocier avec un vendeur.
package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/owulveryck/alphazego/decision/samples/haggling"
	"github.com/owulveryck/alphazego/exp/sellers"
)

func main() {
	c := sellers.Config{Params: haggling.DefaultParams(), Counts: []int{0, 3, 10, 30, 100, 300}}
	history := flag.Int("history", 0, "passé connu : 0 = offres variées, 1 = offres toutes élevées, 2 = ventes conclues seulement")
	flag.IntVar(&c.Sellers, "sellers", 40, "vendeurs testés")
	flag.IntVar(&c.Population, "population", 1000, "vendeurs imaginés par le profil")
	flag.IntVar(&c.Candidates, "candidates", 24, "vendeurs gardés pour chaque conseil")
	flag.Int64Var(&c.Seed, "seed", 1, "graine aléatoire")
	flag.Parse()
	if *history < 0 || *history > 2 {
		log.Fatal("-history doit être 0, 1 ou 2")
	}
	c.History = sellers.History(*history)

	r, err := sellers.Measure(c)
	if err != nil {
		log.Fatal(err)
	}
	percent := func(x float64) float64 { return 100 * x / r.Best }
	fmt.Printf("%d vendeurs, passé connu : %v\n", c.Sellers, c.History)
	fmt.Println("Part du gain possible, 100 % étant obtenu en connaissant les habitudes du vendeur :")
	fmt.Printf("  %-32s %5.1f %%\n", "habitudes par défaut", percent(r.Default))
	for i, n := range c.Counts {
		fmt.Printf("  %-32s %5.1f %% ± %.1f\n", fmt.Sprintf("%d négociations connues", n), percent(r.Learned[i]), percent(r.Margins[i]))
	}
	fmt.Println("\nErreur moyenne sur chaque habitude :")
	fmt.Printf("  %-46s", "négociations connues")
	for _, n := range c.Counts {
		fmt.Printf(" %5d", n)
	}
	fmt.Println()
	for t, trait := range haggling.Traits() {
		fmt.Printf("  %-46s", trait.Name)
		for i := range c.Counts {
			fmt.Printf(" %5.3f", r.Errors[i][t])
		}
		fmt.Println()
	}
}
