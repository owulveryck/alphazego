package haggling

import (
	"math/rand"

	"github.com/owulveryck/alphazego/livre/chapitre09/decision"
	"github.com/owulveryck/alphazego/livre/chapitre13/mcts"
)

// Strategy est une façon d'acheter : que faire dans cette situation ?
type Strategy func(s *Sale) *Sale

// Expected retourne ce qu'une stratégie fait gagner en moyenne, en euros, et la part des
// achats qui se font. Elle passe en revue toutes les réponses possibles du vendeur.
func Expected(s *Sale, choose Strategy) (saved, sales float64) {
	switch s.stage {
	case bought:
		return float64(s.Saved()), 1
	case ended:
		return 0, 0
	case deciding:
		return Expected(choose(s), choose)
	}
	answers, chances := s.Answers()
	for i, next := range answers {
		a, b := Expected(next, choose)
		saved += chances[i] * a
		sales += chances[i] * b
	}
	return saved, sales
}

// Judge dit ce que vaut une situation où le vendeur va répondre, d'après ses réponses
// possibles et leurs chances.
type Judge func(gains, chances []float64) float64

// Average fait la moyenne, où chaque réponse compte selon ses chances.
func Average(gains, chances []float64) float64 {
	sum := 0.0
	for i, gain := range gains {
		sum += chances[i] * gain
	}
	return sum
}

// Hope espère toujours la réponse la plus favorable.
func Hope(gains, _ []float64) float64 {
	best := 0.0
	for _, gain := range gains {
		best = max(best, gain)
	}
	return best
}

// Perfect retourne la meilleure stratégie possible, calculée en entier. judge est Average,
// sauf pour voir ce qui arrive quand on juge mal.
func Perfect(judge Judge) Strategy {
	known := map[string]float64{}
	var value func(s *Sale) float64
	best := func(s *Sale) (*Sale, float64) {
		var choice *Sale
		top := 0.0
		for _, move := range s.PossibleMoves() {
			if v := value(move.(*Sale)); choice == nil || v > top+1e-9 {
				choice, top = move.(*Sale), v
			}
		}
		return choice, top
	}
	value = func(s *Sale) float64 {
		if s.Evaluate() != decision.Undecided {
			return float64(s.Saved())
		}
		if v, ok := known[s.ID()]; ok {
			return v
		}
		v := 0.0
		if s.Waiting() {
			answers, chances := s.Answers()
			gains := make([]float64, len(answers))
			for i, next := range answers {
				gains[i] = value(next)
			}
			v = judge(gains, chances)
		} else {
			_, v = best(s)
		}
		known[s.ID()] = v
		return v
	}
	return func(s *Sale) *Sale { choice, _ := best(s); return choice }
}

// List fait des offres décidées d'avance, sans écouter le vendeur.
func List(prices ...int) Strategy {
	return func(s *Sale) *Sale {
		if s.made < len(prices) && prices[s.made] < s.talk.Ask {
			return s.Offer(prices[s.made])
		}
		return s.Close()
	}
}

// Split coupe la poire en deux : une première offre, puis toujours le milieu entre les
// deux prix.
func Split(first int) Strategy {
	return func(s *Sale) *Sale {
		price := first
		if s.made > 0 {
			price = max((s.talk.Offer+s.talk.Ask)/2/Step*Step, s.talk.Offer+Step)
		}
		if s.made == s.rules.offers || price >= s.talk.Ask {
			return s.Close()
		}
		return s.Offer(price)
	}
}

// Believing suit une stratégie en se trompant de vendeur : imagined est la discussion,
// telle qu'on l'imagine au départ.
func Believing(imagined *Sale, choose Strategy) Strategy {
	return func(s *Sale) *Sale {
		choice := choose(imagined.After(s))
		if choice.stage != answering || choice.talk.Offer >= s.talk.Ask {
			return s.Close()
		}
		return s.Offer(choice.talk.Offer)
	}
}

// After rejoue dans cette discussion tout ce qui s'est dit dans une autre. Si une réponse
// était impossible d'après ce que l'on croit, on note le prix, et l'on n'en déduit rien.
func (s *Sale) After(real *Sale) *Sale {
	for _, turn := range real.heard {
		s = s.Offer(turn[0])
		next := s.hear(turn[1])
		answers, _ := s.Answers()
		for _, answer := range answers {
			if answer.stage == deciding && answer.talk.Ask == turn[1] {
				next = answer
			}
		}
		s = next
	}
	return s
}

// Replay rejoue dans cette discussion tout ce qui s'est dit dans une autre, jusqu'à sa fin,
// et retourne ce que l'on croit après. ok est faux si aucun vendeur possible n'aurait
// répondu ainsi.
func (s *Sale) Replay(real *Sale) (after *Sale, ok bool) {
	s = s.After(real)
	if real.last != SellerActor { // c'est l'acheteur qui a arrêté : le vendeur n'a rien dit
		return s, true
	}
	answers, _ := s.Offer(real.talk.Offer).Answers()
	for _, answer := range answers {
		if answer.stage == real.stage {
			return answer, true
		}
	}
	return s, false
}

// Meet joue une discussion avec un vendeur, en tirant ses réponses au sort. Elle retourne
// toutes les étapes.
func Meet(s *Sale, choose Strategy, rng *rand.Rand) []*Sale {
	steps := []*Sale{s}
	for s.Evaluate() == decision.Undecided {
		if s.stage == deciding {
			s = choose(s)
		} else {
			answers, chances := s.Answers()
			x, i := rng.Float64(), 0
			for ; i < len(answers)-1 && x >= chances[i]; i++ {
				x -= chances[i]
			}
			s = answers[i]
		}
		steps = append(steps, s)
	}
	return steps
}

// Money compte ce que l'acheteur a économisé, quand c'est fini. Avant, rien n'est gagné :
// elle répond 0, et la même part d'attention pour chaque choix.
type Money struct{}

// Evaluate répond au moteur.
func (Money) Evaluate(s decision.State) ([]float64, map[decision.ActorID]float64) {
	sale := s.(*Sale)
	return mcts.Uniform(len(sale.PossibleMoves())), map[decision.ActorID]float64{
		Buyer: float64(sale.Saved()) / float64(sale.rules.worth),
	}
}
