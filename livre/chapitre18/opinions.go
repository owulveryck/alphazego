package main

import (
	"github.com/owulveryck/alphazego/livre/chapitre09/decision"
	"github.com/owulveryck/alphazego/livre/chapitre13/mcts"
	"github.com/owulveryck/alphazego/livre/chapitre18/negotiation"
)

// Money est l'évaluateur du chapitre 12. À la fin, il compte l'argent. Avant, il dit
// qu'il ne sait pas : 0,5 pour chacun, et la même part d'attention pour chaque choix.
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

// Whisper triche : l'arbitre lui souffle le bon choix, et elle lui donne la moitié de
// l'attention. Le reste est partagé entre les autres.
type Whisper struct{ Money }

// Evaluate répond au moteur.
func (w Whisper) Evaluate(s decision.State) ([]float64, map[decision.ActorID]float64) {
	policy, values := w.Money.Evaluate(s)
	perfect := -1
	for i := range policy {
		if s.(negotiation.Deal).Loss(i) < 1e-6 {
			perfect = i // à égalité, le dernier : celui qui garde le plus
			if s.(negotiation.Deal).Answering() {
				break // à égalité, accepter
			}
		}
	}
	for i := range policy {
		policy[i] = 0.5 / float64(len(policy)-1)
		if i == perfect {
			policy[i] = 0.5
		}
	}
	return policy, values
}
