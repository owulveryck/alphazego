package main

import (
	"math"
	"math/rand"

	"github.com/owulveryck/alphazego/livre/chapitre09/decision"
	"github.com/owulveryck/alphazego/livre/chapitre13/mcts"
	"github.com/owulveryck/alphazego/livre/chapitre15/neural"
	"github.com/owulveryck/alphazego/livre/chapitre18/negotiation"
)

// actions est le nombre de choix que le réseau connaît : garder de 0 à 1 000 €, de 100 €
// en 100 €, puis accepter et refuser.
const actions = 13

// Money donne les vrais gains quand c'est fini, comme au chapitre 12. Avant, il dit qu'il
// ne sait pas.
type Money struct{}

// Evaluate répond au moteur.
func (Money) Evaluate(s decision.State) ([]float64, map[decision.ActorID]float64) {
	d := s.(negotiation.Deal)
	if d.Evaluate() == decision.Undecided {
		return mcts.Uniform(len(d.PossibleMoves())), map[decision.ActorID]float64{negotiation.A: 0.5, negotiation.B: 0.5}
	}
	return nil, map[decision.ActorID]float64{
		negotiation.A: d.Gain(negotiation.A) / negotiation.Total,
		negotiation.B: d.Gain(negotiation.B) / negotiation.Total,
	}
}

// Net est un évaluateur pour toute une famille de négociations. Il a deux réseaux du
// chapitre 15, parce que les deux personnes ont chacune leur gain.
type Net struct {
	Mine   *neural.Network // pour celui qui doit agir : son instinct, et son gain
	Theirs *neural.Network // pour l'autre : son gain seulement
}

// NewNet retourne un réseau qui ne sait rien.
func NewNet(neurons int, rng *rand.Rand) *Net {
	inputs := len(Inputs(negotiation.New(negotiation.Rules{Offers: 1, Step: 100})))
	return &Net{
		Mine:   neural.New(inputs, neurons, actions, rng),
		Theirs: neural.New(inputs, neurons, 1, rng),
	}
}

// Inputs décrit une négociation en 16 nombres, tous entre 0 et 1, du point de vue de celui
// qui doit agir.
func Inputs(d negotiation.Deal) []float64 {
	inputs := make([]float64, 6, 16)
	if d.Answering() {
		inputs[0] = 1
	}
	rules := d.Rules()
	left := max(0, rules.Offers-d.Refusals()-1) // les offres possibles après celle-ci
	inputs[1+min(left, 4)] = 1

	me := d.CurrentActor()
	for _, who := range []decision.ActorID{me, 3 - me} {
		person := rules.A
		if who == negotiation.B {
			person = rules.B
		}
		offered := 0.0
		if d.Answering() {
			offered = d.Worth(who) / negotiation.Total
		}
		now := math.Pow(person.Patience, float64(d.Refusals()))
		inputs = append(inputs,
			person.Patience,                   // sa patience
			now,                               // ce que vaut un euro maintenant
			now*person.Patience,               // ce qu'il vaudra après un refus
			person.Fallback/negotiation.Total, // ce qu'il gagnerait ailleurs
			offered,                           // ce que lui rapporte l'offre sur la table
		)
	}
	return inputs
}

// numbers retourne les numéros des choix permis : les onze offres, ou les deux réponses.
func numbers(d negotiation.Deal) []int {
	if d.Answering() {
		return []int{11, 12}
	}
	return []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
}

// allowed dit, pour chacun des 13 choix, s'il est permis.
func allowed(d negotiation.Deal) []bool {
	open := make([]bool, actions)
	for _, i := range numbers(d) {
		open[i] = true
	}
	return open
}

var single = []bool{true} // le second réseau n'a qu'un choix : il ne donne qu'un gain

// Evaluate répond au moteur.
func (n *Net) Evaluate(s decision.State) ([]float64, map[decision.ActorID]float64) {
	d := s.(negotiation.Deal)
	if d.Evaluate() != decision.Undecided {
		return Money{}.Evaluate(d)
	}
	inputs := Inputs(d)
	shares, mine := n.Mine.Predict(inputs, allowed(d))
	_, theirs := n.Theirs.Predict(inputs, single)
	first := numbers(d)[0]
	me := d.CurrentActor()
	return shares[first : first+len(numbers(d))], map[decision.ActorID]float64{me: mine, 3 - me: theirs}
}
