# Les mots du projet

Chaque mot technique de cette documentation, en quelques lignes, avec un exemple. Les liens mènent à des explications plus complètes.

## La recherche

### MCTS

*Monte Carlo Tree Search*, la recherche arborescente Monte-Carlo. Le programme explore des suites de coups possibles, et revient plus souvent vers celles qui réussissent. **Par exemple**, au morpion, 800 essais suffisent à trouver que le centre est la seule bonne réponse à un coin, si un réseau entraîné le guide. [La page du projet](../explanation/mcts.md), [Wikipédia](https://fr.wikipedia.org/wiki/Recherche_arborescente_Monte-Carlo).

### Itération

Un essai de la recherche : descendre dans l'arbre jusqu'à une situation nouvelle, l'évaluer, et retenir le résultat. **Par exemple**, « 200 itérations » veut dire que le programme a imaginé 200 suites avant de jouer un coup.

### Nœud, racine, enfant

L'arbre de recherche est fait de situations. La **racine** est la situation actuelle. Chaque coup mène à un **enfant**, qui a lui-même des enfants. **Par exemple**, après un coup au morpion, la racine a 8 enfants, un par case libre.

### Rollout

Une partie finie au hasard, pour se faire une idée d'une situation. **Par exemple**, si l'on gagne 70 parties au hasard sur 100 depuis une position, elle est sans doute bonne. AlphaZero s'en passe : un réseau donne directement son avis.

### Exploration et exploitation

Explorer, c'est essayer ce que l'on connaît mal. Exploiter, c'est insister sur ce qui marche. **Par exemple** : un nouveau restaurant, ou votre préféré ? Toute la recherche consiste à doser les deux. [Le problème du bandit manchot](https://fr.wikipedia.org/wiki/Probl%C3%A8me_du_bandit_manchot).

### UCB1

La formule qui choisit le prochain coup à essayer quand on ne sait rien : la moyenne obtenue, plus un bonus pour les coups peu essayés. [La formule et un exemple chiffré](formules.md#ucb1-upper-confidence-bound-1).

### PUCT

La formule d'AlphaZero. Comme UCB1, mais le bonus est plus grand pour les coups que le réseau conseille. [La formule et un exemple chiffré](formules.md#puct-polynomial-upper-confidence-trees).

### cpuct

Le réglage de la **curiosité** dans PUCT. Petit, la recherche insiste sur ce qui a déjà bien marché. Grand, elle essaie davantage les coups peu explorés. La valeur habituelle est 1,5.

**Par exemple**, après 100 essais, le coup A a une moyenne de 0,2 en 50 essais, et le réseau lui donnait 30 %. Le coup B n'a jamais été essayé, et le réseau lui donnait 2 % :

| cpuct | Score de A | Score de B | Prochain essai |
|---|---|---|---|
| 0,5 | 0,23 | 0,10 | A, encore |
| 1,5 | 0,29 | 0,30 | B, pour voir |

[La formule complète](formules.md#puct-polynomial-upper-confidence-trees).

### Minimax

La façon de jouer parfaite dans un jeu où l'un gagne ce que l'autre perd : choisir le coup qui laisse le moins de chances à l'adversaire, en supposant qu'il répond au mieux. **Par exemple**, au morpion, deux joueurs parfaits font toujours match nul. [Wikipédia](https://fr.wikipedia.org/wiki/Algorithme_minimax).

## Le réseau de neurones

### Réseau de neurones

Une grande formule, faite de milliers de petites additions et multiplications, dont on règle les nombres pour qu'elle donne les bonnes réponses. **Par exemple**, celui du morpion reçoit 27 nombres qui décrivent le plateau, et donne une chance à chacune des 9 cases. [Celui du projet](../explanation/reseau-et-gradients.md), [Wikipédia](https://fr.wikipedia.org/wiki/R%C3%A9seau_de_neurones_artificiels).

### Policy

L'avis du réseau sur les coups : une chance pour chacun, 100 % en tout. **Par exemple** : 92 % pour le centre, 2 % pour un coin.

### Value

L'avis du réseau sur la situation : un nombre entre -1 (défaite certaine) et 1 (victoire certaine). **Par exemple**, 0 au début d'un morpion, puisque deux bons joueurs font match nul.

### Prior

La chance que la policy donne à un coup **avant** toute recherche. C'est un point de départ, que la recherche confirme ou corrige. **Par exemple**, un coup au prior de 2 % peut finir premier s'il donne de bons résultats.

### Couche cachée

Un étage de calcul entre l'entrée et la réponse. La première couche repère des motifs simples, la suivante les combine. **Par exemple**, « deux X alignés », puis « deux X alignés et la troisième case est libre ».

### Poids

Les nombres réglables du réseau. Apprendre, c'est les ajuster. **Par exemple**, le réseau du morpion en a 2 442.

### Softmax

Un calcul qui transforme des scores quelconques en chances, dont la somme fait 100 %. Les scores s'appellent des **logits**. **Par exemple**, 2, 1 et 0 deviennent 67 %, 24 % et 9 %. [Wikipédia](https://fr.wikipedia.org/wiki/Fonction_softmax).

### ReLU et tanh

Deux calculs très simples appliqués aux résultats des neurones. **ReLU** remplace les nombres négatifs par 0. **tanh** ramène tout entre -1 et 1. **Par exemple**, pour -3, ReLU donne 0 et tanh donne -0,995.

### Tenseur

Un tableau de nombres, à une, deux, trois dimensions ou plus. C'est ainsi que l'on décrit une situation à un réseau. **Par exemple**, un morpion est un tenseur de 3 plans de 3 × 3 cases : mes pièces, celles de l'autre, et qui doit jouer.

### Convolution

Un petit calcul répété partout sur une grille, pour repérer le même motif où qu'il soit. **Par exemple**, un filtre de 3 × 3 cases qui reconnaît un coin, en haut comme en bas d'une image. AlphaGo s'en sert, pas le réseau de ce projet. [Wikipédia](https://fr.wikipedia.org/wiki/R%C3%A9seau_neuronal_convolutif).

## L'apprentissage

### Auto-jeu

Le programme joue contre lui-même, et ses parties lui servent d'exemples. En anglais, *self-play*. **Par exemple**, 8 000 parties pour le morpion, sans jamais voir jouer un humain. [La page du projet](../explanation/auto-jeu.md).

### Perte

La note d'erreur du réseau sur un exemple : 0 serait parfait. En anglais, *loss*. **Par exemple**, s'il annonçait une victoire presque sûre et que la partie est perdue, la perte est grande. [La formule](formules.md#loss-function-dentrainement).

### Gradient

Pour chaque poids, le sens dans lequel la perte augmente. Il suffit d'aller dans l'autre sens, par petits pas, comme on descend une colline dans le brouillard en sentant la pente sous ses pieds. [Wikipédia](https://fr.wikipedia.org/wiki/Algorithme_du_gradient).

### Rétropropagation

Le mot a deux sens :

- **Dans un réseau**, le calcul des gradients, de la réponse vers l'entrée. [Pas à pas](../explanation/reseau-et-gradients.md#la-rétropropagation).
- **Dans MCTS**, la remontée d'un résultat le long des coups qui y ont mené. **Par exemple**, une victoire améliore la moyenne de chacun des coups joués pour l'obtenir.

### Lot

Un petit groupe d'exemples appris ensemble. En anglais, *batch*. **Par exemple**, 32 situations tirées au hasard dans les parties récentes.

### Mémoire

Les dernières situations rencontrées, où l'on pioche pour réviser. En anglais, *replay buffer*. **Par exemple**, les 5 000 dernières au morpion. Sans elle, le réseau oublie les anciennes parties en apprenant la dernière.

### Généraliser

Bien répondre à une situation jamais vue, parce qu'elle ressemble à d'autres. L'inverse est d'apprendre par cœur. **Par exemple**, le réseau trouve plus de 9 coups parfaits sur 10 dans des positions qu'on lui a cachées. [La mesure](../explanation/imitation.md).

### Bruit de Dirichlet

Un peu de hasard ajouté aux priors pendant l'entraînement, pour que le programme essaie aussi les coups que le réseau écarte. **Par exemple**, un coup à 2 % peut recevoir 40 % de bruit : avec une part de bruit d'un quart, il passe à 11,5 %. [La formule](formules.md#ajout-de-bruit-de-dirichlet-à-la-racine).

### Température

Le réglage du hasard au moment de jouer. **Par exemple**, si deux coups ont reçu 80 et 20 essais : à température 1, on joue le premier 8 fois sur 10 ; à température presque nulle, toujours. [La formule](formules.md#loss-function-dentrainement).

### Régularisation

Une petite pénalité sur les grands poids. Elle évite que le réseau s'accroche à quelques exemples. [Wikipédia](https://fr.wikipedia.org/wiki/R%C3%A9gularisation_(math%C3%A9matiques)).

### Graine

Le nombre de départ d'un générateur de hasard. Avec la même graine, on obtient le même hasard. **Par exemple**, « trois graines » veut dire que l'expérience a été refaite trois fois, pour vérifier que le résultat ne tient pas à la chance.

## La négociation

### Offres alternées

Chacun propose à son tour. **Par exemple** : « 8 pour moi, 2 pour toi. — Non, plutôt 5 et 5. — D'accord. » [Le modèle du projet](../explanation/negociation.md#le-modèle).

### BATNA

*Best Alternative To a Negotiated Agreement* : ce que vous ferez si la négociation échoue. C'est votre solution de repli. **Par exemple**, vous vendez une voiture, et un garage vous en offre déjà 4 000 € : refusez toute offre plus basse. Plus votre BATNA est bonne, plus vous pouvez être exigeant. [Wikipédia, en anglais](https://en.wikipedia.org/wiki/Best_alternative_to_a_negotiated_agreement).

### Actualisation

Ce que l'attente fait perdre. Un accord vaut moins demain qu'aujourd'hui. **Par exemple**, avec un facteur de 0,9, 100 € au tour suivant n'en valent que 90 aujourd'hui. Plus le facteur est proche de 1, plus on est patient. [Wikipédia](https://fr.wikipedia.org/wiki/Actualisation).

### Équilibre de Nash

Une situation où personne n'a intérêt à changer seul sa façon de faire. **Par exemple**, rouler à droite quand tout le monde roule à droite. [Wikipédia](https://fr.wikipedia.org/wiki/%C3%89quilibre_de_Nash).

### Équilibre parfait en sous-jeux

Un équilibre qui tient à **chaque étape**, même celles que l'on n'atteint jamais. Il élimine les menaces en l'air. **Par exemple**, « je refuserai toute offre sous 50 € » n'est pas crédible si, le moment venu, accepter 40 € vaut mieux que repartir sans rien. [Le calcul, pas à pas](../explanation/negociation.md#léquilibre-exact), [Wikipédia](https://fr.wikipedia.org/wiki/%C3%89quilibre_parfait_en_sous-jeux).

### Induction à rebours

Résoudre un problème en partant de la fin. **Par exemple** : que ferait l'autre à la dernière offre ? Sachant cela, que faire à l'avant-dernière ? Et ainsi de suite jusqu'à la première. [Wikipédia, en anglais](https://en.wikipedia.org/wiki/Backward_induction).

### Formule de Rubinstein

Le partage que trouvent deux négociateurs parfaits quand rien ne limite le nombre d'offres : c'est le plus patient qui obtient le plus. **Par exemple**, à patience égale (0,9), celui qui commence obtient 53 %. Si l'autre est pressé (0,6), il obtient 87 %. [La formule](formules.md#partage-de-rubinstein).

### Somme nulle

Ce que l'un gagne, l'autre le perd. **Par exemple**, le morpion. Une négociation n'est pas à somme nulle : un échec peut faire perdre les deux. [Wikipédia](https://fr.wikipedia.org/wiki/Jeu_%C3%A0_somme_nulle).

### Information parfaite

Chacun voit tout. **Par exemple**, les échecs. Au poker, ou face à un vendeur qui cache son prix minimum, l'information n'est pas parfaite.

### Ancrage

L'effet du premier nombre prononcé sur la suite. **Par exemple**, une première offre à 400 € pousserait le vendeur à revoir son prix à la baisse. L'effet est bien connu en psychologie, mais [n'apparaît pas à objet égal dans les données d'eBay](../explanation/vraies-negociations.md#lancrage-existe-t-il-). [Wikipédia](https://fr.wikipedia.org/wiki/Ancrage_(psychologie)).

### Prix minimum

Le prix sous lequel le vendeur préfère ne pas vendre. Il le garde secret. **Par exemple**, un vélo affiché 1 000 €, que son propriétaire laisserait à 700 €. On parle aussi de prix de réserve.

## Les mesures

### Règle de Bayes

Corriger ce que l'on croit à chaque nouvel indice. **Par exemple**, un vendeur qui descend vite à 850 € n'a sans doute pas un minimum de 950 € : cette possibilité devient moins probable, et les autres le deviennent plus. [Wikipédia](https://fr.wikipedia.org/wiki/Th%C3%A9or%C3%A8me_de_Bayes).

### Biais du survivant

L'erreur de ne regarder que ceux qui ont réussi. **Par exemple**, si l'on ne note que les ventes conclues, le vendeur semble ne jamais dire non. [Wikipédia](https://fr.wikipedia.org/wiki/Biais_des_survivants).

### Corrélation et cause

Deux choses peuvent aller ensemble sans que l'une provoque l'autre. **Par exemple**, les offres basses vont avec des vendeurs qui baissent leur prix, mais peut-être parce que ces objets étaient affichés trop cher.

### Surprise

La note d'un programme qui prédit des chances. Elle est petite si ce qui arrive était jugé probable. **Par exemple**, 0,69 pour un événement jugé probable à 50 %, 2,3 à 10 %, et 0 pour un devin. En anglais, *log loss*.

### Point

L'écart entre deux pourcentages. **Par exemple**, passer de 40 % à 42 % fait 2 points.

### Marge d'erreur

L'écart que le hasard seul peut expliquer. **Par exemple**, 13,2 % et 13,6 %, avec une marge de 0,4 point : on ne peut pas dire que le second est meilleur.
