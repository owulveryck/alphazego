package selfplay

import (
	"fmt"
	"math"
	"slices"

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
// Il existe deux sortes de Net :
//
//   - [NewNet] : une seule valeur, pour l'acteur courant. L'acteur précédent
//     reçoit la valeur opposée. Convient à un seul acteur, ou à deux acteurs qui
//     alternent dans un jeu à somme nulle.
//   - [NewActorNet] : une valeur par acteur. Convient aux gains quelconques et
//     aux acteurs qui jouent plusieurs fois de suite, comme en négociation.
type Net struct {
	// Rate est la longueur d'un pas de gradient, et L2 le poids de la
	// régularisation. Ils ne servent qu'à [Net.Learn]. [NewNet] choisit 0.1
	// et 1e-4.
	Rate, L2 float64

	// Terminal, s'il est renseigné, donne les gains de fin de partie, comme
	// negotiation.Evaluator. Sinon, le gagnant reçoit 1 et les autres -1.
	Terminal mcts.TerminalEvaluator

	network *neural.Network
	actors  []decision.ActorID // nil : une seule valeur
}

var _ mcts.TerminalEvaluator = (*Net)(nil)

// NewNet relie au MCTS un réseau à une seule valeur. Ses dimensions doivent
// correspondre à [board.Tensorizable] pour les états évalués.
//
// Panique si le réseau prédit plusieurs valeurs : il faut alors [NewActorNet].
func NewNet(network *neural.Network) *Net {
	if network.Values() != 1 {
		panic(fmt.Sprintf("selfplay: NewNet attend une valeur, le réseau en prédit %d", network.Values()))
	}
	return &Net{Rate: 0.1, L2: 1e-4, network: network}
}

// NewActorNet relie au MCTS un réseau qui prédit une valeur par acteur. actors
// doit contenir tous les acteurs du problème, dans l'ordre du tour de jeu.
//
// La première sortie correspond toujours à l'acteur courant, les suivantes aux
// acteurs qui le suivent dans actors. Le réseau voit ainsi chaque situation du
// point de vue de celui qui doit jouer.
func NewActorNet(network *neural.Network, actors ...decision.ActorID) (*Net, error) {
	if network.Values() != len(actors) {
		return nil, fmt.Errorf("selfplay: %d acteurs, mais le réseau prédit %d valeurs", len(actors), network.Values())
	}
	for i, a := range actors {
		if slices.Contains(actors[:i], a) {
			return nil, fmt.Errorf("selfplay: acteur %d en double", a)
		}
	}
	return &Net{Rate: 0.1, L2: 1e-4, network: network, actors: slices.Clone(actors)}, nil
}

// turnOrder retourne les acteurs dans l'ordre des sorties du réseau, l'acteur
// courant en premier.
func (n *Net) turnOrder(current decision.ActorID) ([]decision.ActorID, error) {
	i := slices.Index(n.actors, current)
	if i < 0 {
		return nil, fmt.Errorf("selfplay: acteur %d inconnu du réseau", current)
	}
	return append(slices.Clone(n.actors[i:]), n.actors[:i]...), nil
}

// Evaluate retourne la policy du réseau, dans l'ordre de
// [decision.State.PossibleMoves], et la valeur de chaque acteur.
//
// Panique si l'état n'est pas convertible en entrée du réseau, ou si son acteur
// courant ne fait pas partie de ceux de [NewActorNet].
func (n *Net) Evaluate(state decision.State) ([]float64, map[decision.ActorID]float64) {
	in, err := encode(state)
	if err != nil {
		panic(err)
	}
	byAction, predicted := n.network.Predict(in.features, in.legal)
	policy := make([]float64, len(in.actions))
	for i, action := range in.actions {
		policy[i] = byAction[action]
	}
	values := make(map[decision.ActorID]float64, 2)
	if n.actors == nil {
		// L'acteur courant est écrit en dernier : il l'emporte s'il est seul.
		values[state.PreviousActor()] = -predicted[0]
		values[state.CurrentActor()] = predicted[0]
		return policy, values
	}
	order, err := n.turnOrder(state.CurrentActor())
	if err != nil {
		panic(err)
	}
	for i, actor := range order {
		values[actor] = predicted[i]
	}
	return policy, values
}

// EvaluateTerminal retourne les gains donnés par Terminal, ou nil sans lui.
func (n *Net) EvaluateTerminal(state decision.State) map[decision.ActorID]float64 {
	if n.Terminal == nil {
		return nil
	}
	return n.Terminal.EvaluateTerminal(state)
}

// Learn fait un seul pas de gradient sur les exemples. Une [Memory] améliore
// nettement l'apprentissage du réseau.
//
// Retourne une erreur si un exemple ne convient pas au réseau, au lieu
// d'apprendre en silence des gains faux. Avec une seule valeur, les gains doivent
// être opposés et les acteurs alterner. Avec une valeur par acteur, chacun doit
// avoir un gain.
func (n *Net) Learn(game []Example) error {
	batch := make([]neural.Sample, len(game))
	for i, ex := range game {
		targets, err := n.targets(ex)
		if err != nil {
			return err
		}
		s, err := NewSample(ex.State, ex.Policy, targets...)
		if err != nil {
			return err
		}
		batch[i] = s
	}
	_, err := n.network.Train(batch, n.Rate, n.L2)
	return err
}

// targets retourne les gains de l'exemple dans l'ordre des sorties du réseau.
func (n *Net) targets(ex Example) ([]float64, error) {
	current := ex.State.CurrentActor()
	if n.actors == nil {
		value := ex.Values[current]
		if len(ex.Values) > 1 && current == ex.State.PreviousActor() {
			return nil, fmt.Errorf("selfplay: l'acteur %d joue deux fois de suite : utiliser NewActorNet", current)
		}
		for actor, other := range ex.Values {
			if actor != current && math.Abs(value+other) > 1e-9 {
				return nil, fmt.Errorf("selfplay: gains %v et %v non opposés : utiliser NewActorNet", value, other)
			}
		}
		return []float64{value}, nil
	}
	order, err := n.turnOrder(current)
	if err != nil {
		return nil, err
	}
	targets := make([]float64, len(order))
	for i, actor := range order {
		value, ok := ex.Values[actor]
		if !ok {
			return nil, fmt.Errorf("selfplay: aucun gain pour l'acteur %d", actor)
		}
		targets[i] = value
	}
	return targets, nil
}

// NewSample convertit un état en exemple d'apprentissage. policy suit l'ordre de
// [decision.State.PossibleMoves]. values suit celui des sorties du réseau :
// l'acteur courant en premier.
func NewSample(state decision.State, policy []float64, values ...float64) (neural.Sample, error) {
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
		Values:   values,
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
