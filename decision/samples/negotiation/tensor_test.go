package negotiation

import (
	"fmt"
	"math"
	"testing"
)

func TestFeatures(t *testing.T) {
	start := mustNew(t, params(10, 3, 0.9, 0.8, 0.15, 0.25))
	offer := start.propose(7)
	counter := offer.reject()
	reply := counter.propose(6)
	for _, tc := range []struct {
		name  string
		state *Negotiation
		want  []float64
	}{
		{"A propose", start, []float64{0, 0, 0, 1, 0, 0, 0.9, 1, 0.9, 0.15, 0, 0.8, 1, 0.8, 0.25, 0}},
		{"B répond à 7/3", offer, []float64{1, 0, 0, 1, 0, 0, 0.8, 1, 0.8, 0.25, 0.3, 0.9, 1, 0.9, 0.15, 0.7}},
		{"B propose au tour 2", counter, []float64{0, 0, 1, 0, 0, 0, 0.8, 0.8, 0.64, 0.25, 0, 0.9, 0.9, 0.81, 0.15, 0}},
		{"A répond à 4/6", reply, []float64{1, 0, 1, 0, 0, 0, 0.9, 0.9, 0.81, 0.15, 0.36, 0.8, 0.8, 0.64, 0.25, 0.48}},
	} {
		got := tc.state.Features()
		if len(got) != len(tc.want) {
			t.Fatalf("%s : %d nombres, %d attendus", tc.name, len(got), len(tc.want))
		}
		for i, x := range got {
			if math.Abs(float64(x)-tc.want[i]) > 1e-6 {
				t.Errorf("%s : nombre %d = %v, attendu %v", tc.name, i, x, tc.want[i])
			}
		}
	}
}

// Deux situations différentes ne doivent pas se confondre pour le réseau, et
// chaque coup doit correspondre à une seule sortie.
func TestTensorContract(t *testing.T) {
	start := mustNew(t, params(5, 4, 0.9, 0.8, 0.15, 0.25))
	seen := map[string]string{}
	walk(start, func(n *Negotiation) {
		if n.Evaluate() != 0 {
			return
		}
		features := n.Features()
		shape := n.FeatureShape()
		if len(features) != shape[0]*shape[1]*shape[2] {
			t.Fatalf("%v : %d nombres pour une forme %v", n, len(features), shape)
		}
		for i, x := range features {
			if !(x >= 0 && x <= 1) {
				t.Errorf("%v : nombre %d = %v hors de [0, 1]", n, i, x)
			}
		}
		key := fmt.Sprint(features)
		if id, ok := seen[key]; ok && id != n.ID() {
			t.Errorf("états %s et %s confondus", id, n.ID())
		}
		seen[key] = n.ID()

		actions := map[int]bool{}
		for i, move := range n.PossibleMoves() {
			action := move.(*Negotiation).LastAction()
			want := i // garder i unités
			if n.phase == responding {
				want = n.params.Units + 1 + i // accepter, refuser
			}
			if action != want || action >= n.ActionSize() || actions[action] {
				t.Errorf("%v : coup %d, action %d, attendue %d", n, i, action, want)
			}
			actions[action] = true
		}
	})
}

// Au-delà de 5 offres, l'horizon n'est plus distingué, mais rien ne déborde.
func TestFeatures_LongHorizon(t *testing.T) {
	f := mustNew(t, params(10, 50, 0.9, 0.9, 0, 0)).Features()
	if f[roundFeatures] != 1 || len(f) != featureCount {
		t.Errorf("features = %v", f)
	}
}
