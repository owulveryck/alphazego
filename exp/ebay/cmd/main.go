// Commande ebay : comment de vrais vendeurs réagissent-ils à une première offre ?
//
// Les fichiers du NBER doivent être téléchargés à la main, voir le package ebay.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"path/filepath"
	"time"

	"github.com/owulveryck/alphazego/decision/samples/haggling"
	"github.com/owulveryck/alphazego/exp/ebay"
)

func main() {
	dir := flag.String("data", ".", "dossier de anon_bo_threads.csv.gz et anon_bo_lists.csv.gz")
	low := flag.Float64("min", 0, "prix affiché minimum, en dollars")
	high := flag.Float64("max", 0, "prix affiché maximum, en dollars (0 = aucun)")
	category := flag.Int("category", 0, "grande catégorie eBay, par exemple 11450 pour les vêtements (0 = toutes)")
	flag.Parse()

	// Les deux fichiers sont lus en même temps : le second prend quelques minutes.
	start := time.Now()
	var offers []ebay.Offer
	var offersErr error
	done := make(chan struct{})
	go func() {
		defer close(done)
		offers, offersErr = read(filepath.Join(*dir, "anon_bo_threads.csv.gz"), ebay.ReadOffers)
	}()
	listings, err := read(filepath.Join(*dir, "anon_bo_lists.csv.gz"), ebay.ReadListings)
	<-done
	if err := errors.Join(offersErr, err); err != nil {
		log.Fatal(err)
	}
	log.Printf("%d offres lues en %v", len(offers), time.Since(start).Round(time.Second))

	reactions, skipped := ebay.Reactions(offers, listings, func(l ebay.Listing) bool {
		return float64(l.Price) >= *low && (*high == 0 || float64(l.Price) <= *high) &&
			(*category == 0 || int(l.Category) == *category)
	})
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

// read ouvre un fichier compressé, le lit et le ferme.
func read[T any](path string, parse func(io.Reader) (T, error)) (T, error) {
	file, err := ebay.Open(path)
	if err != nil {
		var none T
		return none, err
	}
	result, err := parse(file)
	return result, errors.Join(err, file.Close())
}
