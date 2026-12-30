package realseller

import (
	"math"
	"slices"
)

// Measure est une moyenne observée chez de vrais acheteurs.
type Measure struct {
	Saving float64 // économie moyenne, en part du prix affiché
	Margin float64 // marge d'erreur : la vraie moyenne s'en écarte rarement de plus de deux fois
	Cases  int     // négociations observées
}

// Bin regroupe des offres dont l'acceptation était jugée à peu près aussi probable.
type Bin struct {
	Announced float64 // probabilité moyenne annoncée
	Observed  float64 // part vraiment acceptée
	Cases     int
}

// Calibration compare les chances d'acceptation annoncées par predict à la réalité, par
// tranches de 10 %. Un prédicteur honnête a Observed proche d'Announced partout.
func Calibration(examples []Example, predict Predictor) [10]Bin {
	var bins [10]Bin
	announced := gather(examples, func(e Example) float64 { return predict(e.Situation)[Accepts] })
	for i, e := range examples {
		b := &bins[min(int(announced[i]*10), 9)]
		b.Cases++
		b.Announced += announced[i]
		if e.Reply == Accepts {
			b.Observed++
		}
	}
	for i := range bins {
		if b := &bins[i]; b.Cases > 0 {
			b.Announced /= float64(b.Cases)
			b.Observed /= float64(b.Cases)
		}
	}
	return bins
}

// Followed mesure ce qu'ont économisé les vrais acheteurs dont la première offre était,
// par hasard, celle que conseille rule, une part du prix affiché.
//
// Ces acheteurs n'achetaient pas les mêmes objets que les autres. Chacun compte donc
// d'autant plus que son offre était rare pour un objet de ce prix et de cette cherté
// (prix affiché comparé au prix habituel) : on retrouve ainsi le mélange de tous les
// objets. Ce que ces deux informations ne disent pas n'est pas corrigé, et le résultat favorise les
// offres basses. Pour comparer deux règles, préférer [ebay.Groups.Compare].
func Followed(examples []Example, rule func(Item) float64) Measure {
	type kind [2]int
	kindOf := func(i Item) kind {
		k := kind{bracket(float64(i.Price), 10, 20, 50, 100, 250, 500, 1000, 2000)}
		if i.Usual > 0 {
			k[1] = 1 + bracket(float64(i.Price/i.Usual), 0.8, 0.95, 1.05, 1.3, 1.7)
		}
		return k
	}
	var firsts []Example
	offers := map[kind]*[Steps + 1]float64{}
	totals := map[kind]float64{}
	for _, e := range examples {
		if e.Round > 0 {
			continue
		}
		firsts = append(firsts, e)
		k := kindOf(e.Item)
		if offers[k] == nil {
			offers[k] = new([Steps + 1]float64)
		}
		offers[k][toStep(float64(e.Offer))]++
		totals[k]++
	}
	// La marge vient de la variation du résultat quand on retire un vingtième des
	// vendeurs. Compter les acheteurs un par un la sous-estimerait : ceux d'un même
	// vendeur se ressemblent.
	const parts = 20
	var weights, savings [parts]float64
	m := Measure{}
	advice := gather(firsts, func(e Example) int { return toStep(rule(e.Item)) })
	for i, e := range firsts {
		step := toStep(float64(e.Offer))
		if advice[i] != step {
			continue
		}
		k := kindOf(e.Item)
		weight := totals[k] / offers[k][step]
		part := scatter(e.Seller) / 10 % parts
		weights[part] += weight
		savings[part] += weight * float64(e.Saving)
		m.Cases++
	}
	weight, saving := sum(weights[:]), sum(savings[:])
	m.Saving = saving / weight
	for i := range parts {
		without := (saving-savings[i])/(weight-weights[i]) - m.Saving
		m.Margin += without * without * (parts - 1) / parts
	}
	m.Margin = math.Sqrt(m.Margin)
	return m
}

// bracket retourne le nombre de limites que x atteint.
func bracket(x float64, limits ...float64) int {
	n := 0
	for _, limit := range limits {
		if x >= limit {
			n++
		}
	}
	return n
}

func sum(x []float64) float64 {
	var total float64
	for _, v := range x {
		total += v
	}
	return total
}

// Plans mesure ce que rapportent des offres fixées d'avance : la première, puis la
// suivante après un refus ou un silence, etc. L'acheteur accepte la première
// contre-offre, et renonce après sa dernière offre.
//
// Aucun modèle n'intervient, seulement les réponses observées. Mais les acheteurs qui
// reviennent après un refus avaient peut-être une raison d'y croire : une moyenne à
// plusieurs offres est sans doute trop optimiste. Une offre basse l'est aussi : elle vise
// souvent un objet affiché trop cher. Dans le monde inventé du package traps, ces deux
// effets font annoncer jusqu'à 10 points de trop.
type Plans map[plan]*replied

// plan contient les offres successives, en pas, complétées par des 0.
type plan [3]int

// replied résume les réponses à la dernière offre d'un plan.
type replied struct {
	cases, gain, squares float64
	refused              float64 // refus et silences, après lesquels on peut refaire une offre
}

// NewPlans observe les négociations sans contre-offre du vendeur, sauf à la fin.
func NewPlans(examples []Example) Plans {
	t := Plans{}
	t.Add(examples)
	return t
}

// Add complète les observations avec d'autres négociations.
func (t Plans) Add(examples []Example) {
	refused := func(r Reply) bool { return r == Refuses || r == Silent }
	for _, e := range examples {
		var p plan
		switch {
		case e.Round == 0:
			p = plan{toStep(float64(e.Offer))}
		case e.Round == 1 && refused(e.Last):
			p = plan{toStep(float64(e.First)), toStep(float64(e.Offer))}
		case e.Round == 2 && refused(e.Last) && e.Ask == 1:
			p = plan{toStep(float64(e.First)), toStep(float64(e.Previous)), toStep(float64(e.Offer))}
		default:
			continue
		}
		if t[p] == nil {
			t[p] = new(replied)
		}
		r := t[p]
		r.cases++
		var gain float64
		if ask, ok := e.Reply.Price(); ok {
			gain = 1 - ask
		} else if e.Reply == Accepts {
			gain = 1 - float64(e.Offer)
		} else if refused(e.Reply) {
			r.refused++
		}
		r.gain += gain
		r.squares += gain * gain
	}
}

// Measure retourne ce que rapporte un plan d'une à trois offres croissantes, en parts du
// prix affiché. Cases est le nombre de négociations observées à la dernière.
func (t Plans) Measure(offers ...float64) Measure {
	var p plan
	reached, m := 1.0, Measure{}
	for i, offer := range offers {
		p[i] = toStep(offer)
		r := t[p]
		if r == nil {
			return Measure{}
		}
		mean := r.gain / r.cases
		variance := max(0, r.squares/r.cases-mean*mean) // un arrondi peut la rendre négative
		margin := reached * math.Sqrt(variance/r.cases)
		m = Measure{Saving: m.Saving + reached*mean, Margin: math.Hypot(m.Margin, margin), Cases: int(r.cases)}
		reached *= r.refused / r.cases
	}
	return m
}

// Best retourne le meilleur plan d'un nombre d'offres donné, parmi ceux qui ont été
// observés au moins enough fois jusqu'au bout, voir [Model.Known].
func (t Plans) Best(offers int) (best []float64, measure Measure) {
	for p, r := range t {
		var prices []float64
		rising := true
		for i, step := range p {
			if step > 0 {
				rising = rising && (i == 0 || step > p[i-1])
				prices = append(prices, float64(step)/Steps)
			}
		}
		if r.cases < enough || !rising || len(prices) != offers {
			continue
		}
		// À égalité, le plan le plus bas : l'ordre de parcours d'une map change à chaque fois.
		m := t.Measure(prices...)
		if m.Saving > measure.Saving || (m.Saving == measure.Saving && slices.Compare(prices, best) < 0) {
			best, measure = prices, m
		}
	}
	return best, measure
}
