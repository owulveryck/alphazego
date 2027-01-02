# Les mots du projet

Chaque mot technique de cette documentation, en quelques lignes, avec un exemple. Les liens mènent à des explications plus complètes. « Dans le code » mène à la documentation Go de ce qui y correspond.

## Décrire une décision

### Situation

Tout ce qu'il faut savoir pour continuer, à un moment donné. On dit aussi un **état**. **Par exemple**, dans l'achat d'un vélo : le prix affiché, votre offre et la réponse du vendeur, mais pas la couleur du vélo. [Le chapitre 1 du livre](../livre/chapitre1/index.html#questions). Dans le code : [`decision.State`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State).

### Acteur

Celui qui doit agir dans une situation. **Par exemple**, vous, puis le vendeur. Le même acteur peut agir deux fois de suite : le vendeur refuse, puis propose un autre prix. Le hasard peut aussi être un acteur, comme un dé. [Le chapitre 9 du livre](../livre/chapitre9/index.html). Dans le code : [`decision.ActorID`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#ActorID).

### Arbre de décision

Le dessin de tout ce qui peut arriver : une branche par choix, puis une branche par réponse, jusqu'aux fins. **Par exemple**, l'achat d'un vélo avec trois prix possibles donne [un arbre de onze fins](../livre/chapitre1/index.html#arbre). À ne pas confondre avec la méthode d'apprentissage du même nom. [Wikipédia](https://fr.wikipedia.org/wiki/Arbre_de_d%C3%A9cision).

### Algorithme

Une suite d'étapes à suivre pour arriver à un résultat. **Par exemple**, une recette de cuisine, ou la façon de poser une addition. [Wikipédia](https://fr.wikipedia.org/wiki/Algorithme).

### Structure de données

Une façon de réunir sous un seul nom des informations qui vont ensemble. En langage Go, c'est un `struct`. **Par exemple**, `Situation` réunit l'endroit où l'on en est, celui qui doit agir, ses choix et le gain. [Le chapitre 1 du livre](../livre/chapitre1/index.html#code), [Wikipédia](https://fr.wikipedia.org/wiki/Structure_de_donn%C3%A9es).

### Tableau et slice

Deux façons de ranger des valeurs à la suite, dans le langage Go. Copier un tableau copie les valeurs. Copier une *slice* ne copie que leur adresse : les deux copies désignent les mêmes valeurs. **Par exemple**, `[9]Player` est un tableau de neuf cases, et `[]Player` une slice. [Le chapitre 5 du livre](../livre/chapitre5/index.html#feuille), [le blog de Go](https://go.dev/blog/slices-intro) (en anglais).

### Niveau d'abstraction

Le choix des détails que l'on montre, et de ceux que l'on cache. **Par exemple**, pour explorer un jeu, MCTS demande « quels coups sont permis ? », sans savoir que le plateau a neuf cases. La même question peut alors servir pour un autre problème. [Le chapitre 5 du livre](../livre/chapitre5/index.html#questions).

### Interface

Dans le langage Go, une liste de questions, sans les réponses. Chaque type qui sait répondre à toutes l'*implémente*. **Par exemple**, `State` demande « qui doit agir ? » et « que peut-il faire ? » : le morpion y répond à sa façon, et une négociation à la sienne. Le moteur les pose sans savoir à qui. [Le chapitre 8 du livre](../livre/chapitre8/index.html#questions), [le tour de Go](https://go.dev/tour/methods/9) (en anglais).

### Package

Dans le langage Go, un dossier de code qui porte un seul concept, en entier. Il n'*exporte*, c'est-à-dire ne montre aux autres, que ce qu'il faut pour s'en servir. **Par exemple**, le package `mcts` du livre exporte `Search`, qui cherche, et cache les quatre gestes de la recherche. [Le chapitre 8 du livre](../livre/chapitre8/index.html#packages).

## La recherche

### MCTS

*Monte Carlo Tree Search*, la recherche arborescente Monte-Carlo. Le programme explore des suites de coups possibles, et revient plus souvent vers celles qui réussissent. **Par exemple**, au morpion, 800 essais suffisent à trouver que le centre est la seule bonne réponse à un coin, si un réseau entraîné le guide. [La page du projet](../explanation/mcts.md), [Wikipédia](https://fr.wikipedia.org/wiki/Recherche_arborescente_Monte-Carlo). Dans le code : [`mcts.NewMCTS`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#NewMCTS) et [`mcts.NewAlphaMCTS`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#NewAlphaMCTS).

### Itération

Un essai de la recherche : descendre dans l'arbre jusqu'à une situation nouvelle, l'évaluer, et retenir le résultat. **Par exemple**, « 200 itérations » veut dire que le programme a imaginé 200 suites avant de jouer un coup. Dans le code : [`mcts.MCTS.RunMCTS`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#MCTS.RunMCTS).

### Nœud, racine, enfant

L'arbre de recherche est fait de situations. La **racine** est la situation actuelle. Chaque coup mène à un **enfant**, qui a lui-même des enfants. **Par exemple**, après un coup au morpion, la racine a 8 enfants, un par case libre.

### Rollout

Une partie finie au hasard, pour se faire une idée d'une situation. **Par exemple**, si l'on gagne 70 parties au hasard sur 100 depuis une position, elle est sans doute bonne. AlphaZero s'en passe : un réseau donne directement son avis.

### Évaluateur

Celui à qui la recherche demande ce que vaut une situation, au lieu de finir la partie au hasard. **Par exemple**, devant un puzzle à moitié rangé, il dit « tu chauffes ». Ce peut être un calcul écrit à la main, ou un réseau de neurones. Dans le code : [`mcts.Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#Evaluator).

### Heuristique

Un avis simple, écrit à la main, qui donne une bonne idée sans être une certitude. **Par exemple**, au taquin, compter les nombres déjà à leur place. Une heuristique raisonnable peut pourtant égarer la recherche, si elle se trompe toujours dans le même sens. [Le chapitre 12 du livre](../livre/chapitre12/index.html) le montre, et [Wikipédia](https://fr.wikipedia.org/wiki/Heuristique) donne d'autres exemples.

### Récompense rare

Quand presque aucun essai n'arrive à un résultat dont on puisse apprendre. **Par exemple**, un puzzle à 16 coups de la solution : un essai au hasard sur 8 000 environ le range. La recherche avance alors dans le noir. [Le chapitre 10 du livre](../livre/chapitre10/index.html).

### Exploration et exploitation

Explorer, c'est essayer ce que l'on connaît mal. Exploiter, c'est insister sur ce qui marche. **Par exemple** : un nouveau restaurant, ou votre préféré ? Toute la recherche consiste à doser les deux. [Le problème du bandit manchot](https://fr.wikipedia.org/wiki/Probl%C3%A8me_du_bandit_manchot).

### UCB1

La formule qui choisit le prochain coup à essayer quand on ne sait rien : la moyenne obtenue, plus un bonus pour les coups peu essayés. [La formule et un exemple chiffré](formules.md#ucb1-upper-confidence-bound-1). Dans le code : [`mcts.NewMCTS`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#NewMCTS).

### PUCT

La formule d'AlphaZero. Comme UCB1, mais le bonus est plus grand pour les coups que le réseau conseille. [La formule et un exemple chiffré](formules.md#puct-polynomial-upper-confidence-trees). Dans le code : [`mcts.NewAlphaMCTS`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#NewAlphaMCTS).

### cpuct

Le réglage de la **curiosité** dans PUCT. Petit, la recherche insiste sur ce qui a déjà bien marché. Grand, elle essaie davantage les coups peu explorés. La valeur habituelle est 1,5.

**Par exemple**, après 100 essais, le coup A a une moyenne de 0,2 en 50 essais, et le réseau lui donnait 30 %. Le coup B n'a jamais été essayé, et le réseau lui donnait 2 % :

| cpuct | Score de A | Score de B | Prochain essai |
|---|---|---|---|
| 0,5 | 0,23 | 0,10 | A, encore |
| 1,5 | 0,29 | 0,30 | B, pour voir |

[La formule complète](formules.md#puct-polynomial-upper-confidence-trees). Dans le code : [`mcts.NewAlphaMCTS`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#NewAlphaMCTS) et [`selfplay.Config.Cpuct`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Config.Cpuct).

### Minimax

La façon de jouer parfaite dans un jeu où l'un gagne ce que l'autre perd : choisir le coup qui assure le meilleur résultat, même si l'adversaire répond au mieux. On part des fins, et l'on remonte : la plus grande note quand c'est à vous, la plus petite quand c'est à l'autre. **Par exemple**, au morpion, deux joueurs parfaits font toujours match nul. [Le chapitre 2 du livre](../livre/chapitre2/index.html#remonter), [Wikipédia](https://fr.wikipedia.org/wiki/Algorithme_minimax).

### Coup parfait

Un coup après lequel vous pouvez encore obtenir un aussi bon résultat qu'avant, même contre un adversaire qui ne se trompe jamais. Il peut y en avoir plusieurs. **Par exemple**, au morpion, les neuf cases du plateau vide sont des coups parfaits : le match nul reste assuré. [Le chapitre 2 du livre](../livre/chapitre2/index.html#parfait).

### Position

Un plateau que l'on peut rencontrer dans un jeu. Compter les positions donne une idée du travail à faire pour tout calculer. **Par exemple**, le morpion en a 5 478, et le go environ 10^170, un 1 suivi de 170 zéros. [Le chapitre 2 du livre](../livre/chapitre2/index.html#compter).

### Fonction récursive

Une fonction qui s'appelle elle-même. **Par exemple**, pour noter une situation, le minimax demande la note des situations suivantes, qui posent la même question aux leurs, jusqu'aux fins. [Le chapitre 2 du livre](../livre/chapitre2/index.html#code), [Wikipédia](https://fr.wikipedia.org/wiki/Algorithme_r%C3%A9cursif).

### Espace de jeu

Toutes les situations que l'on peut rencontrer dans un jeu, et les chemins qui mènent de l'une à l'autre. **Par exemple**, l'espace de jeu du morpion part du plateau vide, et contient 5 478 plateaux. Le MCTS en explore une partie. [Le chapitre 6 du livre](../livre/chapitre6/index.html#carnet).

### Moteur de jeu

Un programme qui joue une partie entière : à chaque tour, il cherche le meilleur coup, puis il le joue. **Par exemple**, le moteur du chapitre 6 relie le MCTS aux règles du morpion. [Le chapitre 6 du livre](../livre/chapitre6/index.html#gestes), [Wikipédia](https://fr.wikipedia.org/wiki/Moteur_d%27%C3%A9checs) pour les échecs.

### Arbitre

Un programme qui connaît tous les coups parfaits d'un jeu, et qui s'en sert pour noter un moteur. Il faut un jeu assez petit pour être calculé en entier. **Par exemple**, au morpion, l'arbitre donne 99,7 sur 100 au moteur du livre avec 1 000 essais par coup, et 40 à un joueur qui répond au hasard. [Le chapitre 7 du livre](../livre/chapitre7/index.html#arbitre).

### Transposition

Le même plateau, atteint par un autre chemin. **Par exemple**, au morpion, « croix en 1, rond en 5, croix en 9 » et « croix en 9, rond en 5, croix en 1 » mènent au même plateau. Partager une ligne entre deux chemins demande des précautions : le résultat peut remonter par le mauvais. [Le chapitre 7 du livre](../livre/chapitre7/index.html#erreur2), [Wikipédia](https://en.wikipedia.org/wiki/Transposition_table) (en anglais).

### Perft

Un test des règles d'un jeu, venu des programmes d'échecs : on compte toutes les suites de coups possibles, et l'on compare avec le nombre attendu. **Par exemple**, au morpion, il y a 9 premiers coups, 72 suites de deux coups, et 549 945 suites en tout. [Le chapitre 5 du livre](../livre/chapitre5/index.html#compter), [Chess Programming Wiki](https://www.chessprogramming.org/Perft) (en anglais).

## Le réseau de neurones

### Réseau de neurones

Une grande formule, faite de milliers de petites additions et multiplications, dont on règle les nombres pour qu'elle donne les bonnes réponses. **Par exemple**, celui du morpion reçoit 27 nombres qui décrivent le plateau, et donne une chance à chacune des 9 cases. [Le chapitre 15 du livre](../livre/chapitre15/index.html), qui en construit un pas à pas, [celui du projet](../explanation/reseau-et-gradients.md), [Wikipédia](https://fr.wikipedia.org/wiki/R%C3%A9seau_de_neurones_artificiels). Dans le code : [`neural.Network`](https://pkg.go.dev/github.com/owulveryck/alphazego/neural#Network).

### Policy

L'avis du réseau sur les coups : une chance pour chacun, 100 % en tout. **Par exemple** : 92 % pour le centre, 2 % pour un coin. Le livre l'appelle [l'instinct](../livre/chapitre13/index.html). Dans le code : [`mcts.Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#Evaluator).

### Value

L'avis du réseau sur la situation : un nombre entre -1 (défaite certaine) et 1 (victoire certaine). **Par exemple**, 0 au début d'un morpion, puisque deux bons joueurs font match nul. Dans le code : [`mcts.Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#Evaluator).

### Prior

La chance que la policy donne à un coup **avant** toute recherche. C'est un point de départ, que la recherche confirme ou corrige. **Par exemple**, un coup au prior de 2 % peut finir premier s'il donne de bons résultats.

### Couche cachée

Un étage de calcul entre l'entrée et la réponse. La première couche repère des motifs simples, la suivante les combine. **Par exemple**, « deux X alignés », puis « deux X alignés et la troisième case est libre ». Dans le code : [`neural.New`](https://pkg.go.dev/github.com/owulveryck/alphazego/neural#New).

### Poids

Les nombres réglables du réseau. Apprendre, c'est les ajuster. **Par exemple**, le réseau du morpion en a 2 442. Dans le code : [`neural.Network.Size`](https://pkg.go.dev/github.com/owulveryck/alphazego/neural#Network.Size).

### Softmax

Un calcul qui transforme des scores quelconques en chances, dont la somme fait 100 %. Les scores s'appellent des **logits**. **Par exemple**, 2, 1 et 0 deviennent 67 %, 24 % et 9 %. [Wikipédia](https://fr.wikipedia.org/wiki/Fonction_softmax).

### ReLU et tanh

Deux calculs très simples appliqués aux résultats des neurones. **ReLU** remplace les nombres négatifs par 0. **tanh** ramène tout entre -1 et 1. **Par exemple**, pour -3, ReLU donne 0 et tanh donne -0,995.

### Tenseur

Un tableau de nombres, à une, deux, trois dimensions ou plus. C'est ainsi que l'on décrit une situation à un réseau. **Par exemple**, un morpion est un tenseur de 3 plans de 3 × 3 cases : mes pièces, celles de l'autre, et qui doit jouer. Dans le code : [`board.Tensorizable`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board#Tensorizable).

### Convolution

Un petit calcul répété partout sur une grille, pour repérer le même motif où qu'il soit. **Par exemple**, un filtre de 3 × 3 cases qui reconnaît un coin, en haut comme en bas d'une image. AlphaGo s'en sert, pas le réseau de ce projet. [Wikipédia](https://fr.wikipedia.org/wiki/R%C3%A9seau_neuronal_convolutif).

## L'apprentissage

### Apprentissage supervisé

Apprendre d'exemples dont on connaît la bonne réponse. **Par exemple**, 33 millions d'offres faites sur eBay, avec ce que chaque vendeur a répondu. [Dans le projet](../explanation/bilan.md#comment-il-apprend), [Wikipédia](https://fr.wikipedia.org/wiki/Apprentissage_supervis%C3%A9).

### Apprentissage par renforcement

Apprendre en essayant, et en regardant ce que cela rapporte. Personne ne donne la bonne réponse. **Par exemple**, l'auto-jeu : le programme joue contre lui-même et garde ce qui réussit. [Dans le projet](../explanation/bilan.md#comment-il-apprend), [Wikipédia](https://fr.wikipedia.org/wiki/Apprentissage_par_renforcement).

### Apprentissage semi-supervisé

Apprendre de quelques exemples dont on connaît la réponse, et de beaucoup d'autres dont on l'ignore. **Par exemple**, 100 courriels classés à la main et 10 000 non classés. Ce projet ne s'en sert pas. [Wikipédia](https://fr.wikipedia.org/wiki/Apprentissage_semi-supervis%C3%A9).

### Auto-jeu

Le programme joue contre lui-même, et ses parties lui servent d'exemples. En anglais, *self-play*. **Par exemple**, 8 000 parties pour le morpion, sans jamais voir jouer un humain. [Le chapitre 14 du livre](../livre/chapitre14/index.html), [la page du projet](../explanation/auto-jeu.md). Dans le code : [`selfplay.Trainer`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Trainer).

### Perte

La note d'erreur du réseau sur un exemple : 0 serait parfait. En anglais, *loss*. **Par exemple**, s'il annonçait une victoire presque sûre et que la partie est perdue, la perte est grande. [La formule](formules.md#loss-function-dentrainement). Dans le code : [`neural.Network.Loss`](https://pkg.go.dev/github.com/owulveryck/alphazego/neural#Network.Loss).

### Gradient

Pour chaque poids, le sens dans lequel la perte augmente. Il suffit d'aller dans l'autre sens, par petits pas, comme on descend une colline dans le brouillard en sentant la pente sous ses pieds. [Le chapitre 15 du livre](../livre/chapitre15/index.html), [Wikipédia](https://fr.wikipedia.org/wiki/Algorithme_du_gradient). Dans le code : [`neural.Network.Train`](https://pkg.go.dev/github.com/owulveryck/alphazego/neural#Network.Train).

### Rétropropagation

Le mot a deux sens :

- **Dans un réseau**, le calcul des gradients, de la réponse vers l'entrée. [Pas à pas](../explanation/reseau-et-gradients.md#la-rétropropagation).
- **Dans MCTS**, la remontée d'un résultat le long des coups qui y ont mené. **Par exemple**, une victoire améliore la moyenne de chacun des coups joués pour l'obtenir.

### Lot

Un petit groupe d'exemples appris ensemble. En anglais, *batch*. **Par exemple**, 32 situations tirées au hasard dans les parties récentes. Dans le code : [`selfplay.MemoryConfig.Batch`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#MemoryConfig.Batch).

### Mémoire

Les dernières situations rencontrées, où l'on pioche pour réviser. En anglais, *replay buffer*. **Par exemple**, les 5 000 dernières au morpion. Sans elle, le réseau oublie les anciennes parties en apprenant la dernière. [Le chapitre 17 du livre](../livre/chapitre17/index.html#memoire). Dans le code : [`selfplay.Memory`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Memory).

### Généraliser

Bien répondre à une situation jamais vue, parce qu'elle ressemble à d'autres. L'inverse est d'apprendre par cœur. **Par exemple**, le réseau trouve plus de 9 coups parfaits sur 10 dans des positions qu'on lui a cachées. [Le chapitre 16 du livre](../livre/chapitre16/index.html), [la mesure](../explanation/imitation.md). Dans le code : [`imitation.Split`](https://pkg.go.dev/github.com/owulveryck/alphazego/exp/imitation#Split).

### Surapprentissage

Le défaut d'un réseau qui a retenu ses exemples au lieu d'en comprendre la raison. En anglais, *overfitting*. Il répond très bien à ce qu'il a étudié, et mal au reste. **Par exemple**, un premier réseau d'AlphaGo se trompait deux fois plus sur les positions nouvelles que sur celles qu'il connaissait. [Le chapitre 16 du livre](../livre/chapitre16/index.html#alphago), [Wikipédia](https://fr.wikipedia.org/wiki/Surapprentissage).

### Oubli catastrophique

Ce qui arrive à un réseau quand il apprend une leçon après l'autre, sans jamais revenir en arrière : chaque leçon efface une partie des précédentes. **Par exemple**, au morpion, il trouve 50 coups parfaits sur 100 avec des leçons données l'une après l'autre, et 97 avec les mêmes leçons mélangées. [Le chapitre 16 du livre](../livre/chapitre16/index.html#lecons), [Wikipédia, en anglais](https://en.wikipedia.org/wiki/Catastrophic_interference).

### Bruit de Dirichlet

Un peu de hasard ajouté aux priors pendant l'entraînement, pour que le programme essaie aussi les coups que le réseau écarte. **Par exemple**, un coup à 2 % peut recevoir 40 % de bruit : avec une part de bruit d'un quart, il passe à 11,5 %. [La formule](formules.md#ajout-de-bruit-de-dirichlet-à-la-racine). Dans le code : [`selfplay.Config.NoiseWeight`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Config.NoiseWeight) et [`selfplay.Config.NoiseAlpha`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Config.NoiseAlpha).

### Température

Le réglage du hasard au moment de jouer. **Par exemple**, si deux coups ont reçu 80 et 20 essais : à température 1, on joue le premier 8 fois sur 10 ; à température presque nulle, toujours. [La formule](formules.md#loss-function-dentrainement).

### Régularisation

Une petite pénalité sur les grands poids. Elle évite que le réseau s'accroche à quelques exemples. [Wikipédia](https://fr.wikipedia.org/wiki/R%C3%A9gularisation_(math%C3%A9matiques)). Dans le code : [`neural.Network.Train`](https://pkg.go.dev/github.com/owulveryck/alphazego/neural#Network.Train).

### Graine

Le nombre de départ d'un générateur de hasard. Avec la même graine, on obtient le même hasard. **Par exemple**, « trois graines » veut dire que l'expérience a été refaite trois fois, pour vérifier que le résultat ne tient pas à la chance.

## La négociation

### Négociation et contre-proposition

Une conversation où chacun propose à son tour, jusqu'à un accord ou jusqu'au départ de l'un des deux. Répondre par un autre prix, c'est faire une **contre-proposition**. **Par exemple**, vous offrez 700 €, le vendeur contre-propose 850 €, et c'est de nouveau à vous. [Le chapitre 1 du livre](../livre/chapitre1/index.html).

### Offres alternées

Chacun propose à son tour. **Par exemple** : « 8 pour moi, 2 pour toi. — Non, plutôt 5 et 5. — D'accord. » [Le modèle du projet](../explanation/negociation.md#le-modèle). Dans le code : [`negotiation.Negotiation`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/negotiation#Negotiation).

### Information complète

Quand chacun sait tout de l'autre : ce qu'il peut faire, et ce qu'il y gagne. On peut alors calculer sa réponse. **Par exemple**, si vous savez qu'il a 150 € ailleurs, vous savez qu'il refusera 100 €. S'il cache cette somme, l'information est incomplète, et il faut deviner. [Le chapitre 11 du livre](../livre/chapitre11/index.html), et [Wikipédia, en anglais](https://en.wikipedia.org/wiki/Complete_information).

### BATNA

*Best Alternative To a Negotiated Agreement* : ce que vous ferez si la négociation échoue. C'est votre solution de repli, et l'on dit aussi MESORE en français. **Par exemple**, vous vendez une voiture, et un garage vous en offre déjà 4 000 € : refusez toute offre plus basse. Plus votre BATNA est bonne, plus vous pouvez être exigeant. [Wikipédia, en anglais](https://en.wikipedia.org/wiki/Best_alternative_to_a_negotiated_agreement). Dans le code : [`negotiation.Params.BATNA`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/negotiation#Params.BATNA).

### Actualisation

Ce que l'attente fait perdre. Un accord vaut moins demain qu'aujourd'hui. **Par exemple**, avec un facteur de 0,9, 100 € au tour suivant n'en valent que 90 aujourd'hui. Plus le facteur est proche de 1, plus on est patient. [Wikipédia](https://fr.wikipedia.org/wiki/Actualisation). Dans le code : [`negotiation.Params.Discount`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/negotiation#Params.Discount).

### Équilibre de Nash

Une situation où personne n'a intérêt à changer seul sa façon de faire. **Par exemple**, rouler à droite quand tout le monde roule à droite. [Wikipédia](https://fr.wikipedia.org/wiki/%C3%89quilibre_de_Nash).

### Équilibre parfait en sous-jeux

Un équilibre **sans bluff** : à chaque étape, chacun fait ce qui lui rapporte le plus à ce moment-là, quoi qu'il ait annoncé avant. **Par exemple**, un vendeur prévient : « jamais sous 50 € ». Le soir venu, on lui en propose 40, et personne d'autre n'en veut. Il acceptera, et un acheteur qui l'a compris ne croit pas à sa menace. [Le calcul, pas à pas](../explanation/negociation.md#léquilibre-exact), [Wikipédia](https://fr.wikipedia.org/wiki/%C3%89quilibre_parfait_en_sous-jeux). Dans le code : [`negotiation.Negotiation.Equilibrium`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/negotiation#Negotiation.Equilibrium).

### Induction à rebours

Résoudre un problème en partant de la fin. **Par exemple** : que ferait l'autre à la dernière offre ? Sachant cela, que faire à l'avant-dernière ? Et ainsi de suite jusqu'à la première. [Wikipédia, en anglais](https://en.wikipedia.org/wiki/Backward_induction). Dans le code : [`negotiation.Negotiation.Equilibrium`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/negotiation#Negotiation.Equilibrium).

### Formule de Rubinstein

Le partage que trouvent deux négociateurs parfaits quand rien ne limite le nombre d'offres : c'est le plus patient qui obtient le plus. **Par exemple**, à patience égale (0,9), celui qui commence obtient 53 %. Si l'autre est pressé (0,6), il obtient 87 %. [La formule](formules.md#partage-de-rubinstein).

### Formule du vendeur

La règle inventée qui fait répondre le vendeur simulé : quel prix il demande, et le risque qu'il s'en aille. Elle a sept réglages, ses **habitudes**. **Par exemple**, affiché à 1 000 € avec un minimum secret de 800 €, il répond 900 € à une offre de 400 €, avec 30 % de risque de partir. [La formule](formules.md#formule-du-vendeur), [pas à pas](../explanation/vendeur-inconnu.md#la-formule-du-vendeur-pas-à-pas). Dans le code : [`haggling.Habits`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/haggling#Habits).

### Somme nulle

Ce que l'un gagne, l'autre le perd. **Par exemple**, le morpion. Une négociation n'est pas à somme nulle : un échec peut faire perdre les deux. [Le chapitre 17 du livre](../livre/chapitre17/index.html#suite), [Wikipédia](https://fr.wikipedia.org/wiki/Jeu_%C3%A0_somme_nulle).

### Information parfaite

Chacun voit tout. **Par exemple**, les échecs. Au poker, ou face à un vendeur qui cache son prix minimum, l'information n'est pas parfaite.

### Ancrage

L'effet du premier nombre prononcé sur la suite. **Par exemple**, une première offre à 400 € pousserait le vendeur à revoir son prix à la baisse. L'effet est bien connu en psychologie, mais [n'apparaît pas à objet égal dans les données d'eBay](../explanation/vraies-negociations.md#lancrage-existe-t-il-). [Wikipédia](https://fr.wikipedia.org/wiki/Ancrage_(psychologie)). Dans le code : [`haggling.Habits.Anchoring`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/haggling#Habits.Anchoring).

### Prix minimum

Le prix sous lequel le vendeur préfère ne pas vendre. Il le garde secret. **Par exemple**, un vélo affiché 1 000 €, que son propriétaire laisserait à 700 €. On parle aussi de prix de réserve. Dans le code : [`haggling.Habits.Floor`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/haggling#Habits.Floor).

## Les mesures

### Règle de Bayes

Corriger ce que l'on croit à chaque nouvel indice. **Par exemple**, un vendeur qui descend vite à 850 € n'a sans doute pas un minimum de 950 € : cette possibilité devient moins probable, et les autres le deviennent plus. [Wikipédia](https://fr.wikipedia.org/wiki/Th%C3%A9or%C3%A8me_de_Bayes). Dans le code : [`haggling.Profile.Learn`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/haggling#Profile.Learn).

### Biais du survivant

L'erreur de ne regarder que ceux qui ont réussi. **Par exemple**, si l'on ne note que les ventes conclues, le vendeur semble ne jamais dire non. [Wikipédia](https://fr.wikipedia.org/wiki/Biais_des_survivants). Dans le code : [`sellers.DealsOnly`](https://pkg.go.dev/github.com/owulveryck/alphazego/exp/sellers#DealsOnly).

### Corrélation et cause

Deux choses peuvent aller ensemble sans que l'une provoque l'autre. **Par exemple**, les offres basses vont avec des vendeurs qui baissent leur prix, mais peut-être parce que ces objets étaient affichés trop cher. Pour connaître la cause, on compare [des exemplaires identiques](../explanation/vraies-negociations.md#quelle-première-offre-rapporte-vraiment-le-plus-), ou l'on tire au sort.

### Banc d'essai

Un monde inventé, dont on connaît la vérité, pour vérifier une méthode avant de lui faire confiance. **Par exemple**, on y oblige tous les acheteurs à offrir 50 %, et l'on regarde si la mesure retrouve ce résultat. [Dans le projet](../explanation/vraies-negociations.md#peut-on-croire-cette-mesure-).

### Surprise

La note d'un programme qui prédit des chances. Elle est petite si ce qui arrive était jugé probable. **Par exemple**, 0,69 pour un événement jugé probable à 50 %, 2,3 à 10 %, et 0 pour un devin. En anglais, *log loss*. Dans le code : [`realseller.Surprise`](https://pkg.go.dev/github.com/owulveryck/alphazego/exp/realseller#Surprise).

### Point

L'écart entre deux pourcentages. **Par exemple**, passer de 40 % à 42 % fait 2 points.

### Marge d'erreur

L'écart que le hasard seul peut expliquer. On l'écrit après « ± », et la vérité s'éloigne rarement de plus de deux fois la marge. **Par exemple**, -1,0 ± 1,6 point : la vérité est sans doute entre -4,2 et +2,2, on ne sait donc pas si c'est un gain ou une perte. Dans le code : [`realseller.Measure.Margin`](https://pkg.go.dev/github.com/owulveryck/alphazego/exp/realseller#Measure.Margin).
