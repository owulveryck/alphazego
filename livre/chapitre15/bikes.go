package main

import (
	"fmt"
	"math/rand"

	"github.com/owulveryck/alphazego/livre/chapitre15/neural"
)

// Sale est la vente d'un vélo : trois indices, et le prix payé. Un indice vaut 1 pour
// oui, 0 pour non.
type Sale struct {
	Clues [3]float64 // une bonne marque ? récent ? abîmé ?
	Price float64
}

// hidden est le vélo que nous ne montrerons pas : une bonne marque, récent, et abîmé.
var hidden = []float64{1, 1, 1}

// Sell invente une vente. Un vélo vaut 300 €, plus 400 € pour la marque, plus 300 € s'il
// est récent, moins 200 € s'il est abîmé, à 50 € près. Le neurone ne verra jamais cette
// règle, seulement les prix.
func Sell(rng *rand.Rand) Sale {
	for {
		c := [3]float64{float64(rng.Intn(2)), float64(rng.Intn(2)), float64(rng.Intn(2))}
		if c[0]+c[1]+c[2] == 3 {
			continue // celui-là reste caché
		}
		price := 300 + 400*c[0] + 300*c[1] - 200*c[2]
		luck := 100*rng.Float64() - 50
		return Sale{c, price + luck}
	}
}

// Adjust corrige le neurone après une vente : chaque poids bouge d'un peu d'erreur, si
// son indice était là.
func Adjust(n *neural.Neuron, sale Sale, rate float64) {
	err := n.Sum(sale.Clues[:]) - sale.Price
	n.Start -= rate * err
	for i, clue := range sale.Clues {
		n.Weights[i] -= rate * err * clue
	}
}

// Bikes montre des ventes à un neurone, et ce qu'il en retient.
func Bikes(moments []int, seed int64) neural.Neuron {
	rng := rand.New(rand.NewSource(seed))
	n := neural.Neuron{Weights: make([]float64, 3), Start: 0}
	fmt.Println("ventes  départ  marque  récent  abîmé  vélo caché")
	seen := 0
	for _, moment := range moments {
		for ; seen < moment; seen++ {
			Adjust(&n, Sell(rng), 0.1)
		}
		fmt.Printf("%6d  %6.0f  %6.0f  %6.0f  %5.0f  %10.0f\n",
			seen, n.Start, n.Weights[0], n.Weights[1], n.Weights[2], n.Sum(hidden))
	}
	return n
}
