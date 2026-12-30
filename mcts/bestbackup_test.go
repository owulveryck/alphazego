package mcts

import (
	"testing"

	"github.com/owulveryck/alphazego/decision"
	"github.com/owulveryck/alphazego/decision/board/samples/tictactoe"
)

// treeState est un jeu décrit par son arbre, avec un gain par acteur.
type treeState struct {
	id            string
	actor, before decision.ActorID
	payoffs       map[decision.ActorID]float64 // non nil : état terminal
	winner        decision.ActorID             // issue, Stalemate si 0
	next          []*treeState
	chances       []float64 // non nil : la suite est tirée au sort
}

func (s *treeState) CurrentActor() decision.ActorID  { return s.actor }
func (s *treeState) PreviousActor() decision.ActorID { return s.before }
func (s *treeState) ID() string                      { return s.id }
func (s *treeState) Probabilities() []float64        { return s.chances }
func (s *treeState) Evaluate() decision.ActorID {
	switch {
	case s.payoffs == nil && s.winner == 0:
		return decision.Undecided
	case s.winner != 0:
		return s.winner
	}
	return decision.Stalemate
}
func (s *treeState) PossibleMoves() []decision.State {
	var moves []decision.State
	for _, n := range s.next {
		moves = append(moves, n)
	}
	return moves
}

// treeEvaluator est neutre et réutilise sa map : le moteur doit la copier.
type treeEvaluator struct {
	uniformEvaluator
	shared map[decision.ActorID]float64
}

func (e *treeEvaluator) Evaluate(s decision.State) ([]float64, map[decision.ActorID]float64) {
	policy, _ := e.uniformEvaluator.Evaluate(s)
	if e.shared == nil {
		e.shared = map[decision.ActorID]float64{}
	}
	e.shared[1], e.shared[2] = 0, 0
	return policy, e.shared
}

func (e *treeEvaluator) EvaluateTerminal(s decision.State) map[decision.ActorID]float64 {
	if t, ok := s.(*treeState); ok {
		return t.payoffs
	}
	return nil
}

// closeCall est un choix serré : l'acteur 2 prend 0.40 tout de suite, ou
// refuse et obtient 0.42 s'il trouve le seul bon coup parmi 11.
func closeCall() *treeState {
	leaf := func(id string, a, b float64) *treeState {
		return &treeState{id: id, actor: 1, before: 2, payoffs: map[decision.ActorID]float64{1: a, 2: b}}
	}
	refuse := &treeState{id: "refuse", actor: 2, before: 2}
	for i := range 10 {
		refuse.next = append(refuse.next, leaf("bad"+string(rune('0'+i)), -0.5, -0.7))
	}
	refuse.next = append(refuse.next, leaf("good", -0.6, 0.42))
	return &treeState{id: "root", actor: 2, before: 1, next: []*treeState{leaf("accept", -0.4, 0.40), refuse}}
}

func TestBestMoveBackup_CloseCall(t *testing.T) {
	// La moyenne se trompe de 500 à 5000 itérations et ne trouve qu'à 20000.
	// Le meilleur coup suffit dès 1000.
	const iterations = 2000
	average := NewAlphaMCTS(&treeEvaluator{}, 1.5).RunMCTS(closeCall(), iterations)
	if average.ID() != "accept" {
		t.Errorf("moyenne : le biais attendu a disparu, coup %q", average.ID())
	}
	best := NewAlphaMCTS(&treeEvaluator{}, 1.5, WithBestMoveBackup()).RunMCTS(closeCall(), iterations)
	if best.ID() != "refuse" {
		t.Errorf("meilleur coup : refus attendu, obtenu %q", best.ID())
	}
}

func TestBestMoveBackup_ValuesFollowBestChild(t *testing.T) {
	m := NewAlphaMCTS(&treeEvaluator{}, 1.5, WithBestMoveBackup())
	root := m.search(closeCall(), 5000)
	// Gains non à somme nulle : chaque acteur garde le sien.
	if root.values[1] != -0.6 || root.values[2] != 0.42 {
		t.Errorf("valeurs de la racine : %v", root.values)
	}
	if root.visits != 5000 {
		t.Errorf("visites = %v", root.visits)
	}
}

// Sans TerminalEvaluator, les valeurs viennent de l'issue de la partie.
func TestBestMoveBackup_TicTacToe(t *testing.T) {
	for name, tc := range map[string]struct {
		moves []uint8
		want  int
	}{
		"X gagne": {[]uint8{0, 3, 1, 4}, 2},
		"O pare":  {[]uint8{0, 4, 1}, 2},
	} {
		game := tictactoe.NewTicTacToe()
		for _, move := range tc.moves {
			if err := game.Play(move); err != nil {
				t.Fatal(err)
			}
		}
		m := NewAlphaMCTS(&uniformEvaluator{}, 1.5, WithBestMoveBackup())
		if got := m.RunMCTS(game, 2000).(*tictactoe.TicTacToe).LastAction(); got != tc.want {
			t.Errorf("%s : coup %d, attendu %d", name, got, tc.want)
		}
	}
}

func TestBestMoveBackup_Outcomes(t *testing.T) {
	won := &treeState{id: "won", actor: 1, before: 2, winner: 2}
	draw := &treeState{id: "draw", actor: 1, before: 2, winner: decision.Stalemate}
	root := &treeState{id: "root", actor: 2, before: 1, next: []*treeState{draw, won}}
	got := NewAlphaMCTS(&uniformEvaluator{}, 1.5, WithBestMoveBackup()).search(root, 200)
	if got.values[1] != -1 || got.values[2] != 1 {
		t.Errorf("victoire de 2 : %v", got.values)
	}
	root.next = root.next[:1]
	got = NewAlphaMCTS(&uniformEvaluator{}, 1.5, WithBestMoveBackup()).search(root, 200)
	if got.values[1] != 0 || got.values[2] != 0 {
		t.Errorf("match nul : %v", got.values)
	}
}
