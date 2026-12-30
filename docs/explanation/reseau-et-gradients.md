# Un réseau et ses gradients

La [table de l'auto-jeu](auto-jeu.md) ne sait rien d'une position jamais rencontrée. Un réseau de neurones remplace cette mémoire par un calcul : deux positions voisines donnent des réponses voisines. Le package `neural` en propose un, assez petit pour être lu en entier.

## L'architecture

```
27 entrées ──> couche cachée (ReLU) ──┬──> policy : 9 logits, softmax
                                      └──> value  : 1 nombre, tanh
```

- **Entrées** : les 27 nombres de `TicTacToe.Features()`.
- **Couche cachée** : chaque neurone fait une somme pondérée des entrées, puis `ReLU` remplace les résultats négatifs par 0.
- **Policy** : `softmax` transforme les scores en probabilités. Les coups illégaux sont exclus avant ce calcul.
- **Value** : `tanh` ramène le résultat entre -1 et 1, du point de vue de celui qui doit jouer.

Les deux têtes partagent la couche cachée. Repérer une menace sert à la fois à choisir un coup et à prédire le résultat.

## Apprendre : descendre la pente

La perte mesure l'erreur du réseau sur un exemple (voir [Formules](../reference/formules.md)) :

```
(z - v)²  -  Σ π·log(p)  +  c·‖θ‖²
```

Le **gradient** indique, pour chaque paramètre, dans quel sens la perte augmente. Un pas d'apprentissage déplace tous les paramètres dans le sens opposé. C'est ce que fait `Network.Train`.

## La rétropropagation

Le gradient se calcule en remontant des sorties vers les entrées (`backward` dans `neural/train.go`) :

| Étape | Dérivée de la perte | Lecture |
|---|---|---|
| Logits de la policy | `p - π` | Trop confiant : baisser. Pas assez : monter. |
| Entrée de `tanh` | `2(v - z)(1 - v²)` | L'erreur, amortie quand `v` approche de ±1 |
| Neurone caché | somme des erreurs des deux têtes, pondérées | Sa part de responsabilité |
| Entrée de `ReLU` | la même si le neurone est actif, sinon 0 | Un neurone éteint n'apprend pas |

## Vérifier les gradients

Une erreur ici est sournoise : le programme fonctionne, la perte baisse souvent, mais le réseau apprend mal. On soupçonne alors le MCTS, les réglages ou les données.

On revient donc à la définition d'une dérivée. On bouge un seul paramètre d'une petite quantité `h` et on regarde la perte :

```
dérivée ≈ (L(θ + h) - L(θ - h)) / 2h
```

C'est trop lent pour apprendre, car il faut deux évaluations par paramètre. Mais c'est indépendant de la rétropropagation, donc c'est un bon contrôle. `TestGradient` compare ainsi **chaque** paramètre, à 10⁻⁷ près, y compris sur de vraies positions de morpion.

Le contrôle a lui-même été contrôlé : huit erreurs classiques introduites volontairement (signe inversé, facteur 2 oublié, dérivée de `tanh` ou de `ReLU` absente, tête ignorée, etc.) ont toutes été détectées.

## Ce qui reste à faire

Le réseau sait imiter la table et généralise à des positions jamais vues : voir [Du par cœur à la généralisation](imitation.md). Il apprend aussi par [auto-jeu](auto-jeu.md), mais moins bien pour l'instant : il lui manque une mémoire des parties récentes.
