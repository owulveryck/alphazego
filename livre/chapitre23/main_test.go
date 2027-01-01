package main

import (
	"math/rand"
	"testing"

	"github.com/owulveryck/alphazego/livre/chapitre23/sellers"
)

// Le vendeur inventé ne dit jamais oui à 60 %, et ne laisse presque jamais tomber. Les
// vrais, si.
func TestInventedAndReal(t *testing.T) {
	study, _, err := sellers.Read()
	if err != nil {
		t.Fatal(err)
	}
	a, b := invented(12), real(study, 12)
	if a[0] != 0 || b[0] < 20 || a[1] > 20 || b[1] < 30 {
		t.Errorf("inventé %v, vrais %v", a, b)
	}
}

// Avec peu de réponses, le réseau est moins surpris que le cahier.
func TestTrain(t *testing.T) {
	study, exam, err := sellers.Read()
	if err != nil {
		t.Fatal(err)
	}
	rng := rand.New(rand.NewSource(1))
	some := sellers.Sample(study, 1000, rng)
	net, _ := Train(some, sellers.Sample(study, 250, rng), 1)
	if network, notebook := sellers.Surprise(exam, net.Predict), sellers.Surprise(exam, sellers.Notebook(some)); network >= notebook {
		t.Errorf("réseau %v, cahier %v", network, notebook)
	}
}

func ExampleHonest() {
	exam := []sellers.Count{{Situation: sellers.Situation{Offer: 10}, Total: 2000, Replies: [sellers.Replies]float64{500, 1500}}}
	Honest(exam, func(sellers.Situation) []float64 { return []float64{0.24, 0.76} })
	// Output:
	// annoncé      24%
	// arrivé       25%
	// milliers       2
}

// Un petit entraînement écrit le tableau, et retourne le réseau de la dernière ligne.
func TestProgress(t *testing.T) {
	study, exam, err := sellers.Read()
	if err != nil {
		t.Fatal(err)
	}
	if testing.Short() {
		t.Skip("quelques secondes")
	}
	if net := Progress(study, exam, []int{1000}); sellers.Surprise(exam, net.Predict) > 1.42 {
		t.Error("le réseau qui a tout étudié devrait être le moins surpris")
	}
}
