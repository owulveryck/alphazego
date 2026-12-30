# AlphaZeGo

[![Go](https://github.com/owulveryck/alphazego/actions/workflows/go.yml/badge.svg)](https://github.com/owulveryck/alphazego/actions/workflows/go.yml)
[![Go Référence](https://pkg.go.dev/badge/github.com/owulveryck/alphazego.svg)](https://pkg.go.dev/github.com/owulveryck/alphazego)

Implémentation d'AlphaZero en Go, from scratch.

## Principe

Le projet s'articule autour de trois couches d'abstraction :

```
decision.State           -- problème de décision séquentiel générique
    board.Boarder        -- spécialisation pour les jeux de plateau
        tictactoe        -- implémentation concrète (morpion)
```

### Décision générique (`decision`)

Le package `decision` définit [`State`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State), une interface pour tout problème de décision séquentiel à un ou plusieurs acteurs : jeux, négociations, planification, diagnostic, etc.

```go
type State interface {
    CurrentActor() ActorID
    PreviousActor() ActorID
    Evaluate() ActorID
    PossibleMoves() []State
    ID() string
}
```

### MCTS générique (`mcts`)

Le moteur [MCTS](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts) travaille uniquement avec `decision.State`. Il ne connaît ni les règles du jeu, ni le domaine. Deux modes :

- **MCTS pur** (`NewMCTS`) : exploration par rollouts aléatoires + UCB1
- **AlphaZero** (`NewAlphaMCTS`) : guidé par un [`Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#Evaluator) qui fournit policy et value

L'`Evaluator` est le point d'injection de la connaissance du domaine. Il peut être un réseau de neurones (ONNX), un rollout, une heuristique, un modèle de langage, ou toute autre source d'évaluation. S'il implémente aussi [`TerminalEvaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#TerminalEvaluator), il note les états terminaux, pour les problèmes où « terminé » ne veut pas dire « réussi ».

### Auto-jeu (`selfplay`)

Le package `selfplay` implémente la boucle d'apprentissage d'AlphaZero : MCTS joue contre lui-même, et ses parties améliorent l'évaluateur qui le guide. Il entraîne tout `Learner` : une table, utilisable avec tout `decision.State`, ou un réseau de neurones pour les états convertibles en tenseur.

Faire varier les positions de départ (`RandomOpenings`) mène le réseau à plus de 98 % de coups parfaits au morpion en 8 000 parties, sans recherche ni professeur.

### Réseau de neurones (`neural`)

Un petit réseau à deux têtes (policy et value) en Go pur, avec sa rétropropagation. `selfplay.NewNet` le relie à MCTS pour les jeux à somme nulle, et `selfplay.NewActorNet` pour les autres, avec une valeur par acteur. En imitant la table au morpion, il trouve plus de 9 coups parfaits sur 10 dans des positions jamais vues. Par auto-jeu, sans professeur, il atteint 90 % de coups parfaits en 8 000 parties, et 98 % avec 30 itérations de MCTS.

### Jeux de plateau (`decision/board`)

Le package [`board`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board) spécialise `State` pour les jeux de plateau avec l'interface `Boarder` (= `State` + `ActionRecorder`) et `Tensorizable` pour la conversion en tenseur.

### Morpion (`decision/board/samples/tictactoe`)

Le [morpion](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board/samples/tictactoe) est l'implémentation de référence. Il sert à valider le moteur MCTS sur un jeu simple avant d'attaquer des domaines plus complexes.

### Négociation (`decision/samples/negotiation`)

Un marchandage à offres alternées entre deux parties, avec coût du temps et solution de repli (BATNA). Ce problème n'est pas un jeu de plateau, et un échec peut faire perdre les deux parties. L'équilibre exact y est calculable, ce qui permet de mesurer l'écart avec MCTS. Par auto-jeu, un réseau apprend à négocier des situations jamais vues : 75 % de premières offres optimales avec 200 itérations de MCTS, contre 46 % sans réseau.

### Achat face à un vendeur inconnu (`decision/samples/haggling`)

« Prix affiché : 1 000 €. Que dois-je proposer ? » Le programme conseille une offre, écoute la réponse du vendeur, puis recalcule la suivante. Le vendeur a un prix minimum secret, peut être influencé par une première offre basse (l'ancrage), et peut se vexer. Ses réponses sont tirées au sort (`decision.ChanceState`). Ce vendeur est simulé : la meilleure stratégie est donc calculable, et MCTS la retrouve.

## Utilisation

```go
// MCTS pur
m := mcts.NewMCTS()
best := m.RunMCTS(state, 1000)

// Avec un évaluateur (style AlphaZero)
m := mcts.NewAlphaMCTS(evaluator, 1.5)
best := m.RunMCTS(state, 800)
```

```bash
go run decision/board/samples/tictactoe/cmd/main.go  # jouer au morpion contre l'IA
go run ./decision/samples/negotiation/cmd            # deux IA négocient un partage
go run ./decision/samples/haggling/cmd               # quel prix proposer à un vendeur ?
go run ./exp/imitation/cmd/autojeu                    # un réseau apprend le morpion seul
go run ./exp/bargaining/cmd                           # un réseau apprend à négocier seul
```

## Structure

```
decision/              Problème de décision générique (State, ActorID, ChanceState)
decision/board/        Abstractions plateau (Boarder, ActionRecorder, Tensorizable)
decision/board/samples/tictactoe/  Morpion (implémentation de référence)
decision/samples/negotiation/      Marchandage à offres alternées
decision/samples/haggling/         Achat face à un vendeur simulé au prix minimum secret
mcts/                  Moteur MCTS (UCB1, PUCT, Evaluator)
selfplay/              Apprentissage par auto-jeu (Learner, Table, Net, Memory, Trainer)
neural/                Réseau policy/value en Go pur
exp/imitation/         Expérience : le réseau imite la table au morpion
exp/bargaining/        Expérience : un réseau apprend à négocier par auto-jeu
```

## Documentation

- [Framework générique](docs/explanation/framework-generique.md) -- pourquoi State est plus qu'un jeu
- [L'auto-jeu](docs/explanation/auto-jeu.md) -- comment AlphaZero apprend de ses propres parties
- [Un réseau et ses gradients](docs/explanation/reseau-et-gradients.md) -- comment le réseau apprend, et comment le vérifier
- [Du par cœur à la généralisation](docs/explanation/imitation.md) -- le réseau face à des positions jamais vues
- [Négocier avec MCTS](docs/explanation/negociation.md) -- offres alternées et comparaison à l'équilibre exact
- [Acheter à un vendeur dont on ignore le secret](docs/explanation/vendeur-inconnu.md) -- quelle offre faire, puis la suivante
- [Implémenter un jeu](docs/how-to/implementer-un-jeu.md) -- guide pas à pas
- [Implémenter un Evaluator](docs/how-to/implementer-evaluator.md) -- connecter un réseau de neurones
- [Référence des interfaces](docs/reference/interfaces-evaluator.md) -- contrats et spécifications
- [Tutoriel morpion](docs/tutorials/morpion-pas-a-pas.md) -- construire le morpion de zéro
