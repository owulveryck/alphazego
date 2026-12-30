package haggling

import (
	"math"
	"math/rand"
	"slices"
	"testing"

	"github.com/owulveryck/alphazego/decision"
)

func mustNew(t *testing.T, change func(*Params)) *Haggling {
	t.Helper()
	p := DefaultParams()
	if change != nil {
		change(&p)
	}
	h, err := New(p)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

// small est un marchandage assez petit pour en parcourir toutes les suites sans
// mémoire.
func small(p *Params) {
	p.Steps, p.MaxOffers, p.Lowest = 10, 3, 0.4
	p.Floor = [2]float64{0.6, 0.9}
}

func TestNew_InvalidParams(t *testing.T) {
	nan := math.NaN()
	for name, change := range map[string]func(*Params){
		"un seul pas":       func(p *Params) { p.Steps = 1 },
		"aucune offre":      func(p *Params) { p.MaxOffers = 0 },
		"budget":            func(p *Params) { p.Budget = 11 },
		"budget NaN":        func(p *Params) { p.Budget = nan },
		"plus basse offre":  func(p *Params) { p.Lowest = -0.1 },
		"minimum nul":       func(p *Params) { p.Floor[0] = 0 },
		"minimums inversés": func(p *Params) { p.Floor = [2]float64{0.9, 0.6} },
		"minimum trop haut": func(p *Params) { p.Floor[1] = 1.2 },
		"minimum NaN":       func(p *Params) { p.Floor[0] = nan },
		"pas trop larges":   func(p *Params) { p.Steps, p.Floor = 2, [2]float64{0.1, 0.2} },
		"ancrage":           func(p *Params) { p.Anchoring = 1.5 },
		"concession":        func(p *Params) { p.Concession = -1 },
		"impatience":        func(p *Params) { p.Impatience = nan },
		"vexation":          func(p *Params) { p.Offense = 2 },
	} {
		p := DefaultParams()
		change(&p)
		if _, err := New(p); err == nil {
			t.Errorf("%s : erreur attendue pour %+v", name, p)
		}
	}
}

// walk visite tous les états, sans mémoire.
func walk(h *Haggling, visit func(*Haggling)) {
	visit(h)
	for _, m := range h.PossibleMoves() {
		walk(m.(*Haggling), visit)
	}
}

func TestStateContract(t *testing.T) {
	for _, budget := range []float64{1, 0.75} {
		seen := map[string]bool{}
		walk(mustNew(t, func(p *Params) { small(p); p.Budget = budget }), func(h *Haggling) {
			if seen[h.ID()] {
				t.Fatalf("identifiant %q en double", h.ID())
			}
			seen[h.ID()] = true
			if sum := total(h.belief); math.Abs(sum-1) > 1e-12 {
				t.Fatalf("%q : croyance de somme %v", h.ID(), sum)
			}
			moves, chances := h.PossibleMoves(), h.Probabilities()
			_, over := h.Saving()
			if done := h.Evaluate() != decision.Undecided; done != over || done != (len(moves) == 0) {
				t.Fatalf("%q : terminal %v, %d suites, gain connu %v", h.ID(), done, len(moves), over)
			}
			if (chances != nil) != (h.CurrentActor() == decision.Nature) {
				t.Fatalf("%q : probabilités %v pour l'acteur %d", h.ID(), chances, h.CurrentActor())
			}
			if chances != nil && (len(chances) != len(moves) || math.Abs(total(chances)-1) > 1e-12) {
				t.Fatalf("%q : probabilités %v pour %d suites", h.ID(), chances, len(moves))
			}
			for _, m := range moves {
				next := m.(*Haggling)
				if next.PreviousActor() != h.CurrentActor() {
					t.Fatalf("%q → %q : acteur précédent %d, %d attendu", h.ID(), next.ID(), next.PreviousActor(), h.CurrentActor())
				}
				if next.phase == answering && (next.last <= h.last && h.offers > 0 || next.last >= h.ask) {
					t.Fatalf("%q : offre de %d après %d, prix demandé %d", next.ID(), next.last, h.last, h.ask)
				}
				if next.phase == bought && float64(next.last) > budget*10+1e-9 {
					t.Fatalf("%q : achat à %d au-dessus du budget", next.ID(), next.last)
				}
				if next.ask > h.ask {
					t.Fatalf("%q : le prix demandé remonte de %d à %d", next.ID(), h.ask, next.ask)
				}
			}
		})
		if len(seen) < 100 {
			t.Errorf("%d états seulement", len(seen))
		}
	}
}

func total(xs []float64) (sum float64) {
	for _, x := range xs {
		sum += x
	}
	return sum
}

// TestAnswer vérifie les règles du vendeur sur des cas calculés à la main.
func TestAnswer(t *testing.T) {
	start := mustNew(t, nil) // 20 pas de 5 %, ancrage 0.3, concession 0.4
	offer := func(h *Haggling, steps int) *Haggling { return h.offer(steps) }
	for _, c := range []struct {
		name    string
		h       *Haggling
		floor   int
		ask     int
		accept  bool
		rupture float64
	}{
		// 20 - 0.4*(20-16) = 18.4, arrondi à 19. Offre au minimum : rien de vexant.
		{"au minimum", offer(start, 16), 16, 19, false, 0.05},
		// Ancrage : minimum 16 - 0.3*8 = 13.6 ; 20 - 0.4*6.4 = 17.44, arrondi à 18.
		// Vexation : 0.5*(16-8)/16.
		{"basse", offer(start, 8), 16, 18, false, 0.05 + 0.25},
		{"acceptée", offer(start, 19), 16, 19, true, 0},
	} {
		ask, accept, rupture := c.h.answer(c.floor)
		if ask != c.ask || accept != c.accept || math.Abs(rupture-c.rupture) > 1e-12 {
			t.Errorf("%s : prix %d, accepté %v, rupture %v ; %d, %v, %v attendus",
				c.name, ask, accept, rupture, c.ask, c.accept, c.rupture)
		}
	}

	// L'ancrage vient de la première offre, pas des suivantes. À la dernière, le
	// vendeur donne son meilleur prix : ceil(13.6) = 14.
	h := offer(start, 8)
	h.ask, h.offers = 17, 3
	last := h.offer(12)
	if ask, accept, _ := last.answer(16); ask != 14 || accept {
		t.Errorf("dernière offre : prix %d, accepté %v ; 14 et refus attendus", ask, accept)
	}
}

func TestBelief(t *testing.T) {
	// Sans ancrage, une contre-offre exclut les minimums qui en donneraient une autre.
	h := mustNew(t, func(p *Params) { p.Anchoring = 0 }).offer(12)
	for _, m := range h.PossibleMoves() {
		next := m.(*Haggling)
		if next.phase != deciding {
			continue
		}
		for i, b := range next.belief {
			ask, _, _ := h.answer(12 + i)
			if (b > 0) != (ask == next.ask) {
				t.Errorf("contre-offre %d : probabilité %v pour le minimum %d, qui répondrait %d", next.ask, b, 12+i, ask)
			}
		}
	}
}

// TestSeller compare deux calculs indépendants : la moyenne exacte, et des
// marchandages simulés avec des vendeurs qui ont chacun leur secret.
func TestSeller(t *testing.T) {
	start := mustNew(t, nil)
	solver := NewSolver()
	rng := rand.New(rand.NewSource(1))
	const n = 40000
	var sum, squares, deals float64
	for range n {
		seller, h := NewSeller(start, rng), start
		if f := seller.Floor(start); f < 0.6-1e-9 || f > 0.95+1e-9 {
			t.Fatalf("minimum %v hors des bornes", f)
		}
		for h.Evaluate() == decision.Undecided {
			if h.CurrentActor() == decision.Nature {
				h = seller.Answer(h)
			} else {
				h, _ = solver.Best(h)
			}
		}
		saving, _ := h.Saving()
		sum += saving
		squares += saving * saving
		if h.Bought() {
			deals++
		}
	}
	want := Expected(start, solver.Strategy)
	mean := sum / n
	if sd := math.Sqrt((squares/n - mean*mean) / n); math.Abs(mean-want.Saving) > 4*sd {
		t.Errorf("gain simulé %v, %v attendu (écart-type %v)", mean, want.Saving, sd)
	}
	if got := deals / n; math.Abs(got-want.Deal) > 0.01 {
		t.Errorf("part de ventes simulée %v, %v attendue", got, want.Deal)
	}
}

func TestSeller_Unknown(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("un vendeur impossible devrait être refusé")
		}
	}()
	h := mustNew(t, func(p *Params) { p.Floor = [2]float64{0.6, 0.6}; p.Anchoring = 0 })
	(&Seller{floor: 19, rng: rand.New(rand.NewSource(1))}).Answer(h.offer(6))
}

func TestObserve(t *testing.T) {
	start := mustNew(t, nil)
	h := start.offer(9)
	var asks []int
	for _, m := range h.PossibleMoves() {
		if n := m.(*Haggling); n.phase == deciding {
			asks = append(asks, n.ask)
			got, expected := h.Observe(n.Ask())
			if !expected || got.ID() != n.ID() || !slices.Equal(got.belief, n.belief) {
				t.Errorf("réponse prévue %v : état %q, %v ; %q attendu", n, got.ID(), expected, n.ID())
			}
		}
	}
	// Une réponse imprévue garde le vrai prix, et la croyance de la plus proche.
	low := slices.Min(asks)
	got, expected := h.Observe(0.6)
	nearest, _ := h.Observe(float64(low) / 20)
	if expected || got.ask != 12 || !slices.Equal(got.belief, nearest.belief) {
		t.Errorf("réponse à 60 %% : %q, prix %d, prévue %v", got.ID(), got.ask, expected)
	}
	if got.CurrentActor() != Buyer || got.PreviousActor() != decision.Nature {
		t.Errorf("après une réponse, c'est à l'acheteur : acteurs %d puis %d", got.PreviousActor(), got.CurrentActor())
	}
	// Hors des limites, le prix est ramené entre l'offre et le dernier prix.
	if got, _ := h.Observe(0.1); got.ask != 10 {
		t.Errorf("prix sous l'offre : %d, 10 attendu", got.ask)
	}
	if got, _ := h.Observe(3); got.ask != 20 {
		t.Errorf("prix au-dessus du précédent : %d, 20 attendu", got.ask)
	}
	// Entre deux pas, le prix est arrondi vers le haut : à 86 %, il demande 90 %.
	if got, _ := h.Observe(0.86); got.ask != 18 {
		t.Errorf("prix entre deux pas : %d, 18 attendu", got.ask)
	}
	// Si le modèle prévoyait un accord certain, une contre-offre n'apprend rien.
	sure := mustNew(t, func(p *Params) { p.Floor[1] = 0.8 })
	if got, expected := sure.offer(19).Observe(1); expected || !slices.Equal(got.belief, sure.belief) {
		t.Errorf("croyance %v, prévue %v ; croyance inchangée attendue", got.belief, expected)
	}
}

func TestDescription(t *testing.T) {
	start := mustNew(t, func(p *Params) { p.Budget = 0.8 })
	if _, ok := start.Offer(); ok || start.String() != "le vendeur demande 100 %" {
		t.Errorf("départ : %v, offre %v", start, ok)
	}
	leave := start.accept().(*Haggling)
	if leave.String() != "pas de vente" || leave.Bought() || leave.PreviousActor() != Buyer {
		t.Errorf("prix au-dessus du budget : %v", leave)
	}
	h, _ := start.offer(12).Observe(0.7)
	deal := h.accept().(*Haggling)
	saving, _ := deal.Saving()
	if deal.String() != "achat à 70 %" || !deal.Bought() || math.Abs(saving-0.1) > 1e-12 {
		t.Errorf("achat : %v, gain %v", deal, saving)
	}
	if _, ok := start.Saving(); ok {
		t.Error("gain connu avant la fin")
	}
	if values := (Evaluator{}).EvaluateTerminal(start); values != nil {
		t.Errorf("gains %v pour un état en cours", values)
	}
}
