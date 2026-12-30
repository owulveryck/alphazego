package neural

import (
	"fmt"
	"math/rand"
	"testing"
)

// BenchmarkTrain mesure la vitesse d'apprentissage. Un grand lot utilise tous les cœurs.
func BenchmarkTrain(b *testing.B) {
	for _, size := range []int{chunk, 256} {
		b.Run(fmt.Sprintf("lot de %d", size), func(b *testing.B) {
			n, err := New(100, []int{128, 64}, 24, 1, rand.New(rand.NewSource(1)))
			if err != nil {
				b.Fatal(err)
			}
			batch := randomBatch(rand.New(rand.NewSource(2)), size, 100, 24, 1)
			for b.Loop() {
				if _, err := n.Train(batch, 0.001, 0); err != nil {
					b.Fatal(err)
				}
			}
			b.ReportMetric(float64(size*b.N)/b.Elapsed().Seconds(), "exemples/s")
		})
	}
}
