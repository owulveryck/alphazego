# Entraîner sur votre problème par auto-jeu

Ce guide montre comment faire apprendre un problème que vous avez déjà décrit avec [`decision.State`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State). Si ce n'est pas fait, commencez par [Implémenter un nouveau jeu](implementer-un-jeu.md). Pour voir la méthode sur un exemple, suivez [le tutoriel](../tutorials/apprendre-seul.md).

## 1. Choisir entre une table et un réseau

| | Table ([`selfplay.Table`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Table)) | Réseau ([`selfplay.Net`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Net)) |
|---|---|---|
| Convient à | Quelques milliers de situations | Tout problème, même trop grand pour tout voir |
| Situation jamais vue | Ne sait rien | Fait une estimation |
| Ce qu'il faut écrire | Rien de plus que [`State`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State) | [`board.Tensorizable`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board#Tensorizable) et [`board.ActionRecorder`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board#ActionRecorder) |
| Pour débuter | **Oui** : si la table n'apprend pas, le problème est mal décrit | Ensuite |

## 2. Avec une table

```go
rng := rand.New(rand.NewSource(1))
table := selfplay.NewTable(selfplay.Uniform{})
trainer, err := selfplay.NewTrainer(table, selfplay.DefaultConfig(), rng)
if err != nil {
	log.Fatal(err)
}
if err := trainer.Train(start, 1500); err != nil { // 1 500 parties depuis start
	log.Fatal(err)
}
best := mcts.NewAlphaMCTS(table, 1.5).RunMCTS(start, 200)
```

[`Uniform`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Uniform) est l'évaluateur de départ : il ne sait rien. Si vos gains ne se résument pas à « gagné ou perdu », donnez-lui à la place un évaluateur qui note la fin (étape 4).

## 3. Avec un réseau

Décrivez d'abord la situation avec des nombres : voir [Brancher un réseau de neurones](integrer-reseau-neurones.md). Ensuite :

```go
network, err := neural.New(len(start.Features()), []int{64}, start.ActionSize(), 1, rng)
if err != nil {
	log.Fatal(err)
}
net := selfplay.NewNet(network)
learner, err := selfplay.NewMemory(net, selfplay.DefaultMemoryConfig(), rng)
if err != nil {
	log.Fatal(err)
}
trainer, err := selfplay.NewTrainer(learner, selfplay.DefaultConfig(), rng)
if err != nil {
	log.Fatal(err)
}
if err := trainer.TrainFrom(selfplay.RandomOpenings(start, 7), 3000); err != nil {
	log.Fatal(err)
}
```

Deux choix comptent beaucoup :

- **Entraîner le [`Memory`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Memory), pas le [`Net`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Net) directement.** Sans mémoire, le réseau n'apprend que de la dernière partie et oublie les autres.
- **Varier les départs avec [`TrainFrom`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Trainer.TrainFrom).** Au morpion, 1 000 parties aux départs variés font au moins aussi bien que 8 000 parties depuis le plateau vide ([mesure](../explanation/auto-jeu.md#varier-les-départs)).

[`RandomOpenings`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#RandomOpenings) joue de 0 à 7 coups au hasard avant chaque partie. Vous pouvez aussi écrire votre propre fonction, par exemple pour tirer au sort les réglages du problème :

```go
next := func(rng *rand.Rand) decision.State {
	return newProblem(rng.Float64()) // un problème différent à chaque partie
}
err = trainer.TrainFrom(next, 3000)
```

## 4. Donner les gains

Par défaut, le gagnant reçoit 1, les autres -1, et chacun 0 en cas de match nul. Pour une négociation ou un achat, écrivez un [`mcts.TerminalEvaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#TerminalEvaluator), comme dans [ce tutoriel](../tutorials/quel-prix-proposer.md#étape-4--ce-que-vaut-un-accord). Les gains doivent rester entre -1 et 1. Donnez-le ensuite :

- à la table : [`selfplay.NewTable(gains)`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#NewTable)
- au réseau : `net.Terminal = gains`

Si le gain de l'un n'est pas la perte de l'autre, il faut une valeur par acteur :

```go
network, err := neural.New(inputs, []int{64, 64}, actions, 2, rng) // 2 valeurs
net, err := selfplay.NewActorNet(network, PartyA, PartyB)
```

## 5. Suivre les progrès

Mesurez toutes les quelques centaines de parties, **contre une référence qui ne change pas** :

- la solution exacte, si elle est calculable, comme au morpion ;
- sinon, un adversaire fixe : un joueur au hasard, puis MCTS sans réseau.

Deux mesures sont trompeuses. Le réseau contre lui-même reste à égalité, même s'il progresse. Et la [perte](../reference/glossaire.md#perte) calculée par [`Network.Loss`](https://pkg.go.dev/github.com/owulveryck/alphazego/neural#Network.Loss) dit s'il imite bien la recherche, pas s'il joue bien.

Mesurez toujours le réseau **seul**, puis **avec la recherche**. Si seule la recherche joue bien, le réseau n'a presque rien appris.

## 6. Régler

Les réglages par défaut conviennent aux petits problèmes. À changer un par un :

| Réglage | Défaut | Quand le changer |
|---|---|---|
| [`Config.Iterations`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Config.Iterations), les essais avant chaque coup | 200 | Plus haut si la recherche joue mal : c'est elle qui enseigne |
| [`Config.Cpuct`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Config.Cpuct), la [curiosité](../reference/glossaire.md#cpuct) de la recherche | 1,5 | Plus bas si les gains sont faibles ou proches les uns des autres |
| [`Config.NoiseWeight`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Config.NoiseWeight), la part de [hasard ajouté](../reference/glossaire.md#bruit-de-dirichlet) | 0,25 | Plus haut si le programme rejoue toujours la même chose |
| [`Config.BestMoveBackup`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Config.BestMoveBackup), juger une situation sur son meilleur coup | non | Oui si les gains sont exacts et si plusieurs bons choix s'enchaînent ([pourquoi](../explanation/auto-jeu.md#loption-withbestmovebackup)) |
| [`MemoryConfig.Capacity`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#MemoryConfig.Capacity), les situations gardées pour réviser | 5 000 | Plus haut si le problème a beaucoup de situations |
| [`MemoryConfig.Steps`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#MemoryConfig.Steps), les corrections du réseau après chaque partie | 8 | Plus haut pour apprendre davantage de chaque partie, au prix du temps |
| [`Net.Rate`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Net.Rate), la longueur de chaque correction | 0,1 | Plus bas si les résultats montent et descendent sans se stabiliser |

## Si cela n'apprend pas

| Ce que l'on voit | Cause probable | À faire |
|---|---|---|
| [`Train`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Trainer.Train) retourne une erreur de gain | Une seule valeur, mais des gains qui ne s'opposent pas | [`NewActorNet`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#NewActorNet), une valeur par acteur |
| Le programme s'arrête avec un message sur les entrées | L'état, ou ses suites, n'ont pas ce que le réseau attend | Vérifier [`Features`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board#Tensorizable.Features), [`ActionSize`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board#Tensorizable.ActionSize) et [`LastAction`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board#ActionRecorder.LastAction) |
| La table apprend, pas le réseau | Les nombres de `Features` ne suffisent pas pour choisir | Ajouter ce qu'un humain regarderait |
| Bon au début de la partie, mauvais ailleurs | Toutes les parties se ressemblent | [`TrainFrom`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Trainer.TrainFrom) avec des départs variés |
| Ni l'une ni l'autre n'apprend | Un gagnant mal désigné, ou un mauvais [`PreviousActor`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.PreviousActor) | Tester [`State`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State) seul, puis avec [`mcts.NewMCTS()`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#NewMCTS) |

## Ensuite

[Enregistrer le réseau](enregistrer-un-reseau.md), pour ne pas refaire l'entraînement.
