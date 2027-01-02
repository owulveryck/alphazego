# AlphaZeGo

[English documentation](https://owulveryck.github.io/alphazego/en/)

[![Go](https://github.com/owulveryck/alphazego/actions/workflows/go.yml/badge.svg)](https://github.com/owulveryck/alphazego/actions/workflows/go.yml)
[![Go Référence](https://pkg.go.dev/badge/github.com/owulveryck/alphazego.svg)](https://pkg.go.dev/github.com/owulveryck/alphazego)

Implémentation d'AlphaZero en Go, from scratch.

## En images

Un exemple de ce que fait le projet : quel prix proposer à un vendeur qui cache son minimum ? Un réseau apprend à répondre comme les vendeurs d'eBay, puis le programme s'entraîne contre lui.

[![Animation : un réseau apprend à imiter les vendeurs d'eBay, puis un programme s'entraîne contre lui et conseille trois offres pour un vélo affiché 1 000 $](docs/animation/prix-cache.gif)](docs/animation/README.md)

Il en existe une [version avec des boutons](https://owulveryck.github.io/alphazego/animation/prix-cache.html), pour avancer à son rythme.

## Principe

Le projet s'articule autour de quatre couches. Chacune ne connaît que celles du dessous :

```
4. Apprentissage   selfplay   fait jouer la recherche contre elle-même, et améliore l'évaluation
3. Recherche       mcts       explore les suites possibles et choisit un coup
2. Évaluation      Evaluator  dit quels coups essayer, et ce que vaut une situation
1. Problème        decision   décrit une situation et les coups possibles
```

Changer de problème ne touche pas à la recherche, et changer d'évaluation (table, réseau de neurones, LLM) non plus. AlphaZero est la boucle entre les couches 2, 3 et 4 : l'évaluation guide la recherche, la recherche joue mieux que l'évaluation seule, et ses parties servent d'exemples pour améliorer l'évaluation.

Chaque couche est définie par de petites interfaces. Seules [`State`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State) et, pour guider la recherche, [`Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#Evaluator) sont nécessaires ; les autres ajoutent une capacité :

| Interface | Ce qu'elle apporte | Implémentée par |
|---|---|---|
| [`decision.State`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State) | Le problème : qui décide, quels coups, est-ce fini | tous les problèmes |
| [`decision.ChanceState`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#ChanceState) | Une suite tirée au sort, que personne ne choisit | [`haggling`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/haggling) |
| [`decision.RandomMover`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#RandomMover) | Des parties au hasard plus rapides | [`tictactoe`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board/samples/tictactoe), [`taquin`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board/samples/taquin) |
| [`board.ActionRecorder`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board#ActionRecorder), [`board.Tensorizable`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board#Tensorizable) | Des coups et des situations en nombres, pour un réseau | `tictactoe`, `taquin`, [`negotiation`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/negotiation) |
| [`mcts.Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#Evaluator) | Quels coups essayer (policy), et ce que vaut une situation (value) | [`selfplay.Table`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Table), [`selfplay.Net`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Net), [`reasoning.Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/reasoning#Evaluator) |
| [`mcts.TerminalEvaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#TerminalEvaluator) | Le gain de chacun à la fin, quand il n'y a pas un simple gagnant | [`negotiation.Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/negotiation#Evaluator), [`haggling.Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/haggling#Evaluator), `reasoning.Evaluator` |
| [`selfplay.Learner`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Learner) | Un `Evaluator` qui apprend de ses parties | `selfplay.Table`, `selfplay.Net`, [`selfplay.Memory`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Memory) |

## Les couches

### 1. Le problème (`decision`)

[`State`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State) décrit tout problème de décision séquentiel à un ou plusieurs acteurs : jeux, négociations, planification, diagnostic, etc.

```go
type State interface {
    CurrentActor() ActorID
    PreviousActor() ActorID
    Evaluate() ActorID
    PossibleMoves() []State
    ID() string
}
```

La façon de représenter **l'autre** est un choix de modélisation :

- **Un adversaire qui réfléchit** est un acteur de plus. La recherche suppose qu'il choisit son meilleur coup : c'est le morpion, ou [`negotiation`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/negotiation).
- **Une personne qui a des habitudes** n'est pas un adversaire parfait. Ses réponses sont tirées au sort, avec des probabilités ([`ChanceState`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#ChanceState)) : c'est le vendeur de [`haggling`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/haggling).
- **Personne** : il n'y a qu'un seul acteur. C'est le [`taquin`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board/samples/taquin), ou [`reasoning`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/reasoning).

Le package [`board`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board) ajoute ce qu'il faut pour les jeux de plateau : [`Boarder`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board#Boarder) (= `State` + [`ActionRecorder`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board#ActionRecorder)), et [`Tensorizable`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board#Tensorizable) pour la conversion en tenseur.

### 2. L'évaluation (`mcts.Evaluator`)

L'[`Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#Evaluator) est le point d'entrée de la connaissance du domaine. Ce peut être un réseau de neurones, une table, une heuristique, un modèle de langage, ou toute autre source.

Le package [`neural`](https://pkg.go.dev/github.com/owulveryck/alphazego/neural) fournit un petit réseau à deux têtes (policy et value) en Go pur, avec sa rétropropagation. Il s'enregistre en JSON, pour être relu ou reprendre son apprentissage. Il ne connaît ni les jeux ni la recherche : [`selfplay.NewNet`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#NewNet) le relie à MCTS pour les jeux à somme nulle, et [`selfplay.NewActorNet`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#NewActorNet) pour les autres, avec une valeur par acteur.

### 3. La recherche (`mcts`)

Le moteur [MCTS](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts) travaille uniquement avec `decision.State`. Il ne connaît ni les règles du jeu, ni le domaine. Deux modes :

- **MCTS pur** ([`NewMCTS`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#NewMCTS)) : sans évaluation, par parties au hasard et UCB1
- **AlphaZero** ([`NewAlphaMCTS`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#NewAlphaMCTS)) : guidé par un `Evaluator`, avec PUCT

### 4. L'apprentissage (`selfplay`)

Le [`Trainer`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Trainer) fait jouer MCTS contre lui-même, puis transmet ses parties à un [`Learner`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Learner) : une table, utilisable avec tout `decision.State`, ou un réseau, pour les états convertibles en tenseur. [`Memory`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Memory) mélange les parties récentes, et [`RandomOpenings`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#RandomOpenings) varie les positions de départ.

Au morpion, après 8 000 parties sans professeur, le réseau trouve seul plus de 98 % des coups parfaits, et plus de 99 % avec 30 itérations de MCTS.

## Les problèmes étudiés

### Morpion (`decision/board/samples/tictactoe`)

Le [morpion](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board/samples/tictactoe) est l'implémentation de référence. Il sert à valider le moteur MCTS sur un jeu simple avant d'attaquer des domaines plus complexes.

### Taquin (`decision/board/samples/taquin`)

Un puzzle à glissement : un seul acteur, sans adversaire. Il montre que le moteur ne suppose pas deux joueurs.

### Négociation (`decision/samples/negotiation`)

Un marchandage à offres alternées entre deux parties, avec coût du temps et solution de repli (BATNA). Ce problème n'est pas un jeu de plateau, et un échec peut faire perdre les deux parties. L'équilibre exact y est calculable, ce qui permet de mesurer l'écart avec MCTS. Par auto-jeu, un réseau apprend à négocier des situations jamais vues : 75 % de premières offres optimales avec 200 itérations de MCTS, contre 46 % sans réseau.

### Achat face à un vendeur inconnu (`decision/samples/haggling`)

« Prix affiché : 1 000 €. Que dois-je proposer ? » Le programme conseille une offre, écoute la réponse du vendeur, puis recalcule la suivante. Le vendeur a un prix minimum secret, peut être influencé par une première offre basse (l'ancrage), et peut se vexer. Ses réponses sont tirées au sort ([`decision.ChanceState`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#ChanceState)). Ce vendeur est simulé : la meilleure stratégie est donc calculable, et MCTS la retrouve.

Avec l'option `-past`, le programme devine les habitudes d'un vendeur d'après ses négociations passées. Sur des vendeurs virtuels, une centaine suffit pour obtenir 97 % du gain possible, à condition de noter aussi les échecs.

Ce vendeur est-il réaliste ? [`exp/ebay`](https://pkg.go.dev/github.com/owulveryck/alphazego/exp/ebay) le compare à 28 millions de vraies négociations eBay : il discute trop, et l'ancrage n'y apparaît pas à objet égal. Entre des exemplaires identiques, une première offre de 60 à 80 % du prix affiché rapporte presque autant, mais 80 % est bien plus souvent accepté.

Un réseau peut-il le remplacer ? [`exp/realseller`](https://pkg.go.dev/github.com/owulveryck/alphazego/exp/realseller) apprend à répondre comme les vrais vendeurs, puis cherche la meilleure offre face à lui. Sur des vendeurs jamais vus, il prédit mieux qu'un tableau de moyennes et que la [formule du vendeur simulé](docs/explanation/vendeur-inconnu.md#la-formule-du-vendeur-pas-à-pas), même réajustée. Rien ne montre encore que ses conseils battent une règle simple comme « toujours 65 % ».

Dans la [formule du vendeur simulé](docs/explanation/vendeur-inconnu.md#la-formule-du-vendeur-pas-à-pas), trois niveaux sont séparés : le **prix minimum** de l'objet, deviné pendant la discussion ; les **habitudes** du vendeur ([`Habits`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/haggling#Habits)), devinées d'après son passé ([`Profile`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/haggling#Profile)) ; et la **formule** qui en tire ses réponses, qui est une hypothèse.

### Raisonnement (`decision/reasoning`)

Les coups sont des étapes de raisonnement proposées par un modèle de langage ([`Generator`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/reasoning#Generator)), et un autre les note ([`Judge`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/reasoning#Judge)). Expérimental. Les fournisseurs (Vertex AI, Ollama) sont dans des modules séparés, sous `exp/benchmark`.

## Utilisation

```go
// MCTS pur : aucune connaissance, seulement les règles
best := mcts.NewMCTS().RunMCTS(state, 1000)

// Style AlphaZero : un réseau apprend seul, puis guide la recherche
network, err := neural.New(27, []int{64}, 9, 1, rng) // entrées, couches cachées, coups, valeurs
learner := selfplay.NewNet(network)
trainer, err := selfplay.NewTrainer(learner, selfplay.DefaultConfig(), rng)
err = trainer.TrainFrom(selfplay.RandomOpenings(state, 7), 8000)
best = mcts.NewAlphaMCTS(learner, 1.5).RunMCTS(state, 800)
```

```bash
go run ./decision/board/samples/tictactoe/cmd  # jouer au morpion contre l'IA
go run ./decision/board/samples/taquin/cmd     # l'IA résout un taquin
go run ./decision/samples/negotiation/cmd      # deux IA négocient un partage
go run ./decision/samples/haggling/cmd         # quel prix proposer à un vendeur ?
go run ./exp/imitation/cmd/autojeu             # un réseau apprend le morpion seul
go run ./exp/bargaining/cmd                    # un réseau apprend à négocier seul
go run ./exp/sellers/cmd                       # deviner les habitudes d'un vendeur
go run ./exp/ebay/cmd -data ~/ebay             # réactions de vrais vendeurs (données à télécharger)
go run ./exp/ebay/cmd -invented                # les mêmes mesures sur des négociations inventées
go run ./exp/realseller/cmd/train -data ~/ebay # un réseau apprend à répondre comme eux
go run ./exp/realseller/cmd/advise -price 100  # quelle offre faire face à ce vendeur appris ?
```

## Structure

```
decision/                          Problème de décision générique (State, ActorID, ChanceState)
├── board/                         Abstractions plateau (Boarder, ActionRecorder, Tensorizable)
│   └── samples/
│       ├── tictactoe/             Morpion (implémentation de référence)
│       └── taquin/                Puzzle à un seul acteur
├── samples/
│   ├── negotiation/               Marchandage à offres alternées, à information parfaite
│   └── haggling/                  Achat face à un vendeur au prix minimum secret
└── reasoning/                     Raisonnement par étapes avec un LLM (Generator, Judge)
mcts/                              Moteur MCTS (UCB1, PUCT, hasard, Evaluator)
neural/                            Réseau policy/value en Go pur
selfplay/                          Apprentissage par auto-jeu (Learner, Table, Net, Memory, Trainer)
exp/                               Expériences
├── imitation/                     Le réseau imite la table au morpion, puis apprend seul
├── bargaining/                    Un réseau apprend à négocier par auto-jeu
├── sellers/                       Deviner les habitudes d'un vendeur d'après son passé
├── ebay/                          Mesurer les réactions de vrais vendeurs, sur 28 millions de négociations
│   └── traps/                     Des négociations inventées, pour vérifier les mesures
├── realseller/                    Un réseau répond comme un vrai vendeur, et l'acheteur cherche sa meilleure offre
├── benchmark/                     Raisonnement par LLM : problèmes, Vertex AI et Ollama (modules séparés)
└── wardley/                       Exploration de cartes Wardley avec un LLM (module séparé)
livre/                             Les programmes du livre, un dossier par chapitre
├── chapitre01/                    Décrire une décision, et dessiner son arbre
├── chapitre02/                    Partir de la fin : le coup parfait, et la taille des jeux
├── chapitre03/                    Dix restaurants : exploration, exploitation et UCB1
├── chapitre04/                    Une maison, des récompenses, un adversaire : MCTS geste par geste
├── chapitre05/                    Les règles du morpion, vérifiées en comptant toutes les parties
├── chapitre06/                    Un moteur MCTS écrit pour le morpion : jouer contre lui
├── chapitre07/                    Un arbitre note le moteur, et deux versions fausses
├── chapitre08/                    Le moteur et le morpion, dans deux packages qui s'ignorent
├── chapitre09/                    Un moteur qui demande qui vient d'agir, au lieu de le deviner
├── chapitre10/                    Le même moteur, seul face à un taquin, et le moment où il se perd
├── chapitre11/                    Partager 1 000 € : le moteur échoue, car il ne sait pas ce que vaut un accord
├── chapitre12/                    Le moteur demande un avis à un évaluateur, au lieu de finir au hasard
├── chapitre13/                    Le moteur écoute un instinct pour choisir où chercher (PUCT), puis vérifie
├── chapitre14/                    Le programme joue contre lui-même, et remplit un cahier de ce qu'il apprend
├── chapitre15/                    Un neurone estime des vélos, puis un réseau de neurones remplace le cahier
├── chapitre16/                    Le réseau apprend le cahier, puis le dépasse sur des plateaux nouveaux
└── chapitre17/                    Le réseau apprend seul, en jouant contre lui-même : AlphaZero, en petit
```

## Documentation

**[Lire la documentation sur le web](https://owulveryck.github.io/alphazego/)**, ou [en anglais](https://owulveryck.github.io/alphazego/en/). GitHub reconstruit ce site à chaque fusion sur `main`, à partir du dossier `docs/`.

**[Lire le livre](docs/livre/README.md)**, « Décider : du joueur au négociateur » : le même chemin, raconté depuis le début. Il est en cours d'écriture, et dix-sept chapitres et la conclusion sont à lire.

Pour commencer :

- [Le morpion pas à pas](docs/tutorials/morpion-pas-a-pas.md) -- écrire les règles, puis jouer contre l'IA
- [Un réseau apprend le morpion seul](docs/tutorials/apprendre-seul.md) -- de 740 défaites sur 1 000 à aucune, en quelques secondes
- [Quel prix proposer ?](docs/tutorials/quel-prix-proposer.md) -- conseiller un acheteur face à un vendeur qui a des habitudes
- [Les mots du projet](docs/reference/glossaire.md) -- MCTS, cpuct, BATNA, gradient : chaque mot technique avec un exemple

Pour comprendre, par thème et dans l'ordre de lecture :

**MCTS**

1. [L'algorithme MCTS](docs/explanation/mcts.md) -- explorer des suites de coups, et revenir vers celles qui réussissent
2. [Framework générique](docs/explanation/framework-generique.md) -- pourquoi State est plus qu'un jeu

**AlphaZero**

1. [De MCTS à AlphaZero](docs/explanation/de-mcts-a-alphazero.md) -- ce qu'un réseau change dans la recherche
2. [L'auto-jeu](docs/explanation/auto-jeu.md) -- comment AlphaZero apprend de ses propres parties
3. [Un réseau et ses gradients](docs/explanation/reseau-et-gradients.md) -- comment le réseau apprend, et comment le vérifier
4. [Du par cœur à la généralisation](docs/explanation/imitation.md) -- le réseau face à des positions jamais vues

**Négociation**

1. [Négocier avec MCTS](docs/explanation/negociation.md) -- offres alternées et comparaison à l'équilibre exact
2. [Acheter à un vendeur dont on ignore le secret](docs/explanation/vendeur-inconnu.md) -- quelle offre faire, puis la suivante
3. [Deviner les habitudes d'un vendeur](docs/explanation/habitudes-vendeur.md) -- ce que ses négociations passées apprennent
4. [Ce que font les vrais vendeurs](docs/explanation/vraies-negociations.md) -- 28 millions de négociations eBay
5. [Un réseau qui répond comme un vrai vendeur](docs/explanation/vendeur-appris.md) -- ce qu'il apprend, et comment il peut tromper l'acheteur
6. [L'animation « Le prix caché »](docs/animation/README.md) -- l'achat d'un vélo, du premier essai à la dernière offre
7. [Bilan : ce que l'on a montré](docs/explanation/bilan.md) -- ce qui est prouvé, ce qui ne l'est pas, et comment le programme apprend

**Raisonnement**

1. [MCTS + IA générative](docs/explanation/mcts-genai.md) -- aider un petit modèle de langage à raisonner (expérimental)

Pour faire :

- [Implémenter un jeu](docs/how-to/implementer-un-jeu.md) -- décrire son propre problème
- [Modéliser le hasard](docs/how-to/modeliser-le-hasard.md) -- un dé, ou une personne aux réponses incertaines
- [Brancher un réseau de neurones](docs/how-to/integrer-reseau-neurones.md), [l'entraîner](docs/how-to/entrainer-un-reseau.md), [l'enregistrer](docs/how-to/enregistrer-un-reseau.md)
- [Implémenter un Evaluator](docs/how-to/implementer-evaluator.md) -- guider la recherche avec ce que l'on sait
- [Préparer un achat](docs/how-to/preparer-un-achat.md) -- demander conseil au programme, et savoir jusqu'où le croire
- [Apprendre de votre historique](docs/how-to/apprendre-de-votre-historique.md) -- appliquer la méthode à vos devis et à vos achats passés
- [Référence des interfaces](docs/reference/interfaces-evaluator.md) -- contrats et spécifications

## Licence

Le code, programmes du livre compris, est sous licence [MIT](LICENSE). Le texte et les figures du livre (`docs/livre` et `docs/en/livre`) sont sous licence [Creative Commons BY-SA 4.0](docs/livre/LICENSE).
