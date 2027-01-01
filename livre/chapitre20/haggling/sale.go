package haggling

import (
	"fmt"

	"github.com/owulveryck/alphazego/livre/chapitre09/decision"
)

// Les deux personnes. L'acheteur est le seul à choisir.
const (
	Buyer       decision.ActorID = 1
	SellerActor decision.ActorID = 2
)

// stage dit où en est la discussion.
type stage int

const (
	deciding  stage = iota // l'acheteur propose un prix, ou paie le prix demandé
	answering              // le vendeur va répondre
	bought                 // le vélo est acheté
	ended                  // pas de vente
)

// rules est ce qui ne change pas pendant la discussion.
type rules struct {
	offers  int      // combien d'offres l'acheteur peut faire
	worth   int      // ce que le vélo vaut pour lui, en euros
	sellers []Seller // les vendeurs possibles
}

// Sale est une situation : les prix prononcés, et ce que l'acheteur croit du vendeur.
type Sale struct {
	rules  *rules
	stage  stage
	talk   Talk
	made   int       // combien d'offres ont été faites
	paid   int       // le prix payé
	belief []float64 // les chances de chaque vendeur possible. Leur somme fait 1
	heard  [][2]int  // les offres, et le prix demandé en réponse à chacune
	story  string    // tout ce qui s'est dit
	last   decision.ActorID
}

// New commence une discussion avec l'un de ces vendeurs, sans savoir lequel. Au départ,
// ils ont tous la même chance.
func New(offers, worth int, sellers []Seller) *Sale {
	belief := make([]float64, len(sellers))
	for i := range belief {
		belief[i] = 1 / float64(len(sellers))
	}
	return NewBelieving(offers, worth, sellers, belief)
}

// NewBelieving commence une discussion en croyant certains vendeurs plus probables.
func NewBelieving(offers, worth int, sellers []Seller, belief []float64) *Sale {
	return &Sale{
		rules: &rules{offers, worth, sellers}, talk: Talk{Ask: Price}, belief: belief, last: SellerActor,
	}
}

// Offer propose un prix.
func (s *Sale) Offer(price int) *Sale {
	next := *s
	next.stage = answering
	next.made++
	next.talk.Offer = price
	if s.made == 0 {
		next.talk.First = price
	}
	next.talk.Last = next.made == s.rules.offers
	next.story += fmt.Sprintf("%d ? ", price)
	next.last = Buyer
	return &next
}

// Close met fin à la discussion : l'acheteur paie le prix demandé, sauf si le vélo ne les
// vaut pas pour lui.
func (s *Sale) Close() *Sale {
	next := *s
	next.stage, next.last = ended, Buyer
	if s.talk.Ask <= s.rules.worth {
		next.stage, next.paid = bought, s.talk.Ask
	}
	next.story += "fin"
	return &next
}

// Answers retourne les réponses possibles du vendeur, et leurs chances. Chaque réponse
// change aussi ce que l'on croit : les vendeurs qui ne répondraient pas ainsi perdent
// leurs chances.
func (s *Sale) Answers() (next []*Sale, chances []float64) {
	// says[réponse][vendeur] : les chances que ce soit lui, et qu'il réponde ainsi.
	// Une réponse est un prix demandé, ou bien :
	const yes, leaves = 0, Price + Step
	says := make([][]float64, Price/Step+2)
	say := func(answer, seller int, chance float64) {
		if chance == 0 {
			return
		}
		if says[answer/Step] == nil {
			says[answer/Step] = make([]float64, len(s.belief))
		}
		says[answer/Step][seller] = chance
	}
	for i, seller := range s.rules.sellers {
		if s.belief[i] == 0 {
			continue
		}
		ask, risk := seller.Answer(s.talk)
		if s.talk.Offer >= ask {
			say(yes, i, s.belief[i])
			continue
		}
		say(ask, i, s.belief[i]*(1-risk))
		say(leaves, i, s.belief[i]*risk)
	}
	for i, belief := range says {
		sum := 0.0
		for _, chance := range belief {
			sum += chance
		}
		if sum == 0 {
			continue
		}
		after := *s
		after.last, after.belief = SellerActor, make([]float64, len(belief))
		for j, chance := range belief {
			after.belief[j] = chance / sum
		}
		switch answer := i * Step; answer {
		case yes:
			after.stage, after.paid = bought, s.talk.Offer
			after.story += "oui"
		case leaves:
			after.stage = ended
			after.story += "il part"
		default:
			after = *s.hear(answer)
			after.belief = make([]float64, len(belief))
			for j, chance := range belief {
				after.belief[j] = chance / sum
			}
		}
		next, chances = append(next, &after), append(chances, sum)
	}
	return next, chances
}

// hear note le prix que demande le vendeur, sans rien en déduire.
func (s *Sale) hear(ask int) *Sale {
	next := *s
	next.stage, next.last, next.talk.Ask = deciding, SellerActor, ask
	next.heard = append(s.heard[:len(s.heard):len(s.heard)], [2]int{s.talk.Offer, ask})
	next.story += fmt.Sprintf("%d. ", ask)
	return &next
}

// Waiting dit si l'on attend la réponse du vendeur.
func (s *Sale) Waiting() bool { return s.stage == answering }

// Talk retourne les prix déjà prononcés.
func (s *Sale) Talk() Talk { return s.talk }

// Belief retourne les vendeurs possibles et leurs chances, d'après ce qu'ils ont dit.
func (s *Sale) Belief() ([]Seller, []float64) { return s.rules.sellers, s.belief }

// Bought dit si le vélo est acheté.
func (s *Sale) Bought() bool { return s.stage == bought }

// Saved est ce que l'acheteur a gagné à la fin : ce que le vélo vaut pour lui, moins ce
// qu'il a payé. Sans achat, il ne gagne rien.
func (s *Sale) Saved() int {
	if s.stage == bought {
		return s.rules.worth - s.paid
	}
	return 0
}

// Les réponses aux questions du moteur.

// CurrentActor répond à « qui doit agir ? ».
func (s *Sale) CurrentActor() decision.ActorID {
	if s.stage == answering {
		return SellerActor
	}
	return Buyer
}

// PreviousActor répond à « qui vient d'agir ? ».
func (s *Sale) PreviousActor() decision.ActorID { return s.last }

// PossibleMoves répond à « que peut-on faire ? ». L'acheteur propose plus que la dernière
// fois, et moins que le prix demandé, ou bien il met fin à la discussion. Le vendeur répond.
func (s *Sale) PossibleMoves() []decision.State {
	var moves []decision.State
	switch s.stage {
	case answering:
		answers, _ := s.Answers()
		for _, next := range answers {
			moves = append(moves, next)
		}
	case deciding:
		if s.made < s.rules.offers {
			for price := max(s.talk.Offer+Step, Lowest); price < s.talk.Ask && price <= s.rules.worth; price += Step {
				moves = append(moves, s.Offer(price))
			}
		}
		moves = append(moves, s.Close())
	}
	return moves
}

// Probabilities répond à la nouvelle question du moteur : quelles sont les chances de
// chaque réponse du vendeur ?
func (s *Sale) Probabilities() []float64 {
	if s.stage != answering {
		return nil
	}
	_, chances := s.Answers()
	return chances
}

// Evaluate répond à « est-ce fini ? ».
func (s *Sale) Evaluate() decision.ActorID {
	if s.stage == bought || s.stage == ended {
		return decision.Stalemate
	}
	return decision.Undecided
}

// ID répond à « où en est-on ? » : tout ce qui s'est dit.
func (s *Sale) ID() string { return s.story }
