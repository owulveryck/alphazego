// Package purchase décrit un achat face à un vendeur appris, celui du chapitre 23.
package purchase

import (
	"fmt"
	"sync"

	"github.com/owulveryck/alphazego/livre/chapitre09/decision"
	"github.com/owulveryck/alphazego/livre/chapitre13/mcts"
	"github.com/owulveryck/alphazego/livre/chapitre23/sellers"
)

// Les deux personnes. L'acheteur est le seul à choisir.
const (
	Buyer  decision.ActorID = 1
	Seller decision.ActorID = 2
)

// Rules est ce qui ne change pas pendant l'achat.
type Rules struct {
	Seller sellers.Predictor            // qui répond à nos offres
	Known  func(sellers.Situation) bool // les offres permises. nil : toutes
	Band   int                          // la tranche du prix affiché, voir sellers.Situation
	Offers int                          // combien d'offres l'acheteur peut faire
}

// Purchase est une situation. Les prix sont des niveaux : 13 pour 65 % du prix affiché.
type Purchase struct {
	rules   *Rules
	now     sellers.Situation // ce que le vendeur a devant lui
	chances func() []float64  // ses réponses possibles, tant qu'on les attend
	made    int               // combien d'offres ont été faites
	ask     int               // le prix auquel on peut acheter tout de suite
	paid    int               // le prix payé
	over    bool
	last    decision.ActorID
	story   string
}

// New commence un achat : le vendeur a affiché son prix.
func New(r Rules) *Purchase {
	return &Purchase{rules: &r, now: sellers.Situation{Band: r.Band}, ask: sellers.Levels, last: Seller}
}

// Offer propose un prix.
func (p *Purchase) Offer(level int) *Purchase {
	next := *p
	next.now.Offer = level
	next.made++
	next.last = Buyer
	next.story += fmt.Sprintf("%d%% ? ", 5*level)
	// On n'interroge le vendeur appris qu'une fois par situation, et seulement si la
	// recherche s'y intéresse.
	next.chances = sync.OnceValue(func() []float64 { return p.rules.Seller(next.now) })
	return &next
}

// Close paie le prix demandé.
func (p *Purchase) Close() *Purchase {
	next := *p
	next.over, next.paid, next.last = true, p.ask, Buyer
	next.story += "fin"
	return &next
}

// Hear est la réponse du vendeur, par son numéro, voir sellers.Replies.
func (p *Purchase) Hear(reply int) *Purchase {
	next := *p
	next.chances, next.last = nil, Seller
	switch reply {
	case sellers.Yes:
		next.over, next.paid = true, p.now.Offer
		next.story += "oui"
	case sellers.No:
		next.now.Before, next.now.Level, next.ask = sellers.Refused, p.now.Offer, sellers.Levels
		next.story += "non. "
	default:
		next.ask = sellers.AskedLevel(reply)
		next.now.Before, next.now.Level = sellers.Asked, next.ask
		next.story += fmt.Sprintf("%d%%. ", 5*next.ask)
	}
	return &next
}

// Saved est ce que l'acheteur a économisé à la fin, en part du prix affiché.
func (p *Purchase) Saved() float64 {
	if p.paid == 0 {
		return 0
	}
	return 1 - float64(p.paid)/sellers.Levels
}

// Level est la dernière offre, ou 0.
func (p *Purchase) Level() int { return p.now.Offer }

// Les réponses aux questions du moteur.

// CurrentActor répond à « qui doit agir ? ».
func (p *Purchase) CurrentActor() decision.ActorID {
	if p.chances != nil {
		return Seller
	}
	return Buyer
}

// PreviousActor répond à « qui vient d'agir ? ».
func (p *Purchase) PreviousActor() decision.ActorID { return p.last }

// PossibleMoves répond à « que peut-on faire ? ». L'acheteur monte son offre, parmi celles
// qui sont permises, ou paie le prix demandé. Le vendeur répond.
func (p *Purchase) PossibleMoves() []decision.State {
	var moves []decision.State
	switch {
	case p.over:
	case p.chances != nil:
		for reply, chance := range p.chances() {
			if chance > 0 {
				moves = append(moves, p.Hear(reply))
			}
		}
	default:
		if p.made < p.rules.Offers {
			for level := p.now.Offer + 1; level < p.ask; level++ {
				if next := p.Offer(level); p.rules.Known == nil || p.rules.Known(next.now) {
					moves = append(moves, next)
				}
			}
		}
		moves = append(moves, p.Close())
	}
	return moves
}

// Probabilities répond à « quelles sont les chances de chaque réponse ? ».
func (p *Purchase) Probabilities() []float64 {
	if p.chances == nil {
		return nil
	}
	var chances []float64
	for _, chance := range p.chances() {
		if chance > 0 {
			chances = append(chances, chance)
		}
	}
	return chances
}

// Evaluate répond à « est-ce fini ? ».
func (p *Purchase) Evaluate() decision.ActorID {
	if p.over {
		return decision.Stalemate
	}
	return decision.Undecided
}

// ID répond à « où en est-on ? » : tout ce qui s'est dit.
func (p *Purchase) ID() string { return p.story }

// Money compte ce que l'acheteur a économisé, quand c'est fini. Avant, rien n'est gagné.
type Money struct{}

// Evaluate répond au moteur.
func (Money) Evaluate(s decision.State) ([]float64, map[decision.ActorID]float64) {
	p := s.(*Purchase)
	if p.over {
		return nil, map[decision.ActorID]float64{Buyer: p.Saved()}
	}
	return mcts.Uniform(len(p.PossibleMoves())), map[decision.ActorID]float64{Buyer: 0}
}

// Best calcule le meilleur choix de l'acheteur, et ce qu'il économise en moyenne, en
// passant en revue toutes les suites.
func Best(p *Purchase) (choice *Purchase, saved float64) {
	for _, move := range p.PossibleMoves() {
		if v := move.(*Purchase).Value(); choice == nil || v > saved+1e-9 {
			choice, saved = move.(*Purchase), v
		}
	}
	return choice, saved
}

// Value est ce que l'acheteur économise en moyenne, s'il choisit toujours au mieux.
func (p *Purchase) Value() float64 {
	if p.over {
		return p.Saved()
	}
	if p.chances == nil {
		_, saved := Best(p)
		return saved
	}
	sum := 0.0
	for reply, chance := range p.chances() {
		if chance > 0 {
			sum += chance * p.Hear(reply).Value()
		}
	}
	return sum
}

// Plan suit les meilleurs choix quand le vendeur refuse à chaque fois, et retourne les
// offres successives.
func Plan(p *Purchase) (levels []int, saved float64) {
	_, saved = Best(p)
	for {
		choice, _ := Best(p)
		if choice.over {
			return levels, saved
		}
		levels = append(levels, choice.now.Offer)
		p = choice.Hear(sellers.No)
	}
}
