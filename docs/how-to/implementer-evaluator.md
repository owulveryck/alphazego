# Implémenter un Evaluator

Guide pour créer une implémentation de l'interface `mcts.Evaluator`, qui permet d'utiliser le MCTS en mode AlphaZero.

## Prérequis

- Comprendre le rôle de l'`Evaluator` : [référence/interfaces-evaluator.md](../reference/interfaces-evaluator.md)
- Comprendre les différences MCTS pur / AlphaZero : [explanation/de-mcts-a-alphazero.md](../explanation/de-mcts-a-alphazero.md)

## L'interface

```go
// dans mcts/evaluator.go
type Evaluator interface {
    Evaluate(state decision.State) (policy []float64, values map[decision.ActorID]float64)
}
```

L'`Evaluator` est appelé par `RunMCTS` à chaque expansion de nœud. Il reçoit un état et doit retourner :

| Retour | Description | Contraintes |
|--------|-------------|-------------|
| `policy` | Probabilité a priori de chaque action légale | Même ordre que `state.PossibleMoves()`, somme = 1.0 |
| `values` | Estimation de victoire par acteur | Clé = `ActorID`, valeur ∈ [-1, 1]. +1 = victoire certaine, -1 = défaite |

## Étape 1 : Définir la structure

```go
package evaluator

import "github.com/owulveryck/alphazego/decision"

type MonEvaluator struct {
    // champs internes : modèle chargé, session, etc.
}
```

## Étape 2 : Implémenter Evaluate

Le corps de `Evaluate` suit toujours le même schéma :

```go
func (e *MonEvaluator) Evaluate(state decision.State) ([]float64, map[decision.ActorID]float64) {
    // 1. Obtenir les actions légales
    moves := state.PossibleMoves()
    n := len(moves)
    if n == 0 {
        return nil, map[decision.ActorID]float64{}
    }

    // 2. Calculer la policy et les values par acteur
    //    (spécifique à chaque implémentation)
    policy := make([]float64, n)
    values := make(map[decision.ActorID]float64)
    // ... remplir policy et values ...

    // 3. Normaliser la policy (somme = 1)
    sum := 0.0
    for _, p := range policy {
        sum += p
    }
    for i := range policy {
        policy[i] /= sum
    }

    return policy, values
}
```

## Exemples d'implémentation

### Évaluateur uniforme (pour tests)

Policy uniforme et value neutre. Utile pour vérifier que le chemin AlphaZero fonctionne sans signal.

```go
type UniformEvaluator struct{}

func (u *UniformEvaluator) Evaluate(state decision.State) ([]float64, map[decision.ActorID]float64) {
    moves := state.PossibleMoves()
    n := len(moves)
    if n == 0 {
        return nil, map[decision.ActorID]float64{}
    }
    policy := make([]float64, n)
    for i := range policy {
        policy[i] = 1.0 / float64(n)
    }
    values := map[decision.ActorID]float64{
        state.CurrentActor():  0.0,
        state.PreviousActor(): 0.0,
    }
    return policy, values
}
```

### Évaluateur à rollout (pour tests tactiques)

Policy uniforme, mais value estimée par un rollout aléatoire. Cela fournit un vrai signal pour guider l'arbre. Cet évaluateur est utilisé dans les tests d'intégration (`mcts/puct_test.go`).

```go
type RolloutEvaluator struct{}

func (r *RolloutEvaluator) Evaluate(state decision.State) ([]float64, map[decision.ActorID]float64) {
    moves := state.PossibleMoves()
    n := len(moves)
    if n == 0 {
        return nil, map[decision.ActorID]float64{}
    }

    // Policy uniforme
    policy := make([]float64, n)
    for i := range policy {
        policy[i] = 1.0 / float64(n)
    }

    // Values par rollout aléatoire
    currentState := state
    for currentState.Evaluate() == decision.Undecided {
        possibleMoves := currentState.PossibleMoves()
        currentState = possibleMoves[rand.Intn(len(possibleMoves))]
    }
    result := currentState.Evaluate()
    current := state.CurrentActor()
    previous := state.PreviousActor()
    values := make(map[decision.ActorID]float64)
    for _, actor := range []decision.ActorID{current, previous} {
        if result == actor {
            values[actor] = 1.0
        } else if result == decision.Stalemate {
            values[actor] = 0.0
        } else {
            values[actor] = -1.0
        }
    }
    return policy, values
}
```

### Évaluateur ONNX (pour un vrai réseau)

Utilise un modèle ONNX exporté depuis PyTorch. L'état doit implémenter `board.Tensorizable` pour la conversion en tenseur.

```go
type ONNXEvaluator struct {
    session    *ort.Session
    actionSize int
}

func NewONNXEvaluator(modelPath string, actionSize int) (*ONNXEvaluator, error) {
    session, err := ort.NewSession(modelPath)
    if err != nil {
        return nil, err
    }
    return &ONNXEvaluator{session: session, actionSize: actionSize}, nil
}

func (e *ONNXEvaluator) Evaluate(state decision.State) ([]float64, map[decision.ActorID]float64) {
    moves := state.PossibleMoves()
    n := len(moves)
    if n == 0 {
        return nil, map[decision.ActorID]float64{}
    }

    // 1. Convertir l'état en tenseur via Tensorizable
    t := state.(board.Tensorizable)
    features := t.Features()
    shape := t.FeatureShape()

    // 2. Appeler le réseau
    input := ort.NewTensor(features, []int64{1, int64(shape[0]), int64(shape[1]), int64(shape[2])})
    outputs, _ := e.session.Run([]ort.Tensor{input})

    // 3. Extraire la policy brute (sur tout l'espace d'action)
    rawPolicy := outputs[0].Float64s() // taille = actionSize

    // 4. Masquer les actions illégales et normaliser
    //    La policy retournée ne doit contenir que les actions légales,
    //    dans le même ordre que state.PossibleMoves().
    policy := filterLegalMoves(state, rawPolicy)

    // 5. Extraire la value et construire la map par acteur
    //    Le réseau retourne une value v ∈ [-1, 1] du point de vue de l'acteur courant.
    //    Pour un jeu à 2 acteurs somme nulle :
    v := outputs[1].Float64s()[0]
    values := map[decision.ActorID]float64{
        state.CurrentActor():  v,
        state.PreviousActor(): -v,
    }

    return policy, values
}

// filterLegalMoves extrait les probabilités des actions légales
// depuis le vecteur brut du réseau et les normalise.
func filterLegalMoves(state decision.State, rawPolicy []float64) []float64 {
    moves := state.PossibleMoves()
    policy := make([]float64, len(moves))
    sum := 0.0

    for i, move := range moves {
        // Identifier l'index de l'action dans l'espace complet
        action := move.(board.ActionRecorder).LastAction()
        p := math.Exp(rawPolicy[action]) // softmax sur les logits
        policy[i] = p
        sum += p
    }

    // Normaliser
    for i := range policy {
        policy[i] /= sum
    }
    return policy
}
```

## Utilisation avec le MCTS

```go
// Créer l'évaluateur
eval := &MonEvaluator{...}

// Créer le MCTS AlphaZero avec cpuct = 1.5
m := mcts.NewAlphaMCTS(eval, 1.5)

// Jouer un coup
bestState := m.RunMCTS(currentState, 800)
move := bestState.(board.ActionRecorder).LastAction()
```

## Noter les états terminaux (optionnel)

Par défaut, un état terminal vaut 1, 0 ou -1 selon `State.Evaluate()`. C'est ce qu'il faut pour un jeu. Si « terminé » ne veut pas dire « réussi » (une conclusion fausse, un plan médiocre), implémentez aussi `mcts.TerminalEvaluator` :

```go
func (e *MonEvaluator) EvaluateTerminal(state decision.State) map[decision.ActorID]float64 {
    if state.Evaluate() == decision.Stalemate {
        return nil // valeur par défaut : 0
    }
    return map[decision.ActorID]float64{Player: e.noter(state)} // dans [-1, 1]
}
```

`NewAlphaMCTS` détecte la méthode automatiquement. Le résultat est conservé par nœud, un appel coûteux n'est donc pas répété à chaque visite. Voir `ExampleTerminalEvaluator` dans `mcts/example_test.go`.

## Points de vigilance

### Erreurs de l'évaluateur

`Evaluate` ne retourne pas d'erreur. Si l'appel sous-jacent échoue (réseau, LLM), retournez une value neutre (0). Une value de -1 signifierait « défaite certaine » et ferait abandonner une branche peut-être bonne.

### Ordre de la policy

`policy[i]` doit correspondre à `state.PossibleMoves()[i]`. Si le réseau produit un vecteur sur tout l'espace d'action (ex: 9 cases pour le morpion), il faut filtrer et réordonner pour ne garder que les actions légales.

### Perspective des values

La map `values` contient une valeur par acteur. Pour un jeu à 2 acteurs somme nulle, si le réseau retourne un scalaire `v` du point de vue de l'acteur courant, on construit : `{CurrentActor: v, PreviousActor: -v}`. Pour un problème à 1 acteur : `{Player: v}`. Le MCTS n'effectue aucune inversion de signe.

### Thread-safety

Si le MCTS est parallélisé, l'`Evaluator` doit être thread-safe. Typiquement, protéger l'appel au réseau avec un `sync.Mutex` ou utiliser un pool de sessions.

### Performance

L'`Evaluate` est appelé une fois par expansion de nœud (pas une fois par itération). Pour le morpion avec 800 itérations, il est appelé au plus ~800 fois. Pour le Go avec 1600 itérations, idem. Le batching (évaluer plusieurs positions en un seul appel réseau) est une optimisation possible pour le MCTS parallèle.

## Vérification

Tester l'évaluateur indépendamment du MCTS :

```go
func TestMonEvaluator(t *testing.T) {
    eval := &MonEvaluator{...}
    state := tictactoe.NewTicTacToe()

    policy, values := eval.Evaluate(state)

    // Vérifier le nombre d'éléments
    if len(policy) != len(state.PossibleMoves()) {
        t.Errorf("policy length mismatch")
    }

    // Vérifier la normalisation
    sum := 0.0
    for _, p := range policy {
        sum += p
    }
    if math.Abs(sum-1.0) > 1e-6 {
        t.Errorf("policy sum = %f, want 1.0", sum)
    }

    // Vérifier les bornes des values
    for actor, v := range values {
        if v < -1.0 || v > 1.0 {
            t.Errorf("value[%d] = %f, want [-1, 1]", actor, v)
        }
    }
}
```

Puis tester avec le MCTS :

```go
func TestMonEvaluator_AvecMCTS(t *testing.T) {
    eval := &MonEvaluator{...}
    m := mcts.NewAlphaMCTS(eval, 1.5)
    state := tictactoe.NewTicTacToe()

    result := m.RunMCTS(state, 100)
    if result == nil {
        t.Fatal("expected non-nil result")
    }
}
```
