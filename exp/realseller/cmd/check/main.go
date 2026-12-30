// Commande check : que valent les conseils chez de vrais acheteurs ? Elle compare les
// économies de ceux qui ont fait l'offre conseillée par le réseau à celles de règles
// simples, sur des vendeurs jamais appris, puis mesure des plans en plusieurs offres.
//
// Il lui faut le fichier enregistré par la commande train, et les mêmes données.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/owulveryck/alphazego/exp/realseller"
)

func main() {
	dir := flag.String("data", ".", "dossier de anon_bo_threads.csv.gz et anon_bo_lists.csv.gz")
	file := flag.String("model", "vendeur.json", "réseau enregistré par la commande train")
	sample := flag.Int("sample", 1_000_000, "réponses de test utilisées pour juger les conseils")
	flag.Parse()

	data, err := os.ReadFile(*file)
	if err != nil {
		log.Fatal(err)
	}
	var model realseller.Model
	if err := json.Unmarshal(data, &model); err != nil {
		log.Fatal(err)
	}
	train, test, err := realseller.Read(*dir, 1)
	if err != nil {
		log.Fatal(err)
	}
	some := test[:min(len(test), *sample)]

	fmt.Println("Chances d'accepter, sur des vendeurs jamais appris")
	fmt.Println("annoncées  observées      offres")
	for _, b := range realseller.Calibration(some, model.Respond) {
		if b.Cases > 0 {
			fmt.Printf("%7.0f %% %8.0f %% %11d\n", 100*b.Announced, 100*b.Observed, b.Cases)
		}
	}

	fmt.Println("\nPremière offre des vrais acheteurs            économie    marge   acheteurs")
	show := func(name string, m realseller.Measure) {
		fmt.Printf("%-44s %7.1f %% ± %4.1f %11d\n", name, 100*m.Saving, 100*m.Margin, m.Cases)
	}
	for _, offer := range []float64{0.4, 0.5, 0.6, 0.65, 0.7, 0.8} {
		show(fmt.Sprintf("toujours %.0f %%", 100*offer), realseller.Followed(some, func(realseller.Item) float64 { return offer }))
	}
	show("conseil du réseau, avec une seule offre", realseller.Followed(some, func(item realseller.Item) float64 {
		p, err := realseller.NewPurchase(realseller.Rules{
			Seller: model.Respond, Known: model.Known, Item: item, MaxOffers: 1, Budget: 1,
		})
		if err != nil {
			return 1 // prix inconnu
		}
		offer, ok := realseller.Solve(p).Move.Offer()
		if !ok {
			return 1 // payer le prix affiché
		}
		return offer
	}))
	show("conseil du réseau, d'après sa value", realseller.Followed(some, func(item realseller.Item) float64 {
		best, highest := 1.0, 0.0
		for step := 1; step < realseller.Steps; step++ {
			offer := float32(step) / realseller.Steps
			s := realseller.Situation{Item: item, Offer: offer, First: offer, Ask: 1}
			if _, saving := model.Predict(s); model.Known(s) && saving > highest {
				best, highest = float64(offer), saving
			}
		}
		return best
	}))

	var refused, back, bought int
	for _, examples := range [][]realseller.Example{train, test} {
		for _, e := range examples {
			switch {
			case e.Round == 0 && e.Reply == realseller.Refuses:
				refused++
			case e.Round == 1 && e.Last == realseller.Refuses:
				back++
				if e.Saving > 0 {
					bought++
				}
			}
		}
	}
	fmt.Printf("\nAprès un premier refus, %.0f %% des acheteurs refont une offre, et %.0f %% de ceux-là achètent moins cher.\n",
		100*float64(back)/float64(refused), 100*float64(bought)/float64(back))

	fmt.Println("\nPlans fixés d'avance, sans réseau             économie    marge         cas")
	plans := realseller.NewPlans(train)
	plans.Add(test)
	for _, offers := range [][]float64{{0.5}, {0.6}, {0.4, 0.55}, {0.5, 0.65}, {0.6, 0.75}} {
		show(describe(offers), plans.Measure(offers...))
	}
	for n := 1; n <= 3; n++ {
		offers, m := plans.Best(n)
		show(fmt.Sprintf("le meilleur en %d offre(s) : %s", n, describe(offers)), m)
	}
}

func describe(offers []float64) string {
	text := ""
	for i, offer := range offers {
		if i > 0 {
			text += ", puis "
		}
		text += fmt.Sprintf("%.0f %%", 100*offer)
	}
	return text
}
