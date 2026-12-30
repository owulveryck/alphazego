package neural

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
)

// savedVersion change quand des poids enregistrés ne donneraient plus les mêmes
// prédictions, par exemple si l'on remplace ReLU ou tanh.
const savedVersion = 1

// saved est la forme enregistrée d'un [Network].
type saved struct {
	Version int       `json:"version"`
	Inputs  int       `json:"inputs"`
	Hidden  []int     `json:"hidden"`
	Actions int       `json:"actions"`
	Values  int       `json:"values"`
	Params  []float64 `json:"params"`
}

// MarshalJSON enregistre les dimensions et les poids du réseau. Le réseau relu
// donne exactement les mêmes prédictions, et peut reprendre son apprentissage.
//
// Les poids ne disent pas ce que signifient les entrées ni les actions : c'est à
// l'appelant de l'enregistrer à côté.
//
// Une erreur est retournée si un poids n'est pas un nombre fini : l'apprentissage
// a alors divergé.
func (n *Network) MarshalJSON() ([]byte, error) {
	if len(n.params) == 0 {
		return nil, errors.New("neural: réseau vide")
	}
	return json.Marshal(saved{savedVersion, n.inputs, n.hidden, n.actions, n.values, n.params})
}

// UnmarshalJSON remplace le réseau par celui qui a été enregistré avec
// [Network.MarshalJSON]. En cas d'erreur, le réseau n'est pas modifié.
func (n *Network) UnmarshalJSON(data []byte) error {
	var s saved
	if err := json.Unmarshal(data, &s); err != nil {
		return fmt.Errorf("neural: réseau illisible : %w", err)
	}
	if s.Version != savedVersion {
		return fmt.Errorf("neural: version %d, %d attendue", s.Version, savedVersion)
	}
	// Chaque dimension a au moins un poids. Le vérifier d'abord évite qu'une
	// dimension absurde fasse déborder le calcul de la taille.
	if max(s.Inputs, s.Actions, s.Values, len(s.Hidden), slices.Max(append(s.Hidden, 0))) > len(s.Params) {
		return errors.New("neural: poids manquants")
	}
	size, err := paramCount(s.Inputs, s.Hidden, s.Actions, s.Values)
	if err != nil {
		return err
	}
	if size != len(s.Params) {
		return fmt.Errorf("neural: %d poids, %d attendus", len(s.Params), size)
	}
	read := Network{inputs: s.Inputs, hidden: s.Hidden, actions: s.Actions, values: s.Values, params: s.Params}
	read.weights = read.view(read.params)
	*n = read
	return nil
}
