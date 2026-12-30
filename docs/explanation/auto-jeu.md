# L'auto-jeu : comment AlphaZero apprend

[De MCTS à AlphaZero](de-mcts-a-alphazero.md) montre comment un évaluateur guide la recherche. Il reste à savoir d'où vient cet évaluateur. Le package `selfplay` répond avec la boucle d'apprentissage d'AlphaZero, sous une forme assez petite pour être observée.

## Le cercle vertueux

MCTS joue mieux que la policy qui le guide, puisqu'il vérifie ses intuitions en regardant plus loin. Si la policy apprend à imiter MCTS, elle s'améliore. MCTS, mieux guidé, s'améliore à son tour.

```
   table (policy, valeurs) ──guide──> recherche MCTS
            ^                               │
            └──────── exemples <── partie jouée
```

Pour chaque état d'une partie, on retient :

- **la répartition des visites**, cible de la policy : quels coups méritaient l'attention ;
- **les gains en fin de partie**, cible des valeurs : ce que l'état a rapporté à chaque acteur.

## Correspondance avec AlphaZero

| AlphaZero | Package `selfplay` |
|---|---|
| Réseau de neurones | `Table`, indexée par `State.ID()` |
| Descente de gradient | Moyenne glissante, avec un pas minimal `Table.MinRate` |
| Cible de policy (visites) | `mcts.Search(...).Policy()` |
| Bruit de Dirichlet à la racine | `NoiseWeight`, `NoiseAlpha` |
| Coup tiré selon les visites | Pendant toute la partie, sans baisse de température |
| Valeur unique, somme nulle | Une valeur par acteur |

La différence essentielle est la **généralisation**. Un réseau reconnaît une position voisine de celles qu'il a vues. La table, elle, ne sait rien d'un état jamais rencontré. Elle suffit quand les états sont peu nombreux.

## Table ou réseau : l'interface `Learner`

`Trainer` ne connaît que cette interface :

```go
type Learner interface {
    mcts.Evaluator                // guider la recherche
    Learn(game []Example) error   // apprendre d'une partie terminée
}
```

`Table` et `Net` l'implémentent. On peut donc remplacer l'une par l'autre sans changer la boucle :

```go
network, err := neural.New(27, 64, 9, rng)
// gérer err
trainer, err := selfplay.NewTrainer(selfplay.NewNet(network), selfplay.DefaultConfig(), rng)
```

### Première mesure du réseau

Au morpion, part de coups parfaits sans recherche, sur toutes les positions où l'on peut se tromper (trois graines, réseau de 64 neurones) :

| Parties | Table | Réseau |
|---|---|---|
| 0 | 41 % (hasard) | 32 à 43 % |
| 300 | 49 % | 49 à 52 % |
| 1 000 | 55 à 56 % | 54 à 58 % |
| 3 000 | 62 à 66 % | **68 à 72 %** |

Le réseau apprend seul et finit devant la table, mais reste loin des 92 à 95 % obtenus [en imitant un professeur](imitation.md) sur des positions cachées. Le même réseau peut donc faire mieux : c'est la façon de l'entraîner qui limite.

Son erreur de valeur, surtout, reste entre 0,69 et 0,75, à peine mieux que répondre toujours « match nul » (0,77). Deux explications sont possibles, et restent à départager :

- **Des exemples trop liés.** `Net.Learn` fait un seul pas de gradient, sur une seule partie, dont tous les états partagent le même résultat. Une mémoire des parties récentes, où piocher des exemples variés, est la réponse d'AlphaZero.
- **Des résultats bruités.** Les coups tirés au sort font parfois perdre une position gagnante.

## Résultats sur la négociation

La [négociation](negociation.md) a une solution exacte, donc on peut mesurer ce qui est appris. Première offre de A, toujours avec 1 000 itérations de recherche :

| Offres possibles | Avant | Après 10 000 parties | Équilibre |
|---|---|---|---|
| 1 | 7/3 | 8/2 | 8/2 |
| 2 | 5/5 | 3/7 | 2/8 |
| 3 | 5/5 | 7/3 | 8/2 |
| 5 | 5/5 | 6/4 | 7/3 |

Le résultat est identique pour les trois graines testées, avec la configuration par défaut. Sur trois offres, 10 millions d'itérations sans apprentissage ne dépassaient pas 6/4.

La boucle est générique : sur le morpion, après 1 500 parties, la policy seule, **sans aucune recherche**, fait match nul contre elle-même.

## Pourquoi il manque une unité

Au-delà d'une offre, l'apprentissage s'arrête à une unité de l'équilibre. Jouer 30 000 parties n'y change rien.

Prenons deux offres. Si A garde 3 unités, B devrait refuser : accepter lui rapporte 0,70, refuser 0,72. L'écart est minuscule, et B accepte à tort. A n'a donc aucune raison d'offrir plus.

La cause est dans la **recherche**. MCTS donne à un état la moyenne de tous les essais qui le traversent, y compris les mauvais coups explorés plus loin. Un refus ouvre une suite à explorer, donc sa valeur est tirée vers le bas. Une acceptation termine la partie, donc sa valeur est exacte. Même avec un évaluateur qui connaît l'équilibre et 100 000 itérations, le refus ne reçoit qu'environ 1 % des visites.

### Ce qui a été essayé

Ces variantes ont été mesurées sur 8 négociations et 3 graines, soit 24 entraînements. Une offre est juste si elle est celle de l'équilibre.

| Variante | Offres justes |
|---|---|
| Boucle actuelle | 6/24 |
| Température : meilleur coup après 2 ou 4 coups | 7/24 ou 6/24 |
| Température : baisse au fil de l'entraînement | 6/24 |
| Bascule vers le meilleur coup à un moment aléatoire | 8/24 |
| Idem, en n'apprenant les valeurs qu'après la bascule | 9/24 |
| `cpuct` réduit à 0,7 | 11/24 |
| **Valeur d'un état = celle de son meilleur coup** | **18/24** |

La température d'AlphaZero ne règle donc pas ce problème. Remplacer la moyenne par le meilleur coup est bien plus efficace.

### L'option `WithBestMoveBackup`

Cette dernière variante est intégrée au moteur, désactivée par défaut :

```go
cfg := selfplay.DefaultConfig()
cfg.BestMoveBackup = true // pendant l'auto-jeu
// ... entraînement ...
m := mcts.NewAlphaMCTS(table, 1.5, mcts.WithBestMoveBackup()) // puis en jeu
```

Elle a trois limites :

- **Elle a besoin de l'apprentissage.** Avec une table vide, elle retombe à 6/24, et ses offres fausses sont plus éloignées de l'équilibre que celles de la moyenne.
- **Elle ne résout pas tout.** Les 6 offres encore fausses sont dans les cas à trois et cinq offres possibles.
- **Elle est sensible au bruit.** Retenir le maximum favorise les évaluations trop optimistes. Avec un réseau peu entraîné ou un juge LLM, la moyenne est plus robuste.

## Essayer

```bash
go run ./decision/samples/negotiation/cmd -iterations 1000               # sans apprentissage
go run ./decision/samples/negotiation/cmd -iterations 1000 -train 3000   # après auto-jeu
go run ./decision/samples/negotiation/cmd -rounds 2 -iterations 1000 -train 3000 -best   # avec WithBestMoveBackup
```

Pour un autre problème :

```go
table := selfplay.NewTable(selfplay.Uniform{})
trainer, err := selfplay.NewTrainer(table, selfplay.DefaultConfig(), rand.New(rand.NewSource(1)))
// gérer err
err = trainer.Train(state, 1500)
best := mcts.NewAlphaMCTS(table, 1.5).RunMCTS(state, 200)
```

Si les gains ne se résument pas à un gagnant, il faut passer à `NewTable` un évaluateur qui implémente `TerminalEvaluator`, comme `negotiation.Evaluator`.
