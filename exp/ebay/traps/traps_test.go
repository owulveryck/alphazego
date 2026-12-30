package traps

import (
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/owulveryck/alphazego/exp/ebay"
)

func read(t *testing.T, w World) ([]ebay.Offer, ebay.Listings) {
	t.Helper()
	offers, listings, err := w.Read()
	if err != nil {
		t.Fatal(err)
	}
	return offers, listings
}

// firsts parcourt les premiers acheteurs des exemplaires affichés le premier mois.
func firsts(offers []ebay.Offer, listings ebay.Listings, use func(seller uint32, level int, gain float64)) {
	last := uint32(0)
	for n := range ebay.Negotiations(offers) {
		l, _ := listings.Of(n[0].Item)
		if n[0].Item == last || l.Start > 170 {
			continue
		}
		last = n[0].Item
		gain := 0.0
		switch n[0].Answer {
		case ebay.Accepted:
			gain = 1 - float64(n[0].Price)/price
		case ebay.Countered:
			gain = 1 - float64(n[1].Price)/price
		}
		use(l.Seller, int(math.Round(float64(n[0].Price)/price/ebay.Step)), gain)
	}
}

// TestCompare vérifie quelles mesures résistent aux pièges. La vérité vient du même monde,
// rejoué en imposant l'offre à tous.
func TestCompare(t *testing.T) {
	for _, drift := range []float64{0, 0.1} {
		t.Run(fmt.Sprintf("dérive %v", drift), func(t *testing.T) { t.Parallel(); testCompare(t, drift) })
	}
}

func testCompare(t *testing.T, drift float64) {
	const reference = 0.65
	w := Default()
	w.Drift = drift
	replay := func(offer float64) []float64 {
		forced := w
		forced.First = offer
		gains := make([]float64, w.Sellers+1)
		offers, listings := read(t, forced)
		firsts(offers, listings, func(seller uint32, _ int, gain float64) { gains[seller] += gain / float64(w.Copies) })
		return gains
	}
	offers, listings := read(t, w)
	counts := make([][21]float64, w.Sellers+1)
	firsts(offers, listings, func(seller uint32, level int, _ float64) { counts[seller][level]++ })
	usual := replay(reference)
	for _, offer := range []float64{0.5, 0.8} {
		// La vérité, chez les vendeurs où les deux offres ont été faites.
		var truth, weight float64
		for seller, gain := range replay(offer) {
			a, b := counts[seller][int(math.Round(offer/ebay.Step))], counts[seller][int(math.Round(reference/ebay.Step))]
			if a > 0 && b > 0 {
				weight += a * b / (a + b)
				truth += a * b / (a + b) * (gain - usual[seller])
			}
		}
		truth /= weight
		for by, reliable := range map[ebay.Comparison]bool{ebay.Everyone: false, ebay.SameItem: false, ebay.SameProduct: true} {
			got := ebay.NewGroups(offers, listings, by, nil).Compare(ebay.Always(offer), ebay.Always(reference)).Gain
			if right := math.Abs(got.Value-truth) < 2.5*got.Margin; right != reliable {
				t.Errorf("dérive %v, offre %v, comparaison %v : %+.3f ± %.3f, vérité %+.3f", drift, offer, by, got.Value, got.Margin, truth)
			}
		}
	}
}

func TestAnchoring(t *testing.T) {
	t.Parallel()
	for _, anchor := range []float64{0, 0.3} {
		w := Default()
		w.Anchor = anchor
		a := ebay.Anchoring(read(t, w))
		if math.Abs(a.SameItem-anchor) > 0.1 || a.Overall < anchor+0.2 {
			t.Errorf("ancrage %v : %.2f à objet égal, %.2f entre tous les objets", anchor, a.SameItem, a.Overall)
		}
	}
}

func TestWorld_Save(t *testing.T) {
	w := World{Sellers: 20, Copies: 2, Months: 2, Buyers: 3, Seed: 1}
	dir := t.TempDir()
	if err := w.Save(dir); err != nil {
		t.Fatal(err)
	}
	offers, listings, err := ebay.Read(dir)
	wantOffers, wantListings := read(t, w)
	if err != nil || !reflect.DeepEqual(offers, wantOffers) || !reflect.DeepEqual(listings, wantListings) {
		t.Errorf("les fichiers relus diffèrent, erreur %v", err)
	}
}

func TestWorld_Plan(t *testing.T) {
	w := World{Sellers: 50, Copies: 1, Months: 1, Buyers: 1, Seed: 1, Plan: []float64{0.4, 0.6}}
	offers, _ := read(t, w)
	lengths := map[int]int{}
	for n := range ebay.Negotiations(offers) {
		lengths[len(n)]++
		for i, want := range []float32{40, 60} {
			if i < len(n) && n[i].Kind == ebay.First && n[i].Price != want {
				t.Errorf("offre %d : %v, %v imposée", i, n[i].Price, want)
			}
		}
	}
	if lengths[1] == 0 || lengths[2] == 0 {
		t.Errorf("longueurs des négociations : %v", lengths)
	}
}

func TestWorld_Errors(t *testing.T) {
	w := World{Sellers: 1, Copies: 1, Months: 1, Buyers: 1}
	if w.Save(filepath.Join(t.TempDir(), "absent")) == nil {
		t.Error("dossier absent : erreur attendue")
	}
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "anon_bo_lists.csv.gz"), 0o700); err != nil {
		t.Fatal(err)
	}
	if w.Save(dir) == nil {
		t.Error("fichier impossible à créer : erreur attendue")
	}
	r, closed := io.Pipe()
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	if w.Write(closed, io.Discard) == nil {
		t.Error("écriture impossible : erreur attendue")
	}
}

func Example() {
	offers, listings, err := Default().Read()
	if err != nil {
		fmt.Println(err)
		return
	}
	a := ebay.Anchoring(offers, listings)
	fmt.Println("Ces vendeurs ignorent le niveau de l'offre. Baisse demandée pour 10 points de moins :")
	fmt.Printf("%.0f points en comparant tous les objets, %.0f à objet égal\n", 10*a.Overall, 10*a.SameItem)
	// Output:
	// Ces vendeurs ignorent le niveau de l'offre. Baisse demandée pour 10 points de moins :
	// 5 points en comparant tous les objets, 1 à objet égal
}
