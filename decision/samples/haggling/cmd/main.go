// Commande haggling : conseille un acheteur, offre après offre, face à un vendeur
// dont le prix minimum est inconnu.
//
// Par défaut, elle demande la réponse du vendeur après chaque offre. Avec -demo, un
// vendeur simulé répond, puis révèle son secret. Avec -compare, elle compare
// plusieurs stratégies.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/owulveryck/alphazego/decision"
	"github.com/owulveryck/alphazego/decision/samples/haggling"
)

func main() {
	p := haggling.DefaultParams()
	price := flag.Float64("price", 1000, "prix affiché, en euros")
	budget := flag.Float64("budget", 0, "prix maximum que vous paieriez, en euros, même au-delà du prix affiché si vous y tenez (0 = le prix affiché)")
	flag.IntVar(&p.MaxOffers, "offers", p.MaxOffers, "nombre maximal d'offres")
	flag.IntVar(&p.Steps, "steps", p.Steps, "finesse des prix : 20 pour des pas de 5 %, au plus 40")
	flag.Float64Var(&p.Floor[0], "floor-min", p.Floor[0], "prix minimum le plus bas d'un vendeur, en fraction du prix affiché")
	flag.Float64Var(&p.Floor[1], "floor-max", p.Floor[1], "prix minimum le plus haut d'un vendeur")
	flag.Float64Var(&p.Anchoring, "anchoring", p.Anchoring, "influence de la première offre, de 0 (aucune) à 1")
	flag.Float64Var(&p.Concession, "concession", p.Concession, "part du chemin vers son minimum que le vendeur fait à chaque réponse")
	flag.Float64Var(&p.Impatience, "impatience", p.Impatience, "risque de rupture à chaque offre refusée")
	flag.Float64Var(&p.Offense, "offense", p.Offense, "risque de rupture dû à une offre vexante")
	flag.Float64Var(&p.Noise, "noise", p.Noise, "flou des réponses du vendeur, de 0 (aucun) à 0.9")
	past := flag.String("past", "", "fichier des négociations passées du vendeur, une par ligne, pour deviner ses habitudes (exemple : 1000 600 900 700 oui)")
	iterations := flag.Int("iterations", 100000, "essais simulés avant chaque conseil")
	demo := flag.Bool("demo", false, "un vendeur simulé répond, puis révèle son secret")
	compare := flag.Bool("compare", false, "comparer plusieurs stratégies")
	seed := flag.Int64("seed", 1, "graine aléatoire du vendeur simulé")
	flag.Parse()
	if *price <= 0 || *iterations < 2 {
		log.Fatal("-price doit être positif et -iterations au moins 2")
	}
	if p.Steps > 40 {
		// Mesuré à 100 pas : même avec un million d'essais, la première offre
		// conseillée reste bien trop haute.
		log.Fatal("-steps doit être au plus 40 : au-delà, les conseils ne sont plus fiables")
	}
	if *budget > 0 {
		p.Budget = *budget / *price
	}
	start, err := haggling.New(p)
	if err == nil && *past != "" {
		start, err = learn(p, *past)
	}
	if err != nil {
		log.Fatal(err)
	}
	euros := func(x float64) string { return strconv.FormatFloat(x**price, 'f', 0, 64) + " €" }

	if *compare {
		compareStrategies(start, haggling.Search(*iterations), euros)
		return
	}
	fmt.Printf("Prix affiché : %s. Pour vous, cet achat vaut au plus %s.\n", euros(1), euros(p.Budget))
	if *past == "" {
		fmt.Println("Attention : les habitudes du vendeur sont inventées, pas mesurées.")
	} else {
		fmt.Println("Attention : ces habitudes supposent que le vendeur suit la formule du modèle, qui est une hypothèse.")
	}
	answer := ask(os.Stdin, *price)
	if *demo {
		seller := haggling.NewSeller(start, rand.New(rand.NewSource(*seed)))
		defer func() {
			fmt.Printf("Le secret du vendeur : il partait d'un minimum de %s.\n", euros(seller.Floor(start)))
		}()
		answer = func(h *haggling.Haggling) *haggling.Haggling {
			next := seller.Answer(h)
			if next.Evaluate() == decision.Undecided {
				fmt.Printf("  Le vendeur demande %s.\n", euros(next.Ask()))
			}
			return next
		}
	}
	advise(start, haggling.Search(*iterations), answer, euros)
}

// learn devine les habitudes d'un vendeur d'après ses négociations passées, les
// affiche, et retourne un marchandage avec lui. Les lignes vides ou commençant par #
// sont ignorées.
func learn(p haggling.Params, file string) (*haggling.Haggling, error) {
	content, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	var records []haggling.Record
	for _, line := range strings.Split(string(content), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		r, err := haggling.ParseRecord(line)
		if err != nil {
			return nil, err
		}
		records = append(records, r)
	}
	rng := rand.New(rand.NewSource(1))
	profile, err := haggling.NewProfile(p, haggling.Population(2000, rng), rng)
	if err != nil {
		return nil, err
	}
	if err := profile.Learn(records...); err != nil {
		return nil, err
	}
	fmt.Printf("Habitudes devinées d'après %d négociations (entre parenthèses, l'intervalle probable à 80 %%) :\n", len(records))
	for _, t := range haggling.Traits() {
		mean, low, high := profile.Estimate(t.Of)
		fmt.Printf("  %-46s %3.0f %%  (%.0f à %.0f %%)\n", t.Name, 100*mean, 100*low, 100*high)
	}
	fmt.Println()
	return haggling.NewAgainst(p, profile.Candidates(24))
}

// advise conseille l'acheteur jusqu'à la fin du marchandage.
func advise(h *haggling.Haggling, best haggling.Strategy, answer func(*haggling.Haggling) *haggling.Haggling, euros func(float64) string) {
	for h != nil && h.Evaluate() == decision.Undecided {
		h = best(h).(*haggling.Haggling)
		offer, _ := h.Offer()
		switch {
		case h.Bought():
			fmt.Println("→ Acceptez son prix.")
			return
		case h.Evaluate() != decision.Undecided:
			fmt.Println("→ N'achetez pas : son prix dépasse votre budget.")
			return
		}
		fmt.Printf("→ Proposez %s.\n", euros(offer))
		h = answer(h)
	}
	if h == nil {
		return
	}
	if h.Bought() {
		offer, _ := h.Offer()
		fmt.Printf("  Le vendeur accepte. Vous payez %s.\n", euros(offer))
	} else {
		fmt.Println("  Le vendeur met fin à la discussion.")
	}
}

// ask lit les réponses d'un vrai vendeur. La fonction retournée retourne nil quand
// il n'y a plus rien à conseiller.
func ask(input *os.File, price float64) func(*haggling.Haggling) *haggling.Haggling {
	scanner := bufio.NewScanner(input)
	return func(h *haggling.Haggling) *haggling.Haggling {
		offer, _ := h.Offer()
		for {
			fmt.Print("  Sa réponse (un prix, « oui » ou « non ») : ")
			if !scanner.Scan() {
				fmt.Println()
				return nil
			}
			text := strings.ToLower(strings.TrimSpace(scanner.Text()))
			switch text {
			case "oui", "o":
				fmt.Println("  Affaire conclue.")
				return nil
			case "non", "n":
				fmt.Println("  Discussion terminée.")
				return nil
			}
			text = strings.NewReplacer("€", "", " ", "", "\u00a0", "", "\u202f", "", ",", ".").Replace(text)
			value, err := strconv.ParseFloat(text, 64)
			switch {
			case err != nil:
				fmt.Println("  Je n'ai pas compris. Exemples : 900, oui, non.")
			case !(value > offer*price) || value > h.Ask()*price+price*0.03:
				fmt.Printf("  Son prix devrait être entre votre offre (%.0f €) et sa dernière demande (%.0f €).\n", offer*price, h.Ask()*price)
			default:
				next, expected := h.Observe(value / price)
				if !expected {
					fmt.Println("  Réponse inattendue : le conseil suivant est moins sûr.")
				}
				return next
			}
		}
	}
}

// compareStrategies affiche ce que l'acheteur économise en moyenne avec chaque
// stratégie, toutes les réponses du vendeur étant pesées par leur probabilité.
func compareStrategies(start *haggling.Haggling, search haggling.Strategy, euros func(float64) string) {
	fmt.Println("L'économie est comptée par rapport au budget. Elle vaut 0 si la vente échoue.")
	fmt.Printf("\n%-44s %8s %11s %14s\n", "", "économie", "vente", "première offre")
	show := func(name string, strategy haggling.Strategy) {
		offer, _ := strategy(start).(*haggling.Haggling).Offer()
		o := haggling.Expected(start, strategy)
		fmt.Printf("%-44s %8s %9.0f %% %14s\n", name, euros(o.Saving), 100*o.Deal, euros(offer))
	}
	best := func(name string, family func(float64) haggling.Strategy) {
		target, value := 0.0, -1.0
		for x := 0.30; x < 1.001; x += 0.05 {
			if v := haggling.Expected(start, family(x)).Saving; v > value {
				target, value = x, v
			}
		}
		show(fmt.Sprintf(name, 100*target), family(target))
	}
	solver := haggling.NewSolver()
	show("meilleure stratégie possible (calcul exact)", solver.Strategy)
	show("programme (MCTS)", search)
	best("Voss, 65/85/95/100 %% d'une cible de %.0f %%", haggling.Voss)
	best("couper la poire en deux, départ à %.0f %%", haggling.SplitDifference)
}
