package haggling

import (
	"math"
	"math/rand"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/owulveryck/alphazego/decision"
)

// blurry est un vendeur aux réponses floues.
func blurry(p *Params) { p.Noise = 0.2 }

func TestNoise(t *testing.T) {
	start := mustNew(t, blurry)
	// Minimum 16, première offre 8 : la règle donne 18 (voir TestAnswer), et 30 %
	// de risque de rupture. Le prix en tête va de 1 à 20.
	a := start.sellers[4].answer(start.offer(8))
	var total float64
	for ask := 1; ask <= 20; ask++ {
		total += math.Pow(0.2, math.Abs(float64(ask-18)))
	}
	for _, c := range []struct {
		name      string
		got, want float64
	}{
		{"la règle", a.counter(18), 0.7 / total},
		{"un pas à côté", a.counter(19), 0.7 * 0.2 / total},
		{"trois pas à côté", a.counter(15), 0.7 * 0.008 / total},
		{"accord", a.accept, math.Pow(0.2, 10) / 0.8 / total}, // 8 est à 10 pas de 18
	} {
		if math.Abs(c.got-c.want) > 1e-7 {
			t.Errorf("%s : probabilité %v, %v attendue", c.name, c.got, c.want)
		}
	}
	// Une offre de 19 : la règle donne 19 (18.4 arrondi). Elle n'est refusée que si
	// le flou remonte le prix à 20.
	total = 0
	for ask := 1; ask <= 20; ask++ {
		total += math.Pow(0.2, math.Abs(float64(ask-19)))
	}
	if a := start.sellers[4].answer(start.offer(19)); math.Abs(a.accept-(1-0.2/total)) > 1e-12 {
		t.Errorf("offre au prix de la règle : accord %v, %v attendu", a.accept, 1-0.2/total)
	}
	// Quelle que soit l'offre, les probabilités font 1 et aucune réponse n'est exclue.
	for _, s := range start.sellers {
		for offer := 6; offer < 20; offer++ {
			a := s.answer(start.offer(offer))
			sum := a.accept + a.leave
			for ask := offer + 1; ask <= 20; ask++ {
				if a.counter(ask) <= 0 {
					t.Fatalf("minimum %d, offre %d : contre-offre %d impossible", s.floor, offer, ask)
				}
				sum += a.counter(ask)
			}
			if a.accept <= 0 || a.leave <= 0 || math.Abs(sum-1) > 1e-12 {
				t.Fatalf("minimum %d, offre %d : accord %v, rupture %v, somme %v", s.floor, offer, a.accept, a.leave, sum)
			}
		}
	}
	// Aucune contre-offre n'est donc imprévue.
	if _, expected := start.offer(9).Observe(0.6); !expected {
		t.Error("contre-offre imprévue malgré le flou")
	}
}

func TestNewAgainst(t *testing.T) {
	p := DefaultParams()
	calm, touchy := p.Habits, p.Habits
	calm.Offense, touchy.Offense = 0, 1
	touchy.Floor = [2]float64{0.8, 0.8}
	h, err := NewAgainst(p, []Candidate{{calm, 3}, {touchy, 1}})
	if err != nil {
		t.Fatal(err)
	}
	if got := total(h.belief[:8]); len(h.belief) != 9 || math.Abs(got-0.75) > 1e-12 {
		t.Fatalf("croyance %v : 0.75 attendu pour le premier vendeur", h.belief)
	}
	// Le risque de rupture est la moyenne des deux vendeurs, pesée 3 contre 1.
	leave := func(b Habits) float64 {
		q := p
		q.Habits = b
		alone, err := New(q)
		if err != nil {
			t.Fatal(err)
		}
		probabilities := alone.offer(8).Probabilities()
		return probabilities[len(probabilities)-1]
	}
	probabilities := h.offer(8).Probabilities()
	if got, want := probabilities[len(probabilities)-1], 0.75*leave(calm)+0.25*leave(touchy); math.Abs(got-want) > 1e-12 {
		t.Errorf("rupture %v, %v attendue", got, want)
	}

	bad := p.Habits
	bad.Noise = 1
	for name, candidates := range map[string][]Candidate{
		"aucun vendeur":        nil,
		"probabilités nulles":  {{p.Habits, 0}},
		"probabilité négative": {{p.Habits, 1}, {p.Habits, -0.5}},
		"probabilité NaN":      {{p.Habits, math.NaN()}},
		"probabilité infinie":  {{p.Habits, math.Inf(1)}},
		"habitudes invalides":  {{bad, 1}},
	} {
		if _, err := NewAgainst(p, candidates); err == nil {
			t.Errorf("%s : erreur attendue", name)
		}
	}
}

func TestParseRecord(t *testing.T) {
	r, err := ParseRecord(" 1000  600 900 700,5 Non")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(r.Offers, []float64{0.6, 0.7005}) || !slices.Equal(r.Asks, []float64{0.9}) || r.Accepted {
		t.Errorf("négociation lue : %+v", r)
	}
	if r, err = ParseRecord("200 100 180"); err != nil || len(r.Offers) != 1 || len(r.Asks) != 1 {
		t.Errorf("acheteur parti : %+v, %v", r, err)
	}
	for _, line := range []string{
		"", "1000", "1000 600", "1000 600 900 700", "1000 oui 900", "oui 600 900",
		"1000 600 oui 700 900", "1000 600 peut-être", "0 600 900", "1000 -5 900", "1000 NaN 900", "Inf 600 900",
	} {
		if _, err := ParseRecord(line); err == nil {
			t.Errorf("%q : erreur attendue", line)
		}
	}
}

func mustProfile(t *testing.T, p Params, n int, seed int64) *Profile {
	t.Helper()
	rng := rand.New(rand.NewSource(seed))
	profile, err := NewProfile(p, Population(n, rng), rng)
	if err != nil {
		t.Fatal(err)
	}
	return profile
}

// history simule des négociations passées, avec des offres au hasard.
func history(t *testing.T, p Params, b Habits, n int, rng *rand.Rand) []Record {
	t.Helper()
	p.Habits = b
	start, err := New(p)
	if err != nil {
		t.Fatal(err)
	}
	records := make([]Record, n)
	for i := range records {
		h, seller := start, NewSeller(start, rng)
		for h.Evaluate() == decision.Undecided {
			moves := h.buyerMoves()
			if h = moves[rng.Intn(len(moves))].(*Haggling); h.phase != answering {
				break
			}
			offer, _ := h.Offer()
			records[i].Offers = append(records[i].Offers, offer)
			if h = seller.Answer(h); h.phase == deciding {
				records[i].Asks = append(records[i].Asks, h.Ask())
			}
			records[i].Accepted = h.Bought()
		}
	}
	return slices.DeleteFunc(records, func(r Record) bool { return len(r.Offers) == 0 })
}

// TestLikelihood compare la probabilité d'une négociation passée à celle que donne
// l'arbre de recherche, calculée autrement : réponse après réponse, en mettant à
// jour la croyance sur le prix minimum.
func TestLikelihood(t *testing.T) {
	p := DefaultParams()
	rng := rand.New(rand.NewSource(1))
	profile := mustProfile(t, p, 100, 1)
	for c, b := range profile.habits[:20] {
		for _, r := range history(t, p, b, 20, rng) {
			q := p
			q.Habits = b
			h, err := New(q)
			if err != nil {
				t.Fatal(err)
			}
			want := 1.0
			for i, x := range r.Offers {
				h = h.offer(p.steps(x))
				moves, probabilities := h.answers()
				for k, m := range moves {
					m := m.(*Haggling)
					match := m.phase == broken && !r.Accepted || m.phase == bought && r.Accepted
					if i < len(r.Asks) {
						match = m.phase == deciding && m.ask == toSteps(r.Asks[i], p.Steps)
					}
					if match {
						want *= probabilities[k]
						h = m
						break
					}
				}
			}
			rounds, err := profile.replay(r)
			if err != nil {
				t.Fatal(err)
			}
			if got := likelihood(profile.sellers[c], rounds); math.Abs(got-want) > 1e-12 {
				t.Fatalf("négociation %+v : probabilité %v, %v attendue", r, got, want)
			}
		}
	}
}

// TestProfile_Calibration vérifie que le profil sait ce qu'il ne sait pas : ses
// intervalles à 80 % contiennent la vraie valeur presque 80 fois sur 100. Avec 1000
// candidats, on mesure 77 % sur 200 vendeurs ; le taux monte avec leur nombre.
func TestProfile_Calibration(t *testing.T) {
	p := DefaultParams()
	const sellers = 50
	inside := make([]float64, sellers)
	var wg sync.WaitGroup
	for i := range sellers {
		wg.Go(func() {
			rng := rand.New(rand.NewSource(int64(i) + 1))
			truth := Population(1, rng)[0]
			profile := mustProfile(t, p, 500, int64(i)+1000)
			if err := profile.Learn(history(t, p, truth, 25, rng)...); err != nil {
				t.Error(err)
			}
			for _, trait := range Traits() {
				_, low, high := profile.Estimate(trait.Of)
				if x := trait.Of(truth); x >= low && x <= high {
					inside[i]++
				}
			}
		})
	}
	wg.Wait()
	if rate := total(inside) / float64(sellers*len(Traits())); rate < 0.68 || rate > 0.88 {
		t.Errorf("la vraie valeur est dans l'intervalle à 80 %% dans %.0f %% des cas", 100*rate)
	}
}

func TestProfile_Learns(t *testing.T) {
	p := DefaultParams()
	truth := Habits{
		Floor: [2]float64{0.55, 0.85}, Anchoring: 0.45, Concession: 0.6,
		Impatience: 0.03, Offense: 0.9, Noise: 0.1,
	}
	profile := mustProfile(t, p, 500, 1)
	records := history(t, p, truth, 400, rand.New(rand.NewSource(2)))
	widths := map[string]float64{}
	for _, trait := range Traits() {
		_, low, high := profile.Estimate(trait.Of)
		widths[trait.Name] = high - low
	}
	if err := profile.Learn(records...); err != nil {
		t.Fatal(err)
	}
	for i, trait := range Traits() {
		mean, low, high := profile.Estimate(trait.Of)
		// Environ trois fois l'erreur moyenne mesurée par exp/sellers.
		tolerance := []float64{0.06, 0.12, 0.05, 0.06, 0.3, 0.06}[i]
		if gap := math.Abs(mean - trait.Of(truth)); gap > tolerance {
			t.Errorf("%s : %.3f, %.3f attendu", trait.Name, mean, trait.Of(truth))
		}
		// L'impatience se précise peu : une rupture peut aussi venir de la vexation.
		if high-low > 0.75*widths[trait.Name] || mean < low || mean > high {
			t.Errorf("%s : intervalle [%.3f, %.3f] après 400 négociations, largeur %.3f avant", trait.Name, low, high, widths[trait.Name])
		}
	}
	// L'affinage imagine de nouveaux vendeurs, sans sortir des bornes.
	population := Population(500, rand.New(rand.NewSource(1)))
	fresh := 0
	for _, b := range profile.habits {
		if !slices.Contains(population, b) {
			fresh++
		}
		if err := b.validate(p.Steps); err != nil {
			t.Fatal(err)
		}
		for i, x := range b.vector() {
			if x < profile.low[i] || x > profile.high[i] {
				t.Fatalf("habitude %d = %v hors de [%v, %v]", i, x, profile.low[i], profile.high[i])
			}
		}
	}
	if fresh < 400 || len(profile.habits) != 500 {
		t.Errorf("%d nouveaux vendeurs sur %d", fresh, len(profile.habits))
	}

	candidates := profile.Candidates(24)
	var sum float64
	for _, c := range candidates {
		sum += c.Probability
	}
	if len(candidates) == 0 || len(candidates) > 24 || math.Abs(sum-1) > 1e-12 {
		t.Errorf("%d candidats de probabilité totale %v", len(candidates), sum)
	}
}

// TestProfile_RefineAddsNothing vérifie que l'affinage renouvelle les candidats sans
// rien inventer : sans nouvelle négociation, ce que l'on sait ne change pas.
func TestProfile_RefineAddsNothing(t *testing.T) {
	p := DefaultParams()
	rng := rand.New(rand.NewSource(1))
	profile := mustProfile(t, p, 2000, 1)
	if err := profile.Learn(history(t, p, Population(1, rng)[0], 10, rng)...); err != nil {
		t.Fatal(err)
	}
	type estimate struct{ mean, width float64 }
	read := func() (all []estimate) {
		for _, trait := range Traits() {
			mean, low, high := profile.Estimate(trait.Of)
			all = append(all, estimate{mean, high - low})
		}
		return all
	}
	before := read()
	for range 6 {
		profile.refine()
	}
	for i, after := range read() {
		if math.Abs(after.mean-before[i].mean) > 0.15*before[i].width || math.Abs(after.width/before[i].width-1) > 0.15 {
			t.Errorf("%s : %+v avant, %+v après", Traits()[i].Name, before[i], after)
		}
	}
}

func TestProfile_Errors(t *testing.T) {
	p := DefaultParams()
	rng := rand.New(rand.NewSource(1))
	population := Population(100, rng)
	if _, err := NewProfile(p, population[:99], rng); err == nil {
		t.Error("population trop petite acceptée")
	}
	bad := p
	bad.Steps = 1
	if _, err := NewProfile(bad, population, rng); err == nil {
		t.Error("règles invalides acceptées")
	}
	wrong := slices.Clone(population)
	wrong[7].Noise = 2
	if _, err := NewProfile(p, wrong, rng); err == nil {
		t.Error("habitudes invalides acceptées")
	}
	for name, r := range map[string]Record{
		"aucune offre":         {},
		"trop d'offres":        {Offers: []float64{0.5, 0.6, 0.7, 0.8, 0.9}, Asks: []float64{0.9, 0.9, 0.9, 0.9}},
		"réponse manquante":    {Offers: []float64{0.5, 0.6, 0.7}, Asks: []float64{0.9}},
		"réponse en trop":      {Offers: []float64{0.5}, Asks: []float64{0.9, 0.8}},
		"offre négative":       {Offers: []float64{-1}},
		"offres en baisse":     {Offers: []float64{0.6, 0.5}, Asks: []float64{0.9}},
		"prix demandé négatif": {Offers: []float64{0.6}, Asks: []float64{-1}},
	} {
		profile := mustProfile(t, p, 100, 1)
		if err := profile.Learn(Record{Offers: []float64{0.6}}, r); err == nil || !strings.Contains(err.Error(), "négociation 2") {
			t.Errorf("%s : erreur %v, la négociation 2 devrait être en cause", name, err)
		}
	}
	// Des vendeurs qui ne partent jamais ne peuvent pas expliquer un refus.
	for i := range population {
		population[i].Impatience, population[i].Offense = 0, 0
	}
	calm, err := NewProfile(p, population, rng)
	if err != nil {
		t.Fatal(err)
	}
	if err := calm.Learn(Record{Offers: []float64{0.6}}); err == nil {
		t.Error("un refus impossible devrait être signalé")
	}
}

// TestSearch_Uncertain vérifie que la recherche reste bonne quand elle hésite entre
// plusieurs vendeurs aux réponses floues.
func TestSearch_Uncertain(t *testing.T) {
	p := DefaultParams()
	p.MaxOffers = 3
	h, err := NewAgainst(p, mustProfile(t, p, 100, 1).Candidates(8))
	if err != nil {
		t.Fatal(err)
	}
	solver := NewSolver()
	_, best := solver.Best(h)
	if got := solver.Value(Search(100000)(h).(*Haggling)); got < 0.98*best {
		t.Errorf("première offre valant %v, au moins 98 %% de %v attendu", got, best)
	}
}
