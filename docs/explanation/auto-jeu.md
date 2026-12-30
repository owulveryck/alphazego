# L'auto-jeu : comment AlphaZero apprend

Personne ne montre de bonne partie à AlphaZero. Il connaît les règles, joue contre lui-même, et apprend de ses parties : c'est l'**auto-jeu**, *self-play* en anglais.

[De MCTS à AlphaZero](de-mcts-a-alphazero.md) montre comment un évaluateur guide la recherche. Il donne deux avis : la **policy**, quels coups essayer d'abord (par exemple, 92 % pour le centre), et la **valeur**, qui va sans doute gagner (de -1 à 1). Il reste à savoir d'où viennent ces avis. Le package [`selfplay`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay) répond avec la boucle d'apprentissage d'AlphaZero, sous une forme assez petite pour être observée.

Pour la pratique, voir [le tutoriel](../tutorials/apprendre-seul.md) et [le guide](../how-to/entrainer-un-reseau.md). Les mots techniques sont dans [Les mots du projet](../reference/glossaire.md).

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

Par exemple, sur 200 essais, le centre en a reçu 150, et O a fini par gagner. L'exemple dit au réseau : « dans cette position, donne 75 % au centre, et annonce une victoire de O ».

## Correspondance avec AlphaZero

Le projet propose deux façons de retenir ce qui est appris. Un **réseau** de neurones, comme AlphaZero. Et une **table**, un simple cahier avec une page par situation, plus facile à comprendre.

| Dans AlphaZero | En quelques mots | Dans [`selfplay`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay) |
|---|---|---|
| Réseau de neurones | Donne son avis sur toute situation | [`Net`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Net), ou [`Table`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Table) avec une page par situation |
| [Descente de gradient](../reference/glossaire.md#gradient) | Corriger le réseau par petits pas | [`Net.Learn`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Net.Learn). Pour la table, une simple moyenne |
| Cible de policy | Ce que la policy doit imiter : la part d'essais de chaque coup | [`mcts.Search(...).Policy()`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#SearchResult.Policy) |
| [Replay buffer](../reference/glossaire.md#mémoire) | La mémoire des parties récentes, pour réviser | [`Memory`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Memory) |
| [Bruit de Dirichlet](../reference/glossaire.md#bruit-de-dirichlet) | Un peu de hasard, pour essayer aussi les coups que le réseau écarte | [`NoiseWeight`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Config.NoiseWeight), [`NoiseAlpha`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Config.NoiseAlpha) |
| [Température](../reference/glossaire.md#température) | La part de hasard au moment de jouer un coup | Fixe : un coup exploré 80 fois sur 100 est joué 8 fois sur 10 |
| Une seule valeur, à [somme nulle](../reference/glossaire.md#somme-nulle) | Ce que l'un gagne, l'autre le perd | Une valeur par acteur, pour les négociations |

La différence essentielle est la **généralisation**. Un réseau reconnaît une position voisine de celles qu'il a vues. La table, elle, ne sait rien d'un état jamais rencontré. Elle suffit quand les états sont peu nombreux.

## Table ou réseau : l'interface `Learner`

[`Trainer`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Trainer) ne connaît que cette interface :

```go
type Learner interface {
    mcts.Evaluator                // guider la recherche
    Learn(game []Example) error   // apprendre d'une partie terminée
}
```

[`Table`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Table) et [`Net`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Net) l'implémentent. On peut donc remplacer l'une par l'autre sans changer la boucle :

```go
network, err := neural.New(27, []int{64}, 9, 1, rng)
// gérer err
trainer, err := selfplay.NewTrainer(selfplay.NewNet(network), selfplay.DefaultConfig(), rng)
```

### Le réseau a besoin d'une mémoire

Apprendre un état dans la table ne change pas les autres. Dans un réseau, tous les états partagent les mêmes poids : apprendre une partie peut en faire oublier d'autres. [`selfplay.NewMemory`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#NewMemory) retient donc les 5 000 derniers exemples. Après chaque partie, le réseau apprend 8 lots de 32 exemples piochés au hasard.

```go
memory, err := selfplay.NewMemory(selfplay.NewNet(network), selfplay.DefaultMemoryConfig(), rng)
// gérer err
trainer, err := selfplay.NewTrainer(memory, selfplay.DefaultConfig(), rng)
```

Mesures au morpion après 2 000 parties, sans recherche, sur toutes les positions où l'on peut se tromper, avec 64 neurones. Chaque mesure est refaite avec trois [graines](../reference/glossaire.md#graine), c'est-à-dire trois hasards différents : d'où les fourchettes. Un **pas** est une correction du réseau. La dernière colonne remplace le résultat de chaque partie par le résultat parfait, pour mesurer l'effet du bruit :

| Apprentissage après chaque partie | Coups parfaits | Avec résultats exacts |
|---|---|---|
| 1 pas, sur cette partie | 64 à 65 % | 63 à 66 % |
| 8 pas, sur cette partie | 71 à 78 % | non mesuré |
| **8 pas, sur la mémoire** | **83 à 87 %** | 80 à 85 % |

- **Répéter aide, varier aide encore plus.** À nombre de pas égal, la mémoire gagne de 8 à 14 points selon la graine.
- **Le bruit des résultats compte peu pour le choix des coups.** Des résultats parfaits ne l'améliorent pas. Ils réduisent un peu l'erreur de valeur : 0,49 à 0,54, contre 0,55 à 0,57.

### Jusqu'où va l'auto-jeu ?

L'**erreur de valeur** est l'écart moyen entre le résultat annoncé et le résultat parfait. Par exemple, annoncer 0,6 pour une position gagnée (1) est une erreur de 0,4.

| Parties | Réseau seul | MCTS + réseau, 30 itérations | Erreur de valeur |
|---|---|---|---|
| 0 | 32 à 43 % | | 0,55 à 0,99 |
| 1 000 | 75 à 80 % | | 0,57 à 0,65 |
| 3 000 | 86 à 88 % | | 0,48 à 0,55 |
| 8 000 | **90 à 91 %** | **98 à 99 %** | 0,45 à 0,48 |

À titre de comparaison, MCTS sans réseau trouve 92 % des coups parfaits avec 30 itérations.

Parti de rien, sans professeur, le réseau approche le niveau atteint [en imitant la table](imitation.md). La valeur progresse aussi, mais reste le point faible : répondre toujours « match nul » donnerait 0,77. La section suivante explique pourquoi, et corrige ce défaut.

### Varier les départs

Dans les mesures ci-dessus, toutes les parties partent du plateau vide. En progressant, le réseau rejoue presque toujours les mêmes : en 3 000 parties, il ne voit qu'un tiers des positions possibles. Son erreur de valeur est de 0,14 sur les positions qu'il rencontre, pondérées par leur fréquence, mais de 0,57 sur celles qu'il a vues moins de trois fois.

[`TrainFrom`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Trainer.TrainFrom) demande un état de départ pour chaque partie. [`RandomOpenings`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#RandomOpenings) en fournit en jouant d'abord quelques coups au hasard :

```go
openings := selfplay.RandomOpenings(tictactoe.NewTicTacToe(), 7) // de 0 à 7 coups
err = trainer.TrainFrom(openings, 8000)
```

Mêmes réglages et mêmes graines que le tableau précédent :

| Parties | Réseau seul | MCTS + réseau, 30 itérations | Erreur de valeur |
|---|---|---|---|
| 1 000 | 92 à 94 % | 98 à 99 % | 0,42 à 0,45 |
| 3 000 | 96 à 97 % | plus de 99 % | 0,29 à 0,34 |
| 8 000 | **98,5 à 98,6 %** | **plus de 99 %** | **0,22 à 0,25** |

- **1 000 parties aux départs variés font au moins aussi bien que 8 000 parties depuis le plateau vide**, alors qu'elles sont plus courtes.
- **Le réseau n'a pas grandi.** Ce qui lui manquait, c'étaient des positions, pas des neurones.
- **Le nombre de coups dépend du problème.** Sept coups couvrent tout le morpion. Dans un grand jeu, des ouvertures aussi longues donneraient surtout des positions sans intérêt.

`TrainFrom` accepte toute fonction qui fournit un état : on peut aussi tirer au sort les paramètres d'un problème, comme le fait [le réseau qui apprend à négocier](negociation.md#un-réseau-qui-apprend-à-négocier).

Pour suivre l'apprentissage :

```bash
go run ./exp/imitation/cmd/autojeu               # 3 000 parties, départs variés
go run ./exp/imitation/cmd/autojeu -openings 0   # toujours du plateau vide
go run ./exp/imitation/cmd/autojeu -openings 0 -no-memory
```

## Résultats sur la négociation

La [négociation](negociation.md) a une solution exacte, donc on peut mesurer ce qui est appris. Première offre de A, toujours avec 1 000 itérations de recherche :

Les partages se lisent « part de A / part de B ». L'**équilibre** est la solution de deux négociateurs parfaits.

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
| Moins de hasard : toujours le meilleur coup, après 2 ou 4 coups | 7/24 ou 6/24 |
| Moins de hasard au fil de l'entraînement | 6/24 |
| Bascule vers le meilleur coup à un moment aléatoire | 8/24 |
| Idem, en n'apprenant les valeurs qu'après la bascule | 9/24 |
| Une recherche moins curieuse : [`cpuct`](../reference/glossaire.md#cpuct) à 0,7 au lieu de 1,5 | 11/24 |
| **Valeur d'un état = celle de son meilleur coup** | **18/24** |

Réduire le hasard, comme le fait la température d'AlphaZero, ne règle donc pas ce problème. Remplacer la moyenne par le meilleur coup est bien plus efficace.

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

Si les gains ne se résument pas à un gagnant, il faut passer à [`NewTable`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#NewTable) un évaluateur qui implémente [`TerminalEvaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#TerminalEvaluator), comme [`negotiation.Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/negotiation#Evaluator).
