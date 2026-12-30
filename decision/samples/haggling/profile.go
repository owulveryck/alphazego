package haggling

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"slices"
	"strconv"
	"strings"
)

// Record est une négociation passée d'un vendeur. Les prix sont des fractions du
// prix affiché.
//
// Il faut aussi noter les échecs : avec les seules ventes réussies, un vendeur qui
// s'en va souvent paraît patient.
type Record struct {
	// Offers contient les offres reçues, dans l'ordre.
	Offers []float64
	// Asks contient les prix qu'il a demandés en réponse, dans l'ordre. Il en a un
	// de moins que Offers s'il a répondu « oui » ou « non » à la dernière offre, et
	// autant si l'acheteur s'est arrêté là, en acceptant ce prix ou en renonçant.
	Asks []float64
	// Accepted indique s'il a accepté la dernière offre, quand Asks en a un de
	// moins que Offers.
	Accepted bool
}

// ParseRecord lit une négociation écrite sur une ligne : le prix affiché, puis les
// offres et les réponses en alternance. Une réponse est un prix, « oui » ou « non ».
//
//	1000 600 900 700 oui
//
// signifie : affiché à 1 000 €, il répond 900 à une offre de 600, puis accepte 700.
func ParseRecord(line string) (Record, error) {
	fields := strings.Fields(line)
	if len(fields) < 3 || len(fields)%2 == 0 {
		return Record{}, fmt.Errorf("haggling: %q : il faut le prix affiché, puis des offres suivies chacune d'une réponse", line)
	}
	var r Record
	var listed float64
	for i, field := range fields {
		answer := i > 0 && i%2 == 0
		if word := strings.ToLower(field); answer && (word == "oui" || word == "non") {
			if i != len(fields)-1 {
				return Record{}, fmt.Errorf("haggling: %q : rien ne peut suivre %q", line, field)
			}
			r.Accepted = word == "oui"
			break
		}
		price, err := strconv.ParseFloat(strings.ReplaceAll(field, ",", "."), 64)
		if err != nil || !(price > 0) || math.IsInf(price, 1) {
			return Record{}, fmt.Errorf("haggling: %q : prix %q invalide", line, field)
		}
		switch {
		case i == 0:
			listed = price
		case answer:
			r.Asks = append(r.Asks, price/listed)
		default:
			r.Offers = append(r.Offers, price/listed)
		}
	}
	return r, nil
}

// Profile est ce que l'on sait des habitudes d'un vendeur. Au départ, il pourrait
// être n'importe lequel des vendeurs imaginés. Chaque négociation passée rend plus
// probables ceux qui auraient répondu comme lui.
//
// Quand trop peu de vendeurs restent plausibles, le profil en imagine d'autres
// autour d'eux, sans sortir des bornes de la population de départ. Sans cela, il ne
// pourrait pas être plus précis que le plus ressemblant du départ.
type Profile struct {
	params    Params
	rng       *rand.Rand
	low, high [7]float64 // bornes de chaque habitude
	past      [][]round  // négociations déjà apprises

	habits  []Habits
	sellers [][]seller // par candidat, un vendeur pour chaque prix minimum
	fits    []float64  // logarithme de la probabilité de tout le passé
	logs    []float64  // logarithme du poids du candidat, à une constante près
}

const (
	// Affinage : il a lieu quand moins d'un candidat sur refineBelow compte encore,
	// et chaque candidat tente alors refineMoves déplacements. Attendre plus
	// longtemps (1 sur 20) rend le profil trop sûr de lui : le nuage se réduit à
	// des copies de quelques candidats.
	refineBelow = 4
	refineMoves = 5
	// refineStride est la longueur des déplacements, en part de l'écart entre deux
	// candidats. 2.38/√(2·7) est la valeur recommandée pour 7 habitudes.
	refineStride = 0.64
)

// NewProfile crée un profil où tous les vendeurs de population sont également
// probables. Il en faut au moins 100, et leur diversité est importante : le profil
// ne découvrira pas d'habitudes hors de leurs bornes. p donne les règles du
// marchandage ; ses habitudes sont ignorées.
func NewProfile(p Params, population []Habits, rng *rand.Rand) (*Profile, error) {
	if err := p.validate(); err != nil {
		return nil, err
	}
	if len(population) < 100 {
		return nil, fmt.Errorf("haggling: population de %d vendeurs, au moins 100 attendus", len(population))
	}
	profile := &Profile{
		params: p, rng: rng, habits: slices.Clone(population),
		fits: make([]float64, len(population)), logs: make([]float64, len(population)),
		low: population[0].vector(), high: population[0].vector(),
	}
	for _, b := range population {
		sellers, err := b.sellers(p.Steps)
		if err != nil {
			return nil, err
		}
		profile.sellers = append(profile.sellers, sellers)
		for i, x := range b.vector() {
			profile.low[i], profile.high[i] = min(profile.low[i], x), max(profile.high[i], x)
		}
	}
	return profile, nil
}

// Learn met à jour le profil d'après des négociations passées de ce vendeur (règle
// de Bayes). En cas d'erreur, le profil n'est plus utilisable.
func (p *Profile) Learn(records ...Record) error {
	for i, r := range records {
		rounds, err := p.replay(r)
		if err != nil {
			return fmt.Errorf("haggling: négociation %d : %w", i+1, err)
		}
		p.past = append(p.past, rounds)
		best := math.Inf(-1)
		for c, sellers := range p.sellers {
			l := math.Log(likelihood(sellers, rounds))
			p.fits[c] += l
			p.logs[c] += l
			best = max(best, p.logs[c])
		}
		if math.IsInf(best, -1) {
			return fmt.Errorf("haggling: négociation %d : aucun vendeur imaginé n'aurait répondu ainsi", i+1)
		}
		for c := range p.logs {
			p.logs[c] -= best // évite que tout devienne minuscule
		}
		if p.plausible() < float64(len(p.habits))/refineBelow {
			p.refine()
		}
	}
	return nil
}

// plausible estime le nombre de candidats qui comptent encore : tous s'ils sont
// également probables, 1 si un seul l'emporte.
func (p *Profile) plausible() float64 {
	var squares float64
	for _, x := range p.probabilities() {
		squares += x * x
	}
	return 1 / squares
}

// refine remplace les candidats peu probables par des copies des autres, puis
// déplace chacun plusieurs fois. Un déplacement est gardé ou non selon que le
// nouveau candidat explique mieux ou moins bien tout le passé (Metropolis), si bien
// que le nuage de candidats garde la bonne répartition.
//
// Le déplacement est une fraction de l'écart entre deux autres candidats : il
// s'adapte ainsi à la taille et à la forme du nuage (évolution différentielle).
func (p *Profile) refine() {
	n := len(p.habits)
	habits, sellers, fits := make([]Habits, 0, n), make([][]seller, 0, n), make([]float64, 0, n)
	p.resample(n, func(i, count int) {
		for range count {
			habits, sellers, fits = append(habits, p.habits[i]), append(sellers, p.sellers[i]), append(fits, p.fits[i])
		}
	})
	for range refineMoves {
		cloud := slices.Clone(habits)
		for i := range habits {
			moved, ok := p.move(cloud[i], cloud[p.rng.Intn(n)], cloud[p.rng.Intn(n)])
			if !ok {
				continue
			}
			candidates, err := moved.sellers(p.params.Steps)
			if err != nil {
				continue
			}
			var fit float64
			for _, rounds := range p.past {
				fit += math.Log(likelihood(candidates, rounds))
			}
			if math.Log(p.rng.Float64()) < fit-fits[i] {
				habits[i], sellers[i], fits[i] = moved, candidates, fit
			}
		}
	}
	p.habits, p.sellers, p.fits, p.logs = habits, sellers, fits, make([]float64, n)
}

// move déplace un candidat selon l'écart entre a et b. ok est faux s'il sort des
// bornes.
func (p *Profile) move(from, a, b Habits) (to Habits, ok bool) {
	v, va, vb := from.vector(), a.vector(), b.vector()
	for i := range v {
		v[i] += refineStride * (va[i] - vb[i])
		if v[i] < p.low[i] || v[i] > p.high[i] {
			return Habits{}, false
		}
	}
	return fromVector(v), true
}

// resample répartit n places entre les candidats, en proportion de leur
// probabilité, et appelle use pour chacun de ceux qui en ont.
func (p *Profile) resample(n int, use func(i, count int)) {
	var cumulated float64
	drawn := 0
	for i, probability := range p.probabilities() {
		cumulated += probability
		count := 0
		for drawn < n && (float64(drawn)+0.5)/float64(n) < cumulated {
			drawn++
			count++
		}
		if count > 0 {
			use(i, count)
		}
	}
}

// round est une offre et la réponse reçue.
type round struct {
	before *Haggling // l'offre attend sa réponse
	answer phase     // bought, broken, ou deciding pour une contre-offre
	ask    int       // prix de la contre-offre
}

// replay convertit une négociation passée en offres et réponses au pas près.
func (p *Profile) replay(r Record) ([]round, error) {
	if len(r.Offers) == 0 || len(r.Offers) > p.params.MaxOffers {
		return nil, fmt.Errorf("%d offres, entre 1 et %d attendues", len(r.Offers), p.params.MaxOffers)
	}
	if n := len(r.Offers) - len(r.Asks); n != 0 && n != 1 {
		return nil, fmt.Errorf("%d contre-offres pour %d offres", len(r.Asks), len(r.Offers))
	}
	h := &Haggling{params: &p.params, ask: p.params.Steps}
	var rounds []round
	for i, x := range r.Offers {
		if !(x > 0) || (i > 0 && x < r.Offers[i-1]) || (i < len(r.Asks) && !(r.Asks[i] > 0)) {
			return nil, errors.New("les prix doivent être positifs et les offres croissantes")
		}
		h = h.offer(min(max(p.params.steps(x), 1), h.ask-1))
		current := round{before: h, answer: broken}
		switch {
		case i < len(r.Asks):
			current.answer, current.ask = deciding, h.asked(r.Asks[i])
			next := *h
			next.ask = current.ask
			h = &next
		case r.Accepted:
			current.answer = bought
		}
		rounds = append(rounds, current)
	}
	return rounds, nil
}

// likelihood retourne la probabilité que ce vendeur ait répondu ainsi, en moyenne
// sur ses prix minimums possibles : celui de l'objet vendu ce jour-là est inconnu.
func likelihood(sellers []seller, rounds []round) float64 {
	var sum float64
	for _, s := range sellers {
		p := 1.0
		for _, r := range rounds {
			a := s.answer(r.before)
			switch r.answer {
			case bought:
				p *= a.accept
			case broken:
				p *= a.leave
			default:
				p *= a.counter(r.ask)
			}
		}
		sum += p
	}
	return sum / float64(len(sellers))
}

// probabilities retourne la probabilité de chaque candidat.
func (p *Profile) probabilities() []float64 {
	probabilities := make([]float64, len(p.logs))
	var total float64
	for i, l := range p.logs {
		probabilities[i] = math.Exp(l)
		total += probabilities[i]
	}
	for i := range probabilities {
		probabilities[i] /= total
	}
	return probabilities
}

// Candidates résume le profil en n vendeurs au plus, pour [NewAgainst]. Chacun
// représente une part égale de la probabilité totale ; un vendeur qui en représente
// plusieurs n'apparaît qu'une fois, avec leur somme.
func (p *Profile) Candidates(n int) []Candidate {
	var candidates []Candidate
	p.resample(n, func(i, count int) {
		candidates = append(candidates, Candidate{Habits: p.habits[i], Probability: float64(count) / float64(n)})
	})
	return candidates
}

// Estimate retourne la valeur moyenne d'une habitude, et l'intervalle qui la
// contient avec 80 % de probabilité. Un intervalle large signale que les
// négociations passées n'en disent pas assez.
func (p *Profile) Estimate(habit func(Habits) float64) (mean, low, high float64) {
	probabilities := p.probabilities()
	order := make([]int, len(p.habits))
	for i := range order {
		order[i] = i
		mean += probabilities[i] * habit(p.habits[i])
	}
	slices.SortFunc(order, func(a, b int) int {
		return cmp.Compare(habit(p.habits[a]), habit(p.habits[b]))
	})
	var cumulated float64
	low, high = habit(p.habits[order[0]]), habit(p.habits[order[len(order)-1]])
	for _, i := range order {
		before := cumulated
		cumulated += probabilities[i]
		if before < 0.1 && cumulated >= 0.1 {
			low = habit(p.habits[i])
		}
		if before < 0.9 && cumulated >= 0.9 {
			high = habit(p.habits[i])
		}
	}
	return mean, low, high
}
