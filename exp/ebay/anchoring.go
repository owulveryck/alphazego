package ebay

// Anchor dit de combien baisse le prix demandé par le vendeur quand la première offre
// baisse de 1. Avec 0,3, offrir 10 points de moins fait demander 3 points de moins. À
// 0, l'offre n'a pas d'influence.
type Anchor struct {
	// Overall compare toutes les négociations entre elles. Ce chiffre est trompeur :
	// un objet affiché trop cher attire à la fois des offres basses et des vendeurs
	// prêts à baisser, sans que les unes causent les autres.
	Overall float64
	// SameItem compare seulement des acheteurs du même objet, donc face au même
	// vendeur et au même prix affiché.
	SameItem float64
	// Items est le nombre d'objets où au moins deux acheteurs ont reçu une
	// contre-offre.
	Items int
}

// Anchoring mesure l'ancrage : une première offre basse fait-elle baisser la première
// contre-offre du vendeur ? Les prix sont comptés en part du prix affiché. Seules les
// négociations où le vendeur répond par un autre prix, entre l'offre et le prix
// affiché, sont étudiées.
func Anchoring(offers []Offer, listings Listings) Anchor {
	var anchor Anchor
	var overall, sameItem, current slope
	var item uint32
	flush := func() {
		if current.n >= 2 {
			anchor.Items++
			// Ne garder que les écarts à la moyenne de l'objet.
			sameItem.xx += current.xx - current.x*current.x/current.n
			sameItem.xy += current.xy - current.x*current.y/current.n
		}
		current = slope{}
	}
	for n := range Negotiations(offers) {
		listing, ok := listings.Of(n[0].Item)
		if !ok || len(n) < 2 || n[0].Kind != First || n[0].Answer != Countered || n[1].Kind != SellerCounter {
			continue
		}
		offer, ask := float64(n[0].Price)/float64(listing.Price), float64(n[1].Price)/float64(listing.Price)
		if offer <= 0 || ask < offer || ask > 1 {
			continue
		}
		if n[0].Item != item {
			flush()
			item = n[0].Item
		}
		overall.add(offer, ask)
		current.add(offer, ask)
	}
	flush()
	anchor.Overall, anchor.SameItem = overall.value(), sameItem.value()
	return anchor
}

// slope accumule les sommes d'une régression linéaire.
type slope struct{ n, x, y, xx, xy float64 }

func (s *slope) add(x, y float64) {
	s.n++
	s.x += x
	s.y += y
	s.xx += x * x
	s.xy += x * y
}

// value retourne la pente, ou 0 si les offres sont toutes égales.
func (s *slope) value() float64 {
	n := max(s.n, 1)
	spread := s.xx - s.x*s.x/n
	if spread <= 1e-12 {
		return 0
	}
	return (s.xy - s.x*s.y/n) / spread
}
