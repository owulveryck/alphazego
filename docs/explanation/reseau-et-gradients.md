# Un réseau et ses gradients

La [table de l'auto-jeu](auto-jeu.md) ne sait rien d'une position jamais rencontrée. Un réseau de neurones remplace cette mémoire par un calcul : deux positions voisines donnent des réponses voisines. Le package [`neural`](https://pkg.go.dev/github.com/owulveryck/alphazego/neural) en propose un, assez petit pour être lu en entier.

Un réseau est une grande formule avec beaucoup de nombres réglables, les **poids** : 2 442 pour le morpion. Au départ, ils sont tirés au hasard, et les réponses ne valent rien. **Apprendre, c'est ajuster ces nombres**, un peu à chaque exemple, pour que les réponses s'améliorent.

## L'architecture

```
27 entrées ──> couche cachée (ReLU) ──┬──> policy : 9 logits, softmax
                                      └──> value  : 1 nombre, tanh
```

- **Entrées** : les 27 nombres de [`TicTacToe.Features()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board/samples/tictactoe#TicTacToe.Features).
- **Couche cachée** : chaque neurone fait une somme pondérée des entrées, puis `ReLU` remplace les résultats négatifs par 0.
- **Policy**, quel coup jouer : `softmax` transforme les scores, appelés *logits*, en probabilités. Par exemple, les scores 2, 1 et 0 deviennent 67 %, 24 % et 9 %. Les coups illégaux sont exclus avant ce calcul.
- **Value**, qui va gagner : `tanh` ramène le résultat entre -1 et 1, du point de vue de celui qui doit jouer. Au morpion, un nombre suffit : ce que l'un gagne, l'autre le perd.

Ces deux sorties s'appellent les **têtes** du réseau. Elles partagent la couche cachée. Repérer une menace sert à la fois à choisir un coup et à prédire le résultat.

## Une ou plusieurs couches

[`neural.New`](https://pkg.go.dev/github.com/owulveryck/alphazego/neural#New) reçoit la taille de chaque couche cachée :

```go
neural.New(27, []int{64}, 9, 1, rng)      // une couche : le morpion
neural.New(16, []int{64, 64}, 13, 2, rng) // deux couches : la négociation
```

La première couche repère des motifs simples, la suivante les combine. Au morpion, une seule suffit : avec la solution exacte pour modèle, une deuxième n'améliore presque pas les réponses sur des positions cachées. En négociation, la bonne offre dépend de la patience, de la solution de repli et du nombre d'offres restantes **à la fois**, et la deuxième couche aide : beaucoup avec la solution exacte pour modèle, un peu par auto-jeu. Voir [Un réseau qui apprend à négocier](negociation.md#un-réseau-qui-apprend-à-négocier).

## Apprendre : descendre la pente

La **perte** est la note d'erreur du réseau sur un exemple : 0 serait parfait. Elle additionne l'erreur sur le résultat, l'erreur sur le choix du coup, et une petite pénalité sur les grands poids ([chaque terme, avec un exemple](../reference/formules.md#loss-function-dentrainement)) :

```
(z - v)²  -  Σ π·log(p)  +  c·‖θ‖²
```

Le **gradient** indique, pour chaque poids, dans quel sens la perte augmente. Un pas d'apprentissage déplace tous les poids dans le sens opposé. C'est comme descendre une colline dans le brouillard : on ne voit pas la vallée, mais on sent la pente sous ses pieds, et on fait un petit pas vers le bas. C'est ce que fait [`Network.Train`](https://pkg.go.dev/github.com/owulveryck/alphazego/neural#Network.Train).

## La rétropropagation

Quand le réseau se trompe, quels poids en sont responsables ? La **rétropropagation** répond en remontant des sorties vers les entrées : chaque étage transmet à celui d'avant sa part de l'erreur. Par exemple, si le réseau donnait 80 % à un coup qui en méritait 30, l'erreur est de 50 points, et chaque neurone en reçoit une part selon son poids dans la décision (`backward` dans `neural/train.go`) :

| Étape | Dérivée de la perte | Lecture |
|---|---|---|
| Logits de la policy | `p - π` | Trop confiant : baisser. Pas assez : monter. |
| Entrée de `tanh` | `2(v - z)(1 - v²)` | L'erreur, amortie quand `v` approche de ±1 |
| Neurone de la dernière couche cachée | somme des erreurs des deux têtes, pondérées | Sa part de responsabilité |
| Neurone d'une couche précédente | somme des erreurs de la couche suivante, pondérées | Idem, une couche plus bas |
| Entrée de `ReLU` | la même si le neurone est actif, sinon 0 | Un neurone éteint n'apprend pas |

## Une valeur par acteur

Au morpion, ce que l'un gagne, l'autre le perd : c'est un jeu **à somme nulle**. Beaucoup de problèmes ne le sont pas. Dans une négociation, un échec peut coûter aux deux parties, et un accord profiter aux deux. Une seule valeur ne peut pas le dire.

Le réseau peut donc prédire plusieurs valeurs, et [`selfplay.NewActorNet`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#NewActorNet) les attribue aux acteurs :

```go
network, err := neural.New(inputs, []int{64}, actions, 2, rng) // 2 valeurs
// gérer err
net, err := selfplay.NewActorNet(network, 1, 2)         // acteurs, dans l'ordre du jeu
```

- **L'acteur courant vient toujours en premier.** Le réseau voit chaque situation du point de vue de celui qui doit jouer, et n'a pas à l'apprendre deux fois.
- **La liste des acteurs est explicite.** Après un refus, la même partie fait une contre-offre : elle joue deux fois de suite, et « l'acteur précédent » n'est pas l'adversaire.
- **La perte fait la moyenne des erreurs de valeur.** La policy garde ainsi le même poids quel que soit le nombre d'acteurs.

Quand la partie ne désigne pas de gagnant, [`Net.Terminal`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Net.Terminal) donne les gains de fin de partie, par exemple [`negotiation.Evaluator{}`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/negotiation#Evaluator).

Un réseau à une valeur ([`NewNet`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#NewNet)) refuse d'apprendre si les gains ne sont pas opposés ou si un acteur joue deux fois de suite. Sans ce contrôle, il apprendrait des gains faux sans que rien ne le signale.

Les tests vérifient l'apprentissage sur un petit jeu où une entreprise décide d'entrer ou non sur un marché. Par auto-jeu, le réseau trouve l'équilibre (entrer, puis partager le marché) et prédit un gain positif pour les deux acteurs.

## Vérifier les gradients

Une erreur ici est sournoise : le programme fonctionne, la perte baisse souvent, mais le réseau apprend mal. On soupçonne alors le MCTS, les réglages ou les données.

On revient donc à la définition d'une dérivée. On bouge un seul paramètre d'une petite quantité `h` et on regarde la perte :

```
dérivée ≈ (L(θ + h) - L(θ - h)) / 2h
```

C'est trop lent pour apprendre, car il faut deux évaluations par paramètre. Mais c'est indépendant de la rétropropagation, donc c'est un bon contrôle. `TestGradient` compare ainsi **chaque** paramètre, à 10⁻⁷ près, y compris sur de vraies positions de morpion.

Le contrôle a lui-même été contrôlé : huit erreurs classiques introduites volontairement (signe inversé, facteur 2 oublié, dérivée de `tanh` ou de `ReLU` absente, tête ignorée, etc.) ont toutes été détectées.

## Enregistrer un réseau

Un entraînement peut durer des heures. [`Network`](https://pkg.go.dev/github.com/owulveryck/alphazego/neural#Network) s'enregistre donc avec `encoding/json` :

```go
data, err := json.Marshal(network)      // enregistrer
err = json.Unmarshal(data, &network)    // relire
```

- **Le réseau relu est identique**, au dernier chiffre près. Il peut servir tout de suite, ou continuer à apprendre : l'apprentissage n'a pas d'autre mémoire que les poids.
- **Les poids ne suffisent pas.** Ils ne disent pas ce que signifie chaque entrée. On enregistre donc le réseau dans une structure plus grande, avec le nom des entrées, les réglages et la graine aléatoire.
- **Un fichier abîmé est refusé** : poids manquants, dimensions incohérentes, ou version différente. De même, un réseau dont les poids ont divergé ne s'enregistre pas.

## Ce qui reste à faire

Le réseau sait imiter la table et généralise à des positions jamais vues : voir [Du par cœur à la généralisation](imitation.md). Il apprend aussi seul, par [auto-jeu](auto-jeu.md).
