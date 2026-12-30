# Préparer un achat

Vous voulez acheter un objet et négocier son prix. Ce guide montre comment demander conseil au programme, et jusqu'où lui faire confiance.

Il faut Go 1.26 ou plus, et une copie du dépôt :

```bash
git clone https://github.com/owulveryck/alphazego && cd alphazego
```

## Demander conseil pendant la discussion

Indiquez le prix affiché, et le maximum que vous paieriez :

```bash
go run ./decision/samples/haggling/cmd -price 1000 -budget 900
```

Le programme conseille une offre. Tapez la réponse du vendeur, un prix, `oui` ou `non`, et il recalcule la suivante :

```
→ Proposez 450 €.
  Sa réponse (un prix, « oui » ou « non ») : 850
→ Proposez 500 €.
  Sa réponse (un prix, « oui » ou « non ») : 750
→ Proposez 550 €.
  Sa réponse (un prix, « oui » ou « non ») : oui
  Affaire conclue.
```

Pour vous entraîner sans vendeur, ajoutez `-demo` : un vendeur simulé répond, puis révèle son prix secret.

## Tenir compte de ce que vous savez du vendeur

Si vous connaissez ses négociations passées, notez-les dans un fichier, une par ligne : le prix affiché, puis les offres et les réponses, une sur deux.

```
# affiché, offre, réponse, offre, réponse...
1000 600 900 700 oui
800 400 700 500 non
1200 900 oui
500 250 non
650 400 600 480 oui
```

```bash
go run ./decision/samples/haggling/cmd -price 1000 -past vendeur.txt
```

Le programme affiche d'abord ce qu'il en déduit, avec une marge d'erreur :

```
Habitudes devinées d'après 5 négociations (entre parenthèses, l'intervalle probable à 80 %) :
  prix minimum moyen                              70 %  (63 à 77 %)
  influence de la première offre                  26 %  (5 à 50 %)
  baisse à chaque réponse                         53 %  (37 à 71 %)
  risque de rupture à chaque refus                 9 %  (3 à 14 %)
  risque en plus si l'offre est vexante           59 %  (19 à 92 %)
  flou de ses réponses                            30 %  (24 à 34 %)
```

- **Notez aussi les échecs.** Avec les seules ventes réussies, le programme croit que le vendeur accepte tout.
- **Cinq négociations donnent une idée, pas une certitude** : les intervalles sont larges. Il en faut [une centaine](../explanation/habitudes-vendeur.md) pour bien le connaître.

## Sans programme : ce que montrent les vraies ventes

Ces règles viennent de 28 millions de négociations sur eBay :

1. **Commencez vers 80 % du prix affiché**, ou vers 65 % sous 20 $. Entre 60 et 80 %, on économise presque autant, mais à 80 % l'offre est [bien plus souvent acceptée](../explanation/vraies-negociations.md#quelle-première-offre-rapporte-vraiment-le-plus-). À 40 %, on y perd.
2. **Revenez après un refus**, avec une offre plus haute. Plus de la moitié des acheteurs refusés abandonnent. Revenir semble rapporter, mais on ne sait pas combien.
3. **Ne comptez pas sur l'ancrage.** À objet égal, une première offre plus basse n'a pas fait baisser la demande du vendeur.

## Jusqu'où faire confiance au programme

- **Son vendeur est inventé.** Il suit une [formule](../explanation/vendeur-inconnu.md#la-formule-du-vendeur-pas-à-pas), et discute plus que les vrais vendeurs d'eBay. Avec `-past`, on change ses réglages, par exemple sa patience, mais pas la formule elle-même.
- **Une première offre à 45 % vient de cette formule**, qui suppose que l'ancrage existe. Sur eBay, 60 à 80 % ont mieux marché.
- **eBay n'est pas toute la vie.** Les offres y sont écrites, et limitées à trois. Une voiture ou un appartement se négocient autrement.

Un réseau a aussi appris à répondre comme les vrais vendeurs. Pour l'utiliser, il faut télécharger les données et l'entraîner : voir [Refaire l'expérience](../explanation/vendeur-appris.md#refaire-lexpérience).

## En savoir plus

- [Apprendre de votre historique de négociations](apprendre-de-votre-historique.md) : la même idée avec vos propres données, par exemple des devis de fournisseurs
- [Ce que font les vrais vendeurs](../explanation/vraies-negociations.md)
- [Un réseau qui répond comme un vrai vendeur](../explanation/vendeur-appris.md)
- [L'animation « Le prix caché »](../animation/README.md)
