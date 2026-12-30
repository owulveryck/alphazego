package neural

import (
	"encoding/json"
	"math"
	"math/rand"
	"reflect"
	"strings"
	"testing"
)

// reload enregistre le réseau puis le relit.
func reload(t *testing.T, n *Network) *Network {
	t.Helper()
	data, err := json.Marshal(n)
	if err != nil {
		t.Fatal(err)
	}
	read := new(Network)
	if err := json.Unmarshal(data, read); err != nil {
		t.Fatal(err)
	}
	return read
}

func TestSave_ResumesTraining(t *testing.T) {
	// S'arrêter, enregistrer, relire et continuer revient à ne pas s'arrêter.
	for _, hidden := range [][]int{{8}, {8, 5}} {
		batch := randomBatch(rand.New(rand.NewSource(2)), 16, 4, 3, 2)
		train := func(n *Network) {
			for range 50 {
				if _, err := n.Train(batch, 0.05, 1e-4); err != nil {
					t.Fatal(err)
				}
			}
		}
		straight := newNetwork(t, 4, hidden, 3, 2)
		train(straight)
		resumed := reload(t, straight)
		if !reflect.DeepEqual(resumed, straight) {
			t.Fatalf("couches %v : le réseau relu est différent", hidden)
		}
		before := straight.params[0]
		train(resumed)
		if straight.params[0] != before {
			t.Fatalf("couches %v : le réseau relu partage ses poids avec l'original", hidden)
		}
		train(straight)
		if !reflect.DeepEqual(resumed, straight) {
			t.Errorf("couches %v : l'apprentissage repris diverge", hidden)
		}
	}
}

func TestMarshalJSON_Errors(t *testing.T) {
	diverged := newNetwork(t, 2, []int{3}, 2, 1)
	diverged.params[4] = math.NaN()
	for name, n := range map[string]*Network{"vide": {}, "divergé": diverged} {
		if _, err := json.Marshal(n); err == nil {
			t.Errorf("réseau %s : erreur attendue", name)
		}
	}
}

func TestUnmarshalJSON_Errors(t *testing.T) {
	data, err := json.Marshal(newNetwork(t, 2, []int{3}, 2, 1))
	if err != nil {
		t.Fatal(err)
	}
	good := string(data)
	for name, edit := range map[string][2]string{
		"autre version":         {`"version":1`, `"version":2`},
		"dimensions fausses":    {`"inputs":2`, `"inputs":3`},
		"dimension nulle":       {`"actions":2`, `"actions":0`},
		"dimension négative":    {`"hidden":[3]`, `"hidden":[-3]`},
		"sans couche cachée":    {`"hidden":[3]`, `"hidden":[]`},
		"dimension gigantesque": {`"hidden":[3]`, `"hidden":[7,8384883669867978007]`},
		"poids absents":         {`"params"`, `"autre"`},
		"mauvais type":          {`"inputs":2`, `"inputs":"2"`},
	} {
		bad := strings.Replace(good, edit[0], edit[1], 1)
		if bad == good {
			t.Fatalf("%s : le test ne modifie rien", name)
		}
		n := newNetwork(t, 5, []int{4}, 3, 2)
		if err := json.Unmarshal([]byte(bad), n); err == nil {
			t.Errorf("%s : erreur attendue", name)
		}
		if !reflect.DeepEqual(n, newNetwork(t, 5, []int{4}, 3, 2)) {
			t.Errorf("%s : le réseau a été modifié malgré l'erreur", name)
		}
	}
	if err := json.Unmarshal([]byte(good[:len(good)/2]), new(Network)); err == nil {
		t.Error("fichier coupé : erreur attendue")
	}
}
