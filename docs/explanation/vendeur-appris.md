# Un réseau qui répond comme un vrai vendeur

[La mesure sur eBay](vraies-negociations.md) a montré que le vendeur inventé n'est pas réaliste. Le package [`exp/realseller`](https://pkg.go.dev/github.com/owulveryck/alphazego/exp/realseller) le remplace par un réseau de neurones, qui apprend à répondre comme les vrais. L'acheteur cherche ensuite sa meilleure stratégie face à lui.

Une [animation](../animation/README.md) raconte tout cela sur l'achat d'un vélo.

En résumé :

- **Le réseau prédit mieux** que la [formule du vendeur inventé](vendeur-inconnu.md#la-formule-du-vendeur-pas-à-pas) et qu'un tableau de moyennes, sur des vendeurs jamais vus. Quand il annonce 25 % de chances d'accepter, c'est 24 % en vrai.
- **On ne sait pas si son conseil pour la première offre bat une règle simple** comme « toujours 65 % » : trop peu de cas permettent de comparer.
- **Revenir après un refus semble rapporter le plus.** Plus de la moitié des vrais acheteurs abandonnent au premier refus. Mais nos mesures à plusieurs offres sont trop optimistes.

> **Ce que ce modèle optimise** : l'économie moyenne prévue sur le prix affiché, face à un vendeur imité.
>
> **Ce qu'il ne faut pas lui demander** : une promesse de gain. Il prédit bien les réponses, mais bien prédire ne prouve pas que ses conseils soient bons.

## Ce que le réseau voit, et ce qu'il prédit

Chaque offre des données donne un exemple : la situation, et la réponse du vendeur.

- **Il voit** l'offre et celles d'avant, la réponse précédente, le prix affiché, le prix habituel du même produit s'il est connu, la catégorie, l'état, la note du vendeur et la durée de mise en vente. Il ne voit pas le seuil de refus automatique : un acheteur ne le connaît pas non plus.
- **Il prédit** la probabilité de chaque réponse : accepter, refuser, ne pas répondre, vendre à quelqu'un d'autre, ou demander un autre prix, de 5 % en 5 %.
- **Il prédit aussi** ce que les vrais acheteurs ont économisé en moyenne à la fin.

C'est le même réseau à deux sorties que pour le morpion. La policy, qui disait quel coup jouer, dit ici comment le vendeur va répondre. La value dit ce que vaut la situation. Par exemple, pour une offre de 60 $ sur un objet affiché 100 $, les vrais vendeurs acceptent dans 27 % des cas, demandent un autre prix dans 34 %, refusent dans 32 % et ne répondent pas dans 7 %. Le réseau donne ce genre de réponse, mais adaptée à chaque situation.

La catégorie, le niveau de l'offre et le prix demandé sont donnés avec une entrée par valeur possible. Sans cela, le réseau faisait moins bien qu'un simple tableau après une contre-offre : il ne voyait pas qu'un vendeur qui demandait 85 % redemande souvent 85 %.

## Fait-il mieux que la formule du vendeur ?

Un vendeur sur dix est mis de côté et n'est jamais appris. Le test porte sur leurs 3,6 millions de réponses. La **surprise** mesure l'erreur : elle vaut 0 pour un devin, et baisse quand la vraie réponse était jugée probable. Par exemple, elle vaut 0,69 si la vraie réponse était jugée probable à 50 %, et 2,3 à 10 % ([définition](../reference/glossaire.md#surprise)).

Le « tableau de moyennes » est la méthode la plus simple : on range les cas par niveau d'offre, et on compte. La « formule ajustée » est la [formule du vendeur inventé](vendeur-inconnu.md#la-formule-du-vendeur-pas-à-pas), avec les sept réglages qui collent le mieux aux données.

| Qui prédit | Toutes les réponses | Réponses simplifiées à la première offre |
|---|---|---|
| Vendeur inventé | | 3,607 |
| Formule ajustée aux données | | 1,628 |
| Tableau de moyennes | 1,628 | 1,550 |
| **Réseau** | **1,526** | **1,443** |

La formule ne connaît qu'une seule façon de ne pas vendre, et rien de ce qui suit un refus. La seconde colonne la compare donc aux autres sur ce qu'elle sait prédire.

En moyenne, la vraie réponse est jugée 11 % plus probable par le réseau que par le tableau, et 20 % plus probable que par la formule ajustée. Les sept réglages de la formule, eux, ne veulent plus rien dire une fois ajustés : le prix minimum devient le prix affiché, et presque tout passe dans le flou. **C'est sa forme qui est fausse, pas ses réglages.**

Le réseau est aussi honnête : quand il annonce 25 % de chances, cela arrive environ une fois sur quatre. On dit qu'il est *calibré*. Sur les vendeurs jamais vus :

| Chances d'accepter annoncées | 4 % | 15 % | 25 % | 35 % | 45 % | 55 % | 65 % | 75 % |
|---|---|---|---|---|---|---|---|---|
| Offres vraiment acceptées | 4 % | 14 % | 24 % | 34 % | 44 % | 54 % | 64 % | 73 % |

Plus de données aident, mais de moins en moins :

| Réponses apprises | Surprise |
|---|---|
| 1 million | 1,568 |
| 11 millions | 1,537 |
| 33 millions, réseau deux fois plus gros | 1,526 |

Il en faut peu pour dépasser un tableau. Avec les mêmes 1 000 réponses, un petit réseau obtient 1,75 et le tableau 1,89. Avec 100 000, 1,58 contre 1,65. Bien prédire ne suffit pourtant pas pour bien conseiller : voir [Apprendre de votre historique de négociations](../how-to/apprendre-de-votre-historique.md), qui applique cette méthode à d'autres données.

## Le piège : un acheteur qui exploite les erreurs du réseau

Avec une seule offre, les premiers conseils étaient raisonnables. Avec deux, le programme conseillait d'ouvrir à **5 %**, puis de monter à 65 %.

Ce n'était pas une découverte. Après un refus à 5 %, le réseau croyait qu'une offre à 65 % marchait très bien. Presque aucun acheteur ne l'a fait, et ceux qui l'ont fait n'ont été acceptés que 20 fois sur 100. Le réseau inventait, et la recherche, qui essaie tout, a trouvé l'endroit où il se trompait le plus en faveur de l'acheteur.

C'est un danger général : **chercher la meilleure stratégie dans un monde appris, c'est aussi chercher ses défauts.** Aux échecs ou au morpion, les règles sont exactes et le problème n'existe pas.

La parade tient en une règle, [`Model.Known`](https://pkg.go.dev/github.com/owulveryck/alphazego/exp/realseller#Model.Known) : l'acheteur ne peut faire que les offres dont au moins 1 000 exemples montrent la suite.

## Ce que le programme conseille

Pour un objet électronique d'occasion. Son prix habituel est inconnu, sauf si le tableau le donne. Le gain est l'économie moyenne prévue, un achat manqué comptant pour 0.

| Objet | Une seule offre | Trois offres, après des refus |
|---|---|---|
| 15 $ | 50 % (gain 21 %) | 25, puis 55, puis 75 % (gain 33 %) |
| 100 $ | 65 % (15 %) | 25, puis 55, puis 75 % (27 %) |
| 100 $, et il se vend 100 $ ailleurs | 80 % (8 %) | 40, puis 75, puis 85 % (16 %) |
| 200 $, et il se vend 100 $ ailleurs | 75 % (10 %) | 25, puis 55, puis 80 % (21 %) |
| 1 000 $ | 80 % (8 %) | 25, puis 55, puis 75 % (21 %) |

- **Le prix habituel compte beaucoup.** Quand un produit se vend souvent au prix affiché, il y a deux fois moins à gagner.
- **La première offre dépend du nombre d'essais.** S'il n'y en a qu'un, il faut viser juste. S'il y en a trois, commencer bas ne coûte presque rien, car le vendeur ne s'en va pas.
- Les premières offres de 25 à 40 % se valent à un ou deux points près : MCTS, avec 20 000 essais, choisit d'ailleurs souvent 40 %.

## Et dans la vraie vie ?

Un conseil peut être bon face au réseau et mauvais face aux gens. Deux vérifications s'en passent.

**La première offre.** Parmi les vrais acheteurs des vendeurs jamais appris, certains ont fait par hasard l'offre que le réseau aurait conseillée. Ont-ils économisé plus que ceux qui ont offert 65 % ? On compare des [exemplaires identiques](vraies-negociations.md#quelle-première-offre-rapporte-vraiment-le-plus-) d'un même produit, la seule méthode qui résiste à notre banc d'essai :

| Conseil du réseau | Économie, par rapport à 65 % | Produits comparés |
|---|---|---|
| D'après les réponses qu'il prédit, avec une seule offre | -1,0 ± 1,6 point | 146 |
| D'après sa value | +6,1 ± 4,1 points | 150 |

**On ne peut pas conclure.** Le vrai écart peut s'éloigner du nombre mesuré de deux fois la marge : ces deux résultats sont compatibles avec zéro.

Une première version de cette page comparait tous les acheteurs, en corrigeant seulement le prix affiché et le prix habituel. Elle donnait 13,4 % d'économie à « toujours 65 % », 11,3 % à « toujours 80 % », et de 13,2 à 13,9 % au réseau. Cette méthode se trompe sur le banc d'essai. À objet identique, 80 % fait au moins aussi bien que 65 %.

**La suite.** On peut calculer ce que rapporte un plan fixé d'avance à partir des seules réponses observées, sans réseau. L'acheteur accepte la première contre-offre.

| Plan | Économie moyenne, trop optimiste | Cas observés |
|---|---|---|
| 50 % | 17,5 % | 2 601 539 |
| 60 % | 16,4 % | 2 239 410 |
| 50 %, puis 65 % | 21,0 % | 106 676 |
| 60 %, puis 75 % | 19,6 % | 57 949 |
| 35 %, puis 65 % (le meilleur en deux offres) | 23,4 % | 5 502 |
| 40 %, puis 60 %, puis 80 % (le meilleur en trois) | 25,0 % | 1 892 |

Ces nombres dépassent ceux du tableau précédent, car l'acheteur y accepte toujours la contre-offre. Les vrais acheteurs en refusent beaucoup, et repartent alors sans rien. Certains ont raison : l'objet ne vaut peut-être pas ce prix pour eux.

**Ces nombres sont trop hauts.** Dans le monde inventé, la même méthode annonce 38 % d'économie pour « 50, puis 65 % », alors que la vérité est 28 %. Les offres basses visent souvent des objets affichés trop cher, où elles réussissent mieux. L'ordre reste le même dans ce monde : revenir y rapporte plus que de s'arrêter. Mais sur eBay, on ne connaît pas la taille du gain.

Pourtant, seuls 43 % des vrais acheteurs refusés refont une offre. Parmi eux, un sur quatre finit par acheter moins cher.

## Limites

- **Une corrélation n'est pas une cause** : deux choses peuvent aller ensemble sans que l'une provoque l'autre. Les acheteurs qui reviennent après un refus avaient peut-être reçu un message du vendeur, que les données ne contiennent pas. Sur un même objet, et pour un même prix, une deuxième offre est acceptée 2 à 3 fois plus souvent qu'une première. Les gains prévus avec plusieurs offres sont donc sans doute trop optimistes.
- **Le réseau ne connaît pas l'objet.** Ni photo, ni description, ni défauts : un acheteur en sait plus que lui.
- **Ce sont des offres écrites sur eBay, en 2012 et 2013**, sans discussion. Rien ne dit que cela vaut pour une maison ou un salaire.

## Refaire l'expérience

Il faut les deux fichiers décrits dans [Ce que font les vrais vendeurs](vraies-negociations.md).

```bash
go run ./exp/realseller/cmd/train -data ~/ebay -out ~/ebay/vendeur.json   # environ 23 minutes sur 7 cœurs
go run ./exp/realseller/cmd/check -data ~/ebay -model ~/ebay/vendeur.json  # 5 minutes : les tableaux de « la vraie vie »
go run ./exp/realseller/cmd/advise -model ~/ebay/vendeur.json -price 100 -usual 90
```

Le réseau est enregistré après chaque passage sur les données. Le fichier contient les poids, le sens de chaque entrée et de chaque réponse, les réglages, la graine et les scores. S'il ne correspond plus au programme, il est refusé : des poids appliqués aux mauvaises entrées donneraient des conseils faux sans que rien ne le montre.

Les deux premières commandes utilisent jusqu'à 8 Go de mémoire. `advise` n'a besoin que du fichier du réseau, pas des données. Son option `-budget` indique ce que l'objet vaut pour vous, même au-delà du prix affiché.
