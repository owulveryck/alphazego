// Package haggling décrit l'achat d'un vélo affiché 1 000 € à quelqu'un qui cache son prix
// minimum.
package haggling

const (
	Price  = 1000 // le prix affiché, en euros
	Step   = 50   // on négocie de 50 € en 50 €
	Lowest = 300  // la première offre la plus basse que l'on envisage
)

// Habits décrit la façon de négocier d'un vendeur. Tout est entre 0 et 1.
type Habits struct {
	// Concession est le chemin qu'il fait vers son minimum à chaque réponse. Par exemple,
	// 0,4 : de 1 000 € vers un minimum de 700 €, il fait 40 % du chemin, soit 120 €.
	Concession float64
	// Influence est l'effet de la première offre sur son minimum. Par exemple, 0,3 : il
	// fait 30 % du chemin entre son minimum et une première offre plus basse.
	Influence float64
	// Impatience est le risque qu'il s'en aille à chaque refus, quelle que soit l'offre.
	Impatience float64
	// Offense est le risque en plus quand l'offre le vexe. Une offre à la moitié de son
	// minimum ajoute la moitié de ce nombre.
	Offense float64
}

// Usual est le vendeur de ce chapitre.
var Usual = Habits{Concession: 0.4, Influence: 0.3, Impatience: 0.05, Offense: 0.5}

// Seller est un vendeur : ses habitudes, et son secret.
type Seller struct {
	Habits
	Floor int // le prix en dessous duquel il ne veut pas vendre, en euros
}

// Talk est ce que les deux savent : les prix déjà prononcés.
type Talk struct {
	First int  // la première offre
	Offer int  // l'offre sur la table
	Ask   int  // le dernier prix demandé par le vendeur
	Last  bool // c'est la dernière offre possible
}

// Answer est la réponse du vendeur à une offre : le prix qu'il a en tête, et le risque
// qu'il s'en aille si l'offre ne l'atteint pas.
func (s Seller) Answer(t Talk) (ask int, leaves float64) {
	floor := float64(s.Floor)
	if t.First < s.Floor {
		floor -= s.Influence * float64(s.Floor-t.First)
	}
	way := s.Concession
	if t.Last {
		way = 1 // c'est la fin : il donne son meilleur prix
	}
	ask = min(roundUp(float64(t.Ask)-way*(float64(t.Ask)-floor)), t.Ask)
	leaves = s.Impatience
	if t.Offer < s.Floor {
		leaves += s.Offense * float64(s.Floor-t.Offer) / float64(s.Floor)
	}
	return ask, min(leaves, 1)
}

// roundUp arrondit un prix au multiple de 50 € supérieur.
func roundUp(price float64) int {
	steps := int(price/Step - 1e-9)
	if float64(steps*Step) < price-1e-6 {
		steps++
	}
	return steps * Step
}

// Secrets retourne tous les vendeurs possibles avec ces habitudes : un par prix minimum,
// de 600 à 950 €.
func (h Habits) Secrets() []Seller {
	var sellers []Seller
	for floor := 600; floor <= 950; floor += Step {
		sellers = append(sellers, Seller{h, floor})
	}
	return sellers
}
