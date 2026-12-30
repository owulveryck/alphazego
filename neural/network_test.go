package neural

import (
	"fmt"
	"math"
	"math/rand"
	"runtime"
	"slices"
	"testing"

	"github.com/owulveryck/alphazego/decision/board/samples/tictactoe"
)

func newNetwork(t *testing.T, inputs int, hidden []int, actions, values int) *Network {
	t.Helper()
	n, err := New(inputs, hidden, actions, values, rand.New(rand.NewSource(1)))
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// randomBatch crée des exemples aléatoires, avec une action illégale chacun.
func randomBatch(rng *rand.Rand, size, inputs, actions, values int) []Sample {
	batch := make([]Sample, size)
	for i := range batch {
		s := Sample{
			Features: make([]float32, inputs),
			Legal:    make([]bool, actions),
			Policy:   make([]float64, actions),
			Values:   make([]float64, values),
		}
		for m := range s.Values {
			s.Values[m] = 2*rng.Float64() - 1
		}
		for j := range s.Features {
			s.Features[j] = float32(rng.NormFloat64())
		}
		var sum float64
		for k := range s.Policy {
			if k == i%actions {
				continue
			}
			s.Legal[k] = true
			s.Policy[k] = rng.Float64()
			sum += s.Policy[k]
		}
		for k := range s.Policy {
			s.Policy[k] /= sum
		}
		batch[i] = s
	}
	return batch
}

// ticTacToeBatch crée des exemples à partir de vraies positions : beaucoup
// d'entrées y sont nulles, comme pendant l'auto-jeu.
func ticTacToeBatch(t *testing.T) []Sample {
	t.Helper()
	game := tictactoe.NewTicTacToe()
	var batch []Sample
	for i, move := range []uint8{4, 0, 8, 2, 1} {
		legal := make([]bool, game.ActionSize())
		for _, m := range game.PossibleMoves() {
			legal[m.(*tictactoe.TicTacToe).LastAction()] = true
		}
		policy := make([]float64, len(legal))
		policy[move] = 1
		values := []float64{[]float64{0, -0.5, 0.8}[i%3]}
		batch = append(batch, Sample{game.Features(), legal, policy, values})
		if err := game.Play(move); err != nil {
			t.Fatal(err)
		}
	}
	return batch
}

// TestGradient compare chaque dérivée calculée par rétropropagation à sa
// définition : la variation de la perte quand on bouge un seul paramètre.
func TestGradient(t *testing.T) {
	rng := rand.New(rand.NewSource(2))
	for name, tc := range map[string]struct {
		n     *Network
		batch []Sample
		l2    float64
	}{
		"un exemple":     {newNetwork(t, 5, []int{7}, 4, 1), randomBatch(rng, 1, 5, 4, 1), 0},
		"lot":            {newNetwork(t, 5, []int{7}, 4, 1), randomBatch(rng, 6, 5, 4, 1), 0},
		"régularisation": {newNetwork(t, 5, []int{7}, 4, 1), randomBatch(rng, 6, 5, 4, 1), 0.1},
		"3 valeurs":      {newNetwork(t, 5, []int{7}, 4, 3), randomBatch(rng, 6, 5, 4, 3), 0.01},
		"2 couches":      {newNetwork(t, 5, []int{7, 6}, 4, 2), randomBatch(rng, 6, 5, 4, 2), 0.01},
		"3 couches":      {newNetwork(t, 5, []int{6, 8, 7}, 4, 2), randomBatch(rng, 6, 5, 4, 2), 0},
		"morpion":        {newNetwork(t, 27, []int{16}, 9, 1), ticTacToeBatch(t), 1e-4},
	} {
		t.Run(name, func(t *testing.T) {
			_, grad := tc.n.gradient(tc.batch, tc.l2)
			loss := func() float64 {
				l, err := tc.n.Loss(tc.batch, tc.l2)
				if err != nil {
					t.Fatal(err)
				}
				return l
			}
			const h = 1e-5
			for i, p := range tc.n.params {
				tc.n.params[i] = p + h
				up := loss()
				tc.n.params[i] = p - h
				down := loss()
				tc.n.params[i] = p
				if want := (up - down) / (2 * h); math.Abs(grad[i]-want) > 1e-7 {
					t.Errorf("paramètre %d : gradient %.9f, numérique %.9f", i, grad[i], want)
				}
			}
			// Un gradient nul partout passerait la comparaison si la perte
			// ignorait une couche.
			g := tc.n.view(grad)
			parts := map[string][]float64{
				"policyW": g.policyW, "policyB": g.policyB, "valueW": g.valueW, "valueB": g.valueB,
			}
			for l := range g.hiddenW {
				parts[fmt.Sprintf("hiddenW[%d]", l)] = g.hiddenW[l]
				parts[fmt.Sprintf("hiddenB[%d]", l)] = g.hiddenB[l]
			}
			for layer, part := range parts {
				if dot(part, part) == 0 {
					t.Errorf("%s : gradient nul", layer)
				}
			}
		})
	}
}

// TestGradient_ManyExamples : répartir un grand lot entre les cœurs ne change rien. Le
// résultat est la moyenne des exemples, et toujours exactement le même.
func TestGradient_ManyExamples(t *testing.T) {
	n := newNetwork(t, 5, []int{7, 6}, 4, 2)
	batch := randomBatch(rand.New(rand.NewSource(2)), 3*chunk+5, 5, 4, 2)
	loss, grad := n.gradient(batch, 0.01)
	var meanLoss float64
	mean := make([]float64, len(grad))
	for _, s := range batch {
		l, g := n.gradient([]Sample{s}, 0.01)
		meanLoss += l / float64(len(batch))
		for i, x := range g {
			mean[i] += x / float64(len(batch))
		}
	}
	if math.Abs(loss-meanLoss) > 1e-12 {
		t.Errorf("perte %v, %v en moyenne", loss, meanLoss)
	}
	for i := range grad {
		if math.Abs(grad[i]-mean[i]) > 1e-12 {
			t.Errorf("paramètre %d : gradient %v, %v en moyenne", i, grad[i], mean[i])
		}
	}
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))
	if l, g := n.gradient(batch, 0.01); l != loss || !slices.Equal(g, grad) {
		t.Error("le résultat dépend du nombre de cœurs")
	}
}

func TestPredict(t *testing.T) {
	n := newNetwork(t, 5, []int{7}, 4, 1)
	for _, s := range randomBatch(rand.New(rand.NewSource(3)), 20, 5, 4, 1) {
		policy, values := n.Predict(s.Features, s.Legal)
		var sum float64
		for k, p := range policy {
			if s.Legal[k] != (p > 0) {
				t.Errorf("action %d : légale=%v, probabilité %v", k, s.Legal[k], p)
			}
			sum += p
		}
		if math.Abs(sum-1) > 1e-12 || len(values) != 1 || values[0] < -1 || values[0] > 1 {
			t.Errorf("somme %v, valeurs %v", sum, values)
		}
	}
}

// Des logits énormes ne doivent pas produire de NaN.
func TestPredict_LargeLogits(t *testing.T) {
	n := newNetwork(t, 1, []int{1}, 3, 2)
	copy(n.policyB, []float64{5000, -5000, 5000})
	policy, _ := n.Predict([]float32{0}, []bool{true, true, true})
	if math.Abs(policy[0]-0.5) > 1e-9 || policy[1] != 0 || math.Abs(policy[2]-0.5) > 1e-9 {
		t.Errorf("policy = %v", policy)
	}
}

func TestPredict_PanicsOnBadInput(t *testing.T) {
	n := newNetwork(t, 2, []int{3}, 2, 1)
	for name, call := range map[string]func(){
		"entrées":       func() { n.Predict(make([]float32, 1), []bool{true, true}) },
		"actions":       func() { n.Predict(make([]float32, 2), []bool{true}) },
		"aucune légale": func() { n.Predict(make([]float32, 2), []bool{false, false}) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s : panique attendue", name)
				}
			}()
			call()
		}()
	}
}

func TestNew(t *testing.T) {
	for _, hidden := range [][]int{nil, {0}, {4, 0}, {-1, 4}} {
		if _, err := New(1, hidden, 1, 1, nil); err == nil {
			t.Errorf("couches %v : erreur attendue", hidden)
		}
	}
	if n, want := newNetwork(t, 16, []int{64, 32}, 13, 2), 16*64+64+64*32+32+(13+2)*(32+1); n.Size() != want {
		t.Errorf("deux couches : Size() = %d, attendu %d", n.Size(), want)
	}
	n := newNetwork(t, 27, []int{32}, 9, 1)
	if want := 27*32 + 32 + 32*9 + 9 + 32 + 1; n.Size() != want || n.Values() != 1 {
		t.Errorf("Size() = %d, attendu %d", n.Size(), want)
	}
	other := newNetwork(t, 27, []int{32}, 9, 1)
	for i, p := range n.params {
		if p != other.params[i] {
			t.Fatal("réseaux différents à graine égale")
		}
	}
}

func TestInvalidBatch(t *testing.T) {
	n := newNetwork(t, 1, []int{2}, 2, 1)
	valid := func() Sample {
		return Sample{[]float32{1}, []bool{true, false}, []float64{1, 0}, []float64{0}}
	}
	for name, change := range map[string]func(*Sample){
		"entrées":           func(s *Sample) { s.Features = nil },
		"taille policy":     func(s *Sample) { s.Policy = nil },
		"action illégale":   func(s *Sample) { s.Policy = []float64{0.5, 0.5} },
		"négative":          func(s *Sample) { s.Policy = []float64{-1, 0} },
		"NaN":               func(s *Sample) { s.Policy = []float64{math.NaN(), 0} },
		"somme":             func(s *Sample) { s.Policy = []float64{0.5, 0} },
		"valeur":            func(s *Sample) { s.Values = []float64{math.NaN()} },
		"nombre de valeurs": func(s *Sample) { s.Values = nil },
	} {
		s := valid()
		change(&s)
		if _, err := n.Train([]Sample{valid(), s}, 0.1, 0); err == nil {
			t.Errorf("Train, %s : erreur attendue", name)
		}
		if _, err := n.Loss([]Sample{s}, 0); err == nil {
			t.Errorf("Loss, %s : erreur attendue", name)
		}
	}
	if _, err := n.Train(nil, 0.1, 0); err == nil {
		t.Error("erreur attendue pour un lot vide")
	}
}

// TestTrain_Memorizes : un réseau correct doit pouvoir apprendre par cœur
// quelques positions.
func TestTrain_Memorizes(t *testing.T) {
	n := newNetwork(t, 27, []int{32}, 9, 1)
	batch := ticTacToeBatch(t)
	before, err := n.Loss(batch, 0)
	if err != nil {
		t.Fatal(err)
	}
	for step := range 2000 {
		loss, err := n.Train(batch, 0.1, 0)
		if err != nil {
			t.Fatal(err)
		}
		if step == 0 && math.Abs(loss-before) > 1e-12 {
			t.Errorf("Train doit retourner la perte avant le pas : %v, attendu %v", loss, before)
		}
	}
	after, err := n.Loss(batch, 0)
	if err != nil {
		t.Fatal(err)
	}
	if after > 0.01 {
		t.Errorf("perte de %.4f à %.4f, attendu moins de 0.01", before, after)
	}
	for i, s := range batch {
		policy, values := n.Predict(s.Features, s.Legal)
		for k, p := range s.Policy {
			if math.Abs(policy[k]-p) > 0.05 {
				t.Errorf("position %d, action %d : %.3f, attendu %.3f", i, k, policy[k], p)
			}
		}
		if math.Abs(values[0]-s.Values[0]) > 0.1 { // converge plus lentement que la policy
			t.Errorf("position %d : valeur %.3f, attendu %.3f", i, values[0], s.Values[0])
		}
	}
}
