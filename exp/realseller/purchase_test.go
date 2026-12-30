package realseller

import (
	"math"
	"testing"

	"github.com/owulveryck/alphazego/decision"
)

// simple est un vendeur calculable à la main : il accepte une première offre à partir de
// 80 %, et demande 90 % en dessous. Il refuse les offres suivantes une fois sur deux, et
// vend sinon à quelqu'un d'autre.
func simple(s Situation) []float64 {
	p := make([]float64, replies)
	switch {
	case s.Round == 0 && s.Offer > .79:
		p[Accepts] = 1
	case s.Round == 0:
		p[Asks(.9)] = 1
	default:
		p[Refuses], p[Gone] = .5, .5
	}
	return p
}

func purchase(t *testing.T, change func(*Rules)) *Purchase {
	t.Helper()
	r := Rules{Seller: simple, Item: Item{Price: 100}, MaxOffers: 2, Budget: 1}
	if change != nil {
		change(&r)
	}
	p, err := NewPurchase(r)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// lottery accepte plus volontiers une offre haute, et mélange toutes les réponses.
func lottery(s Situation) []float64 {
	p := make([]float64, replies)
	p[Accepts] = float64(s.Offer * s.Offer)
	rest := 1 - p[Accepts]
	p[Refuses], p[Silent], p[Gone] = .4*rest, .1*rest, .1*rest
	p[Asks((float64(s.Offer)+1)/2)] = .4 * rest
	return p
}

func TestPurchase_Contract(t *testing.T) {
	for name, change := range map[string]func(*Rules){
		"simple":       nil,
		"loterie":      func(r *Rules) { r.Seller = lottery },
		"petit budget": func(r *Rules) { r.Seller, r.Budget = lottery, .6 },
		"gros budget":  func(r *Rules) { r.Seller, r.Budget = lottery, 1.5 },
	} {
		seen := map[string]bool{}
		var walk func(*Purchase)
		walk = func(p *Purchase) {
			if seen[p.ID()] {
				t.Fatalf("%s : identifiant %q en double", name, p.ID())
			}
			seen[p.ID()] = true
			moves, chances := p.PossibleMoves(), p.Probabilities()
			_, over := p.Gain()
			if over != (p.Evaluate() != decision.Undecided) || over != (len(moves) == 0) {
				t.Fatalf("%s, %q : terminé %v, %d suites", name, p.ID(), over, len(moves))
			}
			if (chances != nil) != (p.CurrentActor() == decision.Nature) {
				t.Fatalf("%s, %q : probabilités %v, acteur %d", name, p.ID(), chances, p.CurrentActor())
			}
			if chances != nil {
				var sum float64
				for _, c := range chances {
					sum += c
				}
				if len(chances) != len(moves) || math.Abs(sum-1) > 1e-6 {
					t.Fatalf("%s, %q : probabilités %v pour %d suites", name, p.ID(), chances, len(moves))
				}
			}
			for _, m := range moves {
				if m.PreviousActor() != p.CurrentActor() {
					t.Fatalf("%s, %q : joué par %d, attribué à %d", name, m.ID(), p.CurrentActor(), m.PreviousActor())
				}
				walk(m.(*Purchase))
			}
		}
		walk(purchase(t, change))
	}
}

func TestSolve(t *testing.T) {
	for name, tc := range map[string]struct {
		change func(*Rules)
		best   string
		gain   float64
	}{
		"offrir juste assez": {nil, "offrir 80 %", .2},
		"budget trop petit":  {func(r *Rules) { r.Budget = .7 }, "offrir 5 %", 0},
		"y tenir vraiment":   {func(r *Rules) { r.Budget = 1.3 }, "offrir 80 %", .5},
		"80 % est interdit": {func(r *Rules) {
			r.Known = func(s Situation) bool { return s.Offer < .79 }
		}, "offrir 5 %", .1}, // puis accepter 90 %
		"rien n'est permis": {func(r *Rules) {
			r.Known = func(Situation) bool { return false }
		}, "payer 100 %", 0},
		"rien n'est permis, budget trop petit": {func(r *Rules) {
			r.Known, r.Budget = func(Situation) bool { return false }, .9
		}, "renoncer", 0},
	} {
		p := purchase(t, tc.change)
		best := Solve(p)
		if best.Move.String() != tc.best || math.Abs(best.Gain-tc.gain) > 1e-9 {
			t.Errorf("%s : %s, gain %v ; attendu %s, %v", name, best.Move, best.Gain, tc.best, tc.gain)
		}
	}
}

// TestSolve_IsBest compare Solve à toutes les règles de la forme « offrir a, puis b ».
func TestSolve_IsBest(t *testing.T) {
	p := purchase(t, func(r *Rules) { r.Seller = lottery })
	gain := Solve(p).Gain
	var highest float64
	for a := 1; a < Steps; a++ {
		for b := a + 1; b <= Steps; b++ {
			highest = max(highest, Expected(p, func(p *Purchase) *Purchase {
				moves := p.PossibleMoves()
				for _, m := range moves {
					m := m.(*Purchase)
					offer, _ := m.Offer()
					if want := [...]int{a, b, 0}[p.offers]; !m.over && toStep(offer) == want {
						return m
					}
				}
				return moves[len(moves)-1].(*Purchase)
			}))
		}
	}
	if gain < highest || gain > highest+.05 {
		t.Errorf("gain %v, meilleure règle fixe %v", gain, highest)
	}
}

func TestSearch(t *testing.T) {
	for name, change := range map[string]func(*Rules){
		"simple":      nil,
		"loterie":     func(r *Rules) { r.Seller = lottery },
		"gros budget": func(r *Rules) { r.Seller, r.Budget = lottery, 1.5 },
	} {
		p := purchase(t, change)
		best := Solve(p).Gain
		if got := value(Search(p, 20000)); got < best-.005 {
			t.Errorf("%s : gain %.4f avec MCTS, %.4f au mieux", name, got, best)
		}
	}
}

func TestPurchase_Observe(t *testing.T) {
	p := purchase(t, nil)
	if _, ok := p.Offer(); ok || p.String() != "faire une première offre" {
		t.Errorf("au départ : %s", p)
	}
	offered := p.PossibleMoves()[9].(*Purchase)
	for reply, want := range map[Reply]string{
		Refuses: "le vendeur refuse", Asks(.8): "le vendeur demande 80 %", Accepts: "payer 50 %", Gone: "renoncer",
	} {
		if got := offered.Observe(reply); got.String() != want {
			t.Errorf("%s : %q, %q attendu", reply, got, want)
		}
	}
	if price, ok := offered.Observe(Accepts).Paid(); price != .5 || !ok {
		t.Errorf("prix payé %v, %v", price, ok)
	}
	if _, ok := offered.Observe(Gone).Paid(); ok {
		t.Error("vendu à quelqu'un d'autre : rien n'est payé")
	}
	// Après une contre-offre à 80 %, l'acheteur peut offrir de 55 à 75 %, ou payer 80 %.
	moves := offered.Observe(Asks(.8)).PossibleMoves()
	if len(moves) != 6 || moves[0].(*Purchase).String() != "offrir 55 %" || moves[5].(*Purchase).String() != "payer 80 %" {
		t.Errorf("%v", moves)
	}
	// Après un refus, le prix affiché reste possible.
	moves = offered.Observe(Refuses).PossibleMoves()
	if len(moves) != 10 || moves[9].(*Purchase).String() != "payer 100 %" {
		t.Errorf("%v", moves)
	}
	// Refuser une nouvelle offre annule la contre-offre à 80 % : il ne reste que le prix
	// affiché.
	again := offered.Observe(Asks(.8)).PossibleMoves()[1].(*Purchase)
	if moves = again.Observe(Refuses).PossibleMoves(); len(moves) != 1 || moves[0].(*Purchase).String() != "payer 100 %" {
		t.Errorf("%v", moves)
	}
	// L'acheteur n'offre jamais plus que son budget.
	moves = purchase(t, func(r *Rules) { r.Budget = .6 }).PossibleMoves()
	if len(moves) != 13 || moves[11].(*Purchase).String() != "offrir 60 %" || moves[12].(*Purchase).String() != "renoncer" {
		t.Errorf("%v", moves)
	}
}

func TestEvaluator(t *testing.T) {
	p := purchase(t, func(r *Rules) { r.Budget = 2 })
	_, value := Evaluator{}.Evaluate(p)
	if value[Buyer] != .5 { // payer le prix affiché : un gain de 1 sur un budget de 2
		t.Errorf("valeur %v", value)
	}
	if v := (Evaluator{}).EvaluateTerminal(p); v != nil {
		t.Errorf("achat en cours : %v", v)
	}
}

func TestNewPurchase_Errors(t *testing.T) {
	good := Rules{Seller: simple, Item: Item{Price: 100}, MaxOffers: 1, Budget: 1}
	for name, change := range map[string]func(*Rules){
		"sans vendeur": func(r *Rules) { r.Seller = nil },
		"sans prix":    func(r *Rules) { r.Item.Price = 0 },
		"sans offre":   func(r *Rules) { r.MaxOffers = 0 },
		"budget nul":   func(r *Rules) { r.Budget = 0 },
		"budget NaN":   func(r *Rules) { r.Budget = math.NaN() },
	} {
		r := good
		change(&r)
		if _, err := NewPurchase(r); err == nil {
			t.Errorf("%s : erreur attendue", name)
		}
	}
}
