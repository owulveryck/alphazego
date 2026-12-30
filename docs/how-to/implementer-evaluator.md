# Implémenter un Evaluator

Un **évaluateur** donne deux avis à la recherche : quels coups essayer d'abord (la *policy*), et ce que vaut la situation (la *value*). Par exemple, au morpion : « 92 % pour le centre, et la position est à égalité ». Ce guide montre comment écrire le vôtre, avec l'interface [`mcts.Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#Evaluator).

## Prérequis

- Comprendre le rôle de l'[`Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#Evaluator) : [référence/interfaces-evaluator.md](../reference/interfaces-evaluator.md)
- Comprendre les différences MCTS pur / AlphaZero : [explanation/de-mcts-a-alphazero.md](../explanation/de-mcts-a-alphazero.md)

## L'interface

```go
// dans mcts/evaluator.go
type Evaluator interface {
    Evaluate(state decision.State) (policy []float64, values map[decision.ActorID]float64)
}
```

L'[`Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#Evaluator) est appelé par [`RunMCTS`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#MCTS.RunMCTS) à chaque expansion de nœud. Il reçoit un état et doit retourner :

| Retour | Description | Contraintes |
|--------|-------------|-------------|
| `policy` | Probabilité a priori de chaque action légale | Même ordre que [`state.PossibleMoves()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.PossibleMoves), somme = 1.0 |
| `values` | Estimation de victoire par acteur | Clé = [`ActorID`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#ActorID), valeur ∈ [-1, 1]. +1 = victoire certaine, -1 = défaite |

## Étape 1 : Définir la structure

```go
package evaluator

import "github.com/owulveryck/alphazego/decision"

type MonEvaluator struct {
    // champs internes : modèle chargé, session, etc.
}
```

## Étape 2 : Implémenter Evaluate

Le corps de [`Evaluate`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#Evaluator.Evaluate) suit toujours le même schéma :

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

### Évaluateur à règle simple

Un évaluateur peut aussi contenir ce que vous savez du problème. Celui-ci préfère le centre au morpion, puis les coins, et ne note pas la position :

```go
type CenterFirst struct{}

func (CenterFirst) Evaluate(state decision.State) ([]float64, map[decision.ActorID]float64) {
    weights := [9]float64{2, 1, 2, 1, 4, 1, 2, 1, 2} // le centre est la case 4
    moves := state.PossibleMoves()
    policy := make([]float64, len(moves))
    sum := 0.0
    for i, next := range moves {
        policy[i] = weights[next.(board.ActionRecorder).LastAction()]
        sum += policy[i]
    }
    for i := range policy {
        policy[i] /= sum
    }
    return policy, map[decision.ActorID]float64{
        state.CurrentActor():  0,
        state.PreviousActor(): 0,
    }
}
```

### Un réseau du projet

Rien à écrire : [`selfplay.NewNet`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#NewNet) et [`selfplay.NewActorNet`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#NewActorNet) sont des [`Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#Evaluator). Voir [Brancher un réseau de neurones](integrer-reseau-neurones.md).

### Un réseau venu d'ailleurs

Pour un réseau entraîné avec un autre outil, il faut faire la traduction : écarter les coups interdits, remettre les probabilités dans l'ordre de [`PossibleMoves`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.PossibleMoves), et donner une valeur à chaque acteur. Ici, `Predict` représente l'appel à cet outil.

```go
type External struct {
    // Predict retourne un score par coup possible du jeu, et la valeur de la
    // position pour celui qui doit jouer, dans [-1, 1].
    Predict func(features []float32) (scores []float64, value float64)
}

func (e *External) Evaluate(state decision.State) ([]float64, map[decision.ActorID]float64) {
    scores, value := e.Predict(state.(board.Tensorizable).Features())

    // Softmax sur les seuls coups permis. Retirer le plus grand score évite un
    // dépassement dans l'exponentielle.
    moves := state.PossibleMoves()
    policy := make([]float64, len(moves))
    highest := math.Inf(-1)
    for i, next := range moves {
        policy[i] = scores[next.(board.ActionRecorder).LastAction()]
        highest = max(highest, policy[i])
    }
    sum := 0.0
    for i := range policy {
        policy[i] = math.Exp(policy[i] - highest)
        sum += policy[i]
    }
    for i := range policy {
        policy[i] /= sum
    }

    // Deux acteurs, à somme nulle : le gain de l'un est la perte de l'autre.
    return policy, map[decision.ActorID]float64{
        state.CurrentActor():  value,
        state.PreviousActor(): -value,
    }
}
```

## Utilisation avec le MCTS

```go
// Créer l'évaluateur
eval := &MonEvaluator{...}

// Créer le MCTS AlphaZero. 1.5 est cpuct, la curiosité de la recherche
m := mcts.NewAlphaMCTS(eval, 1.5)

// Jouer un coup
bestState := m.RunMCTS(currentState, 800)
move := bestState.(board.ActionRecorder).LastAction()
```

## Noter les états terminaux (optionnel)

Par défaut, un état terminal vaut 1, 0 ou -1 selon [`State.Evaluate()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.Evaluate). C'est ce qu'il faut pour un jeu. Si « terminé » ne veut pas dire « réussi » (une conclusion fausse, un plan médiocre), implémentez aussi [`mcts.TerminalEvaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#TerminalEvaluator) :

```go
func (e *MonEvaluator) EvaluateTerminal(state decision.State) map[decision.ActorID]float64 {
    if state.Evaluate() == decision.Stalemate {
        return nil // valeur par défaut : 0
    }
    return map[decision.ActorID]float64{Player: e.noter(state)} // dans [-1, 1]
}
```

[`NewAlphaMCTS`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#NewAlphaMCTS) détecte la méthode automatiquement. Le résultat est conservé par nœud, un appel coûteux n'est donc pas répété à chaque visite. Voir `ExampleTerminalEvaluator` dans `mcts/example_test.go`.

## Points de vigilance

### Erreurs de l'évaluateur

[`Evaluate`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#Evaluator.Evaluate) ne retourne pas d'erreur. Si l'appel sous-jacent échoue (réseau, LLM), retournez une value neutre (0). Une value de -1 signifierait « défaite certaine » et ferait abandonner une branche peut-être bonne.

### Ordre de la policy

`policy[i]` doit correspondre à `state.PossibleMoves()[i]`. Si le réseau produit un vecteur sur tout l'espace d'action (ex: 9 cases pour le morpion), il faut filtrer et réordonner pour ne garder que les actions légales.

### Perspective des values

La map `values` contient une valeur par acteur. Pour un jeu à 2 acteurs somme nulle, si le réseau retourne un scalaire `v` du point de vue de l'acteur courant, on construit : `{CurrentActor: v, PreviousActor: -v}`. Pour un problème à 1 acteur : `{Player: v}`. Le MCTS n'effectue aucune inversion de signe.

### Thread-safety

Une recherche n'utilise qu'une goroutine. Mais si vous partagez un évaluateur entre plusieurs recherches lancées en même temps, il doit supporter plusieurs appels à la fois.

### Performance

`Evaluate` est appelé une fois par situation nouvelle : au plus une fois par itération, et jamais sur une partie terminée. Si l'appel est lent, comme avec un réseau distant ou un LLM, c'est lui qui fixe la durée de la recherche.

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
