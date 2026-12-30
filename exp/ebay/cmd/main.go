// Commande ebay : comment de vrais vendeurs réagissent-ils à une première offre ?
//
// Les fichiers du NBER doivent être téléchargés à la main, voir le package ebay. Avec
// -invented, aucun fichier n'est nécessaire : les négociations sont inventées.
package main

import (
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/owulveryck/alphazego/decision/samples/haggling"
	"github.com/owulveryck/alphazego/exp/ebay"
	"github.com/owulveryck/alphazego/exp/ebay/traps"
)

func main() {
	dir := flag.String("data", ".", "dossier de anon_bo_threads.csv.gz et anon_bo_lists.csv.gz")
	low := flag.Float64("min", 0, "prix affiché minimum, en dollars")
	high := flag.Float64("max", 0, "prix affiché maximum, en dollars (0 = aucun)")
	category := flag.Int("category", 0, "grande catégorie eBay, par exemple 11450 pour les vêtements (0 = toutes)")
	invent := flag.Bool("invented", false, "étudier des négociations inventées, pleines de pièges, voir le package traps")
	reference := flag.Float64("reference", 0.65, "première offre à laquelle comparer les autres, en part du prix affiché")
	flag.Parse()

	start := time.Now()
	read := func() ([]ebay.Offer, ebay.Listings, error) { return ebay.Read(*dir) }
	if *invent {
		read = traps.Default().Read
	}
	offers, listings, err := read()
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("%d offres lues en %v", len(offers), time.Since(start).Round(time.Second))

	keep := func(l ebay.Listing) bool {
		return float64(l.Price) >= *low && (*high == 0 || float64(l.Price) <= *high) &&
			(*category == 0 || int(l.Category) == *category)
	}
	reactions, skipped := ebay.Reactions(offers, listings, keep)
	fmt.Println("offre    négociations  accepte  discute  refuse (auto)  silence   vente  prix payé  économie")
	total := 0
	for _, r := range reactions {
		total += r.Count
		fmt.Printf("%4.0f %% %14d %6.1f %% %6.1f %% %5.1f %% (%2.0f) %6.1f %% %5.1f %% %8.1f %% %7.1f %%\n",
			100*r.Offer, r.Count, 100*r.Accepted, 100*r.Countered, 100*r.Declined, 100*r.AutoDeclined,
			100*r.Expired, 100*r.Bought, 100*r.Paid, 100*r.Saving)
	}
	fmt.Printf("%d négociations étudiées, %d écartées\n", total, skipped)

	anchor := ebay.Anchoring(offers, listings)
	fmt.Printf("\nAncrage : pour 10 points de moins à la première offre, le vendeur demande\n")
	fmt.Printf("%.2f points de moins en comparant tous les objets, et %.2f à objet égal (%d objets).\n",
		10*anchor.Overall, 10*anchor.SameItem, anchor.Items)

	fmt.Printf("\nExemplaires identiques, en vente en même temps : écart avec une première offre de %.0f %%\n", 100**reference)
	fmt.Println("offre        accepte    une seule offre     économie finale   groupes")
	groups := ebay.NewGroups(offers, listings, ebay.SameProduct, keep)
	for i := 6; i <= 20; i++ {
		offer := float64(i) * ebay.Step
		e := groups.Compare(ebay.Always(offer), ebay.Always(*reference))
		if e.Groups == 0 {
			continue
		}
		fmt.Printf("%4.0f %%", 100*offer)
		for _, g := range []ebay.Gap{e.Accepted, e.Gain, e.Saving} {
			fmt.Printf("  %+6.1f ± %4.1f    ", 100*g.Value, 100*g.Margin)
		}
		fmt.Printf("%8d\n", e.Groups)
	}

	invented, err := ebay.Invented(haggling.DefaultParams())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("\nLe vendeur inventé de haggling, réponse immédiate :")
	fmt.Println("offre    accepte  discute   refuse")
	for _, r := range invented[6:20] {
		fmt.Printf("%4.0f %% %7.1f %% %6.1f %% %6.1f %%\n", 100*r.Offer, 100*r.Accepted, 100*r.Countered, 100*r.Declined)
	}
}
