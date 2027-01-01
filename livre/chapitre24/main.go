// Le programme du chapitre 24 : chercher la meilleure offre face à un vendeur appris, et
// découvrir que la recherche profite de ses erreurs.
package main

import (
	"fmt"
	"log"
	"math/rand"
	"strings"
	"sync"

	"github.com/owulveryck/alphazego/livre/chapitre20/mcts"
	"github.com/owulveryck/alphazego/livre/chapitre23/sellers"
	"github.com/owulveryck/alphazego/livre/chapitre24/purchase"
)

// bike est la tranche de prix du vélo : de 500 à 2 000 $.
const bike = 3

// Seen compte les fois où chaque situation a été observée.
type Seen map[sellers.Situation]float64

// Known est la règle de ce chapitre : ne permettre que les offres dont la suite a été
// observée au moins 1 000 fois.
func (s Seen) Known(now sellers.Situation) bool { return s[now] >= 1000 }

// Train entraîne plusieurs vendeurs, en même temps, chacun avec un autre hasard.
func Train(study []sellers.Count, number int) []*sellers.Net {
	nets := make([]*sellers.Net, number)
	var wg sync.WaitGroup
	for i := range nets {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rng := rand.New(rand.NewSource(int64(i + 1)))
			nets[i] = sellers.New(32, rng)
			nets[i].Learn(study, 20000, rng)
		}()
	}
	wg.Wait()
	return nets
}

// prices écrit une suite d'offres, par exemple « 5, puis 65 % ».
func prices(levels []int) string {
	var words []string
	for _, level := range levels {
		words = append(words, fmt.Sprint(5*level))
	}
	return strings.Join(words, ", puis ") + " %"
}

// Trap montre ce que conseille la recherche face à chaque vendeur, avec deux offres, et
// combien de fois la seconde a vraiment été observée.
func Trap(nets []*sellers.Net, study []sellers.Count, seen Seen) {
	pages := map[sellers.Situation]sellers.Count{}
	for _, c := range study {
		pages[c.Situation] = c
	}
	fmt.Println("vendeur  conseil        économie annoncée   la seconde offre : observée  oui annoncé  oui observé")
	for i, net := range nets {
		levels, saved := purchase.Plan(purchase.New(purchase.Rules{Seller: net.Predict, Band: bike, Offers: 2}))
		second := sellers.Situation{Band: bike, Before: sellers.Refused, Level: levels[0], Offer: levels[1]}
		c := pages[second]
		fmt.Printf("%7d  %-13s  %15.1f %%  %21.0f fois  %9.0f %%  %9.0f %%\n", i+1, prices(levels), 100*saved,
			seen[second], 100*net.Predict(second)[sellers.Yes], 100*c.Replies[sellers.Yes]/c.Total)
	}
}

// Advice montre les meilleures offres, pour chaque tranche de prix, avec la règle.
func Advice(net *sellers.Net, seen Seen, most int) {
	fmt.Println("prix affiché           1 offre               2 offres                   3 offres")
	for band, name := range []string{"moins de 20 $", "20 à 100 $", "100 à 500 $", "500 à 2 000 $", "plus de 2 000 $"} {
		fmt.Printf("%-16s", name)
		for offers := 1; offers <= most; offers++ {
			levels, saved := purchase.Plan(purchase.New(purchase.Rules{Seller: net.Predict, Known: seen.Known, Band: band, Offers: offers}))
			fmt.Printf("  %*s (%2.0f %%)", 8*offers, prices(levels), 100*saved)
		}
		fmt.Println()
	}
}

// Engine compare la recherche au calcul entier, selon le nombre d'essais.
func Engine(p *purchase.Purchase, numbers []int) {
	_, best := purchase.Best(p)
	for _, trials := range numbers {
		choice := mcts.Search(p, trials, purchase.Money{}).Best().State.(*purchase.Purchase)
		fmt.Printf("%7d essais : il commence à %d %%, ce qui permet d'économiser %.1f %%, pour %.1f %% au mieux\n",
			trials, 5*choice.Level(), 100*choice.Value(), 100*best)
	}
}

// Once montre ce qu'annonce le vendeur appris quand on ne fait qu'une offre.
func Once(net *sellers.Net) {
	p := purchase.New(purchase.Rules{Seller: net.Predict, Band: bike, Offers: 1})
	for level := 6; level <= 19; level++ {
		fmt.Printf("offre à %d %% : %4.1f %%\n", 5*level, 100*p.Offer(level).Value())
	}
}

// Read retourne les totaux, et le nombre de fois où chaque situation a été observée.
func Read() ([]sellers.Count, Seen) {
	study, _, err := sellers.Read()
	if err != nil {
		log.Fatal(err)
	}
	seen := Seen{}
	for _, c := range study {
		seen[c.Situation] = c.Total
	}
	return study, seen
}

func main() {
	study, seen := Read()
	nets := Train(study, 3)
	net := nets[2]

	fmt.Println("Un objet affiché 1 000 $, une seule offre. Économie moyenne annoncée :")
	Once(net)

	fmt.Println("\nDeux offres, tout est permis :")
	Trap(nets, study, seen)

	fmt.Println("\nSeulement les offres dont la suite a été observée 1 000 fois :")
	Advice(net, seen, 3)

	fmt.Println("\nLe moteur, avec trois offres, pour un objet affiché 1 000 $ :")
	Engine(purchase.New(purchase.Rules{Seller: net.Predict, Known: seen.Known, Band: bike, Offers: 3}), []int{20000, 200000})
}
