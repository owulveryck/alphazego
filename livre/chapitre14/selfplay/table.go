// Package selfplay contient le cahier du chapitre 14, les parties que le programme joue
// contre lui-même pour le remplir, et l'examen qui dit ce qu'il sait.
package selfplay

import (
	"github.com/owulveryck/alphazego/livre/chapitre09/decision"
	"github.com/owulveryck/alphazego/livre/chapitre13/mcts"
)

// Page est ce que le cahier a retenu d'une situation.
type Page struct {
	// L'instinct : une part par choix, et la somme fait 1.
	Policy []float64
	// La valeur : ce que chacun peut espérer, entre 0 et 1.
	Values map[decision.ActorID]float64
	// Combien de fois cette situation a été jouée.
	Seen int
}

// ID est le nom d'une situation, celui que donne sa méthode ID : du texte, par exemple
// "X...O...X O1". Le signe = en fait un autre nom pour string, et non un nouveau type.
type ID = string

// Table est le cahier : une page par situation, rangée sous son ID. C'est un
// évaluateur, que le moteur du chapitre 13 peut donc interroger.
type Table struct {
	pages map[ID]*Page
}

// NewTable retourne un cahier vide.
func NewTable() *Table {
	return &Table{pages: map[ID]*Page{}}
}

// Len retourne le nombre de pages écrites.
func (t *Table) Len() int {
	return len(t.pages)
}

// Knows dit si le cahier a une page sur cette situation.
func (t *Table) Knows(s decision.State) bool {
	return t.pages[s.ID()] != nil
}

// Evaluate répond au moteur. Si la partie est finie, elle donne le résultat. Si la
// situation a une page, elle la lit. Sinon, le cahier ne sait rien, et il le dit : la
// même part pour chaque choix, et 0,5 pour chacun.
func (t *Table) Evaluate(s decision.State) (
	policy []float64,
	values map[decision.ActorID]float64,
) {
	if s.Evaluate() != decision.Undecided {
		return nil, Result(s)
	}
	if page := t.pages[s.ID()]; page != nil {
		return page.Policy, page.Values
	}
	unsure := map[decision.ActorID]float64{1: 0.5, 2: 0.5}
	return mcts.Uniform(len(s.PossibleMoves())), unsure
}

// Result donne 1 au gagnant et 0 à l'autre, ou 0,5 à chacun sans gagnant.
func Result(s decision.State) map[decision.ActorID]float64 {
	if winner := s.Evaluate(); winner != decision.Stalemate {
		return map[decision.ActorID]float64{winner: 1}
	}
	return map[decision.ActorID]float64{1: 0.5, 2: 0.5}
}

// Lesson est une ligne à recopier dans le cahier : dans cette situation, voici ce que
// la recherche a préféré, et comment la partie a fini.
type Lesson struct {
	State  decision.State               // la situation
	Policy []float64                    // ce que la recherche y a préféré
	Values map[decision.ActorID]float64 // comment la partie a fini
}

// Forget est la plus petite correction permise : une leçon compte toujours pour au
// moins 2 %. Les premières, écrites par un cahier ignorant, finissent ainsi par s'effacer.
const Forget = 0.02

// Learn recopie une partie dans le cahier. Chaque page retient la moyenne de ce
// qu'on lui montre.
func (t *Table) Learn(game []Lesson) {
	for _, lesson := range game {
		id := lesson.State.ID()
		page := t.pages[id]
		if page == nil {
			page = &Page{Policy: make([]float64, len(lesson.Policy)), Values: map[decision.ActorID]float64{}}
			t.pages[id] = page
		}
		page.Seen++
		step := max(1/float64(page.Seen), Forget)
		for i := range page.Policy {
			page.Policy[i] += step * (lesson.Policy[i] - page.Policy[i])
		}
		for _, actor := range []decision.ActorID{1, 2} {
			page.Values[actor] += step * (lesson.Values[actor] - page.Values[actor])
		}
	}
}
