package ebay

import "math"

// Step est la largeur d'une tranche d'offres, en part du prix affiché.
const Step = 0.05

// Reaction résume ce qui suit une première offre d'un certain niveau.
type Reaction struct {
	// Offer est le centre de la tranche, en part du prix affiché.
	Offer float64
	// Count est le nombre de négociations.
	Count int
	// Accepted, Countered, Declined, Expired et SoldToOther sont les parts de chaque
	// réponse immédiate. Leur somme vaut 1. AutoDeclined est la part des refus
	// automatiques, comprise dans Declined.
	Accepted, Countered, Declined, Expired, SoldToOther, AutoDeclined float64
	// Bought est la part des négociations qui finissent par une vente, même après
	// plusieurs offres.
	Bought float64
	// Paid est le prix payé moyen quand la vente a lieu, en part du prix affiché.
	Paid float64
	// Saving est l'économie moyenne, en part du prix affiché, une négociation sans
	// vente comptant pour 0.
	Saving float64
}

// Reactions classe les négociations par niveau de leur première offre, du plus bas
// au plus haut, et résume leur suite. keep choisit les annonces à étudier ; nil les
// garde toutes.
//
// skipped compte les négociations écartées : prix affiché inconnu, première offre
// nulle ou au-dessus du prix affiché, ou début manquant.
//
// Ces chiffres décrivent ce qui s'est passé, pas l'effet d'une offre : les acheteurs
// qui offrent peu ne visent peut-être pas les mêmes objets que les autres.
func Reactions(offers []Offer, listings Listings, keep func(Listing) bool) (reactions []Reaction, skipped int) {
	reactions = make([]Reaction, int(math.Round(1/Step))+1)
	for i := range reactions {
		reactions[i].Offer = float64(i) * Step
	}
	for n := range Negotiations(offers) {
		listing, ok := listings.Of(n[0].Item)
		if ok && keep != nil && !keep(listing) {
			continue
		}
		first := float64(n[0].Price) / float64(listing.Price)
		if !ok || n[0].Kind != First || first <= 0 || first > 1 {
			skipped++
			continue
		}
		reactions[int(math.Round(first/Step))].add(n, float64(listing.Price))
	}
	for i := range reactions {
		reactions[i].average()
	}
	return reactions, skipped
}

// add ajoute une négociation aux totaux.
func (r *Reaction) add(n []Offer, listed float64) {
	r.Count++
	switch n[0].Answer {
	case Accepted, AutoAccepted:
		r.Accepted++
	case Countered:
		r.Countered++
	case Declined:
		r.Declined++
	case AutoDeclined:
		r.Declined++
		r.AutoDeclined++
	case SoldToOther:
		r.SoldToOther++
	default:
		r.Expired++
	}
	for _, o := range n {
		if o.Accepted() {
			paid := float64(o.Price) / listed
			r.Bought++
			r.Paid += paid
			r.Saving += 1 - paid
			break
		}
	}
}

// average transforme les totaux en moyennes.
func (r *Reaction) average() {
	if r.Bought > 0 {
		r.Paid /= r.Bought
	}
	if r.Count > 0 {
		for _, x := range []*float64{&r.Accepted, &r.Countered, &r.Declined, &r.Expired, &r.SoldToOther, &r.AutoDeclined, &r.Bought, &r.Saving} {
			*x /= float64(r.Count)
		}
	}
}
