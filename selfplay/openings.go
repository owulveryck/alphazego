package selfplay

import (
	"math/rand"

	"github.com/owulveryck/alphazego/decision"
)

// RandomOpenings retourne une source d'états de départ pour [Trainer.TrainFrom].
// Chaque état est obtenu en jouant au hasard, depuis start, un nombre de coups
// tiré entre 0 et maxMoves inclus.
//
// Ces coups ne servent pas d'exemples : le [Learner] n'apprend pas à les imiter,
// seulement à bien jouer ensuite, y compris dans des situations que de bonnes
// parties évitent. Un événement tiré au sort ([decision.ChanceState]) compte comme
// un coup et suit ses probabilités. Un coup qui terminerait la partie n'est pas
// joué, et l'ouverture s'arrête là. Si maxMoves est nul ou négatif, l'état est
// toujours start.
func RandomOpenings(start decision.State, maxMoves int) func(*rand.Rand) decision.State {
	return func(rng *rand.Rand) decision.State {
		state := start
		if maxMoves <= 0 {
			return state
		}
		for range rng.Intn(maxMoves + 1) {
			moves := state.PossibleMoves()
			if len(moves) == 0 {
				break
			}
			var move decision.State
			if p := decision.Chances(state); p != nil {
				move = moves[decision.Draw(p, rng.Float64())]
			} else {
				move = moves[rng.Intn(len(moves))]
			}
			if move.Evaluate() != decision.Undecided {
				break
			}
			state = move
		}
		return state
	}
}
