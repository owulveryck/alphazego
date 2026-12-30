# Négocier avec MCTS

Deux personnes doivent se partager une somme. Chacune veut la plus grosse part, mais si elles ne se mettent pas d'accord, elles perdent toutes les deux. C'est la différence avec le morpion, où l'un gagne ce que l'autre perd.

Le package `decision/samples/negotiation` décrit ce problème. On en connaît la solution exacte : on peut donc mesurer si le programme négocie bien. Les mots techniques sont expliqués en chemin, et rassemblés dans [Les mots du projet](../reference/glossaire.md#la-négociation).

## Le modèle

Deux parties, A et B, ont quelque chose à se partager : par exemple 1 000 €, par tranches de 100 €. C'est le modèle des **offres alternées** : chacun propose à son tour.

1. A propose un partage : « 8 tranches pour moi, 2 pour toi ». On l'écrit 8/2.
2. B accepte, et c'est fini. Ou il refuse, et propose à son tour : « plutôt 5/5 ».
3. Quand il ne reste plus d'offre, il n'y a pas d'accord. Chacun se rabat sur sa **BATNA**, ce qu'il fera si la négociation échoue. Par exemple, B a un autre client, qui lui rapporterait 150 €.

Quatre réglages décrivent la situation :

| Paramètre | Signification | Par exemple |
|---|---|---|
| `Units` | En combien de parts on divise la valeur | 10 : pour 1 000 €, on négocie de 100 € en 100 € |
| `MaxRounds` | Nombre maximal d'offres | 3 : A propose, puis B, puis A une dernière fois |
| `Discount` | La patience : ce que vaut encore un accord après chaque refus | 0,9 : 8 parts valent 8 tout de suite, 7,2 après un refus, 6,5 après deux |
| `BATNA` | Le gain sans accord, qui ne diminue pas avec le temps | 0,15 : l'autre client rapporte 1,5 part. En accepter 1 seule serait une erreur |

Ce modèle vient de l'économie : [Ståhl en 1972, puis Rubinstein en 1982](#références).

## L'équilibre exact

Que feraient deux négociateurs parfaits ? La réponse s'appelle un **équilibre** : une façon de jouer où personne n'a intérêt à changer seul.

On demande ici un peu plus, un **équilibre parfait en sous-jeux** : cela doit rester vrai à chaque étape, même celles que l'on n'atteint jamais. Cela élimine les menaces en l'air. Par exemple, B annonce : « je refuse tout ce qui est sous 5 parts ». À la toute dernière offre, on lui en propose 2. Refuser lui laisserait 1,5, sa BATNA. Il accepterait donc : sa menace n'était pas crédible.

Cet équilibre se calcule exactement, parce que chacun voit tout et que l'on joue chacun son tour. Il suffit de partir de la fin : c'est l'**induction à rebours**. Voici le calcul avec les réglages du tableau, 10 parts, trois offres, une patience de 0,9 et une BATNA de 0,15 pour chacun :

| Offre | Qui propose | Ce que l'autre peut espérer s'il refuse | Partage A/B |
|---|---|---|---|
| 3, la dernière | A | B : sa BATNA, 1,5 part. Deux parts valent encore 1,6 après deux refus, donc il accepte | 8/2 |
| 2 | B | A : ses 8 parts de l'offre 3, qui vaudront 6,5. Il faut lui en laisser 8, car 7 n'en valent que 6,3 | 8/2 |
| 1 | A | B : ses 2 parts de l'offre 2, qui vaudront 1,8. Il préfère 2 parts tout de suite | **8/2** |

L'accord est donc immédiat, à 8/2. La menace d'attendre suffit : elle n'est jamais mise à exécution. Celui qui fera la dernière offre est avantagé. C'est la fonction `Equilibrium()` qui fait ce calcul.

### Et si l'on pouvait négocier sans fin ?

Plus personne n'a la dernière offre, et seule la patience compte. La part de celui qui commence est donnée par la **formule de Rubinstein**, où `δ` est la patience de chacun :

```
part de A = (1 - δB) / (1 - δA × δB)
```

| Patience de A | Patience de B | Part de A |
|---|---|---|
| 0,9 | 0,9 | 53 % |
| 0,9 | 0,6 : B est pressé | 87 % |
| 0,6 : A est pressé | 0,9 | 22 % |

**Celui qui peut attendre obtient plus.** Les tests vérifient que `Equilibrium()` retrouve cette formule avec 300 offres possibles. [D'où elle vient](../reference/formules.md#partage-de-rubinstein).

## Relier la négociation au moteur

Au morpion, la fin désigne un gagnant. Ici, elle donne un gain à chacun : par exemple, 0,8 pour A et 0,2 pour B. `Evaluate()` répond donc `Stalemate`, « personne n'a gagné », et `negotiation.Evaluator` donne les vrais gains, avec l'interface `TerminalEvaluator`. Il faut utiliser `NewAlphaMCTS` : pour `NewMCTS`, toutes les fins se vaudraient.

Après un refus, la même partie agit deux fois de suite : elle refuse, puis propose. Le moteur l'accepte, car à chaque étape il demande qui vient d'agir, avec `PreviousActor()`.

## Ce que trouve MCTS

[MCTS](mcts.md) ne connaît pas l'équilibre. Il essaie des suites d'offres et de réponses, et retient celles qui rapportent. Une **itération** est un de ces essais.

Voici sa première offre pour A, avec les réglages ci-dessus. Son réglage de curiosité, [`cpuct`](../reference/glossaire.md#cpuct), vaut 1,5 : c'est lui qui dose les essais entre les offres qui marchent déjà et celles que l'on connaît mal.

| Offres possibles | Équilibre | 10 000 itérations | 100 000 | 1 000 000 | 10 000 000 |
|---|---|---|---|---|---|
| 1 | 8/2 | 7/3 | 7/3 | 8/2 | 8/2 |
| 2 | 2/8 | 4/6 | 4/6 | 3/7 | 3/7 |
| 3 | 8/2 | 5/5 | 5/5 | 6/4 | 6/4 |
| 5 | 7/3 | 6/4 | 5/5 | 5/5 | 5/5 |

MCTS se rapproche de l'équilibre, mais très lentement. Ses partages proches de 50/50 ne traduisent pas un sens de l'équité : c'est un défaut d'exploration.

Une offre ambitieuse, comme 8/2, n'est rentable que si B l'accepte. Or, au début, la recherche essaie toutes les réponses de B, y compris le refus. La moyenne de cette offre baisse, et la recherche s'en détourne avant d'avoir compris que B accepterait. ([PUCT](../reference/glossaire.md#puct), la formule qui choisit le prochain essai, se fie à ces moyennes.) L'effet se cumule à chaque offre.

## Pourquoi un réseau aiderait

Un réseau peut donner deux sortes d'indices à la recherche :

- des **valeurs** : ce que vaut une situation. Par exemple, « ici, A peut espérer 0,65 » ;
- des **priors** : quelles offres essayer d'abord. Par exemple, « commence par 8/2 ».

Lequel aiderait le plus ? Pour le savoir, on triche : on donne à la recherche les bons indices, tirés de l'équilibre. Première offre de A, avec 10 000 itérations :

| Offres possibles | Équilibre | Sans indice | Valeurs exactes | Priors seuls | Valeurs et priors |
|---|---|---|---|---|---|
| 1 | 8/2 | 7/3 | 7/3 | 8/2 | 8/2 |
| 2 | 2/8 | 4/6 | 4/6 | 3/7 | 3/7 |
| 3 | 8/2 | 5/5 | 5/5 | 7/3 | 7/3 |
| 5 | 7/3 | 6/4 | 6/4 | 6/4 | 7/3 |

Les priors donnent ici 50 % de chances au meilleur coup. Ils aident plus que les valeurs : la difficulté est surtout de savoir **quoi essayer**. Dans AlphaZero, c'est le rôle de la policy, l'instinct du réseau : voir [De MCTS à AlphaZero](de-mcts-a-alphazero.md).

Ces priors peuvent être appris sans connaître la solution, en jouant contre soi-même : avec une table qui retient chaque situation d'une seule négociation (voir [L'auto-jeu](auto-jeu.md)), ou avec un réseau pour toutes.

## Un réseau qui apprend à négocier

Une table apprend une négociation précise. Si la patience de B change, elle ne sait plus rien. Le package `exp/bargaining` entraîne donc un réseau sur une **famille** de négociations : à chaque partie, le nombre d'offres (1 à 4), la patience (0,5 à 1) et la BATNA (0 à 0,4) de chacun sont tirés au hasard. Par exemple : deux offres, A pressé (0,6), B patient (0,95) avec une bonne solution de repli (0,3).

`Features()` décrit la situation en 16 nombres, du point de vue de celui qui doit jouer : faut-il répondre ou proposer, combien d'offres restent, et pour chaque partie sa patience, ce que vaut un accord maintenant ou au tour suivant, sa BATNA, et ce que lui rapporte l'offre en attente. Le réseau a 13 sorties pour les coups (garder 0 à 10 unités, accepter, refuser) et deux valeurs, une par partie.

L'équilibre exact ne sert qu'à noter le réseau, jamais à l'entraîner. Première offre dans 300 négociations **jamais vues**, avec 200 itérations de recherche et trois [graines](../reference/glossaire.md#graine), c'est-à-dire trois entraînements indépendants :

| | Offres identiques à l'équilibre | Perte moyenne |
|---|---|---|
| MCTS sans réseau | 46 % | 7,5 points |
| Une [couche](../reference/glossaire.md#couche-cachée) de 64 neurones, après 10 000 parties, seule | 54 à 60 % | 4,9 à 5,9 points |
| Une couche de 64 + MCTS | 72 à 74 % | 2,8 à 3,2 points |
| Deux couches de 64, après 10 000 parties, seules | 59 à 65 % | 4,3 à 4,5 points |
| **Deux couches de 64 + MCTS** | **75 à 76 %** | **2,3 à 2,6 points** |

La perte est ce que A gagne en moins à cause d'une mauvaise offre. Un point est 1 % de la valeur à partager : pour 1 000 €, 10 €. Avec deux couches et MCTS, une offre sur quatre est fausse, et coûte en moyenne 10 points, soit une part.

- **Le réseau généralise** : il se débrouille dans des négociations qu'il n'a jamais vues, sans avoir jamais reçu une solution.
- **La recherche reste utile.** Elle corrige une partie de ses erreurs, comme au morpion.
- **Il plafonne vers 5 000 à 7 500 parties.** Le même réseau à deux couches, entraîné sur les solutions exactes de 1 500 négociations, atteint environ 87 % avec MCTS. Il a donc la capacité de faire mieux : ce qui limite, ce sont les exemples produits par l'auto-jeu.

### Ce qui compte dans les réglages

Essais avec deux couches et deux graines, sur 200 ou 300 négociations de test :

- **Juger une situation sur son meilleur coup (`BestMoveBackup`)**, et non sur la moyenne des essais. Par exemple, si trois offres rapportent 0,2, 0,3 et 0,8, la situation vaut 0,8, puisque l'on choisira la troisième. C'est décisif : avec la moyenne, MCTS + réseau reste à 45 à 48 % après 3 000 parties, contre 68 à 70 %.
- **Des départs variés.** Avec jusqu'à 4 offres et réponses au hasard avant chaque partie, on passe de 72 % à 76 à 79 %. Sans elles, le réseau voit peu ce qui suit un refus, alors que c'est ce qui fixe la bonne offre.
- **Sans gain clair** : une première couche de 128 neurones, ou un [pas de gradient](../reference/glossaire.md#gradient) qui diminue, c'est-à-dire des corrections de plus en plus petites.

## Limites

- **Pas d'information privée.** Chaque partie connaît la BATNA et la patience de l'autre. Pour un secret d'un seul côté, face à quelqu'un qui a des habitudes, voir [Acheter à un vendeur dont on ignore le secret](vendeur-inconnu.md). Le bluff, comme au poker, demande un autre algorithme. Le plus connu, CFR (*Counterfactual Regret Minimization*), fait la liste de ce que chacun ignore, et corrige peu à peu les choix que l'on regrette après coup.
- **Un seul enjeu.** On partage une seule valeur : ce qu'une partie gagne, l'autre le perd, sauf en cas de retard ou d'échec. Une négociation à plusieurs enjeux (prix, délai, garantie) permettrait des échanges créateurs de valeur.
- **Des parties sans émotion.** Le modèle ignore l'équité. En vrai, beaucoup de gens refusent une offre de 20 %, quitte à ne rien avoir : c'est ce que montre le [jeu de l'ultimatum](https://fr.wikipedia.org/wiki/Jeu_de_l%27ultimatum).

## Essayer

```bash
go run ./decision/samples/negotiation/cmd                      # MCTS contre MCTS
go run ./decision/samples/negotiation/cmd -discount-b 0.6      # B est pressé
go run ./decision/samples/negotiation/cmd -rounds 1 -iterations 1000000
go run ./decision/samples/negotiation/cmd -iterations 1000 -train 3000   # après auto-jeu
go run ./exp/bargaining/cmd                                    # un réseau apprend à négocier (environ 1 min)
```

## Références

- Ingolf Ståhl, *Bargaining Theory*, Stockholm School of Economics, 1972 : les offres alternées, avec un nombre d'offres limité
- Ariel Rubinstein, [« Perfect Equilibrium in a Bargaining Model »](https://doi.org/10.2307/1912531), *Econometrica* 50, 1982 : la même chose, sans limite
- [Rubinstein bargaining model](https://en.wikipedia.org/wiki/Rubinstein_bargaining_model), sur Wikipédia, en anglais : une introduction plus courte
- Zinkevich et al., « Regret Minimization in Games with Incomplete Information », NIPS 2007 : l'algorithme CFR
