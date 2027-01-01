package selfplay

import (
	"math/rand"

	"github.com/owulveryck/alphazego/livre/chapitre09/decision"
	"github.com/owulveryck/alphazego/livre/chapitre13/mcts"
)

// Play joue une partie contre soi-même. À chaque tour, le moteur cherche en demandant
// son avis à un évaluateur, ici le cahier, et l'on garde sa réponse. Le résultat est
// ajouté à la fin. daring est la part de hasard mêlée à l'instinct de chaque coup.
func Play(s decision.State, table mcts.Evaluator, trials int, daring float64, rng *rand.Rand) []Lesson {
	var game []Lesson
	for s.Evaluate() == decision.Undecided {
		advice := &Daring{Evaluator: table, share: daring, rng: rng}
		policy := Shares(mcts.Search(s, trials, advice))
		game = append(game, Lesson{State: s, Policy: policy})
		s = s.PossibleMoves()[Draw(policy, rng)]
	}
	for i := range game {
		game[i].Values = Result(s)
	}
	return game
}

// Shares retourne la part des essais reçue par chaque choix. Par exemple, 150 essais
// sur 200 font 0,75.
func Shares(root *mcts.Node) []float64 {
	var policy []float64
	sum := 0.0
	for _, n := range root.Children() {
		policy = append(policy, n.Visits)
		sum += n.Visits
	}
	for i := range policy {
		policy[i] /= sum
	}
	return policy
}

// Draw tire un choix au sort, selon sa part. Un choix à 0,75 sort trois fois sur
// quatre.
func Draw(policy []float64, rng *rand.Rand) int {
	x := rng.Float64()
	for i, part := range policy {
		if x -= part; x < 0 {
			return i
		}
	}
	return len(policy) - 1
}

// Train joue des parties, et recopie chacune dans le cahier avant la suivante.
func Train(s decision.State, table *Table, games, trials int, daring float64, rng *rand.Rand) {
	for range games {
		table.Learn(Play(s, table, trials, daring, rng))
	}
}

// Daring est un évaluateur qui ose. Il répond comme celui qu'il enveloppe, mais mêle du
// hasard au premier instinct demandé : celui de la situation où l'on doit jouer.
type Daring struct {
	mcts.Evaluator            // celui à qui il demande d'abord : le cahier
	share          float64    // la part du hasard, par exemple 0,25
	rng            *rand.Rand // de quoi tirer au sort
	done           bool       // a-t-il déjà osé, pour ce coup ?
}

// Evaluate mélange l'instinct et le hasard, la première fois seulement.
func (d *Daring) Evaluate(s decision.State) (
	policy []float64,
	values map[decision.ActorID]float64,
) {
	policy, values = d.Evaluator.Evaluate(s)
	if d.done || d.share == 0 {
		return policy, values
	}
	d.done = true
	noise := Noise(len(policy), d.rng)
	mixed := make([]float64, len(policy))
	for i := range mixed {
		mixed[i] = (1-d.share)*policy[i] + d.share*noise[i]
	}
	return mixed, values
}

// Noise retourne un instinct tiré au sort : une part par choix, et la somme fait 1.
func Noise(moves int, rng *rand.Rand) []float64 {
	parts, sum := make([]float64, moves), 0.0
	for i := range parts {
		parts[i] = rng.ExpFloat64()
		sum += parts[i]
	}
	for i := range parts {
		parts[i] /= sum
	}
	return parts
}
