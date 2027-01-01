// Le programme du chapitre 18 : ce que feraient deux négociateurs parfaits, et ce que
// trouve la recherche.
package main

import (
	"fmt"
	"strings"
	"sync"

	"github.com/owulveryck/alphazego/livre/chapitre13/mcts"
	"github.com/owulveryck/alphazego/livre/chapitre18/negotiation"
)

// artisan est une personne ordinaire : elle perd 10 % à chaque refus, et gagnerait 150 €
// ailleurs.
var artisan = negotiation.Person{Patience: 0.9, Fallback: 150}

// between retourne une négociation entre deux artisans.
func between(offers int) negotiation.Deal {
	return negotiation.New(negotiation.Rules{Offers: offers, Step: 100, A: artisan, B: artisan})
}

// Backward montre le calcul de l'arbitre, de la dernière offre à la première.
func Backward(offers int) {
	fmt.Printf("%d offres possibles, en partant de la dernière :\noffre  propose  pour A  pour B\n", offers)
	d := between(offers)
	steps := []negotiation.Deal{d}
	for range offers - 1 {
		d = d.Offer(0).Refuse()
		steps = append(steps, d)
	}
	for i := offers - 1; i >= 0; i-- {
		end := steps[i].Perfect()
		who := map[bool]string{true: "A", false: "B"}[steps[i].CurrentActor() == negotiation.A]
		if !end.Agreed() {
			fmt.Printf("%5d  %7s  pas d'accord\n", i+1, who)
			continue
		}
		fmt.Printf("%5d  %7s  %4d €  %4d €\n", i+1, who, end.OnTable(), negotiation.Total-end.OnTable())
	}
}

// Endless montre le partage quand on peut négocier presque sans fin : 300 offres, à
// l'euro près, et personne n'a d'autre client.
func Endless(pairs [][2]float64) {
	fmt.Println("300 offres possibles, à l'euro près, sans autre client :\npatience de A  patience de B  pour A")
	for _, p := range pairs {
		end := negotiation.New(negotiation.Rules{
			Offers: 300, Step: 1,
			A: negotiation.Person{Patience: p[0]},
			B: negotiation.Person{Patience: p[1]},
		}).Perfect()
		fmt.Printf("%13.1f  %13.1f  %4d €\n", p[0], p[1], end.OnTable())
	}
}

// Compare fait chercher la première offre de A, avec plusieurs nombres d'essais.
func Compare(title string, eval mcts.Evaluator, offers, trials []int) {
	cells := make([][]string, len(offers))
	var wg sync.WaitGroup
	for i, n := range offers {
		cells[i] = make([]string, len(trials))
		for j, t := range trials {
			wg.Add(1)
			go func() {
				defer wg.Done()
				best := mcts.Search(between(n), t, eval).Best().State.(negotiation.Deal)
				cells[i][j] = fmt.Sprintf("%9d €", best.OnTable())
			}()
		}
	}
	wg.Wait()
	fmt.Printf("%s\noffres  parfait", title)
	for _, t := range trials {
		fmt.Printf("  %9d", t)
	}
	fmt.Println()
	for i, n := range offers {
		fmt.Printf("%6d  %5d €%s\n", n, between(n).Perfect().OnTable(), strings.Join(cells[i], ""))
	}
}

func main() {
	Backward(3)
	fmt.Println()
	Endless([][2]float64{{0.9, 0.9}, {0.9, 0.6}, {0.6, 0.9}})
	fmt.Println()
	offers := []int{1, 2, 3, 5}
	Compare("Ce que A propose de garder, avec la recherche, selon le nombre d'essais :", Money{}, offers, []int{1000, 10000, 100000, 1000000})
	fmt.Println()
	Compare("La même recherche, à qui l'arbitre souffle quoi essayer :", Whisper{}, offers, []int{1000, 10000})
}
