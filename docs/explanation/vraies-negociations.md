# Ce que font les vrais vendeurs

Jusqu'ici, le programme s'entraînait contre un vendeur inventé ([Acheter à un vendeur dont on ignore le secret](vendeur-inconnu.md)). Le package [`exp/ebay`](https://pkg.go.dev/github.com/owulveryck/alphazego/exp/ebay) mesure comment de vrais vendeurs réagissent, dans 28 millions de négociations d'eBay, en 2012 et 2013. Il s'agit des annonces « Best Offer » : le prix est affiché, mais l'acheteur peut en proposer un autre, que le vendeur accepte, refuse, ou discute.

## Refaire les mesures

Les données ne sont pas dans ce dépôt. Il faut les télécharger dans un navigateur, sur [la page du NBER](https://www.nber.org/research/data/best-offer-sequential-bargaining) : `anon_bo_threads.csv.gz` (1,4 Go) et `anon_bo_lists.csv.gz` (4,5 Go), sans les décompresser. Ensuite :

```bash
go run ./exp/ebay/cmd -data ~/ebay
go run ./exp/ebay/cmd -data ~/ebay -min 100 -max 500   # objets affichés de 100 à 500 $
```

La lecture prend environ deux minutes et jusqu'à 6 Go de mémoire.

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

- **Les premières offres de 50 à 65 % ont le plus rapporté**, et se valent presque.
- **Cela dépend du prix.** Sous 20 $, le meilleur niveau est 50 %. Entre 20 et 2 000 $, c'est 65 %. Au-dessus de 2 000 $, c'est 85 %, et l'économie moyenne n'est plus que de 4 %.
- **Les nombres ronds comptent.** Une offre de 50 % est un peu plus souvent acceptée qu'une offre de 55 %.

Ce tableau décrit ce qui s'est passé. Il ne prouve pas qu'offrir 60 % *cause* ce résultat : les offres basses visent peut-être des objets affichés trop cher. [Une étude sur les mêmes données](https://www.pnas.org/doi/10.1073/pnas.2218582120), qui compare des produits identiques, conseille plutôt 80 % en moyenne, et de 33 à 95 % selon le produit.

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
- L'acheteur a pu acheter ailleurs, ou payer le prix affiché après un échec. Ces cas comptent comme des échecs.
- Ce sont des objets vendus sur eBay il y a plus de dix ans, pas des maisons ni des salaires.
