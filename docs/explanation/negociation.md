# Négocier avec MCTS

Le package `decision/samples/negotiation` modélise un marchandage entre deux parties. Il sert à étudier un problème où les intérêts sont en partie communs : contrairement au morpion, un échec peut faire perdre les deux parties.

## Le modèle

C'est le modèle des **offres alternées** (Ståhl 1972, Rubinstein 1982) :

1. A propose un partage de la valeur.
2. B accepte, et la négociation se termine, ou refuse et fait une contre-offre.
3. À l'échéance, sans accord, chacun se rabat sur sa **BATNA**, sa meilleure solution de repli.

| Paramètre | Signification |
|---|---|
| `Units` | Nombre d'unités à partager, donc finesse des offres |
| `MaxRounds` | Nombre maximal d'offres |
| `Discount` | Patience de chaque partie : à 0,9, un accord perd 10 % de sa valeur à chaque refus |
| `BATNA` | Gain sans accord, perçu à l'échéance et non actualisé |

## L'équilibre exact

L'information est parfaite et les coups sont séquentiels. L'**équilibre parfait en sous-jeux** se calcule donc par induction à rebours, en partant de la dernière offre. C'est ce que fait `Equilibrium()`.

Avec 10 unités, trois offres, une actualisation de 0,9 et des BATNA de 0,15 :

- **Tour 3** : B accepte toute offre supérieure à sa BATNA. A garde 8 unités.
- **Tour 2** : A peut attendre le tour 3, B doit donc lui laisser 8 unités.
- **Tour 1** : B n'obtiendrait que 2 unités au tour suivant. Il accepte 2 unités tout de suite.

L'accord est immédiat, à 8/2. La menace d'attendre suffit : elle n'est jamais mise à exécution. Celui qui fait la dernière offre est avantagé.

À horizon infini et avec des offres continues, la part de A tend vers la formule de Rubinstein, `(1-δB) / (1-δA·δB)`. Les tests vérifient cette limite.

## Relier la négociation au moteur

`Evaluate()` désigne un gagnant, ce qui n'a pas de sens ici. L'état terminal retourne donc `Stalemate`, et `negotiation.Evaluator` fournit les gains de chaque partie avec `TerminalEvaluator`. Il faut utiliser `NewAlphaMCTS` : pour `NewMCTS`, toutes les issues se vaudraient.

Après un refus, la même partie agit deux fois de suite : elle refuse, puis propose. Le moteur l'accepte, car il crédite chaque nœud selon `PreviousActor()`.

## Ce que trouve MCTS

Première offre de A, avec les paramètres ci-dessus et `cpuct = 1.5` :

| Offres possibles | Équilibre | 10 000 itérations | 100 000 | 1 000 000 | 10 000 000 |
|---|---|---|---|---|---|
| 1 | 8/2 | 7/3 | 7/3 | 8/2 | 8/2 |
| 2 | 2/8 | 4/6 | 4/6 | 3/7 | 3/7 |
| 3 | 8/2 | 5/5 | 5/5 | 6/4 | 6/4 |
| 5 | 7/3 | 6/4 | 5/5 | 5/5 | 5/5 |

MCTS se rapproche de l'équilibre, mais très lentement. Ses partages proches de 50/50 ne traduisent pas un sens de l'équité : c'est un défaut d'exploration.

Une offre ambitieuse n'est rentable que si B l'accepte. Or, dans l'arbre, B commence par essayer aussi le refus, ce qui fait baisser la valeur moyenne de l'offre. PUCT la visite alors de moins en moins, et la réponse de B y reste mal estimée. L'effet se cumule à chaque tour.

## Pourquoi un réseau aiderait

Pour savoir ce qui manque au moteur, on peut lui donner un évaluateur qui connaît l'équilibre. Première offre de A, avec 10 000 itérations :

| Offres possibles | Équilibre | Neutre | Valeurs exactes | Priors seuls | Valeurs et priors |
|---|---|---|---|---|---|
| 1 | 8/2 | 7/3 | 7/3 | 8/2 | 8/2 |
| 2 | 2/8 | 4/6 | 4/6 | 3/7 | 3/7 |
| 3 | 8/2 | 5/5 | 5/5 | 7/3 | 7/3 |
| 5 | 7/3 | 6/4 | 6/4 | 6/4 | 7/3 |

Les priors placent ici la moitié de la probabilité sur le meilleur coup. Ils aident plus que les valeurs : la difficulté est surtout de savoir **quoi explorer**. C'est le rôle de la policy dans AlphaZero, voir [De MCTS à AlphaZero](de-mcts-a-alphazero.md).

Ces priors peuvent être appris sans connaître la solution : voir [L'auto-jeu](auto-jeu.md).

## Limites

- **Pas d'information privée.** Chaque partie connaît la BATNA et la patience de l'autre. Le bluff demande des ensembles d'information et un autre algorithme, comme CFR.
- **Un seul enjeu.** On partage une seule valeur : ce qu'une partie gagne, l'autre le perd, sauf en cas de retard ou d'échec. Une négociation à plusieurs enjeux (prix, délai, garantie) permettrait des échanges créateurs de valeur.
- **Des parties rationnelles.** Le modèle ignore l'équité, alors que de vraies personnes refusent souvent une offre de 20 %.

## Essayer

```bash
go run ./decision/samples/negotiation/cmd                      # MCTS contre MCTS
go run ./decision/samples/negotiation/cmd -discount-b 0.6      # B est pressé
go run ./decision/samples/negotiation/cmd -rounds 1 -iterations 1000000
go run ./decision/samples/negotiation/cmd -iterations 1000 -train 3000   # après auto-jeu
```
