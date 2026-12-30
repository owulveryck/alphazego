package realseller

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"sync"

	"github.com/owulveryck/alphazego/decision"
	"github.com/owulveryck/alphazego/mcts"
)

// Buyer est le seul décideur : les réponses du vendeur viennent de [decision.Nature].
const Buyer decision.ActorID = 1

// Rules décrit un achat face à un vendeur appris.
type Rules struct {
	Seller Predictor
	// Known limite l'acheteur aux offres dont la réponse est prévisible, voir
	// [Model.Known]. S'il est nil, toutes sont permises.
	Known func(Situation) bool
	Item  Item
	// MaxOffers est le nombre d'offres que l'acheteur peut faire.
	MaxOffers int
	// Budget est ce que vaut l'objet pour l'acheteur, en part du prix affiché. Son gain
	// est la différence avec le prix payé, ou 0 sans achat. Au-delà de 1, il préfère
	// payer le prix affiché que renoncer.
	Budget float64
}

// Purchase est un achat vu par l'acheteur. Il est immuable et implémente
// [decision.ChanceState].
//
// Après un refus ou un silence, l'acheteur peut refaire une offre, plus haute, ou payer
// le prix affiché, comme sur eBay.
type Purchase struct {
	rules     *Rules
	situation Situation // la dernière offre et ce qui la précède
	offers    int       // offres déjà faites
	last      Reply     // réponse à la dernière offre
	ask       int       // prix auquel l'acheteur peut acheter tout de suite, en pas
	history   string

	replies func() []float64 // réponses possibles, nil si l'on n'attend pas le vendeur
	over    bool             // l'achat est conclu ou abandonné
	closed  bool             // c'est l'acheteur qui l'a conclu ou abandonné
	paid    int              // prix payé, en pas, 0 sans achat
}

var _ decision.ChanceState = (*Purchase)(nil)

// NewPurchase crée un achat où l'acheteur va faire sa première offre.
func NewPurchase(r Rules) (*Purchase, error) {
	if r.Seller == nil || !(r.Item.Price > 0) || r.MaxOffers < 1 || !(r.Budget > 0 && r.Budget <= 10) {
		return nil, errors.New("realseller: il faut un vendeur, un prix affiché, au moins une offre, et un budget entre 0 et 10")
	}
	return &Purchase{rules: &r, ask: Steps}, nil
}

// CurrentActor retourne [Buyer], ou [decision.Nature] quand on attend le vendeur.
func (p *Purchase) CurrentActor() decision.ActorID {
	if p.replies != nil {
		return decision.Nature
	}
	return Buyer
}

// PreviousActor retourne l'auteur du dernier événement. Au départ, c'est
// [decision.Nature] : le vendeur a affiché son prix.
func (p *Purchase) PreviousActor() decision.ActorID {
	if p.replies != nil || p.closed {
		return Buyer
	}
	return decision.Nature
}

// Evaluate retourne [decision.Undecided], puis [decision.Stalemate] à la fin : personne
// n'a gagné, mais l'acheteur a un gain, voir [Purchase.Gain].
func (p *Purchase) Evaluate() decision.ActorID {
	if p.over {
		return decision.Stalemate
	}
	return decision.Undecided
}

// Gain retourne le gain de l'acheteur, en part du prix affiché. ok est faux si l'achat
// est en cours.
func (p *Purchase) Gain() (gain float64, ok bool) {
	if p.paid == 0 {
		return 0, p.over
	}
	return p.rules.Budget - float64(p.paid)/Steps, true
}

// Paid retourne le prix payé, en part du prix affiché. ok est faux si l'achat est en
// cours ou abandonné.
func (p *Purchase) Paid() (price float64, ok bool) { return float64(p.paid) / Steps, p.paid > 0 }

// Offer retourne la dernière offre, en part du prix affiché. ok est faux avant la
// première.
func (p *Purchase) Offer() (offer float64, ok bool) {
	return float64(p.situation.Offer), p.offers > 0
}

// PossibleMoves retourne les suites possibles. Pour l'acheteur : des offres croissantes,
// inférieures au prix demandé, puis payer ce prix, ou renoncer s'il dépasse son budget.
// Pour le vendeur : ses réponses, dans l'ordre de [Reply].
func (p *Purchase) PossibleMoves() []decision.State {
	switch {
	case p.over:
		return nil
	case p.replies != nil:
		var moves []decision.State
		for r, probability := range p.replies() {
			if probability > 0 {
				moves = append(moves, p.answered(Reply(r)))
			}
		}
		return moves
	}
	budget := int(math.Floor(p.rules.Budget*Steps + 1e-9))
	var moves []decision.State
	if p.offers < p.rules.MaxOffers {
		for offer := toStepOrZero(p.situation.Offer) + 1; offer < p.ask && offer <= budget; offer++ {
			if next := p.offer(offer); p.rules.Known == nil || p.rules.Known(next.situation) {
				moves = append(moves, next)
			}
		}
	}
	end := *p
	end.over, end.closed = true, true
	if p.ask <= budget {
		end.paid = p.ask
		end.history += "="
	} else {
		end.history += "x"
	}
	return append(moves, &end)
}

// toStepOrZero convertit une offre en pas ; 0 veut dire qu'il n'y en a pas encore.
func toStepOrZero(offer float32) int { return int(math.Round(float64(offer) * Steps)) }

// offer retourne l'état après une offre de l'acheteur.
func (p *Purchase) offer(step int) *Purchase {
	next := *p
	price := float32(step) / Steps
	if p.offers == 0 {
		next.situation = Situation{Item: p.rules.Item, Offer: price, First: price, Ask: 1}
	} else {
		next.situation = p.situation.next(p.last, price)
	}
	next.offers++
	next.history += strconv.Itoa(step) + "?"
	// Une seule prédiction par offre, et seulement si la recherche s'y intéresse.
	next.replies = sync.OnceValue(func() []float64 { return p.rules.Seller(next.situation) })
	return &next
}

// answered retourne l'état après une réponse du vendeur.
func (p *Purchase) answered(r Reply) *Purchase {
	next := *p
	next.replies, next.last, next.ask = nil, r, Steps
	next.history += strconv.Itoa(int(r)) + ";"
	switch price, ok := r.Price(); {
	case ok:
		next.ask = toStep(price)
	case r == Accepts:
		next.over, next.paid = true, toStep(float64(p.situation.Offer))
	case r == Gone:
		next.over = true
	}
	return &next
}

// Probabilities retourne la probabilité de chaque réponse du vendeur, ou nil si c'est à
// l'acheteur de décider.
func (p *Purchase) Probabilities() []float64 {
	if p.replies == nil {
		return nil
	}
	var probabilities []float64
	for _, probability := range p.replies() {
		if probability > 0 {
			probabilities = append(probabilities, probability)
		}
	}
	return probabilities
}

// ID retourne l'historique des échanges, unique pour des [Rules] données.
func (p *Purchase) ID() string { return p.history }

// String décrit le dernier événement en français.
func (p *Purchase) String() string {
	switch {
	case p.replies != nil:
		return fmt.Sprintf("offrir %.0f %%", 100*p.situation.Offer)
	case p.paid > 0:
		return fmt.Sprintf("payer %d %%", 100*p.paid/Steps)
	case p.over:
		return "renoncer"
	case p.offers == 0:
		return "faire une première offre"
	}
	return "le vendeur " + p.last.String()
}

// Observe retourne l'état après une vraie réponse du vendeur à l'offre en attente.
func (p *Purchase) Observe(r Reply) *Purchase { return p.answered(r) }

// Option est une décision possible de l'acheteur et le gain moyen qu'elle permet s'il
// décide ensuite au mieux.
type Option struct {
	Move *Purchase
	Gain float64
}

// Options examine toutes les suites de chaque décision possible, dans l'ordre de
// [Purchase.PossibleMoves]. Le calcul est exact, et rapide avec trois offres au plus ;
// au-delà, il faut une recherche MCTS, voir [Search].
func Options(p *Purchase) []Option {
	moves := p.PossibleMoves()
	options := make([]Option, len(moves))
	var wait sync.WaitGroup
	for i, m := range moves {
		wait.Go(func() { options[i] = Option{m.(*Purchase), value(m.(*Purchase))} })
	}
	wait.Wait()
	return options
}

// Solve retourne la meilleure des [Options] : la plus basse à gain égal.
func Solve(p *Purchase) Option {
	var best Option
	for _, o := range Options(p) {
		if best.Move == nil || o.Gain > best.Gain+1e-12 {
			best = o
		}
	}
	return best
}

// value retourne le gain moyen de l'acheteur s'il décide toujours au mieux.
func value(p *Purchase) float64 {
	if gain, over := p.Gain(); over {
		return gain
	}
	if p.replies != nil {
		return p.average(value)
	}
	best := math.Inf(-1)
	for _, m := range p.PossibleMoves() {
		best = max(best, value(m.(*Purchase)))
	}
	return best
}

// average retourne la moyenne de of sur les réponses du vendeur, pesées par leur
// probabilité.
func (p *Purchase) average(of func(*Purchase) float64) float64 {
	var total float64
	for r, probability := range p.replies() {
		if probability > 0 {
			total += probability * of(p.answered(Reply(r)))
		}
	}
	return total
}

// Expected retourne le gain moyen d'un acheteur qui décide avec choose.
func Expected(p *Purchase, choose func(*Purchase) *Purchase) float64 {
	if gain, over := p.Gain(); over {
		return gain
	}
	if p.replies == nil {
		return Expected(choose(p), choose)
	}
	return p.average(func(next *Purchase) float64 { return Expected(next, choose) })
}

// Evaluator relie l'achat au MCTS. Il estime une situation en cours comme si l'acheteur
// ne faisait plus d'autre offre : la recherche ne peut que faire mieux.
//
// Il n'accepte que des états de type *[Purchase].
type Evaluator struct{}

var _ mcts.TerminalEvaluator = Evaluator{}

// Evaluate retourne une policy uniforme et le gain moyen sans autre offre.
func (Evaluator) Evaluate(state decision.State) ([]float64, map[decision.ActorID]float64) {
	p := state.(*Purchase)
	policy := make([]float64, len(p.PossibleMoves()))
	for i := range policy {
		policy[i] = 1 / float64(len(policy))
	}
	gain := Expected(p, func(p *Purchase) *Purchase {
		moves := p.PossibleMoves()
		return moves[len(moves)-1].(*Purchase)
	})
	return policy, map[decision.ActorID]float64{Buyer: gain / max(1, p.rules.Budget)}
}

// EvaluateTerminal retourne le gain de l'acheteur, ramené à 1 au plus.
func (Evaluator) EvaluateTerminal(state decision.State) map[decision.ActorID]float64 {
	p := state.(*Purchase)
	gain, over := p.Gain()
	if !over {
		return nil
	}
	return map[decision.ActorID]float64{Buyer: gain / max(1, p.rules.Budget)}
}

// Search retourne la décision d'une recherche MCTS.
func Search(p *Purchase, iterations int) *Purchase {
	return mcts.NewAlphaMCTS(Evaluator{}, 2, mcts.WithBestMoveBackup()).RunMCTS(p, iterations).(*Purchase)
}
