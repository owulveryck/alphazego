// Package sellers mesure combien de négociations passées il faut connaître pour
// bien négocier avec un vendeur.
//
// Des vendeurs aux habitudes cachées négocient avec des acheteurs quelconques. Un
// [haggling.Profile] devine leurs habitudes d'après ces échanges, puis conseille un
// nouvel achat. Comme les vraies habitudes sont connues ici, on peut comparer ces
// conseils à la meilleure stratégie possible.
package sellers

import (
	"fmt"
	"math"
	"math/rand"
	"runtime"
	"slices"
	"sync"

	"github.com/owulveryck/alphazego/decision"
	"github.com/owulveryck/alphazego/decision/samples/haggling"
)

// History décrit d'où vient ce que l'on sait d'un vendeur.
type History int

const (
	// Varied : les acheteurs passés ont commencé par toutes sortes d'offres.
	Varied History = iota
	// HighOffers : ils ont tous commencé à 75 % du prix affiché ou plus.
	HighOffers
	// DealsOnly : offres variées, mais seules les ventes conclues sont connues.
	DealsOnly
)

// String retourne le nom de l'historique, en français.
func (h History) String() string {
	return [...]string{"offres variées", "offres toutes élevées", "ventes conclues seulement"}[h]
}

// Past simule n négociations passées de ce vendeur. start est l'état initial d'un
// marchandage où ses habitudes sont connues.
func Past(start *haggling.Haggling, history History, n int, rng *rand.Rand) []haggling.Record {
	var records []haggling.Record
	// Un vendeur qui ne conclut jamais ne doit pas bloquer DealsOnly.
	for tries := 0; len(records) < n && tries < 100*n; tries++ {
		r, deal := negotiate(start, history, rng)
		if history != DealsOnly || deal {
			records = append(records, r)
		}
	}
	return records
}

// negotiate simule une négociation avec un acheteur quelconque : première offre au
// hasard, puis des hausses au hasard, jusqu'à ce que l'un des deux s'arrête.
func negotiate(start *haggling.Haggling, history History, rng *rand.Rand) (r haggling.Record, deal bool) {
	h := start
	seller := haggling.NewSeller(start, rng)
	for {
		moves := h.PossibleMoves()
		stop := moves[len(moves)-1].(*haggling.Haggling) // accepter le prix demandé
		offers := moves[:len(moves)-1]
		if len(r.Offers) == 0 && history == HighOffers {
			offers = slices.DeleteFunc(slices.Clone(offers), func(s decision.State) bool {
				offer, _ := s.(*haggling.Haggling).Offer()
				return offer < 0.75-1e-9
			})
		}
		if len(offers) == 0 || (len(r.Offers) > 0 && rng.Float64() < 0.3) {
			return r, stop.Bought()
		}
		h = offers[rng.Intn(len(offers))].(*haggling.Haggling)
		offer, _ := h.Offer()
		r.Offers = append(r.Offers, offer)
		h = seller.Answer(h)
		if h.Evaluate() != decision.Undecided {
			r.Accepted = h.Bought()
			return r, r.Accepted
		}
		r.Asks = append(r.Asks, h.Ask())
	}
}

// Config règle [Measure].
type Config struct {
	Params     haggling.Params // règles du marchandage, les habitudes sont ignorées
	History    History
	Counts     []int // nombres de négociations passées à comparer, croissants
	Sellers    int   // vendeurs testés
	Population int   // vendeurs imaginés par le profil
	Candidates int   // vendeurs gardés pour chaque conseil
	Seed       int64
}

// Result est la qualité des conseils. Les gains sont des moyennes sur les vendeurs
// testés, en fraction du prix affiché.
type Result struct {
	Best    float64   // en connaissant leurs habitudes, mais pas leur prix minimum
	Default float64   // en supposant qu'ils ont tous les habitudes de [haggling.DefaultParams]
	Learned []float64 // d'après leur passé, pour chaque nombre de Counts
	// Margins est l'écart-type de l'estimation de Best - Learned, dû au nombre
	// limité de vendeurs testés.
	Margins []float64
	// Errors est l'écart moyen entre les habitudes devinées et les vraies, pour
	// chaque nombre de Counts, dans l'ordre de [haggling.Traits].
	Errors [][]float64
}

// Measure teste les conseils sur des vendeurs que le profil n'a jamais vus. Le
// résultat ne dépend que de c, quel que soit le nombre de processeurs.
func Measure(c Config) (Result, error) {
	if c.Sellers < 1 || len(c.Counts) == 0 || !slices.IsSorted(c.Counts) || c.Counts[0] < 0 {
		return Result{}, fmt.Errorf("sellers: configuration invalide : %d vendeurs, passés de %v négociations", c.Sellers, c.Counts)
	}
	population := haggling.Population(c.Population, rand.New(rand.NewSource(c.Seed)))
	results := make([]Result, c.Sellers)
	errs := make([]error, c.Sellers)
	var wg sync.WaitGroup
	next := make(chan int)
	for range workers() {
		wg.Go(func() {
			for i := range next {
				results[i], errs[i] = one(c, population, rand.New(rand.NewSource(c.Seed+int64(i)+1)))
			}
		})
	}
	for i := range results {
		next <- i
	}
	close(next)
	wg.Wait()

	total := Result{
		Learned: make([]float64, len(c.Counts)), Margins: make([]float64, len(c.Counts)),
		Errors: make([][]float64, len(c.Counts)),
	}
	for k := range total.Errors {
		total.Errors[k] = make([]float64, len(haggling.Traits()))
	}
	n := float64(c.Sellers)
	for i, r := range results {
		if errs[i] != nil {
			return Result{}, errs[i]
		}
		total.Best += r.Best / n
		total.Default += r.Default / n
		for k := range c.Counts {
			total.Learned[k] += r.Learned[k] / n
			for t := range r.Errors[k] {
				total.Errors[k][t] += r.Errors[k][t] / n
			}
		}
	}
	for k := range c.Counts {
		var squares float64
		for _, r := range results {
			gap := (r.Best - r.Learned[k]) - (total.Best - total.Learned[k])
			squares += gap * gap
		}
		total.Margins[k] = math.Sqrt(squares) / n
	}
	return total, nil
}

// workers retourne un élément par vendeur à tester en même temps. On laisse un
// processeur libre.
func workers() int { return max(1, runtime.GOMAXPROCS(0)-1) }

// one teste les conseils sur un seul vendeur.
func one(c Config, population []haggling.Habits, rng *rand.Rand) (Result, error) {
	truth := haggling.Population(1, rng)[0]
	p := c.Params
	p.Habits = truth
	world, err := haggling.New(p)
	if err != nil {
		return Result{}, err
	}
	var r Result
	_, r.Best = haggling.NewSolver().Best(world)

	p.Habits = haggling.DefaultParams().Habits
	imagined, err := haggling.New(p)
	if err != nil {
		return Result{}, err
	}
	r.Default = advised(world, imagined)

	profile, err := haggling.NewProfile(p, population, rng)
	if err != nil {
		return Result{}, err
	}
	past := Past(world, c.History, c.Counts[len(c.Counts)-1], rng)
	known := 0
	for _, count := range c.Counts {
		count = min(count, len(past))
		if err := profile.Learn(past[known:count]...); err != nil {
			return Result{}, err
		}
		known = count
		believed, err := haggling.NewAgainst(p, profile.Candidates(c.Candidates))
		if err != nil {
			return Result{}, err
		}
		r.Learned = append(r.Learned, advised(world, believed))
		var gaps []float64
		for _, t := range haggling.Traits() {
			mean, _, _ := profile.Estimate(t.Of)
			gaps = append(gaps, math.Abs(mean-t.Of(truth)))
		}
		r.Errors = append(r.Errors, gaps)
	}
	return r, nil
}

// advised retourne le gain moyen de la meilleure stratégie contre le vendeur
// imaginé, face au vrai. Le calcul est exact : seule compte ici la connaissance du
// vendeur, pas la qualité de la recherche.
func advised(world, believed *haggling.Haggling) float64 {
	return haggling.Expected(world, haggling.Believing(believed, haggling.NewSolver().Strategy)).Saving
}
