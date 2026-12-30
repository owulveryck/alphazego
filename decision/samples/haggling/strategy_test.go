package haggling

import (
	"math"
	"testing"

	"github.com/owulveryck/alphazego/decision"
)

// exhaustive calcule le gain optimal sans mémoire ni [Solver].
func exhaustive(h *Haggling) float64 {
	if saving, ok := h.Saving(); ok {
		return saving
	}
	chances := h.Probabilities()
	best, mean := math.Inf(-1), 0.0
	for i, m := range h.PossibleMoves() {
		v := exhaustive(m.(*Haggling))
		best = max(best, v)
		if chances != nil {
			mean += chances[i] * v
		}
	}
	if chances != nil {
		return mean
	}
	return best
}

func TestSolver(t *testing.T) {
	for _, budget := range []float64{1, 0.8} {
		h := mustNew(t, func(p *Params) { small(p); p.Budget = budget })
		s := NewSolver()
		_, got := s.Best(h)
		if want := exhaustive(h); math.Abs(got-want) > 1e-12 {
			t.Errorf("budget %v : gain %v, %v attendu", budget, got, want)
		}
		if value := s.Value(h); value != got || s.Len() == 0 {
			t.Errorf("Value = %v après %d états, %v attendu", value, s.Len(), got)
		}
		if played := Expected(h, s.Strategy).Saving; math.Abs(played-got) > 1e-12 {
			t.Errorf("gain obtenu en suivant la solution : %v, %v attendu", played, got)
		}
	}
}

func TestSolver_BeatsRules(t *testing.T) {
	for _, anchoring := range []float64{0, 0.3, 0.5} {
		h := mustNew(t, func(p *Params) { p.Anchoring = anchoring })
		_, best := NewSolver().Best(h)
		for x := 0.3; x < 1.001; x += 0.05 {
			for name, s := range map[string]Strategy{"Voss": Voss(x), "moitié": SplitDifference(x)} {
				if got := Expected(h, s); got.Saving > best+1e-12 || got.Deal < 0 || got.Deal > 1+1e-12 {
					t.Errorf("ancrage %v, %s à %.2f : %+v, au plus %v attendu", anchoring, name, x, got, best)
				}
			}
		}
	}
}

func TestSearch_NearOptimal(t *testing.T) {
	for _, anchoring := range []float64{0, 0.5} {
		h := mustNew(t, func(p *Params) { p.Anchoring = anchoring })
		_, best := NewSolver().Best(h)
		// La recherche ne dépend que de la situation : inutile de la refaire.
		search, known := Search(30000), map[string]decision.State{}
		got := Expected(h, func(h *Haggling) decision.State {
			if known[h.ID()] == nil {
				known[h.ID()] = search(h)
			}
			return known[h.ID()]
		})
		if got.Saving < 0.97*best {
			t.Errorf("ancrage %v : gain %v, au moins 97 %% de %v attendu", anchoring, got.Saving, best)
		}
	}
}

// refuse suit une stratégie face à un vendeur qui répond toujours les prix donnés,
// et retourne les offres successives.
func refuse(h *Haggling, s Strategy, asks ...float64) (offers []int, end *Haggling) {
	for {
		h = s(h).(*Haggling)
		if h.phase != answering {
			return offers, h
		}
		offers = append(offers, h.last)
		h, _ = h.Observe(asks[0])
		asks = asks[1:]
	}
}

func TestRules(t *testing.T) {
	hundred := func(p *Params) { p.Steps = 100 }
	for _, c := range []struct {
		name   string
		s      Strategy
		asks   []float64
		offers []int
		price  int
	}{
		// 65, 85, 95 et 100 % de 80, puis le dernier prix du vendeur.
		{"Voss", Voss(0.8), []float64{0.95, 0.92, 0.90, 0.88}, []int{52, 68, 76, 80}, 88},
		// Le vendeur descend à 70 : il ne faut pas lui offrir 76.
		{"Voss, bon prix", Voss(0.8), []float64{0.95, 0.70}, []int{52, 68}, 70},
		// (60+90)/2, (75+85)/2, (80+84)/2.
		{"moitié", SplitDifference(0.6), []float64{0.90, 0.85, 0.84, 0.83}, []int{60, 75, 80, 82}, 83},
	} {
		offers, end := refuse(mustNew(t, hundred), c.s, c.asks...)
		if len(offers) != len(c.offers) {
			t.Fatalf("%s : offres %v, %v attendues", c.name, offers, c.offers)
		}
		for i := range offers {
			if offers[i] != c.offers[i] {
				t.Errorf("%s : offres %v, %v attendues", c.name, offers, c.offers)
				break
			}
		}
		if !end.Bought() || end.last != c.price {
			t.Errorf("%s : %v, achat à %d %% attendu", c.name, end, c.price)
		}
	}
	// Une cible très basse est ramenée à la première offre permise.
	if offers, _ := refuse(mustNew(t, nil), Voss(0.1), 0.9, 0.8, 0.7, 0.7); offers[0] != 6 || offers[1] != 7 {
		t.Errorf("offres %v, 6 puis 7 attendues", offers)
	}
}

func TestBelieving(t *testing.T) {
	h := mustNew(t, nil)
	_, best := NewSolver().Best(h)
	if got := Expected(h, Believing(h, NewSolver().Strategy)).Saving; math.Abs(got-best) > 1e-12 {
		t.Errorf("sans erreur sur le vendeur : gain %v, %v attendu", got, best)
	}
	// Prendre un vendeur susceptible pour un vendeur placide coûte cher : les
	// premières offres sont trop basses.
	touchy := mustNew(t, func(p *Params) { p.Offense = 1 })
	calm := mustNew(t, func(p *Params) { p.Offense = 0.1 })
	_, best = NewSolver().Best(touchy)
	if got := Expected(touchy, Believing(calm, NewSolver().Strategy)).Saving; got > 0.6*best {
		t.Errorf("gain %v en se trompant de vendeur, moins de 60 %% de %v attendu", got, best)
	}
	// Après une réponse imprévue, tout l'historique doit encore être relu.
	odd, _ := h.offer(9).Observe(0.6)
	var seen *Haggling
	Believing(h, func(b *Haggling) decision.State { seen = b; return b.accept() })(odd)
	if seen.ID() != odd.ID() || seen.offers != 1 {
		t.Errorf("historique relu : %q, %q attendu", seen.ID(), odd.ID())
	}
}
