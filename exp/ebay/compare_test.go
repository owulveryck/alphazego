package ebay

import (
	"fmt"
	"math"
	"testing"
)

// sale décrit la première offre d'un acheteur et sa réponse.
type sale struct {
	item, buyer, hour int
	offer             float32
	answer            Answer
	then              []Offer // la suite de la négociation
}

// market construit les offres et les annonces. starts donne le jour de mise en vente de
// chaque objet ; tous sont du même vendeur, au même titre, à 100 $.
func market(starts map[int]int32, sales ...sale) ([]Offer, Listings) {
	var list Listings
	for item, start := range starts {
		list.set(item, Listing{Price: 100, Seller: 1, Title: 1, Start: start})
	}
	var all []Offer
	for _, s := range sales {
		n := append([]Offer{{Price: s.offer, Answer: s.answer}}, s.then...)
		for i := range n {
			n[i].Item, n[i].Buyer, n[i].At = uint32(s.item), uint32(s.buyer), int32(s.hour*3600+i)
		}
		all = append(all, n...)
	}
	return sorted(all), list
}

func same(t *testing.T, name string, got Gap, want float64) {
	t.Helper()
	if math.Abs(got.Value-want) > 1e-6 {
		t.Errorf("%s : écart %v, %v attendu", name, got.Value, want)
	}
}

func TestCompare(t *testing.T) {
	asks := []Offer{{Kind: SellerCounter, Price: 90, Answer: Accepted}}
	offers, list := market(map[int]int32{1: 0, 2: 1, 3: 0},
		sale{item: 1, buyer: 1, hour: 60, offer: 80, answer: Accepted},
		sale{item: 2, buyer: 2, hour: 50, offer: 50, answer: Countered, then: asks},
		sale{item: 3, buyer: 3, hour: 55, offer: 50, answer: Declined, then: []Offer{{Price: 70, Answer: AutoAccepted}}},
		sale{item: 3, buyer: 4, hour: 70, offer: 80, answer: Accepted}, // pas le premier acheteur
	)
	e := NewGroups(offers, list, SameProduct, nil).Compare(Always(.5), Always(.8))
	if e.Groups != 1 || e.Cases != 3 {
		t.Errorf("%d groupes, %d acheteurs", e.Groups, e.Cases)
	}
	same(t, "accepté", e.Accepted, -1)
	same(t, "une seule offre", e.Gain, (.1+0)/2-.2)
	same(t, "économie finale", e.Saving, (.1+.3)/2-.2)

	// Sur l'objet 3, le premier acheteur a échoué par construction.
	e = NewGroups(offers, list, SameItem, nil).Compare(Always(.5), Always(.8))
	if e.Groups != 1 || e.Cases != 2 {
		t.Errorf("même objet : %d groupes, %d acheteurs", e.Groups, e.Cases)
	}
	if e = NewGroups(offers, list, Everyone, nil).Compare(Always(.5), Always(.8)); e.Cases != 4 {
		t.Errorf("tous : %d acheteurs", e.Cases)
	}
	for name, e := range map[string]Effect{
		"même règle":     NewGroups(offers, list, SameProduct, nil).Compare(Always(.5), Always(.5)),
		"offre absente":  NewGroups(offers, list, SameProduct, nil).Compare(Always(.3), Always(.8)),
		"aucune annonce": NewGroups(offers, list, SameProduct, func(Listing) bool { return false }).Compare(Always(.5), Always(.8)),
	} {
		if e != (Effect{}) {
			t.Errorf("%s : %+v", name, e)
		}
	}
}

func TestNewGroups_SameProduct(t *testing.T) {
	low := func(item, hour int) sale {
		return sale{item: item, buyer: item, hour: hour, offer: 50, answer: Declined}
	}
	high := func(item, hour int) sale {
		return sale{item: item, buyer: item, hour: hour, offer: 80, answer: Accepted}
	}
	for name, c := range map[string]struct {
		starts map[int]int32
		change func(*Listing)
		sales  []sale
		want   int
	}{
		"en vente en même temps": {map[int]int32{1: 0, 2: 1}, nil, []sale{low(1, 60), high(2, 60)}, 1},
		"remis en vente":         {map[int]int32{1: 0, 2: 5}, nil, []sale{low(1, 60), high(2, 200)}, 0},
		"même jour que l'offre":  {map[int]int32{1: 0, 2: 2}, nil, []sale{low(1, 60), high(2, 200)}, 0},
		"deux séries":            {map[int]int32{1: 0, 2: 0, 3: 9, 4: 9}, nil, []sale{low(1, 60), high(2, 60), low(3, 300), high(4, 300)}, 2},
		"autre prix":             {map[int]int32{1: 0, 2: 1}, func(l *Listing) { l.Price = 101 }, []sale{low(1, 60), high(2, 60)}, 0},
		"autre état":             {map[int]int32{1: 0, 2: 1}, func(l *Listing) { l.Used = true }, []sale{low(1, 60), high(2, 60)}, 0},
		"autre titre":            {map[int]int32{1: 0, 2: 1}, func(l *Listing) { l.Title = 2 }, []sale{low(1, 60), high(2, 60)}, 0},
		"autre vendeur":          {map[int]int32{1: 0, 2: 1}, func(l *Listing) { l.Seller = 2 }, []sale{low(1, 60), high(2, 60)}, 0},
		"offre au-dessus du prix": {map[int]int32{1: 0, 2: 1}, nil,
			[]sale{low(1, 60), {item: 2, buyer: 2, hour: 60, offer: 180, answer: Accepted}}, 0},
	} {
		offers, list := market(c.starts, c.sales...)
		if c.change != nil {
			l, _ := list.Of(2)
			c.change(&l)
			list.set(2, l)
		}
		if e := NewGroups(offers, list, SameProduct, nil).Compare(Always(.5), Always(.8)); e.Groups != c.want {
			t.Errorf("%s : %d groupes, %d attendus", name, e.Groups, c.want)
		}
	}
}

// Une règle peut dépendre de l'annonce : là où elle conseille la même offre que l'autre, il
// n'y a rien à comparer.
func ExampleGroups_Compare() {
	offers, listings := market(map[int]int32{1: 0, 2: 0},
		sale{item: 1, buyer: 1, hour: 60, offer: 80, answer: Accepted},
		sale{item: 2, buyer: 2, hour: 60, offer: 65, answer: Declined},
	)
	groups := NewGroups(offers, listings, SameProduct, nil)
	cautious := func(l Listing) float64 {
		if l.Price >= 50 {
			return 0.80
		}
		return 0.65
	}
	e := groups.Compare(cautious, Always(0.65))
	fmt.Printf("%d groupe, %+.0f points d'économie\n", e.Groups, 100*e.Saving.Value)
	// Output: 1 groupe, +20 points d'économie
}
