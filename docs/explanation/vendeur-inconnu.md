# Acheter à un vendeur dont on ignore le secret

« Prix affiché : 1 000 €. Que dois-je proposer ? » Le package [`decision/samples/haggling`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/haggling) répond à cette question, puis recommence après chaque réponse du vendeur.

```
→ Proposez 450 €.
  Le vendeur demande 850 €.
→ Proposez 500 €.
  Le vendeur demande 750 €.
→ Proposez 550 €.
```

Les mots techniques sont expliqués en chemin, et rassemblés dans [Les mots du projet](../reference/glossaire.md#la-négociation).

Le vendeur est **inventé**. Cette étape sert à vérifier la méthode, pas à donner de vrais conseils d'achat : voir [Limites](#limites).

> **Ce que ce modèle optimise** : l'économie moyenne de l'acheteur, face à un vendeur inventé dont on connaît la formule.
>
> **Ce qu'il ne faut pas lui demander** : le bon prix pour un vrai achat. [Les vrais vendeurs](vraies-negociations.md) ne suivent pas cette formule.

## Ce qui change par rapport à la négociation

Dans [Négocier avec MCTS](negociation.md), les deux parties savent tout et jouent parfaitement. Ici :

- le vendeur a un **secret**, le prix minimum qu'il accepterait ;
- ce n'est pas un adversaire parfait, il a des **habitudes** ;
- il peut se vexer et mettre fin à la discussion.

L'acheteur est donc le seul à décider. Les réponses du vendeur sont tirées au sort, avec des probabilités connues.

## Le vendeur simulé

Les prix sont donnés en part du prix affiché. Les exemples sont pour un objet affiché 1 000 €.

| Paramètre | Effet | Valeur par défaut | Par exemple |
|---|---|---|---|
| [`Floor`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/haggling#Habits.Floor) | Entre quelles limites se trouve le prix minimum secret. Toutes les valeurs ont la même chance | 60 à 95 % | Son minimum peut être 600 €, 800 € ou 950 € |
| [`Anchoring`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/haggling#Habits.Anchoring) | Une première offre basse fait baisser ce minimum : c'est l'**ancrage** | 0,3 | Minimum de 800 €, première offre de 400 € : il descend à 680 € |
| [`Concession`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/haggling#Habits.Concession) | Part du chemin vers son minimum que le vendeur fait à chaque réponse | 0,4 | De 1 000 € vers 680 €, il fait 40 % du chemin : 872 € |
| [`Impatience`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/haggling#Habits.Impatience) | Risque de rupture à chaque refus | 5 % | Une fois sur vingt, il se lasse et s'en va |
| [`Offense`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/haggling#Habits.Offense) | Risque supplémentaire si l'offre est très en dessous de son minimum | 0,5 | 400 € pour un minimum de 800 € : 25 % de risque en plus |
| [`Noise`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/haggling#Habits.Noise) | Flou de ses réponses : son prix varie un peu autour de la règle | 0 | À 0,2, il répond parfois 850 € ou 950 € au lieu de 900 € |

L'acheteur a droit à quatre offres.

### La formule du vendeur, pas à pas

La **formule du vendeur** est la règle qui donne sa réponse à chaque offre : quel prix il demande, et le risque qu'il s'en aille. Elle est inventée : sa forme vient du bon sens, pas d'une étude. [La voici en trois lignes](../reference/formules.md#formule-du-vendeur). Et la voici étape par étape (`answer()` dans `habits.go`), avec un prix affiché de 1 000 €, un minimum secret de 800 € et une première offre de 400 € :

1. **Ancrage.** Le vendeur parcourt 30 % du chemin entre son minimum et cette offre : `800 - 0,3 × (800 - 400)`. Son minimum descend à **680 €**. Seule la première offre a cet effet, et seulement si elle est sous son minimum.
2. **Concession.** Il baisse son prix de 40 % du chemin vers ce minimum : `1 000 - 0,4 × (1 000 - 680)`, soit 872 €, arrondi au pas supérieur : **900 €**. À la dernière offre, il va directement à son minimum.
3. **Flou.** Avec `Noise` à 0,2, le prix qu'il a en tête peut s'écarter de 900 € : un pas à côté est 5 fois moins probable, deux pas 25 fois moins. À 0, il suit la règle exactement.
4. **Accord ?** Il accepte si l'offre atteint le prix qu'il a en tête. Ici, 400 € est loin de 900 €.
5. **Rupture ?** Sinon, il risque de s'en aller : 5 % d'impatience, plus la vexation, `0,5 × (800 - 400) / 800`, soit 25 %. Au total **30 %**. S'il reste, il demande 900 €.

Une offre basse fait donc descendre le vendeur, mais augmente le risque de le perdre. Toute la difficulté est là.

## Déduire le secret

Au départ, l'acheteur considère tous les minimums comme aussi probables. Chaque réponse en élimine : un vendeur qui descend vite à 85 % n'a sans doute pas un minimum de 95 %. C'est la [règle de Bayes](../reference/glossaire.md#règle-de-bayes), appliquée dans `answers()` : à chaque indice, on corrige ce que l'on croit.

Ces probabilités donnent aussi celles de la réponse suivante. La recherche n'a donc jamais besoin de connaître le secret.

## Le hasard dans MCTS

Jusqu'ici, chaque état de l'arbre appartenait à un acteur qui cherche son meilleur coup. Un état dont la suite est tirée au sort ([`decision.ChanceState`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#ChanceState)) se traite autrement :

- **Choix de la branche** : on visite chaque réponse selon sa probabilité, sans chercher la meilleure.
- **Valeur** : c'est la moyenne des réponses, pesées par leur probabilité, et non la meilleure d'entre elles. Par exemple, une chance sur quatre d'économiser 400 € vaut 100 €, pas 400.

Sans cela, MCTS prendrait ses désirs pour des réalités : il supposerait que le vendeur donne toujours la réponse la plus favorable.

## Ce que trouve le programme

Trois stratégies sont comparées à la meilleure possible : celle du programme (MCTS), celle du négociateur Chris Voss, et la plus courante, couper la poire en deux, c'est-à-dire proposer à chaque fois le milieu entre les deux prix.

Ce problème est assez petit pour en calculer la meilleure stratégie possible ([`Solver`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/haggling#Solver)), ce qui permet de noter les autres. Économie moyenne sur 1 000 €, une vente manquée comptant pour 0 :

| Ancrage | Meilleure possible | MCTS | Voss (65/85/95/100 %) | Couper la poire en deux |
|---|---|---|---|---|
| aucun | 147 € | 147 € | 126 € | 124 € |
| 0,3 | 165 € | 165 € | 149 € | 145 € |
| 0,5 | 182 € | 182 € | 173 € | 169 € |

- **MCTS trouve la meilleure stratégie** avec 100 000 essais par conseil, sans réseau ni exemple.
- **La règle de Voss** (offrir 65, 85, 95 puis 100 % du prix *visé*, pas du prix affiché) est ici avantagée : son prix visé, 75 %, est le meilleur pour ce vendeur. Le livre y ajoute l'empathie et les questions ouvertes, que ce modèle ignore.
- **Couper la poire en deux** arrive dernier, même avec le meilleur départ.

Sur 60 situations tirées au hasard, avec des vendeurs et des budgets très différents, MCTS obtient en moyenne 97,1 % du gain possible avec 3 000 essais, et 99,8 % avec 30 000 ou 100 000. Dans le pire cas, il en obtient 90 %. La règle de Voss en obtient 90 % en moyenne, et couper la poire en deux 84 %, avec le meilleur réglage à chaque fois.

### Recalculer après chaque réponse

Que vaut le fait d'écouter le vendeur ? On peut chercher la meilleure suite de quatre offres **fixées d'avance** :

| Ancrage | Offres fixées d'avance | Recalculées à chaque réponse |
|---|---|---|
| aucun | 137 € (60, 65, 70, 75 %) | 147 € |
| 0,3 | 154 € (60, 65, 70, 75 %) | 165 € |
| 0,5 | 174 € (55, 65, 70, 75 %) | 182 € |

Recalculer rapporte 8 à 11 € de plus. C'est pourquoi le programme ne donne pas une liste d'offres, mais une seule à la fois.

### Faut-il commencer à 60 % ?

Économie moyenne selon la première offre, si les suivantes sont les meilleures possibles :

| Ancrage | 30 % | 45 % | 50 % | 60 % | 70 % | 80 % |
|---|---|---|---|---|---|---|
| aucun | 117 € | 135 € | 140 € | **147 €** | 130 € | 98 € |
| 0,3 | 149 € | **165 €** | 161 € | 162 € | 137 € | 98 € |
| 0,5 | 177 € | **182 €** | 179 € | 175 € | 148 € | 105 € |

Le programme **découvre l'ancrage** quand il existe, et commence plus bas. Il ne l'invente pas quand il n'existe pas.

Le pourcentage exact compte peu : avec un ancrage de 0,3, tout départ entre 45 et 60 % donne le même résultat à 4 € près. Avec des prix de 2,5 % en 2,5 %, le meilleur départ passe d'ailleurs à 55 %. Face à ce vendeur, et avec un budget égal au prix affiché, 60 % est un bon choix dans les trois cas. L'erreur coûteuse est de commencer trop haut.

### Tenez-vous vraiment à cet achat ?

Avec un ancrage de 0,3, la meilleure stratégie n'aboutit que dans 54 % des cas, contre 61 % pour Voss et 66 % en coupant la poire en deux. Elle accepte de perdre des ventes, car avec un budget égal au prix affiché, une vente manquée ne coûte presque rien.

[`Budget`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/haggling#Params.Budget) est le prix le plus élevé que l'acheteur paierait. S'il dépasse le prix affiché, le programme prend moins de risques :

| Budget, pour un prix affiché de 1 000 € | Première offre | Ventes conclues | Prix moyen payé |
|---|---|---|---|
| 1 000 € | 45 % | 54 % | 694 € |
| 1 100 € | 60 % | 70 % | 767 € |
| 1 250 € | 65 % | 85 % | 839 € |
| 1 500 € | 75 % | 91 % | 885 € |
| 2 000 € | 90 % | 97 % | 936 € |

La bonne première offre dépend donc davantage de l'envie d'acheter que de l'ancrage. C'est le réglage le plus important de la commande.

## Que se passe-t-il si l'on se trompe de vendeur ?

C'est la question importante, puisqu'un vrai vendeur ne suivra pas ces règles. [`Believing`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/haggling#Believing) joue la meilleure stratégie contre un vendeur imaginé, face à un autre :

| Vendeur réel | Stratégie prévue pour | Économie | Meilleure possible |
|---|---|---|---|
| ancrage 0,3 | aucun ancrage | 161 € | 165 € |
| aucun ancrage | ancrage 0,3 | 132 € | 147 € |
| très susceptible | placide | **53 €** | 135 € |
| placide | très susceptible | 184 € | 256 € |

Se tromper sur l'ancrage coûte 3 à 10 %. Se tromper sur la **susceptibilité** coûte 28 à 61 %. Avec de vraies données, la première chose à mesurer est donc le risque de rupture selon l'offre, avant l'effet d'ancrage.

## Limites

- **Le vendeur est inventé, et il n'est pas réaliste.** Comparé à 28 millions de négociations eBay, il discute trop et croit trop à l'ancrage : voir [Ce que font les vrais vendeurs](vraies-negociations.md). Aucun de ses paramètres ne vient d'une donnée réelle, et la [formule du vendeur](#la-formule-du-vendeur-pas-à-pas) elle-même est une hypothèse. Si elle décrit mal les vrais vendeurs, les conseils seront mauvais sans que le programme le sache.
- **Les habitudes sont supposées connues.** Seul le prix minimum est secret ici. [Deviner les habitudes d'un vendeur](habitudes-vendeur.md) lève cette limite, à partir de ses négociations passées.
- **Les pas ne peuvent pas être très fins.** À 1 %, il y a 70 premières offres possibles. Même avec un million d'essais, MCTS conseille de commencer à 69 %, bien au-dessus de ce qu'il trouve avec des pas plus larges. La commande refuse donc les pas de moins de 2,5 %. Un réseau qui propose les bonnes offres à essayer pourrait lever cette limite : c'est le rôle de la policy dans [AlphaZero](de-mcts-a-alphazero.md).
- **Un seul enjeu**, le prix. Voss conseille aussi de négocier le reste : délai, garantie, paiement.

## Essayer

```bash
go run ./decision/samples/haggling/cmd                       # conseille, vous tapez les réponses
go run ./decision/samples/haggling/cmd -price 450 -budget 500   # vous y tenez : jusqu'à 500 €
go run ./decision/samples/haggling/cmd -demo -seed 3         # un vendeur simulé répond
go run ./decision/samples/haggling/cmd -compare -anchoring 0 # compare les stratégies
```

Les prix du vendeur sont arrondis au pas supérieur. S'il donne une réponse que le modèle ne prévoyait pas, le programme le signale et part de la réponse prévue la plus proche.
