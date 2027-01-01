// Le programme du chapitre 21 : deviner les habitudes d'un vendeur d'après ses discussions
// passées, et mieux acheter.
package main

import (
	"fmt"
	"math/rand"
	"runtime"
	"sync"

	"github.com/owulveryck/alphazego/livre/chapitre20/haggling"
)

const (
	offers = 4  // combien d'offres l'acheteur peut faire
	kept   = 12 // combien de vendeurs imaginés on garde pour décider
)

// Measure retourne ce que gagne un acheteur qui connaît un certain nombre de discussions
// passées, en part de ce que l'on gagne en connaissant toutes les habitudes, sur 100, et
// sa première offre moyenne.
func Measure(memory Memory, counts []int, sellers int) (scores, firsts []float64) {
	scores, firsts = make([]float64, len(counts)), make([]float64, len(counts))
	best := 0.0
	var wg sync.WaitGroup
	var lock sync.Mutex
	slots := make(chan bool, runtime.NumCPU())
	for i := range sellers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			slots <- true
			defer func() { <-slots }()
			rng := rand.New(rand.NewSource(int64(i + 1)))
			profile := Imagine()
			truth := profile.Habits[rng.Intn(len(profile.Habits))]
			world := haggling.New(offers, haggling.Price, truth.Secrets())
			known, _ := haggling.Expected(world, haggling.Perfect(haggling.Average))
			past := Past(truth, counts[len(counts)-1], memory, rng)
			learned := 0
			for j, n := range counts {
				for ; learned < min(n, len(past)); learned++ {
					profile.Learn(past[learned])
				}
				believed := profile.Likely(kept).sale()
				choose := haggling.Believing(believed, haggling.Perfect(haggling.Average))
				saved, _ := haggling.Expected(world, choose)
				first := choose(world).Talk().Offer
				lock.Lock()
				scores[j] += saved
				firsts[j] += float64(first) / float64(sellers)
				lock.Unlock()
			}
			lock.Lock()
			best += known
			lock.Unlock()
		}()
	}
	wg.Wait()
	for j := range scores {
		scores[j] *= 100 / best
	}
	return scores, firsts
}

// habits nomme les quatre habitudes.
var habits = []struct {
	name string
	of   func(haggling.Habits) float64
}{
	{"concession", func(h haggling.Habits) float64 { return h.Concession }},
	{"influence", func(h haggling.Habits) float64 { return h.Influence }},
	{"impatience", func(h haggling.Habits) float64 { return h.Impatience }},
	{"vexation", func(h haggling.Habits) float64 { return h.Offense }},
}

// Show montre ce que l'on croit d'un vendeur, à mesure que l'on apprend son passé.
func Show(truth haggling.Habits, memory Memory, counts []int, seed int64) {
	profile := Imagine()
	past := Past(truth, counts[len(counts)-1], memory, rand.New(rand.NewSource(seed)))
	fmt.Print("discussions  ")
	for _, h := range habits {
		fmt.Printf("%18s", h.name)
	}
	fmt.Println()
	learned := 0
	for _, n := range counts {
		for ; learned < n; learned++ {
			profile.Learn(past[learned])
		}
		fmt.Printf("%11d  ", n)
		for _, h := range habits {
			value, chance := profile.Guess(h.of)
			fmt.Printf("%9.2f (%3.0f %%)", value, 100*chance)
		}
		fmt.Println()
	}
	fmt.Print("la vérité    ")
	for _, h := range habits {
		fmt.Printf("%9.2f        ", h.of(truth))
	}
	fmt.Println()
}

func main() {
	truth := haggling.Habits{Concession: 0.4, Influence: 0.2, Impatience: 0.05, Offense: 0.75}
	fmt.Println("Un vendeur, et ce que l'on devine de lui (entre parenthèses, les chances) :")
	Show(truth, Everything, []int{0, 1, 3, 10, 30, 100}, 1)
	fmt.Println("\nLe même, si l'on ne connaît que ses ventes :")
	Show(truth, OnlyDeals, []int{0, 1, 3, 10, 30, 100}, 1)

	const sellers = 128
	counts := []int{0, 3, 10, 30, 100, 300}
	fmt.Printf("\nCe que l'on gagne, sur 100 possibles, en moyenne sur %d vendeurs :\n", sellers)
	fmt.Print("discussions connues      ")
	for _, n := range counts {
		fmt.Printf("%6d", n)
	}
	fmt.Println()
	for _, m := range []struct {
		name   string
		memory Memory
	}{{"toutes", Everything}, {"les ventes seulement", OnlyDeals}, {"offres de 750 € ou plus", OnlyHigh}} {
		scores, firsts := Measure(m.memory, counts, sellers)
		fmt.Printf("%-25s", m.name)
		for _, score := range scores {
			fmt.Printf("%6.1f", score)
		}
		fmt.Print("\n  première offre (€)     ")
		for _, first := range firsts {
			fmt.Printf("%6.0f", first)
		}
		fmt.Println()
	}
}
