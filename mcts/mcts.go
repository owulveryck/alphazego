package mcts

import (
	"maps"
	"math/rand"

	"github.com/owulveryck/alphazego/decision"
)

// nodeBatchSize est la taille des blocs pré-alloués de mctsNode.
// Un batch de 256 nœuds réduit le nombre d'allocations heap de N à N/256,
// tout en conservant une localité mémoire favorable au cache CPU.
const nodeBatchSize = 256

// NewMCTS initializes a new MCTS structure.
// Chaque nœud est créé indépendamment (pas de table de transposition)
// pour que la backpropagation remonte correctement via parent.
func NewMCTS() *MCTS {
	return &MCTS{
		rng: rand.New(rand.NewSource(rand.Int63())),
	}
}

// MCTS holds the state for the Monte Carlo Tree Search.
// En mode MCTS pur (créé par [NewMCTS]), le champ evaluator est nil et
// l'algorithme utilise des rollouts aléatoires avec UCB1.
// En mode AlphaZero (créé par [NewAlphaMCTS]), l'evaluator fournit policy et
// value, et la sélection utilise PUCT.
//
// MCTS n'est pas thread-safe : chaque goroutine doit utiliser sa propre instance.
type MCTS struct {
	evaluator Evaluator  // nil = MCTS pur, non-nil = AlphaZero
	cpuct     float64    // constante d'exploration pour PUCT (utilisé uniquement avec evaluator)
	rng       *rand.Rand // générateur aléatoire pour les rollouts (reproductibilité)
	// Allocateur par batch pour les mctsNode. Réduit les allocations
	// individuelles (~140 B/nœud) en blocs contigus de nodeBatchSize.
	nodeBatch []mctsNode
	nodeIdx   int
	// expandErrors compte les itérations perdues à cause d'une erreur
	// dans expandAll (policy incompatible avec les coups possibles).
	expandErrors int
	// bestMoveBackup remplace la moyenne par la valeur du meilleur coup
	// (voir WithBestMoveBackup).
	bestMoveBackup bool
}

// NewAlphaMCTS initialise un MCTS guidé par un réseau de neurones (style AlphaZero).
// L'évaluateur fournit une policy (priors) et une value pour chaque position,
// remplaçant les rollouts aléatoires. Le paramètre cpuct contrôle l'exploration
// dans la formule PUCT (typiquement entre 1.0 et 5.0). Les options, comme
// [WithBestMoveBackup], sont facultatives.
func NewAlphaMCTS(eval Evaluator, cpuct float64, opts ...Option) *MCTS {
	m := &MCTS{
		evaluator: eval,
		cpuct:     cpuct,
		rng:       rand.New(rand.NewSource(rand.Int63())),
	}
	for _, opt := range opts {
		opt(m)
	}
	return m
}

// allocNode retourne un *mctsNode pré-alloué depuis le batch courant.
// Quand le batch est épuisé, un nouveau batch est alloué en une seule
// allocation heap, réduisant la pression GC.
func (m *MCTS) allocNode() *mctsNode {
	if m.nodeIdx >= len(m.nodeBatch) {
		m.nodeBatch = make([]mctsNode, nodeBatchSize)
		m.nodeIdx = 0
	}
	node := &m.nodeBatch[m.nodeIdx]
	m.nodeIdx++
	return node
}

// newNode crée un nouveau nœud pour l'état donné.
func (m *MCTS) newNode(s decision.State, parent *mctsNode) *mctsNode {
	node := m.allocNode()
	*node = mctsNode{
		state:         s,
		parent:        parent,
		mcts:          m,
		previousActor: s.PreviousActor(),
	}
	return node
}

// RunMCTS runs the Monte Carlo Tree Search algorithm for a specified number of iterations.
// It takes the current state 's' and the number of iterations 'iterations' as input.
// It returns the state resulting from the best move found.
func (m *MCTS) RunMCTS(s decision.State, iterations int) decision.State {
	bestChild := m.search(s, iterations).selectBestMove()
	if bestChild == nil {
		return s
	}
	return bestChild.state
}

// search construit l'arbre de recherche depuis s et retourne sa racine.
func (m *MCTS) search(s decision.State, iterations int) *mctsNode {
	root := m.newNode(s, nil)
	// nil si l'evaluator ne note pas lui-même les états terminaux.
	terminalEval, _ := m.evaluator.(TerminalEvaluator)

	for i := 0; i < iterations; i++ {
		// Selection: descend the tree using UCB until a leaf node is found.
		// Un nœud tiré au sort est développé puis traversé aussitôt : la feuille
		// est toujours un état où un acteur décide, ou une fin.
		node, err := root.descend()
		if err != nil {
			m.expandErrors++
			continue
		}

		// Expansion + Évaluation + Backpropagation
		if !node.isTerminal() && !node.isFullyExpanded() {
			if m.evaluator != nil {
				policy, values := m.evaluator.Evaluate(node.state)
				if err := node.expandAll(policy); err != nil {
					// L'évaluateur a retourné une policy incompatible (taille,
					// nil). L'itération est perdue ; on continue plutôt que
					// de planter, car l'erreur vient du code appelant.
					m.expandErrors++
					continue
				}
				if m.bestMoveBackup {
					// Copie : ces valeurs sont conservées dans l'arbre, et
					// l'évaluateur peut réutiliser sa map.
					node.backpropagateBest(maps.Clone(values))
				} else {
					node.backpropagateValue(values)
				}
			} else {
				expandedNode := node.expand()
				if expandedNode == nil {
					expandedNode = node
				}
				result := expandedNode.simulate()
				expandedNode.backpropagate(result)
			}
		} else {
			if m.evaluator != nil {
				// Un nœud non terminal arrive ici s'il n'a aucun coup possible
				// (voir outcome) : il ne relève pas de TerminalEvaluator.
				var values map[decision.ActorID]float64
				if terminalEval != nil && node.isTerminal() {
					values = node.evaluateTerminal(terminalEval)
				}
				switch {
				case m.bestMoveBackup && values != nil:
					node.backpropagateBest(values)
				case m.bestMoveBackup:
					node.backpropagateBest(node.outcomeValues())
				case values != nil:
					node.backpropagateValue(values)
				default:
					node.backpropagateTerminal()
				}
			} else {
				// Utiliser le résultat caché par isTerminal() au lieu de
				// relancer simulate() qui rappellerait Evaluate().
				node.backpropagate(node.outcome())
			}
		}
	}

	return root
}

// descend suit les meilleurs enfants jusqu'à un nœud à développer ou sans suite.
// L'erreur signale des probabilités incompatibles avec les suites possibles.
func (n *mctsNode) descend() (*mctsNode, error) {
	for !n.isTerminal() {
		if !n.isFullyExpanded() {
			if chance, err := n.expandChance(); !chance || err != nil {
				return n, err
			}
		}
		child := n.selectChildUCB()
		if child == nil {
			break
		}
		n = child
	}
	return n, nil
}

// ExpandErrors retourne le nombre d'itérations perdues à cause d'une erreur
// d'expansion : [Evaluator.Evaluate] a retourné une policy, ou un
// [decision.ChanceState] des probabilités, dont la taille ne correspond pas au
// nombre de coups possibles.
// Utile pour diagnostiquer les problèmes d'implémentation de l'Evaluator.
func (m *MCTS) ExpandErrors() int {
	return m.expandErrors
}
