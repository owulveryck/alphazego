package realseller

import (
	"math"
	"reflect"
	"testing"

	"github.com/owulveryck/alphazego/exp/ebay"
)

func TestReply(t *testing.T) {
	for price, want := range map[float64]string{0.85: "demande 85 %", 0.86: "demande 85 %", 0.001: "demande 5 %", 3: "demande 100 %"} {
		if got := Asks(price).String(); got != want {
			t.Errorf("%v : %q, %q attendu", price, got, want)
		}
	}
	for r := range replies {
		price, ok := Reply(r).Price()
		if ok != (r >= int(asks)) || (ok && Asks(price) != Reply(r)) || Reply(r).String() == "" {
			t.Errorf("réponse %d : %v, %v, %s", r, price, ok, Reply(r))
		}
	}
}

// listing est un objet affiché 200 $, mis en vente un jour avant le début des offres.
var listing = ebay.Listing{Price: 200, Usual: 160, Feedback: 50, Category: 281, Start: 9, Used: true, Seller: 12}

const day = 24 * 3600

func TestExamples(t *testing.T) {
	// Refusé à 80 $, l'acheteur offre 120 $, le vendeur demande 172 $, et l'acheteur
	// finit par payer 150 $.
	got := Examples([]ebay.Offer{
		{At: 10 * day, Price: 80, Kind: ebay.First, Answer: ebay.AutoDeclined},
		{At: 11 * day, Price: 120, Kind: ebay.First, Answer: ebay.Countered},
		{At: 11 * day, Price: 172, Kind: ebay.SellerCounter, Answer: ebay.Countered},
		{At: 12 * day, Price: 150, Kind: ebay.BuyerCounter, Answer: ebay.Accepted},
	}, listing)
	item := func(age int32) Item {
		return Item{Price: 200, Usual: 160, Feedback: 50, Category: 281, Age: age, Used: true}
	}
	want := []Example{
		{Situation{Item: item(1), Offer: .4, First: .4, Ask: 1}, Refuses, .25, 12},
		{Situation{Item: item(2), Offer: .6, First: .4, Previous: .4, Ask: 1, Round: 1, Last: Refuses}, Asks(.85), .25, 12},
		{Situation{Item: item(3), Offer: .75, First: .4, Previous: .6, Ask: .85, Round: 2, Last: Asks(.85)}, Accepts, .25, 12},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("exemples :\n%+v\nattendus :\n%+v", got, want)
	}
}

func TestExamples_Replies(t *testing.T) {
	first := func(price float32, answer ebay.Answer, more ...ebay.Offer) []ebay.Offer {
		return append([]ebay.Offer{{Price: price, Kind: ebay.First, Answer: answer}}, more...)
	}
	counter := func(price float32, answer ebay.Answer) ebay.Offer {
		return ebay.Offer{Price: price, Kind: ebay.SellerCounter, Answer: answer}
	}
	for name, tc := range map[string]struct {
		offers []ebay.Offer
		reply  Reply
		saving float32
	}{
		"accepte":               {first(150, ebay.Accepted), Accepts, .25},
		"accepté par eBay":      {first(200, ebay.AutoAccepted), Accepts, 0},
		"refuse":                {first(150, ebay.Declined), Refuses, 0},
		"silence":               {first(150, ebay.Expired), Silent, 0},
		"vendu ailleurs":        {first(150, ebay.SoldToOther), Gone, 0},
		"contre-offre acceptée": {first(100, ebay.Countered, counter(180, ebay.Accepted)), Asks(.9), .1},
		"contre-offre refusée":  {first(100, ebay.Countered, counter(180, ebay.Declined)), Asks(.9), 0},
		// Un prix demandé plus bas que l'offre n'a pas de sens : il y est ramené.
		"contre-offre sous l'offre":         {first(100, ebay.Countered, counter(40, ebay.Declined)), Asks(.5), 0},
		"contre-offre au-dessus de l'objet": {first(100, ebay.Countered, counter(400, ebay.Accepted)), Asks(1), 0},
	} {
		got := Examples(tc.offers, listing)
		if len(got) != 1 || got[0].Reply != tc.reply || math.Abs(float64(got[0].Saving-tc.saving)) > 1e-6 {
			t.Errorf("%s : %+v, attendu %v et %v", name, got, tc.reply, tc.saving)
			continue
		}
		if !got[0].legal()[got[0].Reply] {
			t.Errorf("%s : la vraie réponse est jugée impossible", name)
		}
	}
	for name, offers := range map[string][]ebay.Offer{
		"début manquant":        {{Price: 100, Kind: ebay.BuyerCounter, Answer: ebay.Accepted}},
		"offre nulle":           first(0, ebay.Declined),
		"offre trop haute":      first(201, ebay.Accepted),
		"contre-offre absente":  first(100, ebay.Countered),
		"contre-offre d'autrui": first(100, ebay.Countered, first(120, ebay.Accepted)...),
		"contre-offre nulle":    first(100, ebay.Countered, counter(0, ebay.Accepted)),
	} {
		if got := Examples(offers, listing); len(got) != 0 {
			t.Errorf("%s : %+v, aucun exemple attendu", name, got)
		}
	}
}

func TestFeatures(t *testing.T) {
	value := func(s Situation) map[string]float32 {
		m := map[string]float32{}
		for i, x := range s.features() {
			m[inputs[i].name] = x
		}
		if len(m) != len(inputs) {
			t.Fatal("deux entrées ont le même nom")
		}
		return m
	}
	item := Item{Price: 200, Usual: 160, Feedback: 50, Category: 281, Age: 2, Used: true}
	start := Situation{Item: item, Offer: .4, First: .4, Ask: 1}
	after := start.next(Asks(.85), .6)
	for name, tc := range map[string]struct {
		s    Situation
		want map[string]float32
	}{
		"première offre": {start, map[string]float32{
			"offre": .4, "offre précédente": 0, "offre de 40 %": 1, "offre de 60 %": 0, "2e offre": 0, "offre précédente refusée": 0,
			"catégorie 281": 1, "catégorie 1": 0, "occasion": 1, "prix habituel connu": 1, "offre / prix habituel": .5,
			"log(prix affiché / prix habituel)": .22314355, "log(1 + jours en vente) / 5": .21972246, "log(1 + note du vendeur) / 10": .39318255,
			"log(prix affiché) / 5": 1.0596634,
		}},
		"après une contre-offre": {after, map[string]float32{
			"offre": .6, "première offre": .4, "offre précédente": .4, "dernier prix demandé": .85, "le vendeur demandait 85 %": 1,
			"le vendeur demandait 100 %": 0, "offre / dernier prix demandé": .6 / .85, "2e offre": 1, "3e offre ou plus": 0,
		}},
		"après un refus": {after.next(Refuses, .7), map[string]float32{
			"dernier prix demandé": .85, "le vendeur demandait 85 %": 0, "offre précédente refusée": 1, "offre précédente sans réponse": 0,
			"2e offre": 0, "3e offre ou plus": 1, "offre précédente": .6,
		}},
		"après un silence": {start.next(Silent, .5), map[string]float32{"offre précédente refusée": 0, "offre précédente sans réponse": 1}},
		"objet inconnu": {Situation{Item: Item{Price: 1, Age: -3}, Offer: .5, First: .5, Ask: 1}, map[string]float32{
			"prix habituel connu": 0, "offre / prix habituel": 0, "log(prix affiché / prix habituel)": 0, "occasion": 0, "log(1 + jours en vente) / 5": 0,
		}},
		"prix aberrants": {Situation{Item: Item{Price: 1e6, Usual: 1}, Offer: .5, First: .5, Ask: 1}, map[string]float32{
			"offre / prix habituel": 2, "log(prix affiché / prix habituel)": 2,
		}},
	} {
		got := value(tc.s)
		for input, want := range tc.want {
			if x, ok := got[input]; !ok || math.Abs(float64(x-want)) > 1e-6 {
				t.Errorf("%s, %s : %v, %v attendu", name, input, x, want)
			}
		}
	}
}

func TestLegal(t *testing.T) {
	legal := Situation{Offer: .6}.legal()
	for r := range legal {
		price, asked := Reply(r).Price()
		if legal[r] != (!asked || price > .59) {
			t.Errorf("offre de 60 %%, %s : %v", Reply(r), legal[r])
		}
	}
}

func TestUnseen(t *testing.T) {
	var unseen, small, large int
	const sellers = 100000
	for s := range uint32(sellers) {
		half, tenth := Chosen(s, .5), Chosen(s, .1)
		if Unseen(s) {
			unseen++
		}
		if half {
			large++
		}
		if tenth {
			small++
		}
		if (tenth && !half) || (Unseen(s) && Chosen(s, 1)) || (!Unseen(s) && !Chosen(s, 1)) {
			t.Fatalf("vendeur %d : test %v, un dixième %v, la moitié %v", s, Unseen(s), tenth, half)
		}
	}
	for name, x := range map[string][2]float64{
		"tests": {float64(unseen) / sellers, .1}, "un dixième": {float64(small) / sellers, .09}, "la moitié": {float64(large) / sellers, .45},
	} {
		if math.Abs(x[0]-x[1]) > .01 {
			t.Errorf("%s : %v des vendeurs, %v attendu", name, x[0], x[1])
		}
	}
}
