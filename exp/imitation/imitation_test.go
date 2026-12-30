package imitation

import (
	"math"
	"math/rand"
	"testing"

	"github.com/owulveryck/alphazego/decision"
	"github.com/owulveryck/alphazego/decision/board/samples/tictactoe"
	"github.com/owulveryck/alphazego/neural"
	"github.com/owulveryck/alphazego/selfplay"
)

// perfectEvaluator répond toujours la solution exacte.
type perfectEvaluator map[string]Position

func (e perfectEvaluator) Evaluate(s decision.State) ([]float64, map[decision.ActorID]float64) {
	policy, value := Perfect(e[s.ID()])
	return policy, map[decision.ActorID]float64{s.CurrentActor(): value, s.PreviousActor(): -value}
}

func solution(positions []Position) perfectEvaluator {
	e := perfectEvaluator{}
	for _, p := range positions {
		e[p.State.ID()] = p
	}
	return e
}

// Les effectifs du morpion sont connus : 5478 positions, dont 958 terminales,
// et 765 classes de symétrie, dont 138 terminales.
func TestPositions(t *testing.T) {
	all := Positions()
	classes := map[string]bool{}
	for _, p := range all {
		classes[class(p.State)] = true
		if p.State.Evaluate() != decision.Undecided {
			t.Fatal("position terminale")
		}
	}
	if len(all) != 5478-958 || len(classes) != 765-138 {
		t.Errorf("%d positions et %d classes, attendu 4520 et 627", len(all), len(classes))
	}

	e := solution(all)
	start := e[tictactoe.NewTicTacToe().ID()]
	if start.Value != 0 || start.Decisive() {
		t.Errorf("départ : match nul attendu quel que soit le coup, obtenu %+v", start)
	}
	// X menace la case 2 et doit y jouer pour gagner.
	game := tictactoe.NewTicTacToe()
	for _, move := range []uint8{0, 3, 1, 4} {
		if err := game.Play(move); err != nil {
			t.Fatal(err)
		}
	}
	p := e[game.ID()] // cases libres : 2, 5, 6, 7, 8
	if p.Value != 1 || !p.Decisive() || !p.Best[0] {
		t.Errorf("X gagne en 2 : obtenu %+v", p)
	}
}

func TestSplit_NoSymmetryLeak(t *testing.T) {
	all := Positions()
	seen, unseen := Split(all, 0.2, rand.New(rand.NewSource(1)))
	if len(seen)+len(unseen) != len(all) || len(unseen) < len(all)/10 || len(unseen) > len(all)*3/10 {
		t.Fatalf("%d vues, %d cachées", len(seen), len(unseen))
	}
	classes := map[string]bool{}
	for _, p := range seen {
		classes[class(p.State)] = true
	}
	for _, p := range unseen {
		if classes[class(p.State)] {
			t.Fatal("une position cachée a une symétrie visible")
		}
	}
}

func TestMetrics(t *testing.T) {
	all := Positions()
	perfect := solution(all)
	if a, e := Accuracy(perfect, all), ValueError(perfect, all); a != 1 || e != 0 {
		t.Errorf("solution : précision %v, erreur %v", a, e)
	}
	// Une policy uniforme obtient la proportion moyenne de bons coups.
	var want, count float64
	for _, p := range all {
		if !p.Decisive() {
			continue
		}
		count++
		var good float64
		for _, best := range p.Best {
			if best {
				good++
			}
		}
		want += good / float64(len(p.Best))
	}
	if got := Accuracy(selfplay.Uniform{}, all); math.Abs(got-want/count) > 1e-12 {
		t.Errorf("hasard : %v, attendu %v", got, want/count)
	}
	if Accuracy(perfect, nil) != 0 || ValueError(perfect, nil) != 0 {
		t.Error("sans position, les mesures doivent valoir 0")
	}
}

func TestSearch(t *testing.T) {
	_, some := Split(Positions(), 0.05, rand.New(rand.NewSource(1)))
	guide := selfplay.Uniform{}
	if got := Accuracy(Search{guide, 200}, some); got <= Accuracy(guide, some) {
		t.Errorf("la recherche devrait faire mieux que son guide : %v", got)
	}
}

// TestFit_Generalizes est le résultat attendu de l'expérience : le réseau joue
// bien des positions dont il n'a vu ni l'exemple ni les symétries.
func TestFit_Generalizes(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	all := Positions()
	seen, unseen := Split(all, 0.2, rng)
	samples, err := Samples(seen, From(solution(all)))
	if err != nil {
		t.Fatal(err)
	}
	cfg := DefaultConfig()
	cfg.Epochs = 15
	net, err := Fit(samples, cfg, rng)
	if err != nil {
		t.Fatal(err)
	}
	if got := Accuracy(net, unseen); got < 0.8 {
		t.Errorf("positions cachées : %.3f, attendu au moins 0.8 (hasard : %.3f)", got, Accuracy(selfplay.Uniform{}, unseen))
	}
	if got, base := ValueError(net, unseen), ValueError(selfplay.Uniform{}, unseen); got >= base {
		t.Errorf("erreur de valeur %.3f, pas mieux que 0 partout (%.3f)", got, base)
	}
}

func TestErrors(t *testing.T) {
	all := Positions()[:1]
	short := func(Position) ([]float64, float64) { return nil, 0 }
	if _, err := Samples(all, short); err == nil {
		t.Error("Samples : erreur attendue pour une policy vide")
	}
	cfg := DefaultConfig()
	if _, err := Fit([]neural.Sample{{}}, cfg, rand.New(rand.NewSource(1))); err == nil {
		t.Error("Fit : erreur attendue pour un exemple invalide")
	}
	cfg.Hidden = 0
	if _, err := Fit(nil, cfg, rand.New(rand.NewSource(1))); err == nil {
		t.Error("Fit : erreur attendue sans neurone")
	}
}

// TestSelfPlay_Memory : le réseau dépasse nettement le hasard après une courte
// période d'auto-jeu, sans professeur.
func TestSelfPlay_Memory(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	network, err := neural.New(27, []int{64}, 9, 1, rng)
	if err != nil {
		t.Fatal(err)
	}
	memory, err := selfplay.NewMemory(selfplay.NewNet(network), selfplay.DefaultMemoryConfig(), rng)
	if err != nil {
		t.Fatal(err)
	}
	trainer, err := selfplay.NewTrainer(memory, selfplay.DefaultConfig(), rng)
	if err != nil {
		t.Fatal(err)
	}
	if err := trainer.Train(tictactoe.NewTicTacToe(), 300); err != nil {
		t.Fatal(err)
	}
	all := Positions()
	if got, luck := Accuracy(memory, all), Accuracy(selfplay.Uniform{}, all); got < luck+0.1 {
		t.Errorf("coups parfaits : %.3f, hasard %.3f", got, luck)
	}
}
