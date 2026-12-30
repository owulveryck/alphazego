# Un framework générique de décision, pas un moteur de jeu

## L'intuition

Le MCTS est souvent présenté comme un algorithme pour les jeux de plateau. C'est historiquement vrai -- il a été inventé pour le Go. Mais l'idée sert dans bien d'autres cas. (Les mots techniques sont dans [Les mots du projet](../reference/glossaire.md).)

Ce que le MCTS fait réellement :

1. **Explorer un arbre de décisions** possibles
2. **Estimer la qualité** de chaque chemin (par simulation ou évaluation)
3. **Équilibrer** entre approfondir les chemins prometteurs et en essayer de nouveaux

Ce mécanisme fonctionne pour **tout problème** où :

- On prend des **décisions séquentielles** (une après l'autre)
- Chaque décision mène à un **état** identifiable
- On peut **énumérer les choix** possibles à chaque étape
- On peut **évaluer** (même approximativement) la qualité d'un état

Par exemple, acheter un vélo : on propose un prix, le vendeur répond, on propose à nouveau (décisions l'une après l'autre). « J'ai offert 550 €, il demande 850 € » est un état. Les prochaines offres possibles se comptent. Et à la fin, on sait combien on a économisé.

## L'interface State : un contrat minimal

L'interface [`decision.State`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State) capture exactement ces quatre propriétés :

```go
type State interface {
    CurrentActor() ActorID    // Quel agent doit agir ?
    PreviousActor() ActorID   // Quel agent a effectué la dernière action ?
    Evaluate() ActorID        // L'état est-il terminal ? Quelle issue ?
    PossibleMoves() []State   // Quels états sont atteignables ?
    ID() string               // Identifiant unique de cet état
}
```

Les noms sont génériques (`Actor`, `Moves`) et chaque méthode a une signification adaptable à tout domaine :

| Méthode | Jeu de plateau | Négociation | Diagnostic médical | Composition musicale |
|---------|---------------|-------------|-------------------|---------------------|
| [`CurrentActor()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.CurrentActor) | Joueur actif | Partie qui propose | Décideur (patient/médecin) | Compositeur/critique |
| [`PreviousActor()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.PreviousActor) | Joueur précédent | Partie qui vient de proposer | Dernier décideur | Dernier contributeur |
| [`Evaluate()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.Evaluate) | Victoire/nul/en cours | Accord/blocage/en cours | Guérison/échec/en cours | Pièce terminée/en cours |
| [`PossibleMoves()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.PossibleMoves) | Coups légaux | Propositions possibles | Examens/traitements | Notes/accords possibles |
| [`ID()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.ID) | Position du plateau | État de la négociation | Dossier patient | Partition en cours |

## Le morpion comme implémentation de référence

Le morpion ([`decision/board/samples/tictactoe`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board/samples/tictactoe)) n'est pas le framework -- c'est **une** implémentation de [`State`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State) :

```
decision/
├── state.go              ← le contrat générique (State, ActorID)
└── board/
    ├── board.go           ← les abstractions plateau (Boarder, ActionRecorder, Tensorizable)
    └── samples/tictactoe/
        └── ttt.go         ← une implémentation concrète pour le morpion
```

Pour résoudre un autre problème, il suffit d'implémenter `State` avec la logique spécifique au domaine. Le moteur MCTS ([`mcts/`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts)) fonctionne avec n'importe quelle implémentation.

## Exemples de problèmes modélisables

### Planification de traitement

```
State = état du patient (symptômes, traitements en cours, résultats d'examens)
CurrentActor() = le décideur (alternance médecin/maladie comme adversaire)
PossibleMoves() = examens prescriptibles, traitements disponibles
Evaluate() = guérison, aggravation, ou en cours
ID() = hash du dossier médical courant
```

L'adversaire ici est la maladie : on fait comme si elle "choisissait" les pires réactions du patient. Le MCTS cherche alors le traitement qui résiste le mieux. Si l'on connaît les chances de chaque réaction, mieux vaut les [tirer au sort](../how-to/modeliser-le-hasard.md).

### Négociation

```
State = état des offres et contre-offres
CurrentActor() = quelle partie négocie
PossibleMoves() = propositions possibles (concéder, exiger, bluffer)
Evaluate() = accord trouvé, rupture, ou en cours
ID() = hash de l'historique des offres
```

Le projet le fait vraiment, entre [deux parties qui réfléchissent](negociation.md) et face à [un vendeur qui a des habitudes](vendeur-inconnu.md).

### Génération de texte/code

```
State = texte généré jusqu'ici + contexte
CurrentActor() = le générateur (ou alternance générateur/critique)
PossibleMoves() = tokens ou blocs de code possibles
Evaluate() = qualité du texte final (cohérence, correction)
ID() = hash du texte courant
```

C'est l'idée derrière les modèles de raisonnement actuels : au lieu de générer du texte token par token, on explore un arbre de possibilités et on choisit le chemin le plus prometteur.

## De deux agents à N agents

### L'abstraction : `PreviousActor()`

Le moteur MCTS n'a pas besoin de connaître le nombre d'acteurs. Il a besoin de savoir **qui a effectué l'action menant à un état donné**. C'est le rôle de [`PreviousActor()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.PreviousActor) :

```go
type State interface {
    CurrentActor() ActorID    // Qui doit agir maintenant ?
    PreviousActor() ActorID   // Qui a agi pour arriver ici ?
    Evaluate() ActorID        // L'état est-il terminal ?
    PossibleMoves() []State   // Quels états sont atteignables ?
    ID() string               // Identifiant unique
}
```

Chaque implémentation de [`State`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State) encapsule sa propre logique de tour :

| Nombre d'acteurs | Logique de `PreviousActor()` |
|-------------------|-------------------------------|
| 2 acteurs (morpion) | `3 - CurrentActor()` |
| 3 acteurs (round-robin) | `(CurrentActor() + 1) % 3 + 1` (le précédent) |
| 1 acteur (planification) | Toujours le même agent |

Quand la recherche connaît le résultat d'un essai, elle le note à chaque étape du chemin : c'est la **rétropropagation**. `PreviousActor()` lui dit à qui revient chaque victoire. (« Round-robin » veut dire à tour de rôle : A, B, C, puis A à nouveau.)

### Le chemin MCTS pur : N acteurs immédiatement

La backpropagation fonctionne pour N acteurs : à chaque nœud, elle vérifie si le résultat terminal correspond à l'agent qui a effectué l'action (`result == PreviousActor()`). Si oui, elle crédite une victoire. Sinon, elle ne crédite rien (ou 0.5 pour un match nul).

### Le chemin AlphaZero : une valeur par acteur

L'évaluateur donne une valeur à chaque acteur, par exemple `{A: 0.8, B: 0.2}`. Rien n'oblige donc le gain de l'un à être la perte de l'autre, et le nombre d'acteurs est libre.

### La contrainte sur les constantes

[`Evaluate()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.Evaluate) retourne directement un [`ActorID`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#ActorID) : le gagnant si le problème est résolu, [`Undecided`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#Undecided) (0) s'il est en cours, ou [`Stalemate`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#Stalemate) (-1) en cas de match nul. Il n'y a pas de type `Result` séparé. Pour un problème à 3+ acteurs, il suffit d'utiliser des `ActorID` distincts (3, 4, ...). Les valeurs négatives sont réservées, donc aucune confusion n'est possible.

### Cas d'usage selon le nombre d'agents

- **1 agent** : planification, composition, optimisation. L'unique agent explore un arbre de décisions sans adversaire.
- **2 agents** (cas de référence) : jeux (morpion, Go, échecs), négociations bilatérales, vérification adversariale.
- **N agents** : négociations multilatérales, jeux à plusieurs joueurs, simulations multi-acteurs.

## L'Evaluator comme "oracle du domaine"

L'interface [`Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#Evaluator) abstrait la manière dont on estime la qualité d'un état :

```go
type Evaluator interface {
    Evaluate(state decision.State) (policy []float64, values map[decision.ActorID]float64)
}
```

La **policy** dit quels coups essayer d'abord, et les **values** ce que chacun peut espérer. Par exemple : « 92 % pour le centre, et la position est à égalité ».

En MCTS pur, l'estimation se fait par simulation aléatoire : on finit la partie au hasard (*rollout*). Avec AlphaZero, un réseau de neurones sert d'oracle. Mais l'évaluateur peut être **n'importe quoi** :

- Un modèle statistique
- Une règle simple d'expert, comme « le centre d'abord »
- Un modèle de langage
- Un ensemble de règles métier
- Même un humain dans la boucle

L'Evaluator est le point d'injection de la **connaissance du domaine**. Le MCTS fournit le mécanisme de recherche ; l'Evaluator fournit l'intuition.

## Résumé

```
Framework générique          Implémentation concrète
─────────────────            ─────────────────────
decision.State               tictactoe.TicTacToe
mcts.Evaluator               selfplay.Table, selfplay.Net, reasoning.Evaluator, ...
board.Tensorizable           tictactoe.Features(), ...
mcts.MCTS                    (moteur, agnostique au domaine)
```

L'idée clé : **le MCTS ne sait rien du morpion**. Il sait explorer un arbre, équilibrer exploration et exploitation, et propager des résultats. Le domaine est entièrement encapsulé dans l'implémentation de [`State`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State) et d'[`Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#Evaluator).
