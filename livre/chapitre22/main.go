// Le programme du chapitre 22 : vérifier une façon de mesurer, dans un marché inventé où
// l'on connaît la vérité.
package main

import (
	"fmt"
	"math"
	"sync"
)

// Mean retourne la moyenne de plusieurs mesures, et sa marge d'erreur.
func Mean(measures []float64) (mean, margin float64) {
	n := float64(len(measures))
	for _, m := range measures {
		mean += m / n
	}
	for _, m := range measures {
		margin += (m - mean) * (m - mean)
	}
	return mean, math.Sqrt(margin / (n - 1) / n)
}

// Check compare trois façons de mesurer à la vérité, dans plusieurs marchés.
func Check(offers []float64, other float64, worlds, sellers int) {
	ways := []struct {
		name string
		by   Comparison
	}{{"tous les acheteurs", Everyone}, {"le même exemplaire", SameItem}, {"des exemplaires identiques", Twins}, {"la vérité", nil}}
	results := make([][][]float64, len(ways))
	for i := range results {
		results[i] = make([][]float64, len(offers))
		for j := range results[i] {
			results[i][j] = make([]float64, worlds)
		}
	}
	var wg sync.WaitGroup
	for k := range worlds {
		wg.Add(1)
		go func() {
			defer wg.Done()
			w := World{Sellers: sellers, Seed: int64(k + 1)}
			records := w.Trade()
			for i, way := range ways {
				for j, offer := range offers {
					if way.by == nil {
						results[i][j][k] = Truth(w, records, offer, other)
					} else {
						results[i][j][k] = Gap(records, way.by, offer, other)
					}
				}
			}
		}()
	}
	wg.Wait()
	fmt.Printf("Ce que rapporte une offre, par rapport à %.0f %%, en points du prix affiché :\n%-28s", 100*other, "on compare")
	for _, offer := range offers {
		fmt.Printf("%7.0f %%      ", 100*offer)
	}
	fmt.Println("|")
	for i, way := range ways {
		fmt.Printf("%-28s", way.name)
		for j := range offers {
			mean, margin := Mean(results[i][j])
			fmt.Printf("%+6.1f ± %.1f  ", 100*mean, 100*margin)
		}
		fmt.Println("|")
	}
}

func main() {
	Check([]float64{0.5, 0.8}, 0.65, 20, 20000)
}
