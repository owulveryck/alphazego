# Négocier avec MCTS

Deux personnes doivent se partager une somme. Chacune veut la plus grosse part, mais si elles ne se mettent pas d'accord, elles perdent toutes les deux. C'est la différence avec le morpion, où l'un gagne ce que l'autre perd.

Le package [`decision/samples/negotiation`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/negotiation) décrit ce problème. On en connaît la solution exacte : on peut donc mesurer si le programme négocie bien. Les mots techniques sont expliqués en chemin, et rassemblés dans [Les mots du projet](../reference/glossaire.md#la-négociation).

> **Ce que ce modèle optimise** : la part que chacun obtient d'une somme connue, quand les deux jouent au mieux.
>
> **Ce qu'il ne faut pas lui demander** : comment parle un vrai vendeur, ni comment négocier un contrat à plusieurs clauses, par exemple un prix, un délai et une garantie. Les économistes appellent ce partage d'une somme le *bargaining*, ou marchandage.

## Le modèle

Deux parties, A et B, ont quelque chose à se partager : par exemple 1 000 €, par tranches de 100 €. C'est le modèle des **offres alternées** : chacun propose à son tour.

1. A propose un partage : « 8 tranches pour moi, 2 pour toi ». On l'écrit 8/2.
2. B accepte, et c'est fini. Ou il refuse, et propose à son tour : « plutôt 5/5 ».
3. Quand il ne reste plus d'offre, il n'y a pas d'accord. Chacun se rabat sur sa **BATNA**, ce qu'il fera si la négociation échoue. Par exemple, B a un autre client, qui lui rapporterait 150 €.

Quatre réglages décrivent la situation :

| Paramètre | Signification | Par exemple |
|---|---|---|
| [`Units`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/negotiation#Params.Units) | En combien de parts on divise la valeur | 10 : pour 1 000 €, on négocie de 100 € en 100 € |
| [`MaxRounds`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/negotiation#Params.MaxRounds) | Nombre maximal d'offres | 3 : A propose, puis B, puis A une dernière fois |
| [`Discount`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/negotiation#Params.Discount) | La patience : ce que vaut encore un accord après chaque refus | 0,9 : 8 parts valent 8 tout de suite, 7,2 après un refus, 6,5 après deux |
| [`BATNA`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/negotiation#Params.BATNA) | Le gain sans accord, qui ne diminue pas avec le temps | 0,15 : l'autre client rapporte 1,5 part. En accepter 1 seule serait une erreur |

Ce modèle vient de l'économie : [Ståhl en 1972, puis Rubinstein en 1982](#références).

## L'équilibre exact

Que feraient deux négociateurs parfaits ? La réponse s'appelle un **équilibre** : une façon de jouer où personne n'a intérêt à changer seul.

Mais un équilibre peut reposer sur un bluff. Par exemple, B prévient : « à moins de 500 €, je refuse ». Si A le croit, il propose 500 € chacun, et l'affaire est conclue.

A doit-il le croire ? Imaginons que l'on arrive à la toute dernière offre, et que A laisse 200 € à B. Après deux refus, ces 200 € n'en valent plus que 162. Que va faire B ?

| Choix de B | Ce qu'il gagne |
|---|---|
| Accepter | 162 € |
| Refuser, comme il l'avait annoncé | 150 €, avec son autre client |

B acceptera : tenir parole lui coûterait 12 €. Son annonce était un bluff. A sait faire ce calcul, donc il n'y croit pas.

Un équilibre **sans bluff** s'appelle un **équilibre parfait en sous-jeux**. Un sous-jeu, c'est ce qui reste de la négociation à partir d'une étape : par exemple, la dernière offre et sa réponse. « Parfait » veut dire qu'à chaque étape, chacun fait ce qui lui rapporte le plus à ce moment-là, quoi qu'il ait annoncé avant.

Cet équilibre se calcule exactement, parce que chacun voit tout et que l'on joue chacun son tour. On part de la fin : que se passerait-il à la dernière offre ? Sachant cela, à l'avant-dernière ? Et ainsi de suite jusqu'à la première. C'est l'**induction à rebours**. Voici le calcul pour 1 000 € et trois offres. Chacun a une patience de 0,9 et un autre client à 150 € :

| Offre | Qui propose | Que gagnerait l'autre à refuser ? | Partage A/B |
|---|---|---|---|
| 3, la dernière | A | B aurait 150 €, avec son autre client. Il accepte donc 200 €, qui en valent encore 162. Mais pas 100 €, qui n'en valent plus que 81 | 800/200 |
| 2 | B | A aurait 800 € à l'offre 3, qui n'en vaudraient plus que 648. Il accepte donc 800 € maintenant, qui en valent 720. Mais pas 700 €, qui n'en valent que 630 | 800/200 |
| 1 | A | B aurait 200 € à l'offre 2, qui n'en vaudraient plus que 180. Il accepte donc 200 € tout de suite | **800/200** |

L'accord est donc immédiat : 800 € pour A, 200 € pour B. A est avantagé parce que c'est lui qui ferait la dernière offre. C'est la fonction [`Equilibrium()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/negotiation#Negotiation.Equilibrium) qui fait ce calcul.

### Et si l'on pouvait négocier sans fin ?

Plus personne n'a la dernière offre, et seule la patience compte. La part de celui qui commence est donnée par la **[formule de Rubinstein](../reference/formules.md#partage-de-rubinstein)**, où `δ` est la patience de chacun :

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

Au morpion, la fin désigne un gagnant. Ici, elle donne un gain à chacun : par exemple, 800 € pour A et 200 € pour B. Il n'y a donc pas de gagnant à nommer, et [`Evaluate()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.Evaluate) répond [`Stalemate`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#Stalemate), « match nul ».

Cela suffit-il pour choisir une bonne offre ? Tout dépend de la façon dont le moteur note les fins :

- **[`NewMCTS`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#NewMCTS)** ne connaît que la réponse d'`Evaluate()` : 1 pour une victoire, 0,5 pour un match nul, 0 pour une défaite.
- **[`NewAlphaMCTS`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#NewAlphaMCTS)** peut demander la note à un évaluateur. Ici, c'est [`negotiation.Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/negotiation#Evaluator), qui donne les vrais gains grâce à l'interface [`TerminalEvaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#TerminalEvaluator).

Voici la note que reçoit A, sur les mêmes fins :

| Fin de la négociation | Avec `NewMCTS` | Avec `NewAlphaMCTS` |
|---|---|---|
| A obtient 800 € | 0,5 | 0,8 |
| A obtient 200 € | 0,5 | 0,2 |
| Pas d'accord, A se rabat sur son autre client | 0,5 | 0,15 |

À l'intérieur du moteur, les notes de `NewAlphaMCTS` vont de -1 à 1 : 0,8 y devient 0,6, et 0,2 devient -0,6. L'ordre reste le même.

Pour `NewMCTS`, gagner 800 € ou 200 €, c'est la même chose : un match nul. Aucune offre ne lui paraît meilleure qu'une autre, et il ne peut rien apprendre de ses essais.

On le voit en ne laissant qu'une seule offre à A, avec 10 000 essais pour choisir entre 11 partages, de 0/10 à 10/0. `NewMCTS` essaie chaque partage 909 ou 910 fois : il n'a aucune préférence. `NewAlphaMCTS` en consacre 9 759 au partage 7/3. **Pour négocier, il faut donc `NewAlphaMCTS`.**

Après un refus, la même partie agit deux fois de suite : elle refuse, puis propose. Le moteur l'accepte, car à chaque étape il demande qui vient d'agir, avec [`PreviousActor()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.PreviousActor).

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

Une table apprend une négociation précise. Si la patience de B change, elle ne sait plus rien. Le package [`exp/bargaining`](https://pkg.go.dev/github.com/owulveryck/alphazego/exp/bargaining) entraîne donc un réseau sur une **famille** de négociations : à chaque partie, le nombre d'offres (1 à 4), la patience (0,5 à 1) et la BATNA (0 à 0,4) de chacun sont tirés au hasard. Par exemple : deux offres, A pressé (0,6), B patient (0,95) avec une bonne solution de repli (0,3).

[`Features()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/negotiation#Negotiation.Features) décrit la situation en 16 nombres, du point de vue de celui qui doit jouer : faut-il répondre ou proposer, combien d'offres restent, et pour chaque partie sa patience, ce que vaut un accord maintenant ou au tour suivant, sa BATNA, et ce que lui rapporte l'offre en attente. Le réseau a 13 sorties pour les coups (garder 0 à 10 unités, accepter, refuser) et deux valeurs, une par partie.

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

- **Juger une situation sur son meilleur coup ([`BestMoveBackup`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Config.BestMoveBackup))**, et non sur la moyenne des essais. Par exemple, si trois offres rapportent 0,2, 0,3 et 0,8, la situation vaut 0,8, puisque l'on choisira la troisième. C'est décisif : avec la moyenne, MCTS + réseau reste à 45 à 48 % après 3 000 parties, contre 68 à 70 %.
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
