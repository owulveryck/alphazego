package neural

import (
	"fmt"
	"math"
	"math/rand"
	"testing"
)

// Un neurone additionne ses entrées, chacune avec son poids.
func ExampleNeuron() {
	n := Neuron{Weights: []float64{2, 3}, Start: 1}
	fmt.Println(n.Sum([]float64{1, 0}), n.Sum([]float64{1, 1}))
	// Output: 3 6
}

// Les notes 2, 1 et 0 deviennent des parts. Une action interdite n'a rien.
func ExampleShares() {
	fmt.Printf("%.2f\n", Shares([]float64{2, 1, 0}, []bool{true, true, true}))
	fmt.Printf("%.2f\n", Shares([]float64{2, 1, 0}, []bool{false, true, true}))
	// Output:
	// [0.67 0.24 0.09]
	// [0.00 0.73 0.27]
}

func ExampleSquash() {
	fmt.Printf("%.2f %.2f %.2f\n", Squash(-2), Squash(0), Squash(2))
	// Output: 0.12 0.50 0.88
}

// samples retourne des leçons au hasard, avec des actions interdites.
func samples(rng *rand.Rand) []Lesson {
	var all []Lesson
	for range 4 {
		lesson := Lesson{Allowed: []bool{true, false, true, true}, Policy: []float64{0.7, 0, 0.3, 0}, Value: rng.Float64()}
		for range 6 {
			lesson.Inputs = append(lesson.Inputs, float64(rng.Intn(2)))
		}
		all = append(all, lesson)
	}
	return all
}

// Chaque nombre est bougé un tout petit peu, et l'on compare ce que fait la perte avec
// ce que le calcul annonce.
func TestNetwork_Gradient(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	n, all := New(6, 5, 4, rng), samples(rng)
	blame := n.Gradient(all).Numbers()
	const h = 1e-5
	for i, w := range n.Numbers() {
		old := *w
		*w = old + h
		up := n.Loss(all)
		*w = old - h
		down := n.Loss(all)
		*w = old
		if measured := (up - down) / (2 * h); math.Abs(measured-*blame[i]) > 1e-7 {
			t.Errorf("nombre %d : mesuré %v, calculé %v", i, measured, *blame[i])
		}
	}
}

// Une correction réduit la perte.
func TestNetwork_Learn(t *testing.T) {
	rng := rand.New(rand.NewSource(2))
	n, all := New(6, 5, 4, rng), samples(rng)
	for range 100 {
		before := n.Loss(all)
		n.Learn(all, 0.05)
		if after := n.Loss(all); after > before {
			t.Fatalf("la perte monte de %v à %v", before, after)
		}
	}
}
