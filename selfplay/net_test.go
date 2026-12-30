package selfplay

import (
	"math/rand"
	"testing"

	"github.com/owulveryck/alphazego/decision"
	"github.com/owulveryck/alphazego/decision/board/samples/taquin"
	"github.com/owulveryck/alphazego/decision/board/samples/tictactoe"
	"github.com/owulveryck/alphazego/mcts"
	"github.com/owulveryck/alphazego/neural"
)

func newNet(t *testing.T, inputs, actions int) (*Net, *neural.Network) {
	t.Helper()
	network, err := neural.New(inputs, []int{8}, actions, 1, rand.New(rand.NewSource(1)))
	if err != nil {
		t.Fatal(err)
	}
	return NewNet(network), network
}

func TestNet_Evaluate(t *testing.T) {
	net, network := newNet(t, 27, 9)
	game := tictactoe.NewTicTacToe()
	for _, move := range []uint8{0, 4} { // coups restants : 1, 2, 3, 5, 6, 7, 8
		if err := game.Play(move); err != nil {
			t.Fatal(err)
		}
	}
	policy, values := net.Evaluate(game)
	legal := []bool{false, true, true, true, false, true, true, true, true}
	byAction, predicted := network.Predict(game.Features(), legal)
	for i, action := range []int{1, 2, 3, 5, 6, 7, 8} {
		if policy[i] != byAction[action] {
			t.Errorf("coup %d : %v, attendu %v", action, policy[i], byAction[action])
		}
	}
	if values[tictactoe.Cross] != predicted[0] || values[tictactoe.Circle] != -predicted[0] {
		t.Errorf("valeurs %v, attendu ±%v", values, predicted[0])
	}

	m := mcts.NewAlphaMCTS(net, 1.5)
	m.RunMCTS(game, 100)
	if m.ExpandErrors() != 0 {
		t.Errorf("%d erreurs d'expansion", m.ExpandErrors())
	}
}

// Avec un seul acteur, la valeur ne doit pas être inversée.
func TestNet_SingleActor(t *testing.T) {
	puzzle := taquin.NewTaquin(2, 3, 10)
	puzzle.Shuffle(5, rand.New(rand.NewSource(1)))
	net, network := newNet(t, 6, 4)
	in, err := encode(puzzle)
	if err != nil {
		t.Fatal(err)
	}
	_, want := network.Predict(in.features, in.legal)
	if _, values := net.Evaluate(puzzle); len(values) != 1 || values[taquin.Player] != want[0] {
		t.Errorf("valeurs %v, attendu %v", values, want)
	}
}

func TestNewSample(t *testing.T) {
	game := tictactoe.NewTicTacToe()
	if err := game.Play(0); err != nil {
		t.Fatal(err)
	}
	policy := []float64{0, 0, 0, 1, 0, 0, 0, 0} // 4e coup légal : case 4
	s, err := NewSample(game, policy, 0.5)
	if err != nil {
		t.Fatal(err)
	}
	if s.Policy[4] != 1 || s.Legal[0] || !s.Legal[4] || s.Values[0] != 0.5 || len(s.Features) != 27 {
		t.Errorf("exemple inattendu : %+v", s)
	}
	if _, err := NewSample(game, policy[:3], 0); err == nil {
		t.Error("erreur attendue pour une policy trop courte")
	}
}

// Variantes invalides d'un état tensorisable.
type wrongMoves struct {
	*tictactoe.TicTacToe
	move decision.State
}

func (w wrongMoves) PossibleMoves() []decision.State { return []decision.State{w.move} }

type farAction struct{ *tictactoe.TicTacToe }

func (farAction) LastAction() int { return 99 }

func TestEncode_Errors(t *testing.T) {
	game := tictactoe.NewTicTacToe()
	for name, s := range map[string]decision.State{
		"sans tenseur":    deadEnd{},
		"sans action":     wrongMoves{game, deadEnd{}},
		"action hors jeu": wrongMoves{game, farAction{game}},
	} {
		if _, err := NewSample(s, []float64{1}, 0); err == nil {
			t.Errorf("%s : erreur attendue", name)
		}
	}
	defer func() {
		if recover() == nil {
			t.Error("Evaluate : panique attendue")
		}
	}()
	net, _ := newNet(t, 27, 9)
	net.Evaluate(deadEnd{})
}

func TestTable_Knows(t *testing.T) {
	game := tictactoe.NewTicTacToe()
	table := NewTable(Uniform{})
	if table.Knows(game) {
		t.Error("une table vide ne connaît rien")
	}
	if err := table.Learn([]Example{{State: game, Policy: make([]float64, 9)}}); err != nil {
		t.Fatal(err)
	}
	if !table.Knows(game) {
		t.Error("état appris inconnu")
	}
}

// TestNet_Learn vérifie que le réseau apprend d'une vraie partie d'auto-jeu.
func TestNet_Learn(t *testing.T) {
	net, network := newNet(t, 27, 9)
	game, err := newTrainer(t, net, DefaultConfig(), 1).play(tictactoe.NewTicTacToe())
	if err != nil {
		t.Fatal(err)
	}
	loss := func() float64 {
		var batch []neural.Sample
		for _, ex := range game {
			s, err := NewSample(ex.State, ex.Policy, ex.Values[ex.State.CurrentActor()])
			if err != nil {
				t.Fatal(err)
			}
			batch = append(batch, s)
		}
		l, err := network.Loss(batch, 0)
		if err != nil {
			t.Fatal(err)
		}
		return l
	}
	before := loss()
	for range 200 {
		if err := net.Learn(game); err != nil {
			t.Fatal(err)
		}
	}
	if after := loss(); after >= before*0.8 {
		t.Errorf("perte de %.3f à %.3f, une nette baisse est attendue", before, after)
	}
}

func TestNet_LearnErrors(t *testing.T) {
	net, _ := newNet(t, 27, 9)
	game := tictactoe.NewTicTacToe()
	uniform, _ := Uniform{}.Evaluate(game)
	for name, ex := range map[string]Example{
		"somme non nulle": {game, uniform, map[decision.ActorID]float64{1: 0.5, 2: 0.5}},
		"sans tenseur":    {deadEnd{}, nil, nil},
		"policy absente":  {game, nil, nil},
	} {
		if err := net.Learn([]Example{ex}); err == nil {
			t.Errorf("%s : erreur attendue", name)
		}
	}
}
