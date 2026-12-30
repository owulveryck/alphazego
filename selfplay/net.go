package selfplay

import (
	"fmt"
	"math"

	"github.com/owulveryck/alphazego/decision"
	"github.com/owulveryck/alphazego/decision/board"
	"github.com/owulveryck/alphazego/mcts"
	"github.com/owulveryck/alphazego/neural"
)

// Net est un [mcts.Evaluator] qui interroge un réseau de neurones.
//
// Les états doivent implémenter [board.Tensorizable], et leurs successeurs
// [board.ActionRecorder], pour relier chaque coup à une sortie du réseau.
//
// Le réseau ne prédit qu'une valeur, pour l'acteur courant. Net donne la valeur
// opposée à l'acteur précédent : il ne convient donc qu'aux problèmes à deux
// acteurs et à somme nulle, ou à un seul acteur.
type Net struct {
	// Rate est la longueur d'un pas de gradient, et L2 le poids de la
	// régularisation. Ils ne servent qu'à [Net.Learn]. [NewNet] choisit 0.1
	// et 1e-4.
	Rate, L2 float64

	network *neural.Network
}

var _ mcts.Evaluator = (*Net)(nil)

// NewNet relie un réseau au MCTS. Ses dimensions doivent correspondre à
// [board.Tensorizable] pour les états évalués.
func NewNet(network *neural.Network) *Net { return &Net{Rate: 0.1, L2: 1e-4, network: network} }

// Evaluate retourne la policy du réseau, dans l'ordre de
// [decision.State.PossibleMoves], et sa valeur pour les deux acteurs.
//
// Panique si l'état n'est pas convertible en entrée du réseau.
func (n *Net) Evaluate(state decision.State) ([]float64, map[decision.ActorID]float64) {
	in, err := encode(state)
	if err != nil {
		panic(err)
	}
	byAction, value := n.network.Predict(in.features, in.legal)
	policy := make([]float64, len(in.actions))
	for i, action := range in.actions {
		policy[i] = byAction[action]
	}
	// L'acteur courant est écrit en dernier : il l'emporte s'il est seul.
	values := map[decision.ActorID]float64{state.PreviousActor(): -value}
	values[state.CurrentActor()] = value
	return policy, values
}

// Learn fait un seul pas de gradient sur les exemples. Une [Memory] améliore
// nettement l'apprentissage du réseau.
//
// Retourne une erreur si les gains ne sont pas à somme nulle : le réseau, qui ne
// prédit qu'une valeur, apprendrait en silence des gains faux pour l'adversaire.
func (n *Net) Learn(game []Example) error {
	batch := make([]neural.Sample, len(game))
	for i, ex := range game {
		current, previous := ex.State.CurrentActor(), ex.State.PreviousActor()
		value := ex.Values[current]
		if current != previous && math.Abs(value+ex.Values[previous]) > 1e-9 {
			return fmt.Errorf("selfplay: gains %v et %v : Net demande un jeu à somme nulle", value, ex.Values[previous])
		}
		s, err := NewSample(ex.State, ex.Policy, value)
		if err != nil {
			return err
		}
		batch[i] = s
	}
	_, err := n.network.Train(batch, n.Rate, n.L2)
	return err
}

// NewSample convertit un état en exemple d'apprentissage. policy suit l'ordre de
// [decision.State.PossibleMoves] et value est donnée pour l'acteur courant.
func NewSample(state decision.State, policy []float64, value float64) (neural.Sample, error) {
	in, err := encode(state)
	if err != nil {
		return neural.Sample{}, err
	}
	if len(policy) != len(in.actions) {
		return neural.Sample{}, fmt.Errorf("selfplay: policy de taille %d pour %d coups", len(policy), len(in.actions))
	}
	s := neural.Sample{
		Features: in.features,
		Legal:    in.legal,
		Policy:   make([]float64, len(in.legal)),
		Value:    value,
	}
	for i, action := range in.actions {
		s.Policy[action] = policy[i]
	}
	return s, nil
}

// input est un état sous la forme attendue par le réseau.
type input struct {
	features []float32
	legal    []bool // par action
	actions  []int  // action de chaque coup possible
}

// encode convertit un état en entrée du réseau.
func encode(state decision.State) (input, error) {
	t, ok := state.(board.Tensorizable)
	if !ok {
		return input{}, fmt.Errorf("selfplay: %T n'implémente pas board.Tensorizable", state)
	}
	moves := state.PossibleMoves()
	in := input{
		features: t.Features(),
		legal:    make([]bool, t.ActionSize()),
		actions:  make([]int, len(moves)),
	}
	for i, move := range moves {
		r, ok := move.(board.ActionRecorder)
		if !ok {
			return input{}, fmt.Errorf("selfplay: %T n'implémente pas board.ActionRecorder", move)
		}
		action := r.LastAction()
		if action < 0 || action >= len(in.legal) {
			return input{}, fmt.Errorf("selfplay: action %d hors de [0, %d[", action, len(in.legal))
		}
		in.actions[i] = action
		in.legal[action] = true
	}
	return in, nil
}
