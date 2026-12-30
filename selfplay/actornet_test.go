package selfplay

import (
	"math"
	"math/rand"
	"testing"

	"github.com/owulveryck/alphazego/decision"
	"github.com/owulveryck/alphazego/decision/board/samples/tictactoe"
	"github.com/owulveryck/alphazego/mcts"
	"github.com/owulveryck/alphazego/neural"
)

// entryGame : l'acteur 1 entre ou non sur le marché de l'acteur 2, qui répond par
// une guerre des prix ou par un partage. Ce n'est pas un jeu à somme nulle : la
// guerre nuit aux deux, le partage profite aux deux.
type entryGame struct {
	step   int // 0 : acteur 1, 1 : acteur 2, 2 : terminé
	action int
}

const (
	stayOut = iota
	enter
	fight
	share
)

func (g entryGame) CurrentActor() decision.ActorID {
	if g.step == 1 {
		return 2
	}
	return 1
}
func (g entryGame) PreviousActor() decision.ActorID {
	if g.step == 2 && g.action == stayOut {
		return 1
	}
	return 3 - g.CurrentActor()
}
func (g entryGame) Evaluate() decision.ActorID {
	if g.step == 2 {
		return decision.Stalemate
	}
	return decision.Undecided
}
func (g entryGame) PossibleMoves() []decision.State {
	switch g.step {
	case 0:
		return []decision.State{entryGame{2, stayOut}, entryGame{1, enter}}
	case 1:
		return []decision.State{entryGame{2, fight}, entryGame{2, share}}
	}
	return nil
}
func (g entryGame) ID() string           { return string([]byte{byte(g.step), byte(g.action)}) }
func (g entryGame) LastAction() int      { return g.action }
func (g entryGame) ActionSize() int      { return 4 }
func (g entryGame) FeatureShape() [3]int { return [3]int{1, 1, 2} }
func (g entryGame) Features() []float32 {
	return []float32{float32(1 - g.step), float32(g.step)}
}

// entryPayoffs donne les gains de fin de partie du jeu d'entrée.
type entryPayoffs struct{ Uniform }

func (entryPayoffs) EvaluateTerminal(s decision.State) map[decision.ActorID]float64 {
	switch s.(entryGame).action {
	case fight:
		return map[decision.ActorID]float64{1: -0.5, 2: -0.5}
	case share:
		return map[decision.ActorID]float64{1: 0.5, 2: 0.4}
	}
	return map[decision.ActorID]float64{1: 0, 2: 0.8}
}

func newActorNet(t *testing.T, inputs, actions int, actors ...decision.ActorID) (*Net, *neural.Network) {
	t.Helper()
	network, err := neural.New(inputs, []int{16}, actions, len(actors), rand.New(rand.NewSource(1)))
	if err != nil {
		t.Fatal(err)
	}
	net, err := NewActorNet(network, actors...)
	if err != nil {
		t.Fatal(err)
	}
	return net, network
}

// TestActorNet_LearnsNonZeroSum : par auto-jeu, le réseau trouve l'équilibre
// (entrer, partager) et prédit un gain positif pour les deux acteurs.
func TestActorNet_LearnsNonZeroSum(t *testing.T) {
	net, _ := newActorNet(t, 2, 4, 1, 2)
	net.Terminal = entryPayoffs{}
	cfg := DefaultConfig()
	cfg.Iterations = 50
	if err := newTrainer(t, net, cfg, 1).Train(entryGame{}, 1000); err != nil {
		t.Fatal(err)
	}
	if policy, _ := net.Evaluate(entryGame{}); policy[1] < 0.8 {
		t.Errorf("acteur 1 : policy %v, attendu entrer", policy)
	}
	policy, values := net.Evaluate(entryGame{1, enter})
	if policy[1] < 0.8 {
		t.Errorf("acteur 2 : policy %v, attendu partager", policy)
	}
	if math.Abs(values[1]-0.5) > 0.2 || math.Abs(values[2]-0.4) > 0.2 {
		t.Errorf("valeurs %v, attendu environ 0.5 et 0.4", values)
	}
}

// Un réseau à une valeur doit refuser ce jeu au lieu d'apprendre des gains faux.
func TestNet_RefusesNonZeroSum(t *testing.T) {
	net, _ := newNet(t, 2, 4)
	net.Terminal = entryPayoffs{}
	if err := newTrainer(t, net, DefaultConfig(), 1).Train(entryGame{}, 20); err == nil {
		t.Error("erreur attendue")
	}
}

// turn est une position de morpion dont on choisit les acteurs.
type turn struct {
	*tictactoe.TicTacToe
	current, previous decision.ActorID
}

func (s turn) CurrentActor() decision.ActorID  { return s.current }
func (s turn) PreviousActor() decision.ActorID { return s.previous }

func TestActorNet_TurnOrder(t *testing.T) {
	net, network := newActorNet(t, 27, 9, 5, 7, 9)
	game := tictactoe.NewTicTacToe()
	in, err := encode(game)
	if err != nil {
		t.Fatal(err)
	}
	_, out := network.Predict(in.features, in.legal)
	for _, tc := range []struct {
		current, previous decision.ActorID
		order             []decision.ActorID
	}{
		{5, 9, []decision.ActorID{5, 7, 9}},
		{7, 5, []decision.ActorID{7, 9, 5}},
		{9, 9, []decision.ActorID{9, 5, 7}}, // joue deux fois de suite
	} {
		s := turn{game, tc.current, tc.previous}
		_, values := net.Evaluate(s)
		gains := map[decision.ActorID]float64{5: 0.5, 7: 0.7, 9: 0.9}
		targets, err := net.targets(Example{State: s, Values: gains})
		if err != nil {
			t.Fatal(err)
		}
		for i, actor := range tc.order {
			if values[actor] != out[i] || targets[i] != gains[actor] {
				t.Errorf("acteur courant %d, sortie %d : ordre incorrect", tc.current, i)
			}
		}
	}
}

func TestActorNet_Errors(t *testing.T) {
	two, err := neural.New(27, []int{4}, 9, 2, rand.New(rand.NewSource(1)))
	if err != nil {
		t.Fatal(err)
	}
	for _, actors := range [][]decision.ActorID{{1}, {1, 2, 3}, {1, 1}} {
		if _, err := NewActorNet(two, actors...); err == nil {
			t.Errorf("acteurs %v : erreur attendue", actors)
		}
	}

	net, _ := newActorNet(t, 27, 9, 1, 2)
	single, _ := newNet(t, 27, 9)
	game := tictactoe.NewTicTacToe()
	uniform, _ := Uniform{}.Evaluate(game)
	zeroSum := map[decision.ActorID]float64{1: 1, 2: -1}
	for name, tc := range map[string]struct {
		net *Net
		ex  Example
	}{
		"acteur inconnu":     {net, Example{turn{game, 3, 1}, uniform, zeroSum}},
		"gain absent":        {net, Example{game, uniform, map[decision.ActorID]float64{1: 1}}},
		"deux fois de suite": {single, Example{turn{game, 1, 1}, uniform, zeroSum}},
	} {
		if err := tc.net.Learn([]Example{tc.ex}); err == nil {
			t.Errorf("%s : erreur attendue", name)
		}
	}
	for name, call := range map[string]func(){
		"NewNet à deux valeurs":    func() { NewNet(two) },
		"Evaluate, acteur inconnu": func() { net.Evaluate(turn{game, 3, 1}) },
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

// Le moteur accepte le réseau, y compris avec la valeur du meilleur coup.
func TestActorNet_WithMCTS(t *testing.T) {
	net, _ := newActorNet(t, 2, 4, 1, 2)
	net.Terminal = entryPayoffs{}
	m := mcts.NewAlphaMCTS(net, 1.5, mcts.WithBestMoveBackup())
	if got := m.RunMCTS(entryGame{}, 500).(entryGame).action; got != enter || m.ExpandErrors() != 0 {
		t.Errorf("action %d, %d erreurs", got, m.ExpandErrors())
	}
}
