package sellers_test

import (
	"fmt"
	"math"
	"math/rand"
	"testing"

	"github.com/owulveryck/alphazego/livre/chapitre23/sellers"
)

func read(t testing.TB) (study, exam []sellers.Count) {
	study, exam, err := sellers.Read()
	if err != nil {
		t.Fatal(err)
	}
	return study, exam
}

func ExampleAsk() {
	fmt.Println(sellers.AskedLevel(sellers.Ask(18)), sellers.AskedLevel(sellers.Yes), sellers.AskedLevel(sellers.No))
	// Output: 18 0 0
}

// Le fichier ne contient que des totaux d'au moins 20 réponses : rien qui montre une
// négociation en particulier.
func TestReadOnlyTotals(t *testing.T) {
	study, exam := read(t)
	sum := 0.0
	for _, c := range append(study, exam...) {
		if c.Total < 20 {
			t.Errorf("%+v : %v réponses seulement", c.Situation, c.Total)
		}
		sum += c.Total
	}
	if sum != 35433943 {
		t.Errorf("%.0f réponses", sum)
	}
}

// Devant des vendeurs jamais étudiés, le réseau est moins surpris après l'étude.
func TestLearn(t *testing.T) {
	study, exam := read(t)
	rng := rand.New(rand.NewSource(1))
	net := sellers.New(32, rng)
	before := sellers.Surprise(exam, net.Predict)
	net.Learn(study, 500, rng)
	if after := sellers.Surprise(exam, net.Predict); after > before-0.3 {
		t.Errorf("surprise %v, puis %v", before, after)
	}
}

// Quelle que soit la situation, les chances font 1, et personne ne demande moins que l'offre.
func TestPredictors(t *testing.T) {
	study, _ := read(t)
	net := sellers.New(8, rand.New(rand.NewSource(1)))
	for name, predict := range map[string]sellers.Predictor{"réseau": net.Predict, "cahier": sellers.Notebook(study)} {
		for _, s := range []sellers.Situation{
			{Band: 3, Offer: 13}, {Band: 3, Before: sellers.Refused, Level: 1, Offer: 13},
			{Band: 0, Before: sellers.Asked, Level: 18, Offer: 15}, {Band: 4, Before: sellers.Refused, Level: 2, Offer: 3},
		} {
			sum := 0.0
			for reply, chance := range predict(s) {
				sum += chance
				if level := sellers.AskedLevel(reply); level > 0 && level < s.Offer && chance > 0 {
					t.Errorf("%s, %+v : il demande %d", name, s, level)
				}
			}
			if math.Abs(sum-1) > 1e-9 {
				t.Errorf("%s, %+v : %v", name, s, sum)
			}
		}
	}
}

func TestSample(t *testing.T) {
	study, _ := read(t)
	sum := 0.0
	for _, c := range sellers.Sample(study, 500, rand.New(rand.NewSource(1))) {
		sum += c.Total
	}
	if sum != 500 {
		t.Errorf("%v réponses", sum)
	}
}
