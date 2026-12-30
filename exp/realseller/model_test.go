package realseller

import (
	"encoding/json"
	"errors"
	"math"
	"math/rand"
	"reflect"
	"strings"
	"testing"

	"github.com/owulveryck/alphazego/decision/samples/haggling"
)

// simulate invente des vendeurs simples : ils acceptent à partir de 70 %, et demandent
// sinon 80 % si l'objet est neuf, ou refusent s'il est d'occasion.
func simulate(n int) []Example {
	rng := rand.New(rand.NewSource(3))
	examples := make([]Example, n)
	for i := range examples {
		s := Situation{Item: Item{Price: 100, Category: 1, Used: rng.Intn(2) == 0}, Offer: float32(1+rng.Intn(Steps)) / Steps, Ask: 1}
		s.First = s.Offer
		e := Example{Situation: s, Reply: Refuses}
		if s.Offer > .69 {
			e.Reply, e.Saving = Accepts, 1-s.Offer
		} else if !s.Used {
			e.Reply = Asks(.8)
		}
		examples[i] = e
	}
	return examples
}

var quick = Config{Hidden: []int{16}, Epochs: 4, Batch: 16, Rate: .3, Seed: 1}

func TestTrain(t *testing.T) {
	examples := simulate(4000)
	var epochs []int
	m, err := Train(examples, quick, func(epoch int, m *Model) error {
		epochs = append(epochs, epoch)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(epochs, []int{1, 2, 3, 4}) || m.Examples != 4000 {
		t.Errorf("passages %v, %d exemples", epochs, m.Examples)
	}
	unseen := simulate(5000)[4000:]
	network, table := Surprise(unseen, m.Respond), Surprise(unseen, NewTable(examples).Predict)
	if network > .1 || network > table/2 {
		t.Errorf("surprise %.3f, tableau %.3f : le tableau ignore l'état de l'objet", network, table)
	}
	if _, saving := m.Predict(Situation{Item: Item{Price: 100, Category: 1}, Offer: .75, First: .75, Ask: 1}); math.Abs(saving-.25) > .05 {
		t.Errorf("économie prédite %.3f, 0.25 attendue", saving)
	}

	// Relu, le modèle prédit la même chose.
	data, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	var read Model
	if err := json.Unmarshal(data, &read); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(&read, m) {
		t.Error("le modèle relu est différent")
	}
	for name, damaged := range map[string]string{
		"entrée renommée":  strings.Replace(string(data), "occasion", "neuf", 1),
		"réponse renommée": strings.Replace(string(data), "refuse", "accepte", 1),
		"sans réseau":      strings.Replace(string(data), `"Network":`, `"Autre":`, 1),
		"tronqué":          `{"Inputs": 3}`,
	} {
		if err := json.Unmarshal([]byte(damaged), &read); err == nil {
			t.Errorf("%s : erreur attendue", name)
		}
	}
	if !reflect.DeepEqual(&read, m) {
		t.Error("une lecture ratée ne doit rien changer")
	}
}

func TestTrain_Errors(t *testing.T) {
	examples := simulate(20)
	for name, change := range map[string]func(*Config){
		"aucun passage": func(c *Config) { c.Epochs = 0 },
		"lot vide":      func(c *Config) { c.Batch = 0 },
		"pas nul":       func(c *Config) { c.Rate = 0 },
		"pas NaN":       func(c *Config) { c.Rate = math.NaN() },
		"aucune couche": func(c *Config) { c.Hidden = nil },
	} {
		cfg := quick
		change(&cfg)
		if _, err := Train(examples, cfg, nil); err == nil {
			t.Errorf("%s : erreur attendue", name)
		}
	}
	if _, err := Train(nil, quick, nil); err == nil {
		t.Error("aucun exemple : erreur attendue")
	}
	bad := simulate(20)
	bad[7].Saving = 2
	if _, err := Train(bad, quick, nil); err == nil {
		t.Error("économie de 200 % : erreur attendue")
	}
	full := errors.New("disque plein")
	if _, err := Train(examples, quick, func(int, *Model) error { return full }); !errors.Is(err, full) {
		t.Errorf("l'erreur de progress doit remonter, pas %v", err)
	}
}

func TestKnown(t *testing.T) {
	first := Situation{Item: Item{Price: 100}, Offer: .5, First: .5, Ask: 1}
	refused, asked := first.next(Refuses, .6), first.next(Asks(.8), .6)
	var examples []Example
	add := func(s Situation, n int) {
		for range n {
			examples = append(examples, Example{Situation: s})
		}
	}
	add(first, enough)
	add(refused, enough-1)
	add(asked, enough)
	cfg := quick
	cfg.Epochs = 1
	m, err := Train(examples, cfg, nil)
	if err != nil {
		t.Fatal(err)
	}
	for name, tc := range map[string]struct {
		s    Situation
		want bool
	}{
		"assez vue":              {first, true},
		"trop rare":              {refused, false},
		"après 80 %":             {asked, true},
		"après 85 %":             {first.next(Asks(.85), .6), false},
		"jamais vue":             {first.next(Silent, .6), false},
		"autre objet, même cas":  {Situation{Item: Item{Price: 9}, Offer: .5, First: .5, Ask: 1}, true},
		"autre première offre":   {Situation{Offer: .55, First: .55, Ask: 1}, false},
		"autre offre précédente": {Situation{Offer: .55}.next(Asks(.8), .6), true},
	} {
		if got := m.Known(tc.s); got != tc.want {
			t.Errorf("%s : %v", name, got)
		}
	}
	for _, want := range []string{"offre 50 %", "offre 60 %, le vendeur refuse à 50 %", "offre 60 %, le vendeur demande 80 %"} {
		if m.Seen[want] == 0 {
			t.Errorf("%q absent de %v", want, m.Seen)
		}
	}
}

func TestTable(t *testing.T) {
	s := Situation{Offer: .5, First: .5, Ask: 1}
	var examples []Example
	for i := range 1000 {
		e := Example{Situation: s, Reply: Refuses}
		if i < 250 {
			e.Reply = Accepts
		}
		examples = append(examples, e)
	}
	table := NewTable(examples)
	for name, s := range map[string]Situation{"case connue": s, "même offre, autre passé": Situation{Offer: .4}.next(Refuses, .5)} {
		if p := table.Predict(s); math.Abs(p[Accepts]-.25) > .02 || math.Abs(p[Refuses]-.75) > .03 {
			t.Errorf("%s : %v", name, p)
		}
	}
	p := table.Predict(Situation{Offer: .9})
	if math.Abs(p[Accepts]-1/float64(replies)) > 1e-9 {
		t.Errorf("offre inconnue : %v", p)
	}
	if got, want := Surprise(examples, func(Situation) []float64 {
		p := make([]float64, replies)
		p[Accepts], p[Refuses] = .5, .25
		return p
	}), -(.25*math.Log(.5) + .75*math.Log(.25)); math.Abs(got-want) > 1e-9 {
		t.Errorf("surprise %v, %v attendue", got, want)
	}
	if err := Surprise(examples[:1], func(Situation) []float64 { return make([]float64, replies) }); !(err > 20 && err < 21) {
		t.Errorf("une réponse jugée impossible doit coûter cher, mais pas l'infini : %v", err)
	}
}

func TestFitFormula(t *testing.T) {
	// Des vendeurs qui suivent la formule : l'ajustement doit prédire aussi bien
	// qu'elle, même s'il trouve d'autres habitudes.
	truth := Invented()
	formula, err := Formula(truth)
	if err != nil {
		t.Fatal(err)
	}
	rng := rand.New(rand.NewSource(5))
	examples := make([]Example, 20000)
	for i := range examples {
		s := Situation{Offer: float32(6+rng.Intn(13)) / Steps}
		u, reply := rng.Float64(), 0
		for r, p := range formula(s) {
			if u -= p; u < 0 {
				reply = r
				break
			}
		}
		examples[i] = Example{Situation: s, Reply: Reply(reply)}
	}
	fitted, err := FitFormula(examples, 4000, rng)
	if err != nil {
		t.Fatal(err)
	}
	found, err := Formula(fitted)
	if err != nil {
		t.Fatal(err)
	}
	if best, got := Surprise(examples, formula), Surprise(examples, found); got > best+.02 {
		t.Errorf("surprise %.3f avec %+v, %.3f pour la vraie formule", got, fitted, best)
	}
	if _, err := FitFormula([]Example{{Situation: Situation{Offer: 1}}}, 10, rng); err == nil {
		t.Error("aucune première offre utile : erreur attendue")
	}
	if _, err := Formula(haggling.Habits{}); err == nil {
		t.Error("habitudes impossibles : erreur attendue")
	}
}

func TestGrouped(t *testing.T) {
	first := Situation{Offer: .5}
	examples := GroupedExamples([]Example{
		{Situation: first, Reply: Silent}, {Situation: first, Reply: Asks(.8)},
		{Situation: first.next(Refuses, .6)}, {Situation: Situation{Offer: 1}},
	})
	if len(examples) != 2 || examples[0].Reply != Refuses || examples[1].Reply != Asks(.8) {
		t.Errorf("%+v", examples)
	}
	p := Grouped(func(Situation) []float64 {
		p := make([]float64, replies)
		p[Accepts], p[Refuses], p[Silent], p[Gone], p[asks] = .1, .2, .3, .15, .25
		return p
	})(first)
	if math.Abs(p[Refuses]-.65) > 1e-9 || p[Silent] != 0 || p[Gone] != 0 || p[Accepts] != .1 || p[asks] != .25 {
		t.Errorf("%v", p)
	}
}
