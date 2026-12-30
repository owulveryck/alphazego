# Formules mathématiques

Les formules utilisées dans le projet. Chacune est d'abord dite avec des mots, puis suivie d'un exemple. Les autres termes sont dans [Les mots du projet](glossaire.md).

## UCB1 (Upper Confidence Bound 1)

**Origine** : Auer, Cesa-Bianchi & Fischer, "Finite-time Analysis of the Multiarmed Bandit Problem", Machine Learning 47, 2002.

### Contexte : le problème du bandit multi-bras

Un joueur fait face à K machines à sous (bandits). À chaque tour, il choisit une machine et observe une récompense. Objectif : maximiser la récompense cumulée. Le dilemme : exploiter la machine qui a le mieux payé jusqu'ici, ou explorer les autres ?

### Formule

En mots : la moyenne obtenue, plus un bonus pour ce que l'on a peu essayé.

```
UCB1(i) = X̄ᵢ + C × √(ln(N) / nᵢ)
```

| Symbole | Signification |
|---|---|
| `X̄ᵢ` | Récompense moyenne du bras `i` (exploitation) |
| `N` | Nombre total de tirages (toutes machines confondues) |
| `nᵢ` | Nombre de tirages du bras `i` |
| `C` | Constante d'exploration (théoriquement `√2`) |
| `ln` | Logarithme naturel |

### Par exemple

Après 100 essais, le coup A a une moyenne de 0,6 en 60 essais, et le coup B une moyenne de 0,4 en 10 essais :

```
A : 0,6 + √2 × √(ln(100) / 60) = 0,6 + 0,39 = 0,99
B : 0,4 + √2 × √(ln(100) / 10) = 0,4 + 0,96 = 1,36
```

Le prochain essai va à B. Il est moins bon pour l'instant, mais on le connaît trop mal pour l'écarter.

### Propriétés

- **Peu de regrets** : le regret est ce que l'on a perdu en n'ayant pas toujours choisi la meilleure machine. Avec UCB1, il augmente de plus en plus lentement, comme un logarithme. Aucune méthode ne peut faire beaucoup mieux (borne de Lai et Robbins).
- **Exploration garantie** : le terme `√(ln(N) / nᵢ)` tend vers l'infini pour un bras ignoré, donc chaque bras est essayé infiniment souvent.
- **Convergence** : `X̄ᵢ` converge vers la vraie moyenne par la loi des grands nombres.

### Application aux arbres (UCT)

**Origine** : Kocsis & Szepesvari, "Bandit based Monte-Carlo Planning", ECML 2006.

UCT (Upper Confidence bounds applied to Trees) applique UCB1 à chaque nœud de l'arbre MCTS. La formule devient :

```
UCT(s, a) = Q(s, a) + C × √(ln(N(s)) / N(s, a))
```

| Symbole | Signification |
|---|---|
| `Q(s, a)` | Valeur moyenne de l'action `a` dans l'état `s` : `wins / visits` |
| `N(s)` | Nombre de visites du nœud parent (état `s`) |
| `N(s, a)` | Nombre de visites du nœud enfant (état après action `a`) |

**Implémentation** (`mcts/ucb1.go`) :

```go
avgReward := n.wins / float64(n.visits)                    // Q(s, a)
C := math.Sqrt(2)                                          // constante d'exploration
ucbValue := avgReward + C*math.Sqrt(
    math.Log(float64(n.parent.visits)) / float64(n.visits)) // UCT complet
```

**Cas special** : si `N(s, a) = 0`, UCB1 = +∞, ce qui force l'exploration de chaque action au moins une fois.

---

## PUCT (Polynomial Upper Confidence Trees)

**Origine** : Rosin, "Multi-armed bandits with episode context", Annals of Mathematics and AI 61, 2011.
**Application à AlphaGo** : Silver et al., Nature 550, 2017.

### Formule

En mots : la moyenne obtenue, plus un bonus. Le bonus est grand pour un coup que le réseau conseille, et diminue à chaque essai.

```
PUCT(s, a) = Q(s, a) + C_puct × P(s, a) × √N(s) / (1 + N(s, a))
```

| Symbole | Signification |
|---|---|
| `Q(s, a)` | Valeur moyenne de l'action `a` dans l'état `s` |
| `P(s, a)` | Probabilité a priori de l'action `a` selon le policy network |
| `N(s)` | Nombre de visites du nœud parent |
| `N(s, a)` | Nombre de visites du nœud enfant |
| `C_puct` | Le réglage de la curiosité, `cpuct` dans le code. AlphaGo Zero utilise environ 1,5 à 2,5 |

### Par exemple

Après 100 essais, le coup A a une moyenne de 0,2 en 50 essais, et un prior de 30 %. Le coup B n'a jamais été essayé, et son prior est de 2 %. Avec `C_puct` = 1,5 :

```
A : 0,2 + 1,5 × 0,30 × √100 / (1 + 50) = 0,2 + 0,09 = 0,29
B : 0   + 1,5 × 0,02 × √100 / (1 + 0)  = 0   + 0,30 = 0,30
```

Le prochain essai va à B, de justesse. Avec `C_puct` = 0,5, ce serait 0,23 contre 0,10 : la recherche insisterait sur A. **Plus `C_puct` est grand, plus la recherche est curieuse.**

### Différences avec UCT

| Aspect | UCT | PUCT |
|---|---|---|
| Prior | Aucun (exploration uniforme) | `P(s, a)` du policy network |
| Terme d'exploration | `√(ln N(s) / N(s, a))` | `√N(s) / (1 + N(s, a))` |
| Nœud non visité | Score = +∞ | Score = `C_puct × P(s, a) × √N(s)` |
| Croissance exploration | Logarithmique | Polynomiale (plus rapide) |
| Source de connaissance | Statistique pure | Apprentissage + statistique |

### Comportement du prior

Le prior `P(s, a)` domine quand `N(s, a)` est petit :

```
N(s, a) = 0  →  PUCT = Q + C × P(s,a) × √N(s)           (prior maximum)
N(s, a) → ∞  →  PUCT ≈ Q + C × P(s,a) × √N(s) / N(s,a)  (prior dilué)
```

Avec suffisamment de visites, le terme `Q(s, a)` domine et le prior n'a plus d'influence. Cela signifie que même si le réseau se trompe sur un coup, MCTS finira par corriger l'erreur grâce aux simulations.

### C_puct adaptatif (AlphaZero)

Dans la version finale d'AlphaZero, la curiosité augmente un peu avec le nombre de visites. Ce projet garde une valeur fixe.

```
C_puct(s) = log((1 + N(s) + C_base) / C_base) + C_init
```

avec `C_base = 19652` et `C_init = 1.25`. Par exemple, `C_puct` vaut 1,25 au début, et 1,66 après 10 000 visites.

### Valeur Q : moyenne ou meilleur coup

Par défaut, `Q(s, a)` est la moyenne des valeurs de tous les essais passés par `a`, comme dans AlphaZero. Avec l'option [`mcts.WithBestMoveBackup()`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#WithBestMoveBackup), la valeur d'un état est celle de son meilleur enfant visité, pour l'acteur `i` qui y choisit :

```
V(s) = V(s·a*)   avec   a* = argmax_a V_i(s·a),  N(s, a) > 0
```

`V` contient une valeur par acteur : tous reprennent celle de l'enfant `a*`. Pour les compromis entre les deux, voir [L'auto-jeu](../explanation/auto-jeu.md).

---

## Ajout de bruit de Dirichlet à la racine

**Objectif** : garantir l'exploration même quand le policy network est très confiant.

En mots : on ajoute un peu de hasard aux priors, pour que le programme essaie parfois un coup que le réseau écarte. Cela ne se fait qu'à la racine de l'arbre, et seulement pendant l'entraînement :

```
P(s, a) = (1 - ε) × p_a + ε × η_a
```

| Symbole | Signification |
|---|---|
| `p_a` | Prior brut du policy network |
| `η_a` | Bruit tiré de Dir(α) (distribution de Dirichlet) |
| `ε` | Poids du bruit (AlphaGo Zero : ε = 0.25) |
| `α` | Paramètre de Dirichlet (Go : α = 0.03, Échecs : α = 0.3) |

**Par exemple**, un coup a un prior de 2 %, et reçoit 40 % du bruit. Avec `ε = 0.25`, il passe à `0,75 × 2 + 0,25 × 40`, soit 11,5 % : il a maintenant une vraie chance d'être essayé.

Plus `α` est petit, plus le bruit se concentre sur quelques coups. Il est choisi d'après le nombre de coups permis : `α ≈ 10 / nombre_moyen_de_coups`.

---

## Loss function d'entrainement

La perte (*loss*) est la note d'erreur du réseau : 0 serait parfait. L'entraînement cherche à la réduire :

```
L = (z - v)² - π^T × log(p) + c × ||θ||²
```

| Terme | Signification |
|---|---|
| `(z - v)²` | L'erreur sur le résultat : `z` est ce qui est arrivé (1, 0 ou -1), `v` ce que le réseau annonçait |
| `-π^T × log(p)` | L'erreur sur les coups : `π` est la part d'essais de chaque coup dans la recherche, `p` la chance que le réseau lui donnait ([entropie croisée](https://fr.wikipedia.org/wiki/Entropie_crois%C3%A9e)) |
| `c × \|\|θ\|\|²` | Une petite pénalité sur les grands poids `θ` (c = 10⁻⁴ dans AlphaGo Zero) |

**Par exemple**, le réseau annonçait 0,2, et la partie est gagnée : `(1 - 0,2)²`, soit 0,64. Il donnait 50 % au coup que la recherche a toujours choisi : `-log(0,5)`, soit 0,69. Sa perte est de 1,33, sans compter la pénalité.

La politique MCTS `π` est calculée à partir des compteurs de visite :

```
π(a) = N(s, a)^(1/τ) / Σ_b N(s, b)^(1/τ)
```

où `τ` est un paramètre de **température** :
- `τ = 1` : proportionnel aux visites (exploration, utilisé en début de partie)
- `τ → 0` : sélectionne le coup le plus visité (exploitation, utilisé en fin de partie)

**Par exemple**, deux coups ont reçu 80 et 20 visites. Avec `τ = 1`, on les joue 80 % et 20 % du temps. Avec `τ = 0,5`, 94 % et 6 %. Avec `τ` proche de 0, on joue toujours le premier.

---

## Partage de Rubinstein

**Origine** : Rubinstein, [« Perfect Equilibrium in a Bargaining Model »](https://doi.org/10.2307/1912531), Econometrica 50, 1982.

En mots : deux personnes se partagent une somme en proposant chacune à son tour, sans limite. Chaque refus fait perdre de la valeur à tout le monde. Quel partage proposer pour qu'il soit accepté tout de suite ?

```
part de celui qui commence = (1 - δB) / (1 - δA × δB)
```

`δA` et `δB` sont la patience de chacun, entre 0 et 1 : avec 0,9, ce que l'on obtient au tour suivant ne vaut plus que 90 %.

**Pourquoi.** A veut laisser à B juste assez pour qu'il accepte. Appelons `x` la part de A quand il propose, et `y` celle de B quand c'est lui qui propose. B accepte s'il reçoit autant qu'en attendant son tour, et A de même :

```
1 - x = δB × y        1 - y = δA × x
```

En remplaçant `y` dans la première égalité, on trouve la formule.

**Par exemple**, à patience égale (0,9 et 0,9), A obtient `0,1 / 0,19`, soit 53 % : commencer donne un petit avantage. Si B est pressé (0,6), A obtient `0,4 / 0,46`, soit 87 %.

La formule suppose que personne n'a de solution de repli intéressante. Avec un nombre d'offres limité, le résultat change : voir [Négocier avec MCTS](../explanation/negociation.md#léquilibre-exact).

---

## Formule du vendeur

**Origine** : inventée pour ce projet, d'après le bon sens. Ce n'est pas une loi connue, et [les vrais vendeurs ne la suivent pas](../explanation/vraies-negociations.md#le-vendeur-inventé-est-il-réaliste-).

En mots : le [vendeur simulé](../explanation/vendeur-inconnu.md#le-vendeur-simulé) a un prix minimum secret. À chaque offre, trois calculs donnent sa réponse : jusqu'où il est prêt à descendre, quel prix il demande, et le risque qu'il s'en aille.

```
minimum revu      = minimum - ancrage × (minimum - première offre)
prix demandé      = prix actuel - concession × (prix actuel - minimum revu)
risque de rupture = impatience + vexation × (minimum - offre) / minimum
```

Il accepte si l'offre atteint le prix qu'il allait demander. Une offre au-dessus de son minimum n'a pas d'effet d'ancrage et ne le vexe pas. À la dernière offre, il va directement à son minimum revu.

**Par exemple**, l'objet est affiché 1 000 €, son minimum secret est de 800 €, et la première offre de 400 € :

| Calcul | Avec les réglages par défaut | Résultat |
|---|---|---|
| Minimum revu | 800 - 0,3 × (800 - 400) | 680 € |
| Prix demandé | 1 000 - 0,4 × (1 000 - 680) = 872 €, arrondi au pas de 50 € supérieur | 900 € |
| Risque de rupture | 5 % + 0,5 × (800 - 400) / 800 | 30 % |

Elle a sept réglages, rassemblés dans [`Habits`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/haggling#Habits) : les deux limites du prix minimum, l'ancrage, la concession, l'impatience, la vexation, et le flou de ses réponses. [Chaque étape est expliquée ici](../explanation/vendeur-inconnu.md#la-formule-du-vendeur-pas-à-pas).

## Références

- Auer, Cesa-Bianchi & Fischer, "Finite-time Analysis of the Multiarmed Bandit Problem", Machine Learning 47, 2002 -- UCB1
- Kocsis & Szepesvari, "Bandit based Monte-Carlo Planning", ECML 2006 -- UCT
- Rosin, "Multi-armed bandits with episode context", Annals of Mathematics and AI 61, 2011 -- PUCT
- Silver et al., "Mastering the game of Go without human knowledge", Nature 550, 2017 -- Application PUCT + Dirichlet + loss function
- Silver et al., "A general reinforcement learning algorithm that masters chess, shogi, and Go through self-play", Science 362, 2018 -- C_puct adaptatif
