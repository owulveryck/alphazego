package ebay

import (
	"cmp"
	"math"
	"slices"
)

// Comparison choisit quels acheteurs sont comparés entre eux, pour mesurer l'effet de la
// première offre.
type Comparison int

const (
	// Everyone compare tous les acheteurs. C'est trompeur : les offres basses ne visent
	// pas les mêmes objets que les autres.
	Everyone Comparison = iota
	// SameItem compare les acheteurs d'un même objet. C'est trompeur aussi : l'objet
	// quitte la vente dès qu'une offre est acceptée, donc tous les acheteurs sauf le
	// dernier ont forcément échoué.
	SameItem
	// SameProduct compare les premiers acheteurs d'exemplaires identiques : même vendeur,
	// même titre, même état, même prix affiché. Avant une première offre, aucun acheteur
	// n'a échoué : le piège précédent disparaît.
	//
	// Les exemplaires doivent être en vente en même temps, tous affichés avant la première
	// offre. Sinon, le second serait souvent le premier, invendu puis remis en vente : le
	// premier acheteur aurait encore forcément échoué.
	SameProduct
)

// Effect est l'écart entre deux règles de première offre, là où des acheteurs comparables
// ont suivi l'une et l'autre.
type Effect struct {
	Groups int // groupes d'acheteurs comparables où les deux offres ont été faites
	Cases  int // acheteurs comparés
	// Accepted est l'écart sur la part d'offres acceptées aussitôt.
	Accepted Gap
	// Gain est l'écart d'économie, en part du prix affiché, pour un acheteur qui ne fait
	// qu'une offre et accepte la contre-offre. Il ne dépend que de la réponse du vendeur.
	Gain Gap
	// Saving est l'écart d'économie finale des vrais acheteurs, quoi qu'ils aient fait
	// ensuite.
	Saving Gap
}

// Gap est un écart mesuré.
type Gap struct {
	Value  float64
	Margin float64 // marge d'erreur : le vrai écart s'en éloigne rarement de plus de deux fois
}

const (
	outcomes = 3  // Accepted, Gain et Saving
	parts    = 20 // groupes de vendeurs, pour la marge d'erreur
	day      = 24 * 3600
)

// observation est une première offre et ce qu'elle a donné.
type observation struct {
	key      [4]uint32 // seules les observations de même clé sont comparées
	item     uint32
	start    int32 // mise en vente, en jours
	at       int32 // en secondes
	part     uint8
	level    uint8 // en pas de [Step]
	outcomes [outcomes]float32
}

// Groups contient des groupes d'acheteurs comparables.
type Groups struct {
	groups   [][]observation
	listings Listings
}

// NewGroups range les acheteurs par groupes comparables. keep choisit les annonces à
// étudier ; nil les garde toutes. offers doit être trié, comme le fait [ReadOffers].
func NewGroups(offers []Offer, listings Listings, by Comparison, keep func(Listing) bool) *Groups {
	var seen []observation
	for n := range Negotiations(offers) {
		listing, ok := listings.Of(n[0].Item)
		if !ok || keep != nil && !keep(listing) {
			continue
		}
		o, ok := observe(n, listing)
		if !ok {
			continue
		}
		switch by {
		case Everyone:
			o.key = [4]uint32{uint32(o.part)}
		case SameItem:
			o.key = [4]uint32{o.item}
		case SameProduct:
			o.key = [4]uint32{listing.Seller, listing.Title, math.Float32bits(listing.Price)}
			if listing.Used {
				o.key[3] = 1
			}
			if last := len(seen) - 1; last >= 0 && seen[last].item == o.item { // ne garder que le premier acheteur
				if o.at < seen[last].at {
					seen[last] = o
				}
				continue
			}
		}
		seen = append(seen, o)
	}
	slices.SortFunc(seen, func(a, b observation) int {
		return cmp.Or(slices.Compare(a.key[:], b.key[:]), cmp.Compare(a.start, b.start), cmp.Compare(a.item, b.item))
	})

	g := &Groups{listings: listings}
	var offered int32 // première offre reçue par le groupe
	for start, i := 0, 0; i <= len(seen); i++ {
		if i > start && (i == len(seen) || seen[i].key != seen[start].key || by == SameProduct && seen[i].start >= offered/day) {
			if i-start > 1 {
				g.groups = append(g.groups, seen[start:i])
			}
			start = i
		}
		if i < len(seen) && (i == start || seen[i].at < offered) {
			offered = seen[i].at
		}
	}
	return g
}

// observe résume une négociation. ok est faux si sa première offre est inutilisable.
func observe(n []Offer, listing Listing) (o observation, ok bool) {
	offer := n[0].Price / listing.Price
	if n[0].Kind != First || !(offer > 0 && offer <= 1) {
		return o, false
	}
	o = observation{
		item: n[0].Item, start: listing.Start, at: n[0].At, level: level(float64(offer)),
		part: uint8(listing.Seller * 2654435769 >> 16 % parts), // disperse les vendeurs
	}
	switch {
	case n[0].Accepted():
		o.outcomes[0], o.outcomes[1] = 1, 1-offer
	case n[0].Answer == Countered && len(n) > 1 && n[1].Kind == SellerCounter:
		o.outcomes[1] = max(0, 1-max(offer, n[1].Price/listing.Price))
	}
	for _, x := range n {
		if x.Accepted() {
			o.outcomes[2] = 1 - x.Price/listing.Price
			break
		}
	}
	return o, true
}

func level(offer float64) uint8 { return uint8(math.Round(offer / Step)) }

// Always est la règle qui offre toujours la même part du prix affiché.
func Always(offer float64) func(Listing) float64 { return func(Listing) float64 { return offer } }

// Compare mesure ce que rapporte la première offre conseillée par rule de plus que celle
// de other, en part du prix affiché. Dans chaque groupe où les deux ont été faites, il
// compare les deux moyennes. Les groupes où elles l'ont souvent été comptent davantage.
//
// Ce résultat ne vaut que pour ces groupes : là où personne n'offre 40 %, on ne sait pas
// ce que cela donnerait.
func (g *Groups) Compare(rule, other func(Listing) float64) Effect {
	var sums [parts][outcomes]float64
	var weights [parts]float64
	var e Effect
	for _, group := range g.groups {
		listing, _ := g.listings.Of(group[0].item)
		a, b := level(rule(listing)), level(other(listing))
		if a == b {
			continue
		}
		var n [2]float64
		var totals [2][outcomes]float64
		for _, o := range group {
			side := 0
			switch o.level {
			case a:
			case b:
				side = 1
			default:
				continue
			}
			n[side]++
			for k, x := range o.outcomes {
				totals[side][k] += float64(x)
			}
		}
		if n[0] == 0 || n[1] == 0 {
			continue
		}
		e.Groups++
		e.Cases += int(n[0] + n[1])
		weight, part := n[0]*n[1]/(n[0]+n[1]), group[0].part
		weights[part] += weight
		for k := range outcomes {
			sums[part][k] += weight * (totals[0][k]/n[0] - totals[1][k]/n[1])
		}
	}
	e.Accepted, e.Gain, e.Saving = gap(&sums, &weights, 0), gap(&sums, &weights, 1), gap(&sums, &weights, 2)
	return e
}

// gap calcule un écart et sa marge. Elle vient de la variation du résultat quand on retire
// un vingtième des vendeurs : les acheteurs d'un même vendeur se ressemblent, et les compter
// un par un la sous-estimerait.
func gap(sums *[parts][outcomes]float64, weights *[parts]float64, k int) Gap {
	var sum, weight float64
	for p := range parts {
		sum += sums[p][k]
		weight += weights[p]
	}
	if weight == 0 {
		return Gap{}
	}
	g := Gap{Value: sum / weight}
	for p := range parts {
		if rest := weight - weights[p]; rest > 0 {
			d := (sum-sums[p][k])/rest - g.Value
			g.Margin += d * d * (parts - 1) / parts
		}
	}
	g.Margin = math.Sqrt(g.Margin)
	return g
}
