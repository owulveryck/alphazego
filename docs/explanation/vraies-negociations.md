# Ce que font les vrais vendeurs

Jusqu'ici, le programme s'entraînait contre un vendeur inventé ([Acheter à un vendeur dont on ignore le secret](vendeur-inconnu.md)). Le package [`exp/ebay`](https://pkg.go.dev/github.com/owulveryck/alphazego/exp/ebay) mesure comment de vrais vendeurs réagissent, dans 28 millions de négociations d'eBay, en 2012 et 2013. Il s'agit des annonces « Best Offer » : le prix est affiché, mais l'acheteur peut en proposer un autre, que le vendeur accepte, refuse, ou discute.

> **Ce que l'on mesure** : ce que répondent les vendeurs d'eBay, et ce qu'économisent les acheteurs.
>
> **Ce qu'il ne faut pas en tirer** : une règle pour une maison ou un salaire, ni pour une négociation où l'on discute aussi du délai ou de la garantie.

## Refaire les mesures

Les données ne sont pas dans ce dépôt. Il faut les télécharger dans un navigateur, sur [la page du NBER](https://www.nber.org/research/data/best-offer-sequential-bargaining) : `anon_bo_threads.csv.gz` (1,4 Go) et `anon_bo_lists.csv.gz` (4,5 Go), sans les décompresser. Ensuite :

```bash
go run ./exp/ebay/cmd -data ~/ebay
go run ./exp/ebay/cmd -data ~/ebay -min 100 -max 500   # objets affichés de 100 à 500 $
```

Il faut environ trois minutes et 8 Go de mémoire.

## La réaction à une première offre

Prix et offres sont donnés en part du prix affiché. « Vente » compte aussi les accords trouvés après plusieurs offres. « Économie » est une moyenne où une négociation sans vente compte pour 0. Par exemple, sur une ligne à 60 %, pour un objet affiché 100 $ : le vendeur accepte 60 $ dans 27 % des cas, et en moyenne, échecs compris, l'acheteur économise 14,40 $.

| Première offre | Accepte | Discute | Refuse | Sans réponse | Vente | Économie |
|---|---|---|---|---|---|---|
| 30 % | 6 % | 31 % | 52 % | 10 % | 13 % | 7,8 % |
| 40 % | 11 % | 35 % | 44 % | 9 % | 22 % | 11,0 % |
| 50 % | 20 % | 36 % | 35 % | 8 % | 35 % | **14,4 %** |
| 60 % | 27 % | 34 % | 32 % | 7 % | 42 % | **14,4 %** |
| 65 % | 33 % | 31 % | 29 % | 6 % | 49 % | **14,7 %** |
| 70 % | 36 % | 29 % | 28 % | 6 % | 52 % | 13,5 % |
| 80 % | 50 % | 22 % | 23 % | 5 % | 63 % | 11,4 % |
| 90 % | 58 % | 16 % | 20 % | 4 % | 67 % | 6,6 % |

- **Dans ce tableau, les offres de 50 à 65 % semblent rapporter le plus.** C'est en partie une illusion : voir la section suivante.
- **Les nombres ronds comptent.** Une offre de 50 % est un peu plus souvent acceptée qu'une offre de 55 %.

## Quelle première offre rapporte vraiment le plus ?

Le tableau compare des objets différents. Par exemple, un objet qui vaut 60 $ est affiché 100 $. Il attire des offres basses, et son vendeur les accepte volontiers. On croit que l'offre basse a bien marché, alors que c'est le prix qui était gonflé. C'est la différence entre [corrélation et cause](../reference/glossaire.md#corrélation-et-cause).

Il faut donc comparer des acheteurs devant la **même chose**. Mais deux pièges attendent :

- **Le même objet.** Il quitte la vente dès qu'une offre est acceptée. Tous ses acheteurs, sauf le dernier, ont donc forcément échoué.
- **Le même objet, remis en vente.** S'il réapparaît avec le même titre et le même prix, c'est souvent que la première annonce a échoué.

On compare donc des **exemplaires identiques** : même vendeur, même titre, même état, même prix, et en vente en même temps. De chacun, on ne garde que le premier acheteur. Voici l'écart avec une première offre de 65 %, en [points](../reference/glossaire.md#point) du prix affiché, avec sa [marge d'erreur](../reference/glossaire.md#marge-derreur) :

| Première offre | Acceptée aussitôt | Économie finale | Produits comparés |
|---|---|---|---|
| 40 % | -32 ± 2 | -5,2 ± 1,2 | 728 |
| 50 % | -24 ± 2 | -1,9 ± 1,2 | 1 620 |
| 60 % | -11 ± 1 | -0,6 ± 0,5 | 1 086 |
| 65 % | 0 | 0 | |
| 70 % | +12 ± 2 | +1,2 ± 0,5 | 1 133 |
| 75 % | +22 ± 1 | +0,6 ± 0,4 | 1 774 |
| **80 %** | **+33 ± 2** | **+1,0 ± 0,3** | 1 444 |
| 85 % | +42 ± 3 | -0,7 ± 0,7 | 1 341 |
| 90 % | +59 ± 2 | -1,6 ± 0,8 | 602 |

- **De 60 à 80 %, l'économie est presque la même.** Comparées directement, 60 et 80 % ne diffèrent que de 0,2 ± 0,6 point. Mais à 80 %, l'offre est bien plus souvent acceptée.
- **Offrir très peu coûte cher** : à 40 %, on perd 5 points.
- **Cela dépend du prix.** De 20 à 100 $, offrir 80 % rapporte 2,1 ± 0,6 points de plus que 65 %, et 2,7 ± 0,9 de 100 à 500 $. Sous 20 $, c'est l'inverse : 2,0 ± 0,8 points de moins.

Le premier tableau donnait 80 % perdant de 3 points. [Une étude sur les mêmes données](https://www.pnas.org/doi/10.1073/pnas.2218582120), qui compare aussi des produits identiques, conseille 80 % en moyenne, et de 33 à 95 % selon le produit.

Deux réserves. Ces produits sont vendus en plusieurs exemplaires, souvent par des professionnels : un objet unique peut se négocier autrement. Et l'offre n'est pas tirée au sort : ceux qui offrent 80 % ont peut-être un autre profil, que le vendeur voit.

## Peut-on croire cette mesure ?

Sur eBay, personne ne connaît la bonne réponse. On vérifie donc la méthode dans un monde inventé, où on la connaît. Le package [`exp/ebay/traps`](https://github.com/owulveryck/alphazego/tree/main/exp/ebay/traps) fabrique des négociations avec tous ces pièges. Puis il rejoue le même monde en obligeant tous les acheteurs à faire la même offre, ce qui est impossible sur eBay : c'est la vérité.

Ce que rapporte une offre, par rapport à 65 %, pour un acheteur qui n'en fait qu'une et accepte la contre-offre :

| Comparaison | Offre de 50 % | Offre de 80 % |
|---|---|---|
| Tous les acheteurs | +9,0 ± 0,3 | -8,1 ± 0,2 |
| Même objet | +0,2 ± 0,9 | -0,6 ± 0,4 |
| **Exemplaires identiques** | **+4,7 ± 0,8** | **-4,3 ± 0,5** |
| **La vérité, sur ces produits** | **+3,3** | **-4,5** |

Ces nombres ne disent rien d'eBay : seule compte la distance à la vérité.

Les deux premières méthodes se font piéger, chacune dans un sens. Un test le vérifie à chaque modification du code. Pour essayer, sans rien télécharger :

```bash
go run ./exp/ebay/cmd -invented
```

## L'ancrage existe-t-il ?

L'ancrage est l'effet du premier nombre prononcé. Il dit qu'une première offre basse fait baisser le prix que le vendeur a en tête. Par exemple, après une offre de 400 €, un vendeur qui pensait à 800 € se contenterait de 700. On regarde donc sa première contre-offre, quand l'acheteur offre 10 points de moins, par exemple 50 % du prix au lieu de 60 % :

| Comparaison | Le vendeur demande |
|---|---|
| Entre tous les objets | 3,65 points de moins |
| Entre acheteurs du **même objet** | 0,04 point de moins |

La première ligne semble confirmer l'ancrage, mais elle mélange des objets différents. Un objet affiché trop cher attire des offres basses, et son vendeur est prêt à baisser. La seconde compare des acheteurs face au même vendeur, au même objet et au même prix affiché, sur 1,1 million d'objets : **l'effet disparaît**.

Cela vaut pour des offres écrites sur eBay, et pour la première contre-offre. L'ancrage peut exister en face à face, ou jouer sur la suite de la discussion.

## Le vendeur inventé est-il réaliste ?

Non. Voici ce que répondent les vrais vendeurs, et ce que répond [notre formule](vendeur-inconnu.md#la-formule-du-vendeur-pas-à-pas), aussitôt après une première offre de 60 % :

| | Accepte | Discute | Refuse ou ne répond pas |
|---|---|---|---|
| Vendeur inventé | 0 % | 85 % | 15 % |
| Vrais vendeurs | 27 % | 34 % | 38 % |

- **Il discute beaucoup trop.** Les vrais vendeurs tranchent plus souvent, dans un sens ou dans l'autre.
- **Il est trop sensible à l'ancrage** : 0,3 dans le modèle, presque 0 dans les données.
- **Il s'en va pour de bon.** Sur eBay, un acheteur refusé peut refaire une offre.

La méthode reste valable : la recherche trouve la meilleure stratégie *face au vendeur qu'on lui donne*. C'est ce vendeur qu'il faut remplacer : [un réseau apprend à répondre comme les vrais](vendeur-appris.md).

## Limites

- L'économie est comptée par rapport au prix affiché, et une vente manquée vaut 0. Un acheteur qui tient à l'objet devrait offrir plus.
- L'acheteur a pu acheter ailleurs, ou payer le prix affiché après un échec. Ces cas comptent comme des échecs. Un échec n'est donc pas une impasse, comme dans la [négociation à deux](negociation.md) : l'acheteur perd surtout le temps de chercher un autre vendeur.
- Ce sont des objets vendus sur eBay il y a plus de dix ans, pas des maisons ni des salaires.
