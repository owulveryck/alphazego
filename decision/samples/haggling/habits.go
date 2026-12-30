package haggling

import (
	"errors"
	"fmt"
	"math"
	"math/rand"
)

// Habits décrit la façon de négocier d'un vendeur. Elle ne change pas d'une vente à
// l'autre, contrairement à son prix minimum, qui dépend de l'objet.
type Habits struct {
	// Floor donne les bornes du prix minimum du vendeur, en fraction du prix
	// affiché. Toutes les valeurs entre les deux sont équiprobables. Celle de
	// l'objet en vente est son secret.
	Floor [2]float64
	// Anchoring est l'influence de la première offre sur ce minimum. À 0, elle
	// n'en a aucune. À 0.3, le vendeur parcourt 30 % du chemin entre son
	// minimum et une première offre plus basse.
	Anchoring float64
	// Concession est la part du chemin vers son minimum que le vendeur
	// parcourt à chaque contre-offre.
	Concession float64
	// Impatience est la probabilité que le vendeur mette fin à la discussion
	// après n'importe quelle offre refusée.
	Impatience float64
	// Offense est la probabilité supplémentaire de rupture pour une offre
	// vexante. Elle est proportionnelle à l'écart avec son minimum : une offre
	// à la moitié du minimum ajoute Offense/2.
	Offense float64
	// Noise est le flou de ses réponses. À 0, il suit la règle au pas près. À
	// 0.2, un prix à un pas de la règle est 5 fois moins probable qu'elle, à
	// deux pas 25 fois moins, etc. Aucune réponse n'est alors impossible.
	Noise float64
}

// Population imagine n vendeurs très différents, pour [NewProfile]. Les bornes de
// chaque habitude sont inventées : aucune donnée réelle ne les confirme.
func Population(n int, rng *rand.Rand) []Habits {
	between := func(low, high float64) float64 { return low + (high-low)*rng.Float64() }
	population := make([]Habits, n)
	for i := range population {
		population[i] = Habits{
			Floor:      [2]float64{between(0.4, 0.7), between(0.75, 1)},
			Anchoring:  between(0, 0.6),
			Concession: between(0.2, 0.8),
			Impatience: between(0, 0.15),
			Offense:    between(0, 1),
			Noise:      between(0.05, 0.35),
		}
	}
	return population
}

// Candidate est une possibilité pour les habitudes d'un vendeur.
type Candidate struct {
	Habits
	Probability float64
}

// vector retourne les habitudes sous forme de liste, dans l'ordre de fromVector.
func (b Habits) vector() [7]float64 {
	return [7]float64{b.Floor[0], b.Floor[1], b.Anchoring, b.Concession, b.Impatience, b.Offense, b.Noise}
}

// fromVector est l'inverse de vector.
func fromVector(v [7]float64) Habits {
	return Habits{
		Floor: [2]float64{v[0], v[1]}, Anchoring: v[2], Concession: v[3],
		Impatience: v[4], Offense: v[5], Noise: v[6],
	}
}

// validate vérifie la cohérence des habitudes, pour des prix en steps pas.
func (b Habits) validate(steps int) error {
	in := func(x, low, high float64) bool { return x >= low && x <= high }
	switch {
	case !(b.Floor[0] > 0) || !in(b.Floor[1], b.Floor[0], 1):
		return fmt.Errorf("haggling: Floor = %v doit être croissant et dans ]0, 1]", b.Floor)
	case toSteps(b.Floor[0], steps) < 1:
		return fmt.Errorf("haggling: Floor = %v est plus fin que les pas", b.Floor)
	case !in(b.Anchoring, 0, 1) || !in(b.Concession, 0, 1) || !in(b.Impatience, 0, 1) || !in(b.Offense, 0, 1):
		return errors.New("haggling: Anchoring, Concession, Impatience et Offense doivent être dans [0, 1]")
	case !in(b.Noise, 0, 0.9):
		return errors.New("haggling: Noise doit être dans [0, 0.9]")
	}
	return nil
}

// toSteps convertit une fraction du prix affiché en pas.
func toSteps(x float64, steps int) int { return int(math.Round(x * float64(steps))) }

// seller est un vendeur entièrement connu : ses habitudes et son prix minimum pour
// l'objet en vente.
type seller struct {
	*Habits
	floor int
	// blur[d] est le poids d'un prix à d pas de la règle : Noise puissance d.
	// reach[d] est la somme de ces poids de 0 à d.
	blur, reach []float64
}

// sellers retourne un vendeur pour chaque prix minimum possible, du plus bas au
// plus haut.
func (b Habits) sellers(steps int) ([]seller, error) {
	if err := b.validate(steps); err != nil {
		return nil, err
	}
	blur, reach := make([]float64, steps+1), make([]float64, steps+1)
	blur[0], reach[0] = 1, 1
	for d := 1; d <= steps; d++ {
		blur[d] = blur[d-1] * b.Noise
		reach[d] = reach[d-1] + blur[d]
	}
	var all []seller
	for floor := toSteps(b.Floor[0], steps); floor <= toSteps(b.Floor[1], steps); floor++ {
		all = append(all, seller{Habits: &b, floor: floor, blur: blur, reach: reach})
	}
	return all, nil
}

// answer est la réponse d'un vendeur à une offre, sous forme de probabilités.
type answer struct {
	accept, leave float64
	price         int       // prix demandé d'après la règle, sans flou
	stay          float64   // probabilité de contre-proposer, divisée par le poids total
	blur          []float64 // voir seller
}

// counter retourne la probabilité que le vendeur demande ce prix, compris entre
// l'offre et son prix précédent.
func (a answer) counter(ask int) float64 { return a.stay * a.blur[max(ask-a.price, a.price-ask)] }

// answer retourne la réponse du vendeur à l'offre en attente dans h. C'est la
// formule du modèle :
//
//  1. la première offre rapproche son minimum d'elle (Anchoring) ;
//  2. il descend d'une partie du chemin vers ce minimum (Concession), ou jusqu'au
//     bout si c'est la dernière offre ;
//  3. le prix qu'il a en tête varie un peu autour (Noise) ;
//  4. il accepte si l'offre atteint ce prix ;
//  5. sinon il s'en va (Impatience, Offense), ou demande ce prix.
func (s seller) answer(h *Haggling) answer {
	low := float64(s.floor) - s.Anchoring*float64(max(0, s.floor-h.first))
	concession := s.Concession
	if h.offers == h.params.MaxOffers {
		concession = 1
	}
	// Arrondi au pas supérieur : sans flou, il ne descend jamais sous son minimum.
	price := int(math.Ceil(float64(h.ask) - concession*(float64(h.ask)-low) - 1e-9))
	a := answer{price: min(max(price, 1), h.ask), blur: s.blur}

	// Le prix qu'il a en tête va de 1 à h.ask ; total et below sont la somme des
	// poids de tous ces prix, et de ceux que l'offre atteint.
	total := s.reach[a.price-1] + s.reach[h.ask-a.price] - 1
	below := s.reach[a.price-1]
	if h.last < a.price {
		below -= s.reach[a.price-1-h.last]
	} else {
		below += s.reach[h.last-a.price] - 1
	}
	a.accept = below / total
	insult := float64(max(0, s.floor-h.last)) / float64(s.floor)
	rupture := min(1, s.Impatience+s.Offense*insult)
	a.leave = (1 - a.accept) * rupture
	a.stay = (1 - rupture) / total
	return a
}

// Trait est une habitude que l'on peut lire et nommer.
type Trait struct {
	Name string
	Of   func(Habits) float64
}

// Traits retourne les habitudes d'un vendeur, avec un nom en français.
func Traits() []Trait {
	return []Trait{
		{"prix minimum moyen", func(b Habits) float64 { return (b.Floor[0] + b.Floor[1]) / 2 }},
		{"influence de la première offre", func(b Habits) float64 { return b.Anchoring }},
		{"baisse à chaque réponse", func(b Habits) float64 { return b.Concession }},
		{"risque de rupture à chaque refus", func(b Habits) float64 { return b.Impatience }},
		{"risque en plus si l'offre est vexante", func(b Habits) float64 { return b.Offense }},
		{"flou de ses réponses", func(b Habits) float64 { return b.Noise }},
	}
}
