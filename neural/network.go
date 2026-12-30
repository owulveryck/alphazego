package neural

import (
	"errors"
	"fmt"
	"math"
	"math/rand"
)

// Network est un réseau à une couche cachée et deux têtes. Il doit être créé
// avec [New].
//
// Plusieurs goroutines peuvent appeler [Network.Predict] en même temps, mais
// pas pendant [Network.Train].
type Network struct {
	inputs, hidden, actions, values int

	// params contient tous les paramètres à la suite. weights en donne des
	// vues par couche. Un seul slice simplifie la mise à jour, la
	// régularisation et la vérification des gradients.
	params []float64
	weights
}

// weights regroupe des vues par couche sur un slice de paramètres. Le gradient
// utilise la même disposition que les paramètres.
type weights struct {
	hiddenW []float64 // [hidden × inputs], ligne par neurone caché
	hiddenB []float64 // [hidden]
	policyW []float64 // [actions × hidden], ligne par action
	policyB []float64 // [actions]
	valueW  []float64 // [values × hidden], ligne par valeur
	valueB  []float64 // [values]
}

// New crée un réseau aux poids aléatoires et aux biais nuls. À rng identique, le
// réseau est identique.
//
// values est le nombre de valeurs prédites : 1 suffit pour un jeu à somme nulle,
// où le gain de l'un est la perte de l'autre. Sinon, il en faut une par acteur.
func New(inputs, hidden, actions, values int, rng *rand.Rand) (*Network, error) {
	if inputs < 1 || hidden < 1 || actions < 1 || values < 1 {
		return nil, fmt.Errorf("neural: dimensions invalides (%d, %d, %d, %d)", inputs, hidden, actions, values)
	}
	n := &Network{inputs: inputs, hidden: hidden, actions: actions, values: values}
	n.params = make([]float64, hidden*(inputs+1)+(actions+values)*(hidden+1))
	n.weights = n.view(n.params)
	// Initialisation de He pour la couche ReLU : la variance 2/entrées garde
	// des activations d'ampleur stable. Les têtes utilisent 1/entrées.
	randomize(n.hiddenW, math.Sqrt(2/float64(inputs)), rng)
	randomize(n.policyW, math.Sqrt(1/float64(hidden)), rng)
	randomize(n.valueW, math.Sqrt(1/float64(hidden)), rng)
	return n, nil
}

// randomize remplit w selon une loi normale centrée d'écart type sigma.
func randomize(w []float64, sigma float64, rng *rand.Rand) {
	for i := range w {
		w[i] = sigma * rng.NormFloat64()
	}
}

// view découpe un slice de la taille des paramètres en vues par couche.
func (n *Network) view(p []float64) weights {
	next := func(size int) []float64 {
		part := p[:size:size]
		p = p[size:]
		return part
	}
	return weights{
		hiddenW: next(n.hidden * n.inputs),
		hiddenB: next(n.hidden),
		policyW: next(n.actions * n.hidden),
		policyB: next(n.actions),
		valueW:  next(n.values * n.hidden),
		valueB:  next(n.values),
	}
}

// Size retourne le nombre de paramètres du réseau.
func (n *Network) Size() int { return len(n.params) }

// Values retourne le nombre de valeurs prédites.
func (n *Network) Values() int { return n.values }

// activations conserve les résultats intermédiaires d'une prédiction, dont la
// rétropropagation a besoin.
type activations struct {
	hidden    []float64 // sortie de la couche cachée, après ReLU
	policy    []float64 // probabilités, 0 pour les actions illégales
	logPolicy []float64 // log des probabilités, -Inf pour les actions illégales
	values    []float64
}

// Predict retourne la probabilité de chaque action et les valeurs estimées, dans
// [-1, 1]. legal indique les actions permises.
//
// Panique si les dimensions ne correspondent pas au réseau ou si aucune action
// n'est légale : ce sont des erreurs de programmation.
func (n *Network) Predict(features []float32, legal []bool) (policy, values []float64) {
	if err := n.checkInput(features, legal); err != nil {
		panic(err)
	}
	a := n.forward(features, legal)
	return a.policy, a.values
}

// checkInput vérifie les dimensions et la présence d'une action légale.
func (n *Network) checkInput(features []float32, legal []bool) error {
	if len(features) != n.inputs {
		return fmt.Errorf("neural: %d entrées, %d attendues", len(features), n.inputs)
	}
	if len(legal) != n.actions {
		return fmt.Errorf("neural: %d actions, %d attendues", len(legal), n.actions)
	}
	for _, ok := range legal {
		if ok {
			return nil
		}
	}
	return errors.New("neural: aucune action légale")
}

// forward calcule la prédiction, des entrées vers les deux têtes.
func (n *Network) forward(features []float32, legal []bool) activations {
	a := activations{
		hidden:    make([]float64, n.hidden),
		policy:    make([]float64, n.actions),
		logPolicy: make([]float64, n.actions),
		values:    make([]float64, n.values),
	}
	for j := range a.hidden {
		sum := n.hiddenB[j]
		row := n.hiddenW[j*n.inputs:][:n.inputs]
		for i, x := range features {
			sum += row[i] * float64(x)
		}
		a.hidden[j] = max(0, sum) // ReLU
	}

	// Policy : softmax sur les actions légales. Soustraire le plus grand logit
	// évite un dépassement dans l'exponentielle sans changer le résultat.
	highest := math.Inf(-1)
	for k := range a.logPolicy {
		if !legal[k] {
			a.logPolicy[k] = math.Inf(-1)
			continue
		}
		a.logPolicy[k] = n.policyB[k] + dot(n.policyW[k*n.hidden:][:n.hidden], a.hidden)
		highest = max(highest, a.logPolicy[k])
	}
	var total float64
	for _, logit := range a.logPolicy {
		total += math.Exp(logit - highest)
	}
	for k := range a.logPolicy {
		a.logPolicy[k] -= highest + math.Log(total)
		a.policy[k] = math.Exp(a.logPolicy[k])
	}

	for m := range a.values {
		a.values[m] = math.Tanh(n.valueB[m] + dot(n.valueW[m*n.hidden:][:n.hidden], a.hidden))
	}
	return a
}

// dot retourne le produit scalaire de deux slices de même taille.
func dot(a, b []float64) float64 {
	var sum float64
	for i, x := range a {
		sum += x * b[i]
	}
	return sum
}
