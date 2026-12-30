# Interfaces Go pour le réseau de neurones

Spécification des interfaces dans `decision/state.go`, `decision/board/board.go` et `mcts/evaluator.go` pour le MCTS d'AlphaZeGo.

## Interface State

[`State`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State) est l'interface centrale du framework. Elle représente un état dans un problème de décision séquentiel à un ou plusieurs acteurs. Définie dans `decision/state.go`.

```go
type State interface {
    // CurrentActor retourne l'acteur dont c'est le tour d'agir.
    CurrentActor() ActorID
    // PreviousActor retourne l'acteur qui a effectué l'action menant à cet état.
    PreviousActor() ActorID
    // Evaluate retourne l'issue du problème : Undecided (en cours), Stalemate, ou l'ActorID gagnant.
    Evaluate() ActorID
    // PossibleMoves retourne tous les états atteignables depuis l'état courant.
    PossibleMoves() []State
    // ID retourne un identifiant unique pour cet état.
    ID() string
}
```

[`PreviousActor()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.PreviousActor) permet au moteur MCTS de savoir qui a effectué la dernière action sans connaître la logique de tour (2 acteurs en alternance, N acteurs en round-robin, etc.).

## Interface ChanceState

[`ChanceState`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#ChanceState) est une interface complémentaire à [`State`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State), définie dans `decision/state.go`, pour les problèmes où une partie de la suite est tirée au sort : un dé, ou la réponse d'une personne dont on ne connaît que les habitudes.

```go
type ChanceState interface {
    State
    // Probabilities retourne la probabilité de chaque état de PossibleMoves,
    // dans le même ordre et de somme 1, ou nil si un acteur décide.
    Probabilities() []float64
}
```

Dans un état tiré au sort, [`CurrentActor()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.CurrentActor) retourne [`Nature`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#Nature), et [`PreviousActor()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.PreviousActor) des états suivants aussi. Un même type peut représenter les deux sortes d'états.

| Où | Ce qui change dans un état tiré au sort |
|---|---|
| Sélection | L'enfant visité est le plus en retard sur sa probabilité : le plus grand `p × (N + 1) - n`, avec `N` les visites du nœud et `n` celles de l'enfant. Il n'y a pas de tirage, la recherche reste reproductible |
| Évaluation | L'[`Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#Evaluator) n'est jamais appelé. La recherche continue jusqu'à un état où un acteur décide, ou une fin |
| [`WithBestMoveBackup`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#WithBestMoveBackup) | La valeur est la moyenne des enfants visités, pesés par leur probabilité |
| MCTS pur | Les rollouts tirent la suite selon les probabilités |
| [`selfplay`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay) | La suite est tirée au sort. Aucun exemple n'est retenu, et `Nature` n'a pas de gain |

[`decision.Chances(s)`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#Chances) retourne les probabilités de tout état, ou `nil` si un acteur décide. [`decision.Draw`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#Draw) tire une suite.

## Interface Boarder

[`Boarder`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board#Boarder) combine [`decision.State`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State) et [`ActionRecorder`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board#ActionRecorder) pour représenter un état de jeu de plateau complet. Définie dans `decision/board/board.go`.

```go
type Boarder interface {
    decision.State
    ActionRecorder
}
```

## Interface ActionRecorder

[`ActionRecorder`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board#ActionRecorder) est une interface complémentaire à [`State`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State), définie dans `decision/board/board.go`. Elle n'est pas utilisée par le moteur MCTS mais par l'appelant pour extraire l'action choisie.

```go
type ActionRecorder interface {
    // LastAction retourne l'action qui a été effectuée pour atteindre cet état.
    LastAction() int
}
```

Le type de retour est `int` (pas `uint8`) pour supporter des espaces d'action supérieurs à 256 (Go 19x19 : 362, échecs : ~4672).

Utilisation typique :

```go
bestState := m.RunMCTS(currentState, 1000)
move := bestState.(board.ActionRecorder).LastAction()
```

## Interface Evaluator

L'[`Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#Evaluator) est le point d'entrée entre le MCTS et le réseau de neurones. Il est défini dans `mcts/evaluator.go` (package [`mcts`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts)).

```go
// Evaluator fournit une évaluation d'une position.
// Il est utilisé par le MCTS pour remplacer les rollouts aléatoires (values)
// et guider l'exploration (policy).
type Evaluator interface {
    // Evaluate prend un état et retourne :
    //   - policy : probabilité a priori pour chaque action légale,
    //     dans le même ordre que state.PossibleMoves()
    //   - values : estimation de victoire par acteur, dans [-1, 1]
    //
    // La somme des éléments de policy doit être égale à 1.
    // Les actions illégales ne doivent pas apparaître dans policy.
    Evaluate(state decision.State) (policy []float64, values map[decision.ActorID]float64)
}
```

### Contrat

- `policy` a exactement [`len(state.PossibleMoves())`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.PossibleMoves) éléments, dans le même ordre
- `sum(policy) = 1.0` (distribution de probabilités normalisée)
- `values[actorID] ∈ [-1, 1]` pour chaque acteur du problème
- La map doit contenir au minimum [`CurrentActor()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.CurrentActor) et [`PreviousActor()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.PreviousActor)
- L'implémentation doit être **thread-safe** si le MCTS est parallélisé

### Exemple d'implémentation (évaluation uniforme, pour tests)

```go
type RandomEvaluator struct{}

func (r *RandomEvaluator) Evaluate(state decision.State) ([]float64, map[decision.ActorID]float64) {
    moves := state.PossibleMoves()
    n := len(moves)
    policy := make([]float64, n)
    for i := range policy {
        policy[i] = 1.0 / float64(n) // distribution uniforme
    }
    values := map[decision.ActorID]float64{
        state.CurrentActor():  0.0,
        state.PreviousActor(): 0.0,
    }
    return policy, values
}
```

## Interface TerminalEvaluator (optionnelle)

Un [`Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#Evaluator) peut aussi implémenter [`TerminalEvaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#TerminalEvaluator), défini dans `mcts/evaluator.go`, pour noter les états terminaux de façon graduée.

```go
type TerminalEvaluator interface {
    Evaluator
    // EvaluateTerminal retourne la valeur d'un état terminal pour chaque
    // acteur, dans [-1, 1]. nil = valeur par défaut.
    EvaluateTerminal(state decision.State) map[decision.ActorID]float64
}
```

Sans cette interface, un état terminal vaut 1 pour l'acteur désigné par [`State.Evaluate()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.Evaluate), -1 pour les autres et 0 en cas de [`Stalemate`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#Stalemate).

### Contrat

- Appelée uniquement en mode AlphaZero, sur un état dont `Evaluate() != Undecided`
- Appelée une seule fois par nœud : le résultat (`nil` compris) est conservé pour les visites suivantes
- `values[actorID] ∈ [-1, 1]`, même convention que [`Evaluator.Evaluate`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#Evaluator.Evaluate)
- `nil` : le moteur applique la valeur par défaut

Un état [`Undecided`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#Undecided) sans coup possible (génération des coups en échec, par exemple) n'est pas terminal : le moteur ne le soumet pas à [`EvaluateTerminal`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#TerminalEvaluator.EvaluateTerminal) et lui donne une valeur neutre.

Implémentations : [`negotiation.Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/negotiation#Evaluator) et [`haggling.Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/haggling#Evaluator) (ce que chacun gagne à la fin), [`reasoning.Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/reasoning#Evaluator) (conclusions notées par le Judge) et `wardley.Evaluator` (cartes finales).

## Interface Tensorizable

[`Tensorizable`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board#Tensorizable) est implémentée par les états qui savent se décrire avec des nombres, un [tenseur](glossaire.md#tenseur), pour un réseau de neurones. Définie dans `decision/board/board.go`.

```go
// Tensorizable est implémenté par les états de jeu qui peuvent être convertis
// en tenseur pour l'évaluation par un réseau de neurones.
type Tensorizable interface {
    // Features retourne l'état du jeu sous forme de tenseur aplati.
    // Le format attendu est [C * H * W] en row-major order,
    // où C est le nombre de canaux (plans de features),
    // H la hauteur et W la largeur du plateau.
    //
    // Exemple pour le morpion : [3 * 3 * 3] = 27 float32
    //   Plan 0 : positions de l'acteur courant (binaire)
    //   Plan 1 : positions de l'adversaire (binaire)
    //   Plan 2 : indicateur de l'acteur courant (constant)
    Features() []float32

    // FeatureShape retourne les dimensions du tenseur [C, H, W].
    FeatureShape() [3]int

    // ActionSize retourne le nombre total d'actions possibles dans le jeu
    // (pas seulement les actions légales dans l'état courant).
    // Morpion : 9, Go 19x19 : 362 (361 + passe).
    ActionSize() int
}
```

### Contrat

- [`len(Features())`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board#Tensorizable.Features) == `C * H * W` (cohérent avec [`FeatureShape()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board#Tensorizable.FeatureShape))
- `Features()` ne modifie pas l'état
- [`ActionSize()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board#Tensorizable.ActionSize) est une constante du jeu, pas de l'état courant

### Exemple pour le morpion

```go
func (t *TicTacToe) Features() []float32 {
    features := make([]float32, 3*3*3) // [3][3][3]
    current := t.CurrentActor()
    opponent := 3 - current

    for i := 0; i < 9; i++ {
        if t.board[i] == current {
            features[i] = 1.0         // Plan 0 : acteur courant
        }
        if t.board[i] == opponent {
            features[9+i] = 1.0       // Plan 1 : adversaire
        }
    }

    // Plan 2 : indicateur de l'acteur courant
    val := float32(0.0)
    if current == tictactoe.Cross {
        val = 1.0
    }
    for i := 18; i < 27; i++ {
        features[i] = val
    }

    return features
}

func (t *TicTacToe) FeatureShape() [3]int {
    return [3]int{3, 3, 3} // 3 canaux, 3x3
}

func (t *TicTacToe) ActionSize() int {
    return 9
}
```

## Utilisation du MCTS

### MCTS pur

```go
m := mcts.NewMCTS()
bestState := m.RunMCTS(currentState, 1000)
move := bestState.(board.ActionRecorder).LastAction()
```

### MCTS avec Evaluator (style AlphaZero)

```go
m := mcts.NewAlphaMCTS(evaluator, 1.5)
bestState := m.RunMCTS(currentState, 800)
move := bestState.(board.ActionRecorder).LastAction()
```

Le second argument, 1.5, est [`cpuct`](glossaire.md#cpuct), le réglage de la curiosité : plus il est grand, plus la recherche essaie des coups peu explorés.

En mode AlphaZero, la sélection utilise PUCT (avec les priors du policy network) au lieu de UCB1, et les values par acteur du réseau remplacent les rollouts aléatoires. Les détails internes (nœuds, PUCT, backpropagation) sont encapsulés dans le package [`mcts`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts) et ne sont pas exposés.

## Choix d'implémentation du réseau en Go

Le projet a son propre réseau, le package [`neural`](https://pkg.go.dev/github.com/owulveryck/alphazego/neural), écrit en Go pur. Il suffit pour tous les problèmes du dépôt : voir [Brancher un réseau de neurones](../how-to/integrer-reseau-neurones.md). Pour un réseau bien plus grand, entraîné avec un autre outil, voici les possibilités :

| Option | Avantages | Inconvénients |
|---|---|---|
| **ONNX Runtime** (`onnxruntime_go`) | Performant, modèle entraîné en Python | Dépendance C, cross-compilation complexe |
| **Gorgonia** | Natif Go, pas de CGo | Moins mature, API en évolution |
| **gRPC vers Python** | Découplage total, écosystème Python | Latence réseau, déploiement plus complexe |
| **TensorFlow Go** | Officiel Google | Bindings Go peu maintenus |

### Recommandation

Pour un grand réseau : **ONNX Runtime**.

1. Entrainer le réseau en Python (PyTorch)
2. Exporter en ONNX : `torch.onnx.export(model, ...)`
3. Charger en Go avec `onnxruntime_go`
4. Implémenter [`Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#Evaluator) autour du runtime ONNX

L'`Evaluator` encapsule les détails du runtime. Le MCTS ne connaît que l'interface.

## Références

- Package `github.com/yalue/onnxruntime_go` -- Bindings Go pour ONNX Runtime
- Package `gorgonia.org/gorgonia` -- Framework de deep learning natif Go
- ONNX format specification -- https://onnx.ai/
