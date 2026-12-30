package realseller_test

import (
	"fmt"
	"math/rand"

	"github.com/owulveryck/alphazego/exp/realseller"
)

// Dans ce petit monde, les vendeurs acceptent à partir de 70 % du prix affiché et
// refusent en dessous. Le réseau l'apprend en regardant des négociations, puis
// l'acheteur en déduit la meilleure offre.
func Example() {
	rng := rand.New(rand.NewSource(1))
	examples := make([]realseller.Example, 30000)
	for i := range examples {
		offer := float32(1+rng.Intn(realseller.Steps)) / realseller.Steps
		e := realseller.Example{Reply: realseller.Refuses}
		e.Situation = realseller.Situation{Item: realseller.Item{Price: 100}, Offer: offer, First: offer, Ask: 1}
		if offer > 0.69 {
			e.Reply, e.Saving = realseller.Accepts, 1-offer
		}
		examples[i] = e
	}
	seller, err := realseller.Train(examples, realseller.Config{Hidden: []int{16}, Epochs: 2, Batch: 32, Rate: 0.3}, nil)
	if err != nil {
		fmt.Println(err)
		return
	}
	purchase, err := realseller.NewPurchase(realseller.Rules{
		Seller: seller.Respond, Known: seller.Known, Item: realseller.Item{Price: 100}, MaxOffers: 1, Budget: 1,
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	best := realseller.Solve(purchase)
	fmt.Printf("%s : un gain de %.0f %% en moyenne\n", best.Move, 100*best.Gain)
	// Output: offrir 70 % : un gain de 30 % en moyenne
}
