package realseller

import (
	"compress/gzip"
	"fmt"
	"io"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestCalibration(t *testing.T) {
	var examples []Example
	for i := range 100 {
		e := Example{Situation: Situation{Offer: .55}, Reply: Refuses}
		if i < 30 {
			e.Reply = Accepts
		}
		examples = append(examples, e, Example{Situation: Situation{Offer: 1}}) // toujours accepté
	}
	bins := Calibration(examples, func(s Situation) []float64 { return []float64{float64(s.Offer) * float64(s.Offer)} })
	if low := bins[3]; math.Abs(low.Announced-.3025) > 1e-6 || low.Observed != .3 || low.Cases != 100 || bins[9] != (Bin{1, 1, 100}) || bins[2].Cases != 0 {
		t.Errorf("%+v", bins)
	}
}

func TestFollowed(t *testing.T) {
	// Les objets à 5 $ s'achètent à 50 %, ceux à 500 $ à 90 %. Presque tous les acheteurs
	// des premiers offrent 50 %, et presque tous ceux des seconds 90 %.
	rng := rand.New(rand.NewSource(1))
	var examples []Example
	for range 40000 {
		item, offer, minimum := Item{Price: 5}, float32(.5), float32(.5)
		if rng.Intn(4) == 0 {
			item, offer, minimum = Item{Price: 500}, .9, .9
		}
		if rng.Intn(10) == 0 {
			offer = 1.4 - offer // l'autre offre
		}
		e := Example{Situation: Situation{Item: item, Offer: offer}, Seller: rng.Uint32()}
		if offer >= minimum {
			e.Saving = 1 - offer
		}
		examples = append(examples, e, Example{Situation: Situation{Offer: .5, Round: 1}, Saving: 1}) // ignoré : 2e offre
	}
	for name, tc := range map[string]struct {
		rule func(Item) float64
		want float64
	}{
		"toujours 50 %": {func(Item) float64 { return .5 }, .75 * .5},
		"toujours 90 %": {func(Item) float64 { return .9 }, .1},
		"selon l'objet": {func(i Item) float64 {
			if i.Price > 100 {
				return .9
			}
			return .5
		}, .75*.5 + .25*.1},
	} {
		m := Followed(examples, tc.rule)
		if math.Abs(m.Saving-tc.want) > .01 || m.Cases < 5000 || !(m.Margin < .01) {
			t.Errorf("%s : %+v, %.3f attendu", name, m, tc.want)
		}
	}
}

func TestFollowed_Margin(t *testing.T) {
	// La moitié des acheteurs économisent 50 %, les autres rien : l'écart type est de
	// 0,25, et la marge de la moyenne est connue.
	examples := make([]Example, 40000)
	for i := range examples {
		examples[i] = Example{Situation: Situation{Item: Item{Price: 5}, Offer: .5}, Saving: .5 * float32(i%2), Seller: uint32(i)}
	}
	m, want := Followed(examples, func(Item) float64 { return .5 }), .25/math.Sqrt(40000)
	if m.Saving != .25 || m.Margin < want/2 || m.Margin > want*2 {
		t.Errorf("%+v, marge d'environ %.5f attendue", m, want)
	}
}

func TestFollowed_Usual(t *testing.T) {
	// À prix égal, les objets affichés deux fois trop cher se négocient mieux, et leurs
	// acheteurs offrent peu. Offrir 50 % n'y est pour rien.
	var examples []Example
	for i := range 4000 {
		e := Example{Situation: Situation{Item: Item{Price: 200, Usual: 200}, Offer: .5}, Seller: uint32(i)}
		if i%2 == 0 {
			e.Usual, e.Saving = 100, .5
			if i%40 == 0 {
				e.Offer = .8
			}
		} else if i%40 != 1 {
			e.Offer = .8
		}
		examples = append(examples, e)
	}
	low := Followed(examples, func(Item) float64 { return .5 })
	high := Followed(examples, func(Item) float64 { return .8 })
	if math.Abs(low.Saving-.25) > 1e-6 || math.Abs(high.Saving-.25) > 1e-6 {
		t.Errorf("%v et %v, 0.25 attendu dans les deux cas", low, high)
	}
}

func TestPlans(t *testing.T) {
	first := Situation{Offer: .4, First: .4, Ask: 1}
	second := first.next(Refuses, .6)
	third := second.next(Silent, .8)
	var examples []Example
	add := func(s Situation, replies map[Reply]int) {
		for r, n := range replies {
			for range n {
				examples = append(examples, Example{Situation: s, Reply: r})
			}
		}
	}
	add(first, map[Reply]int{Accepts: 100, Asks(.7): 200, Refuses: 500, Silent: 100, Gone: 100})
	add(second, map[Reply]int{Accepts: 500, Refuses: 250, Gone: 250})
	add(third, map[Reply]int{Accepts: 999})
	// Après une contre-offre, ce n'est plus le même plan.
	add(first.next(Asks(.7), .6), map[Reply]int{Accepts: 5000})
	add(first.next(Asks(.7), .5).next(Refuses, .6), map[Reply]int{Accepts: 5000})
	// Une 4e offre, et une 2e offre plus basse que la première.
	add(third.next(Refuses, .9), map[Reply]int{Accepts: 5000})
	add(first.next(Refuses, .3), map[Reply]int{Accepts: 5000})

	plans := NewPlans(examples)
	// 10 % paient 40 %, 20 % paient 70 %, et 60 % peuvent continuer.
	one := .1*.6 + .2*.3
	two := one + .6*.5*.4
	three := two + .6*.25*.2
	for _, tc := range []struct {
		offers []float64
		want   float64
		cases  int
	}{
		{[]float64{.4}, one, 1000}, {[]float64{.4, .6}, two, 1000}, {[]float64{.4, .6, .8}, three, 999},
		{[]float64{.45}, 0, 0}, {[]float64{.4, .65}, 0, 0},
	} {
		m := plans.Measure(tc.offers...)
		if math.Abs(m.Saving-tc.want) > 1e-6 || m.Cases != tc.cases || !(m.Margin >= 0 && m.Margin < .02) {
			t.Errorf("%v : %+v, %v attendu sur %d cas", tc.offers, m, tc.want, tc.cases)
		}
	}
	if r := plans[plan{8, 10, 12}]; r != nil {
		t.Errorf("une contre-offre a déjà eu lieu, ce n'est pas ce plan : %+v", r)
	}
	// Marge connue : 1 000 tirages d'un gain de 0,4 une fois sur deux.
	single := NewPlans(examples[1000:2000])
	single[plan{8}] = single[plan{8, 12}]
	if m := single.Measure(.4); math.Abs(m.Margin-.2/math.Sqrt(1000)) > 1e-6 {
		t.Errorf("marge %v", m.Margin)
	}
	for offers, want := range map[int][]float64{1: {.4}, 2: {.4, .6}, 3: nil} { // le plan en 3 offres est trop rare
		if best, m := plans.Best(offers); !slices.Equal(best, want) || (want != nil && m != plans.Measure(want...)) {
			t.Errorf("%d offres : %v, %+v", offers, best, m)
		}
	}
}

// writeGzip écrit un fichier compressé.
func writeGzip(t *testing.T, path, content string) {
	t.Helper()
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	w := gzip.NewWriter(file)
	if _, err := io.WriteString(w, content); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestRead(t *testing.T) {
	// Cent vendeurs, un objet chacun, et une offre de 60 $ sur 100 $ pour chaque objet.
	offers := "anon_item_id,anon_byr_id,src_cre_date,offr_type_id,status_id,offr_price\n5000,1,03jul2012 18:00:00,0,1,60\n"
	listings := "anon_item_id,start_price_usd,decline_price,meta_categ_id,anon_slr_id,fdbk_score_start,auct_start_dt,item_cndtn_id,ref_price3,ref_price4,anon_title_code\n"
	unseen, half := 0, 0
	for i := range uint32(100) {
		offers += fmt.Sprintf("%d,1,03jul2012 18:00:00,0,1,60\n", i)
		listings += fmt.Sprintf("%d,100,,281,%d,120,28jun2012,3000,,,9\n", i, i)
		if Unseen(i) {
			unseen++
		}
		if Chosen(i, .5) {
			half++
		}
	}
	dir := t.TempDir()
	writeGzip(t, filepath.Join(dir, "anon_bo_threads.csv.gz"), offers)
	if _, _, err := Read(dir, 1); err == nil {
		t.Error("fichier des annonces absent : erreur attendue")
	}
	writeGzip(t, filepath.Join(dir, "anon_bo_lists.csv.gz"), listings)
	for part, want := range map[float64]int{1: 100 - unseen, .5: half} {
		train, test, err := Read(dir, part)
		if err != nil {
			t.Fatal(err)
		}
		if len(train) != want || len(test) != unseen || want == 0 || unseen == 0 {
			t.Errorf("part %v : %d exemples et %d de test, %d et %d attendus", part, len(train), len(test), want, unseen)
		}
		for _, e := range test {
			if !Unseen(e.Seller) || math.Abs(float64(e.Saving)-.4) > 1e-6 || e.Reply != Accepts || e.Age != 5 {
				t.Errorf("%+v", e)
			}
		}
	}
	if _, _, err := Read(dir, 0); err == nil {
		t.Error("rien à apprendre : erreur attendue")
	}
}
