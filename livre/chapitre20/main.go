// Le programme du chapitre 20 : acheter un vélo affiché 1 000 € à quelqu'un qui cache son
// prix minimum.
package main

import (
	"fmt"
	"math/rand"

	"github.com/owulveryck/alphazego/livre/chapitre20/haggling"
	"github.com/owulveryck/alphazego/livre/chapitre20/mcts"
)

// offers est le nombre d'offres que l'acheteur peut faire.
const offers = 4

// Advisor est notre conseiller : la recherche, avec un nombre d'essais avant chaque choix.
func Advisor(trials int) haggling.Strategy {
	return func(s *haggling.Sale) *haggling.Sale {
		return mcts.Search(s, trials, haggling.Money{}).Best().State.(*haggling.Sale)
	}
}

// bike est l'achat du vélo, face à un vendeur dont on connaît les habitudes, mais pas le
// secret.
func bike(h haggling.Habits, worth int) *haggling.Sale {
	return haggling.New(offers, worth, h.Secrets())
}

// Talk raconte une discussion avec un vendeur, et ce que l'acheteur croit de son secret
// après chaque réponse.
func Talk(secret int, choose haggling.Strategy, seed int64) {
	seller := []haggling.Seller{{Habits: haggling.Usual, Floor: secret}}
	world := haggling.New(offers, haggling.Price, seller)
	believed := bike(haggling.Usual, haggling.Price)
	steps := haggling.Meet(world, haggling.Believing(believed, choose), rand.New(rand.NewSource(seed)))
	fmt.Printf("Une discussion. Le minimum secret est de %d €.\n                     ", secret)
	sellers, chances := believed.Belief()
	for _, s := range sellers {
		fmt.Printf("%5d", s.Floor)
	}
	line := func(said string, chances []float64) {
		fmt.Printf("\n%-21s", said)
		for _, c := range chances {
			if c > 0 {
				fmt.Printf("%4.0f%%", 100*c)
			} else {
				fmt.Print("    .")
			}
		}
	}
	line("au départ", chances)
	for _, s := range steps[1:] {
		if s.Waiting() {
			continue
		}
		t := s.Talk()
		switch {
		case s.Bought():
			fmt.Printf("\nacheté %d €", haggling.Price-s.Saved())
		case s.Evaluate() != 0:
			fmt.Print("\npas de vente")
		default:
			_, chances = believed.After(s).Belief()
			line(fmt.Sprintf("offre %d, il dit %d", t.Offer, t.Ask), chances)
		}
	}
	fmt.Println()
}

// Compare note des stratégies, face au même vendeur.
func Compare(s *haggling.Sale, names []string, strategies []haggling.Strategy) {
	fmt.Println("                          commence à  économie  achats")
	for i, choose := range strategies {
		saved, sales := haggling.Expected(s, choose)
		fmt.Printf("%-26s  %5d €  %5.0f €  %5.0f%%\n", names[i], choose(s).Talk().Offer, saved, 100*sales)
	}
}

// Mistaken montre ce que coûte une erreur sur les habitudes du vendeur.
func Mistaken(placid, touchy haggling.Habits) {
	fmt.Println("le vendeur est     on le croit        économie")
	for _, c := range []struct {
		real, imagined string
		a, b           haggling.Habits
	}{
		{"susceptible", "susceptible", touchy, touchy}, {"susceptible", "placide", touchy, placid},
		{"placide", "placide", placid, placid}, {"placide", "susceptible", placid, touchy},
	} {
		best := haggling.Believing(bike(c.b, haggling.Price), haggling.Perfect(haggling.Average))
		saved, _ := haggling.Expected(bike(c.a, haggling.Price), best)
		fmt.Printf("%-17s  %-17s  %6.0f €\n", c.real, c.imagined, saved)
	}
}

// Wanted montre la meilleure stratégie, selon ce que le vélo vaut pour l'acheteur.
func Wanted(worths []int) {
	fmt.Println("il vaut pour vous  première offre  achats  prix moyen payé")
	for _, worth := range worths {
		s, best := bike(haggling.Usual, worth), haggling.Perfect(haggling.Average)
		saved, sales := haggling.Expected(s, best)
		fmt.Printf("%15d €  %12d €  %5.0f%%  %13.0f €\n", worth, best(s).Talk().Offer, 100*sales, float64(worth)-saved/sales)
	}
}

func main() {
	Talk(700, Advisor(10000), 2)

	fmt.Println("\nEn moyenne, sur tous les secrets possibles :")
	Compare(bike(haggling.Usual, haggling.Price),
		[]string{"espérer le meilleur", "couper la poire en deux", "600, 650, 700, 750", "notre conseiller, 1 000", "notre conseiller, 10 000", "le meilleur possible"},
		[]haggling.Strategy{
			haggling.Perfect(haggling.Hope), haggling.Split(500), haggling.List(600, 650, 700, 750),
			Advisor(1000), Advisor(10000), haggling.Perfect(haggling.Average),
		})

	placid, touchy := haggling.Usual, haggling.Usual
	placid.Offense, touchy.Offense = 0.1, 1
	fmt.Println("\nSe tromper de vendeur :")
	Mistaken(placid, touchy)

	fmt.Println("\nTenez-vous à ce vélo ?")
	Wanted([]int{1000, 1250, 1500, 2000})
}
