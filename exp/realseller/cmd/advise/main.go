// Commande advise : conseille un acheteur, offre après offre, face à un vendeur appris
// sur de vraies négociations eBay.
//
// Il lui faut le fichier enregistré par la commande train, mais pas les données.
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/owulveryck/alphazego/exp/realseller"
)

func main() {
	file := flag.String("model", "vendeur.json", "réseau enregistré par la commande train")
	price := flag.Float64("price", 100, "prix affiché, en dollars")
	usual := flag.Float64("usual", 0, "prix habituel du même produit, en dollars (0 = inconnu)")
	category := flag.Int("category", 293, "grande catégorie eBay : 293 électronique, 11450 vêtements, 281 bijoux et montres...")
	used := flag.Bool("used", false, "objet d'occasion")
	feedback := flag.Uint("feedback", 1000, "note du vendeur")
	age := flag.Int("age", 7, "jours depuis la mise en vente")
	budget := flag.Float64("budget", 0, "ce que vaut l'objet pour vous, en dollars, même au-delà du prix affiché (0 = le prix affiché)")
	offers := flag.Int("offers", 3, "nombre maximal d'offres ; au-delà de 3, le calcul exact laisse la place à MCTS")
	iterations := flag.Int("iterations", 100000, "essais de MCTS avant chaque conseil, au-delà de 3 offres")
	flag.Parse()

	data, err := os.ReadFile(*file)
	if err != nil {
		log.Fatal(err)
	}
	var model realseller.Model
	if err := json.Unmarshal(data, &model); err != nil {
		log.Fatal(err)
	}
	if *budget == 0 {
		*budget = *price
	}
	item := realseller.Item{
		Price: float32(*price), Usual: float32(*usual), Feedback: uint32(*feedback),
		Category: int32(*category), Age: int32(*age), Used: *used,
	}
	p, err := realseller.NewPurchase(realseller.Rules{
		Seller: model.Respond, Known: model.Known, Item: item, MaxOffers: *offers, Budget: *budget / *price,
	})
	if err != nil {
		log.Fatal(err)
	}
	dollars := func(x float64) string { return strconv.FormatFloat(x**price, 'f', 2, 64) + " $" }

	fmt.Printf("Réseau appris sur %d réponses de vendeurs eBay (2012-2013).\n", model.Examples)
	fmt.Println("Il décrit ce qui a suivi de vraies offres : c'est une indication, pas une garantie.")
	if *offers <= 3 {
		fmt.Println("\nPremière offre    accepte  discute  refuse  se tait    gain moyen prévu")
		for _, o := range realseller.Options(p) {
			offer, ok := o.Move.Offer()
			if !ok {
				continue // payer le prix affiché
			}
			r := model.Respond(realseller.Situation{Item: item, Offer: float32(offer), First: float32(offer), Ask: 1})
			var talks float64
			for reply, probability := range r {
				if _, asked := realseller.Reply(reply).Price(); asked {
					talks += probability
				}
			}
			fmt.Printf("%4.0f %% %10s %7.0f %% %6.0f %% %5.0f %% %6.0f %% %15s\n", 100*offer, dollars(offer),
				100*r[realseller.Accepts], 100*talks, 100*r[realseller.Refuses], 100*r[realseller.Silent], dollars(o.Gain))
		}
	}
	fmt.Println()

	input := bufio.NewScanner(os.Stdin)
	for {
		var next *realseller.Purchase
		if *offers <= 3 {
			next = realseller.Solve(p).Move
		} else {
			next = realseller.Search(p, *iterations)
		}
		offer, _ := next.Offer()
		if _, over := next.Gain(); over {
			if ask, buy := next.Paid(); buy {
				fmt.Printf("→ Plus rien à négocier. Il reste à payer %s, si ce prix vous convient.\n", dollars(ask))
			} else {
				fmt.Println("→ Renoncez : le prix demandé dépasse ce que l'objet vaut pour vous.")
			}
			return
		}
		fmt.Printf("→ Proposez %s (%.0f %%).\n", dollars(offer), 100*offer)
		reply, ok := ask(input, *price)
		if !ok {
			return
		}
		p = next.Observe(reply)
		if _, over := p.Gain(); over {
			fmt.Println("  Affaire conclue.")
			return
		}
	}
}

// ask lit la réponse d'un vrai vendeur. ok est faux quand il n'y a plus rien à lire.
func ask(input *bufio.Scanner, price float64) (reply realseller.Reply, ok bool) {
	for {
		fmt.Print("  Sa réponse (un prix, « oui », « non » ou « rien ») : ")
		if !input.Scan() {
			fmt.Println()
			return 0, false
		}
		text := strings.ToLower(strings.TrimSpace(input.Text()))
		switch text {
		case "oui", "o":
			return realseller.Accepts, true
		case "non", "n":
			return realseller.Refuses, true
		case "rien", "r":
			return realseller.Silent, true
		}
		text = strings.NewReplacer("$", "", " ", "", "\u00a0", "", "\u202f", "", ",", ".").Replace(text)
		if asked, err := strconv.ParseFloat(text, 64); err == nil && asked > 0 && asked <= price {
			return realseller.Asks(asked / price), true
		}
		fmt.Printf("  Je n'ai pas compris. Exemples : %.0f, oui, non, rien.\n", 0.8*price)
	}
}
