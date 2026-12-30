package sellers

import (
	"fmt"
	"math/rand"
	"reflect"
	"testing"

	"github.com/owulveryck/alphazego/decision/samples/haggling"
)

// small est une configuration rapide.
func small() Config {
	p := haggling.DefaultParams()
	p.Steps, p.MaxOffers = 10, 3
	return Config{Params: p, Counts: []int{0, 60}, Sellers: 12, Population: 200, Candidates: 8, Seed: 1}
}

func ExampleHistory() {
	fmt.Println(Varied, "|", HighOffers, "|", DealsOnly)
	// Output: offres variées | offres toutes élevées | ventes conclues seulement
}

func TestMeasure(t *testing.T) {
	r, err := Measure(small())
	if err != nil {
		t.Fatal(err)
	}
	for i, x := range append([]float64{r.Default}, r.Learned...) {
		if x <= 0 || x > r.Best+1e-12 {
			t.Errorf("gain %d : %v, au plus %v attendu", i, x, r.Best)
		}
	}
	if r.Learned[1] <= r.Learned[0] || r.Learned[1] < 0.9*r.Best {
		t.Errorf("gains %v, meilleur %v : 60 négociations devraient aider", r.Learned, r.Best)
	}
	for k, m := range r.Margins {
		if m <= 0 || m > r.Best {
			t.Errorf("marge %d : %v", k, m)
		}
	}
	// La baisse à chaque réponse est l'habitude la plus facile à deviner.
	if before, after := r.Errors[0][2], r.Errors[1][2]; after > 0.6*before {
		t.Errorf("erreur sur la concession : %v puis %v", before, after)
	}
	// Le résultat ne dépend pas de l'ordre des calculs.
	if again, err := Measure(small()); err != nil || !reflect.DeepEqual(again, r) {
		t.Errorf("deux mesures identiques diffèrent : %+v et %+v (%v)", r, again, err)
	}
}

func TestMeasure_LearnsAllThePast(t *testing.T) {
	// Un arrêt à 20 négociations ne change rien à ce que l'on sait après 60.
	c := small()
	c.Counts = []int{0, 20, 60}
	stops, err := Measure(c)
	if err != nil {
		t.Fatal(err)
	}
	direct, err := Measure(small())
	if err != nil {
		t.Fatal(err)
	}
	if stops.Learned[2] != direct.Learned[1] || !reflect.DeepEqual(stops.Errors[2], direct.Errors[1]) {
		t.Errorf("après 60 négociations : %v avec un arrêt, %v sans", stops.Learned[2], direct.Learned[1])
	}
}

func TestPast(t *testing.T) {
	p := haggling.DefaultParams()
	p.Noise = 0.2
	start, err := haggling.New(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, history := range []History{Varied, HighOffers, DealsOnly} {
		records := Past(start, history, 300, rand.New(rand.NewSource(1)))
		if len(records) != 300 {
			t.Fatalf("%v : %d négociations, 300 attendues", history, len(records))
		}
		low, refused := 0, 0
		for _, r := range records {
			if len(r.Offers) == 0 || len(r.Offers)-len(r.Asks) > 1 || len(r.Asks) > len(r.Offers) {
				t.Fatalf("%v : négociation %+v", history, r)
			}
			if r.Offers[0] < 0.75-1e-9 {
				low++
			}
			if len(r.Asks) < len(r.Offers) && !r.Accepted {
				refused++
			}
		}
		if (low > 0) != (history != HighOffers) {
			t.Errorf("%v : %d premières offres basses", history, low)
		}
		if (refused > 0) != (history != DealsOnly) {
			t.Errorf("%v : %d refus", history, refused)
		}
	}
	// Avec un budget nul, aucune offre n'est possible, donc aucune vente.
	p.Budget = 0
	if start, err = haggling.New(p); err != nil {
		t.Fatal(err)
	}
	if records := Past(start, DealsOnly, 5, rand.New(rand.NewSource(1))); len(records) != 0 {
		t.Errorf("%d ventes sans budget", len(records))
	}
}

func TestMeasure_Errors(t *testing.T) {
	for name, change := range map[string]func(*Config){
		"aucun vendeur":          func(c *Config) { c.Sellers = 0 },
		"aucun passé":            func(c *Config) { c.Counts = nil },
		"passés en désordre":     func(c *Config) { c.Counts = []int{10, 0} },
		"passé négatif":          func(c *Config) { c.Counts = []int{-1} },
		"population trop petite": func(c *Config) { c.Population = 10 },
		"règles invalides":       func(c *Config) { c.Params.Budget = -1 },
		"aucun candidat":         func(c *Config) { c.Candidates = 0 },
	} {
		c := small()
		change(&c)
		if _, err := Measure(c); err == nil {
			t.Errorf("%s : erreur attendue", name)
		}
	}
}
