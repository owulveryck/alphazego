package realseller

import (
	"fmt"
	"math"

	"github.com/owulveryck/alphazego/exp/ebay"
)

// Steps est le nombre de pas entre 0 et le prix affiché : les prix demandés par le
// vendeur sont prédits de 5 % en 5 %.
const Steps = 20

// Reply est la réponse d'un vendeur à une offre. Les valeurs à partir de asks sont des
// contre-offres, voir [Asks].
type Reply uint8

// Réponses sans autre prix.
const (
	Accepts Reply = iota
	Refuses
	Silent // pas de réponse en 48 heures
	Gone   // le vendeur a accepté l'offre de quelqu'un d'autre
	asks   // demande 1 pas ; asks+1 en demande 2, etc.
)

// replies est le nombre de réponses possibles.
const replies = int(asks) + Steps

// Asks retourne la contre-offre la plus proche de price, en part du prix affiché.
func Asks(price float64) Reply { return asks + Reply(toStep(price)-1) }

// toStep convertit une part du prix affiché en pas, entre 1 et Steps.
func toStep(x float64) int { return min(max(int(math.Round(x*Steps)), 1), Steps) }

// Price retourne le prix demandé, en part du prix affiché. ok est faux si la réponse
// n'est pas une contre-offre.
func (r Reply) Price() (price float64, ok bool) {
	return float64(r-asks+1) / Steps, r >= asks
}

// String décrit la réponse en français.
func (r Reply) String() string {
	if price, ok := r.Price(); ok {
		return fmt.Sprintf("demande %.0f %%", 100*price)
	}
	return [...]string{"accepte", "refuse", "ne répond pas", "vend à quelqu'un d'autre"}[r]
}

// Item est l'objet en vente, tel que l'acheteur le voit.
type Item struct {
	Price    float32 // prix affiché, en dollars
	Usual    float32 // prix habituel du même produit, 0 s'il est inconnu
	Feedback uint32  // note du vendeur, voir [ebay.Listing]
	Category int32   // grande catégorie eBay
	Age      int32   // jours depuis la mise en vente
	Used     bool    // objet d'occasion
}

// Situation est tout ce que l'acheteur sait quand il fait une offre. Les prix de la
// négociation sont des parts du prix affiché.
type Situation struct {
	Item
	Offer    float32 // l'offre qui attend une réponse
	First    float32 // première offre, égale à Offer si c'est elle
	Previous float32 // offre précédente, 0 s'il n'y en a pas
	Ask      float32 // dernier prix demandé par le vendeur, 1 au départ
	Round    uint8   // nombre d'offres déjà faites avant celle-ci
	Last     Reply   // réponse à l'offre précédente
}

// next retourne la situation quand l'acheteur fait une nouvelle offre, après la réponse
// last à la précédente.
func (s Situation) next(last Reply, offer float32) Situation {
	if ask, ok := last.Price(); ok {
		s.Ask = float32(ask)
	}
	s.Previous, s.Offer, s.Last = s.Offer, offer, last
	s.Round++
	return s
}

// legal indique les réponses possibles : le vendeur ne demande pas moins que ce qu'on
// lui offre.
func (s Situation) legal() []bool {
	legal := make([]bool, replies)
	for r := range legal {
		legal[r] = r < int(asks) || r >= int(Asks(float64(s.Offer)))
	}
	return legal
}

// input est une entrée du réseau.
type input struct {
	name string
	of   func(*Situation) float32
}

// inputs décrit les entrées du réseau, dans l'ordre. Leurs noms sont enregistrés avec
// les poids, qui n'ont aucun sens sans eux. Les valeurs restent proches de [-1, 1],
// pour que l'apprentissage soit stable.
var inputs = func() []input {
	yes := func(b bool) float32 {
		if b {
			return 1
		}
		return 0
	}
	log := func(x float32) float32 { return float32(math.Log(float64(x))) }
	list := []input{
		{"offre", func(s *Situation) float32 { return s.Offer }},
		{"première offre", func(s *Situation) float32 { return s.First }},
		{"offre précédente", func(s *Situation) float32 { return s.Previous }},
		{"dernier prix demandé", func(s *Situation) float32 { return s.Ask }},
		{"offre / dernier prix demandé", func(s *Situation) float32 { return min(s.Offer/s.Ask, 2) }},
		{"2e offre", func(s *Situation) float32 { return yes(s.Round == 1) }},
		{"3e offre ou plus", func(s *Situation) float32 { return yes(s.Round >= 2) }},
		{"offre précédente refusée", func(s *Situation) float32 { return yes(s.Round > 0 && s.Last == Refuses) }},
		{"offre précédente sans réponse", func(s *Situation) float32 { return yes(s.Round > 0 && s.Last == Silent) }},
		{"log(prix affiché) / 5", func(s *Situation) float32 { return log(s.Price) / 5 }},
		{"prix habituel connu", func(s *Situation) float32 { return yes(s.Usual > 0) }},
		{"log(prix affiché / prix habituel)", func(s *Situation) float32 {
			if s.Usual <= 0 {
				return 0
			}
			return min(max(log(s.Price/s.Usual), -2), 2)
		}},
		{"offre / prix habituel", func(s *Situation) float32 {
			if s.Usual <= 0 {
				return 0
			}
			return min(s.Offer*s.Price/s.Usual, 2)
		}},
		{"occasion", func(s *Situation) float32 { return yes(s.Used) }},
		{"log(1 + note du vendeur) / 10", func(s *Situation) float32 { return log(1+float32(s.Feedback)) / 10 }},
		{"log(1 + jours en vente) / 5", func(s *Situation) float32 { return log(1+float32(max(s.Age, 0))) / 5 }},
	}
	// Une entrée par niveau : une offre de 50 % n'est pas seulement un peu plus que 45 %,
	// c'est un nombre rond. Et un vendeur qui demandait 85 % redemande souvent 85 %.
	for step := 1; step <= Steps; step++ {
		list = append(list, input{fmt.Sprintf("offre de %d %%", 100*step/Steps), func(s *Situation) float32 {
			return yes(toStep(float64(s.Offer)) == step)
		}})
	}
	for step := 1; step <= Steps; step++ {
		list = append(list, input{fmt.Sprintf("le vendeur demandait %d %%", 100*step/Steps), func(s *Situation) float32 {
			_, asked := s.Last.Price()
			return yes(asked && toStep(float64(s.Ask)) == step)
		}})
	}
	for _, category := range categories {
		list = append(list, input{fmt.Sprintf("catégorie %d", category), func(s *Situation) float32 {
			return yes(s.Category == category)
		}})
	}
	return list
}()

// categories contient les grandes catégories d'eBay (meta_categ_id).
var categories = []int32{
	1, 99, 220, 237, 260, 267, 281, 293, 316, 550, 619, 625, 870, 888, 1249, 1281, 1305, 2984, 3252, 6000,
	10542, 11116, 11232, 11233, 11450, 11700, 12576, 14339, 15032, 20081, 26395, 45100, 58058, 64482, 172008,
}

// features retourne les entrées du réseau.
func (s Situation) features() []float32 {
	x := make([]float32, len(inputs))
	for i, in := range inputs {
		x[i] = in.of(&s)
	}
	return x
}

// Example est une offre réelle et sa suite.
type Example struct {
	Situation
	Reply Reply
	// Saving est ce que l'acheteur a finalement économisé, en part du prix affiché, ou
	// 0 s'il n'a pas acheté.
	Saving float32
	Seller uint32 // inconnu du réseau, qui doit savoir prédire de nouveaux vendeurs
}

// Examples retourne les offres d'une négociation avec la réponse du vendeur. offers est
// l'une des négociations de [ebay.Negotiations].
//
// Il s'arrête à la première donnée inutilisable : une offre nulle ou au-dessus du prix
// affiché, ou une contre-offre absente du fichier.
func Examples(offers []ebay.Offer, listing ebay.Listing) []Example {
	if offers[0].Kind != ebay.First {
		return nil // il manque le début
	}
	var examples []Example
	var s Situation
	for i, o := range offers {
		if o.Kind == ebay.SellerCounter {
			continue // déjà vue : c'est la réponse à l'offre précédente
		}
		offer := o.Price / listing.Price
		if !(offer > 0 && offer <= 1) {
			break
		}
		reply, ok := reply(offers[i:], listing.Price)
		if !ok {
			break
		}
		if len(examples) == 0 {
			s = Situation{Offer: offer, First: offer, Ask: 1}
		} else {
			s = s.next(examples[len(examples)-1].Reply, offer)
		}
		s.Item = Item{
			Price: listing.Price, Usual: listing.Usual, Feedback: listing.Feedback, Category: listing.Category,
			Age: o.At/(24*3600) - listing.Start, Used: listing.Used,
		}
		examples = append(examples, Example{Situation: s, Reply: reply, Saving: saving(offers[i:], listing.Price), Seller: listing.Seller})
	}
	return examples
}

// reply retourne la réponse à la première des offres. ok est faux si c'est une
// contre-offre absente des données.
func reply(offers []ebay.Offer, price float32) (reply Reply, ok bool) {
	switch offers[0].Answer {
	case ebay.Accepted, ebay.AutoAccepted:
		return Accepts, true
	case ebay.Declined, ebay.AutoDeclined:
		return Refuses, true
	case ebay.SoldToOther:
		return Gone, true
	case ebay.Expired:
		return Silent, true
	}
	if len(offers) < 2 || offers[1].Kind != ebay.SellerCounter || !(offers[1].Price > 0) {
		return 0, false
	}
	return max(Asks(float64(offers[1].Price/price)), Asks(float64(offers[0].Price/price))), true
}

// saving retourne l'économie finale de l'acheteur, en part du prix affiché.
func saving(offers []ebay.Offer, price float32) float32 {
	for _, o := range offers {
		if o.Accepted() {
			return min(max(1-o.Price/price, 0), 1)
		}
	}
	return 0
}
