package selfplay

import (
	"math/rand"
	"testing"

	"github.com/owulveryck/alphazego/decision"
	"github.com/owulveryck/alphazego/decision/board/samples/tictactoe"
)

// plies compte les coups joués d'après les plans de l'acteur courant et de son
// adversaire.
func plies(s decision.State) int {
	var n int
	for _, x := range s.(*tictactoe.TicTacToe).Features()[:18] {
		n += int(x)
	}
	return n
}

func TestRandomOpenings(t *testing.T) {
	next := RandomOpenings(tictactoe.NewTicTacToe(), 7)
	rng := rand.New(rand.NewSource(1))
	lengths := map[int]int{}
	ids := map[string]bool{}
	for range 2000 {
		s := next(rng)
		if s.Evaluate() != decision.Undecided {
			t.Fatalf("départ terminal : %q", s.ID())
		}
		lengths[plies(s)]++
		ids[s.ID()] = true
	}
	for n := range 8 {
		if lengths[n] == 0 {
			t.Errorf("aucun départ après %d coups : %v", n, lengths)
		}
	}
	if len(lengths) != 8 {
		t.Errorf("départs de plus de 7 coups : %v", lengths)
	}
	if len(ids) < 500 {
		t.Errorf("%d départs différents, au moins 500 attendus", len(ids))
	}
}

func TestRandomOpenings_NoMoves(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	start := tictactoe.NewTicTacToe()
	for _, maxMoves := range []int{0, -1} {
		if got := RandomOpenings(start, maxMoves)(rng); got != decision.State(start) {
			t.Errorf("maxMoves = %d : départ %q, état initial attendu", maxMoves, got.ID())
		}
	}
	// Un état sans coup possible est rendu tel quel.
	for range 10 {
		if got := RandomOpenings(deadEnd{}, 3)(rng); got != decision.State(deadEnd{}) {
			t.Errorf("départ %q, impasse attendue", got.ID())
		}
	}
}

// Les exemples commencent à l'état fourni : l'ouverture n'est pas apprise.
func TestTrainFrom_LearnsFromGivenState(t *testing.T) {
	next := RandomOpenings(tictactoe.NewTicTacToe(), 7)
	learner := &recorder{}
	trainer := newTrainer(t, learner, DefaultConfig(), 1)
	var starts []string
	spy := func(rng *rand.Rand) decision.State {
		s := next(rng)
		starts = append(starts, s.ID())
		return s
	}
	if err := trainer.TrainFrom(spy, 20); err != nil {
		t.Fatal(err)
	}
	if len(starts) != 20 || len(learner.batches) != 20 {
		t.Fatalf("%d départs et %d parties, 20 attendus", len(starts), len(learner.batches))
	}
	for i, game := range learner.batches {
		if got := game[0].State.ID(); got != starts[i] {
			t.Errorf("partie %d : premier exemple %q, départ %q", i, got, starts[i])
		}
	}
}

// Depuis un état à un coup de la fin, un seul acteur joue. L'autre doit quand même
// recevoir son gain, sinon [Net] refuse l'exemple.
func TestTrainFrom_ActorWithoutMove(t *testing.T) {
	var state decision.State = tictactoe.NewTicTacToe()
	for _, cell := range []int{4, 0, 8, 2, 1, 7, 6, 3} { // il reste la case 5
		for _, move := range state.PossibleMoves() {
			if move.(*tictactoe.TicTacToe).LastAction() == cell {
				state = move
				break
			}
		}
	}
	if plies(state) != 8 || state.Evaluate() != decision.Undecided {
		t.Fatalf("position de test invalide : %d coups", plies(state))
	}
	learner := &recorder{}
	if err := newTrainer(t, learner, DefaultConfig(), 1).Train(state, 1); err != nil {
		t.Fatal(err)
	}
	game := learner.batches[0]
	if len(game) != 1 {
		t.Fatalf("%d exemples, 1 attendu", len(game))
	}
	for _, actor := range []decision.ActorID{state.CurrentActor(), state.PreviousActor()} {
		if v, ok := game[0].Values[actor]; !ok || v != 0 {
			t.Errorf("acteur %d : gain %v (présent : %v), match nul attendu", actor, v, ok)
		}
	}
	net, _ := newNet(t, 27, 9)
	if err := newTrainer(t, net, DefaultConfig(), 1).TrainFrom(RandomOpenings(tictactoe.NewTicTacToe(), 7), 100); err != nil {
		t.Errorf("le réseau refuse une partie courte : %v", err)
	}
}
