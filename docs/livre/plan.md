# Plan du livre « Décider : du joueur au négociateur »

**Titre provisoire** : *Décider : du joueur au négociateur. Construire une machine apprenante, brique par brique, avec les principes d'AlphaZero.*

Ceci est un plan de travail, à côté du [sommaire du livre](README.md). [L'introduction](introduction/index.html) et dix-sept chapitres sont écrits, en brouillon : [le chapitre 1, « Qu'est-ce qu'une décision ? »](chapitre1/index.html), [le chapitre 2, « Tout calculer, et pourquoi cela ne suffit pas »](chapitre2/index.html), [le chapitre 3, « Essayer pour savoir »](chapitre3/index.html), [le chapitre 4, « Un arbre qui pousse »](chapitre4/index.html), [le chapitre 5, « Écrire les règles du morpion »](chapitre5/index.html), [le chapitre 6, « Le programme joue »](chapitre6/index.html), [le chapitre 7, « Il joue, mais joue-t-il bien ? »](chapitre7/index.html), [le chapitre 8, « Cinq questions suffisent »](chapitre8/index.html), [le chapitre 9, « Qui décide ? »](chapitre9/index.html), [le chapitre 10, « Seul face au puzzle »](chapitre10/index.html), [le chapitre 11, « Partager 1 000 € »](chapitre11/index.html), [le chapitre 12, « Demander un avis »](chapitre12/index.html), [le chapitre 13, « Écouter l'instinct, puis vérifier »](chapitre13/index.html), [le chapitre 14, « Jouer contre soi-même »](chapitre14/index.html), [le chapitre 15, « Un réseau de neurones, sans bibliothèque »](chapitre15/index.html), [le chapitre 16, « Apprendre n'est pas retenir »](chapitre16/index.html), et [le chapitre 17, « Sans professeur »](chapitre17/index.html).

## L'idée

Un vélo est affiché 1 000 €. Quel prix proposer ? Le livre pose cette question à la première page et y répond à la dernière. Entre les deux, le lecteur construit tout ce qu'il faut pour y répondre, en partant d'un dossier vide.

Une règle tient le récit : **aucune brique n'arrive avant que son absence n'ait fait échouer la précédente**. Chaque chapitre se termine donc par une limite, mesurée quand c'est possible, et le suivant s'en occupe.

**Pour qui ?** Une personne qui sait lire du Go. Aucune connaissance en intelligence artificielle ou en économie n'est nécessaire : chaque mot technique est expliqué à sa première apparition, avec un exemple.

| Partie | La question | Ce qui manque à la fin |
|---|---|---|
| [I. Décider](#partie-i--décider) | Qu'est-ce qu'une décision ? | On ne peut pas tout calculer |
| [II. MCTS](#partie-ii--mcts) | Comment choisir sans tout calculer ? | L'algorithme n'existe que sur le papier |
| [III. Le jeu](#partie-iii--le-jeu) | Est-ce que cela marche ? | Le moteur ne connaît que le morpion |
| [IV. L'abstraction](#partie-iv--labstraction) | Qu'est-ce que la recherche a besoin de savoir ? | Rien ne prouve que l'abstraction tienne |
| [V. Premiers essais hors du morpion](#partie-v--premiers-essais-hors-du-morpion) | Le même moteur sert-il ailleurs ? | Le hasard ne suffit plus pour juger une situation |
| [VI. L'évaluateur](#partie-vi--lévaluateur) | Comment donner un avis à la recherche ? | Il faut écrire cet avis à la main |
| [VII. Apprendre](#partie-vii--apprendre) | Le programme peut-il trouver cet avis seul ? | Au morpion, ce que l'un gagne, l'autre le perd |
| [VIII. Négocier](#partie-viii--négocier) | Peut-il apprendre à négocier ? | Le vendeur est inventé |
| [IX. Le monde réel](#partie-ix--le-monde-réel) | Et face à de vrais vendeurs ? | Un essai avec de vrais acheteurs |

Sous chaque chapitre, la ligne *Matière* indique ce qui existe déjà dans le dépôt.

## Introduction : un vélo à 1 000 €

[Lire le brouillon de l'introduction](introduction/index.html)

**Dans cette introduction, nous allons voir comment** une question ordinaire, « combien proposer ? », cache un problème difficile. Une offre trop haute coûte de l'argent, une offre trop basse peut faire fuir le vendeur, et la bonne réponse dépend de ce qu'il dira ensuite.

**À la fin de l'introduction, vous aurez** la carte du voyage : un programme qui joue au morpion, puis qui apprend seul à y jouer, puis qui négocie. Vous saurez aussi ce que le livre ne promet pas : rien ne montre encore que ses conseils battent une règle simple.

**Vers le chapitre 1.** Avant de chercher la bonne offre, il faut savoir ce que l'on cherche. Le vélo, une partie de morpion et un puzzle ont un point commun : dans les trois cas, quelqu'un doit décider, puis vivre avec la suite.

*Matière : [l'animation « Le prix caché »](../animation/README.md), [le bilan](../explanation/bilan.md).*

## Partie I : Décider

### Chapitre 1. Qu'est-ce qu'une décision ?

[Lire le brouillon du chapitre](chapitre1/index.html)

**Dans ce chapitre, nous allons voir comment** décrire une décision avec cinq questions : où en est-on, qui doit agir, que peut-il faire, est-ce fini, et qu'a-t-on gagné ? Nous les poserons au morpion, au taquin (le puzzle où l'on fait glisser des cases) et à l'achat du vélo. Le plus important est l'enchaînement : une décision se juge à ce qu'elle rend possible ensuite.

**À la fin du chapitre, vous aurez** une grille remplie pour ces trois problèmes, et une quatrième pour un problème à vous. Vous saurez dessiner l'**arbre** d'une décision : une branche par choix, puis une branche par réponse.

**Vers le chapitre 2.** Une fois l'arbre dessiné, il suffirait de regarder toutes les fins et de remonter vers la meilleure. Essayons.

*Matière : [un framework générique de décision](../explanation/framework-generique.md). Le programme de l'arbre est dans `livre/chapitre01`.*

### Chapitre 2. Tout calculer, et pourquoi cela ne suffit pas

[Lire le brouillon du chapitre](chapitre2/index.html)

**Dans ce chapitre, nous allons voir comment** trouver le meilleur coup en partant de la fin, en supposant que l'autre joue toujours au mieux. C'est le [minimax](../reference/glossaire.md#minimax). Nous le ferons à la main sur une fin de partie de morpion où il reste trois cases.

**À la fin du chapitre, vous aurez** la définition d'un coup parfait, qui servira à noter tous les programmes du livre. Vous aurez aussi compté : le morpion se calcule en entier, le jeu de go jamais, avec ses 10^170 positions environ.

**Vers le chapitre 3.** Si l'on ne peut pas regarder toutes les suites, il faut en choisir quelques-unes. Lesquelles ? C'est la question que l'on se pose devant les restaurants d'une ville inconnue.

*Matière : [AlphaGo et les réseaux de neurones](../explanation/alphago-et-reseaux-de-neurones.md) pour les ordres de grandeur. Le programme du minimax est dans `livre/chapitre02`.*

## Partie II : MCTS

### Chapitre 3. Essayer pour savoir

[Lire le brouillon du chapitre](chapitre3/index.html)

**Dans ce chapitre, nous allons voir comment** estimer la valeur d'un choix par des essais au hasard, puis comment répartir ces essais. Faut-il retourner au meilleur restaurant connu, ou en tenter un nouveau ? La formule [UCB1](../reference/glossaire.md#ucb1) tranche : elle ajoute à la moyenne obtenue un bonus pour ce que l'on connaît mal. Par exemple, après 100 essais, un choix à 40 % de réussite essayé 10 fois passe avant un choix à 60 % essayé 60 fois.

**À la fin du chapitre, vous aurez** un petit programme qui choisit entre dix restaurants, et la fonction UCB1 en quelques lignes de Go, celle que le moteur utilisera.

**Vers le chapitre 4.** Un restaurant est un choix unique. Dans une partie, chaque choix en ouvre d'autres. Il faut donc appliquer cette idée à chaque étage d'un arbre.

*Matière : [UCB1 et son exemple chiffré](../reference/formules.md#ucb1-upper-confidence-bound-1). Le programme des restaurants est dans `livre/chapitre03`.*

### Chapitre 4. Un arbre qui pousse

[Lire le brouillon du chapitre](chapitre4/index.html)

**Dans ce chapitre, nous allons voir comment** [MCTS](../reference/glossaire.md#mcts), la recherche arborescente Monte Carlo, répète quatre gestes : descendre vers une branche prometteuse, y ajouter un coup, finir la partie au hasard, puis remonter le résultat. Nous déroulerons les premiers essais à la main, compteurs compris.

**À la fin du chapitre, vous aurez** exécuté l'algorithme sur le papier. Vous saurez pourquoi il se rapproche du coup parfait quand on lui laisse du temps, et pourquoi on peut l'arrêter à tout moment.

**Vers le chapitre 5.** Sur le papier, tout marche. Pour en faire un programme, il manque des règles à explorer. Prenons les plus simples possibles.

*Matière : [l'algorithme MCTS](../explanation/mcts.md). Le programme, une petite maison où deux joueurs ouvrent des portes, est dans `livre/chapitre04`.*

## Partie III : Le jeu

### Chapitre 5. Écrire les règles du morpion

[Lire le brouillon du chapitre](chapitre5/index.html)

**Dans ce chapitre, nous allons voir comment** traduire des règles en Go : le plateau, les coups permis, et la fin de la partie. Un détail compte plus que les autres : jouer un coup crée un nouveau plateau, sans toucher à l'ancien. Sinon, les branches de l'arbre se mélangeraient.

**À la fin du chapitre, vous aurez** un morpion testé, auquel deux personnes peuvent jouer dans un terminal.

**Vers le chapitre 6.** Les règles savent dire ce qui est permis, pas ce qui est bon. C'est le travail de l'algorithme du chapitre 4.

*Matière : [le morpion pas à pas](../tutorials/morpion-pas-a-pas.md), à alléger : ici, l'interface `State` n'existe pas encore. Le programme est dans `livre/chapitre05`.*

### Chapitre 6. Le programme joue

[Lire le brouillon du chapitre](chapitre6/index.html)

**Dans ce chapitre, nous allons voir comment** écrire les quatre gestes de MCTS en Go, une fonction chacun. Pour aller au plus simple, le moteur est écrit pour le morpion, et pour lui seul.

**À la fin du chapitre, vous aurez** un adversaire. Il ne contient aucune stratégie de morpion, et pourtant il bloque vos alignements.

**Vers le chapitre 7.** Il a l'air de bien jouer. Mais « avoir l'air » n'est pas une mesure, et une recherche fausse joue souvent des coups raisonnables.

*Matière : le package [`mcts`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts), dans une version réduite. Le programme est dans `livre/chapitre06`.*

### Chapitre 7. Il joue, mais joue-t-il bien ?

[Lire le brouillon du chapitre](chapitre7/index.html)

**Dans ce chapitre, nous allons voir comment** vérifier une recherche. Nous partirons de deux vraies erreurs de ce projet, corrigées en mars 2026. La première donnait la victoire au mauvais joueur : à celui dont c'est le tour, au lieu de celui qui vient de jouer. La seconde partageait un même nœud entre plusieurs chemins, et le résultat remontait par le mauvais. Avec la première, le programme compilait et tournait sans rien signaler. Le projet s'est pourtant arrêté deux ans, sur un commit nommé « event worse ».

**À la fin du chapitre, vous aurez** un arbitre : le calcul complet du morpion, qui connaît tous les coups parfaits. Il donne sa note au moteur : 93 % de coups parfaits avec seulement 30 essais, sur les positions où l'on peut se tromper. Et trois règles pour repérer une erreur, même quand il n'y aura plus d'arbitre.

**Vers le chapitre 8.** Le moteur est juste. Mais il est rempli de détails du morpion, et le vélo n'a pas neuf cases. Faut-il tout réécrire ?

*Matière : les commits [`cba5ed2`](https://github.com/owulveryck/alphazego/commit/cba5ed2) et [`3c55fa9`](https://github.com/owulveryck/alphazego/commit/3c55fa9), [les positions et les coups parfaits](https://pkg.go.dev/github.com/owulveryck/alphazego/exp/imitation). Le code de la première erreur est dans l'historique. La seconde n'est connue que par le message du second commit : elle est reconstituée. Le programme est dans `livre/chapitre07`.*

## Partie IV : L'abstraction

### Chapitre 8. Cinq questions suffisent

[Lire le brouillon du chapitre](chapitre8/index.html)

**Dans ce chapitre, nous allons voir comment** relire le moteur en cherchant ce qu'il demande vraiment au morpion. La réponse tient en quatre méthodes, l'interface `State` : comment reconnaître cette situation, qui doit agir, quelles sont les suites, et est-ce fini, avec quel gagnant. ([Celle du vrai projet](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State) en a une de plus, qui vient d'agir : c'est le sujet du chapitre 9.) La grille du chapitre 1 est devenue du code.

**À la fin du chapitre, vous aurez** deux packages qui s'ignorent, les règles d'un côté et la recherche de l'autre. Les épreuves des chapitres 6 et 7 donnent les mêmes résultats, au chiffre près. Et le même moteur joue à un autre jeu, un escalier à monter.

**Vers le chapitre 9.** Une trace du morpion résiste. Pour savoir qui vient de jouer, le moteur calculait `3 - joueur`. Cela suppose deux joueurs, qui jouent chacun leur tour.

*Matière : [un framework générique de décision](../explanation/framework-generique.md), le commit [`46f9ef2`](https://github.com/owulveryck/alphazego/commit/46f9ef2). Le programme est dans `livre/chapitre08`.*

### Chapitre 9. Qui décide ?

[Lire le brouillon du chapitre](chapitre9/index.html)

**Dans ce chapitre, nous allons voir comment** remplacer « le joueur » par « l'acteur », un simple numéro : l'[`ActorID`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#ActorID). C'est au problème, et non au moteur, de dire qui [vient d'agir](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.PreviousActor). Il peut y avoir un seul acteur, deux, ou davantage, et le même peut agir deux fois de suite. Un morpion où chacun pose deux signes le montre : l'ancien moteur y plafonne à 65 bons coups sur 100, le nouveau arrive à 100.

**À la fin du chapitre, vous aurez** un moteur qui ne sait ni combien ils sont, ni dans quel ordre ils agissent. Il sait seulement à qui attribuer une victoire.

**Vers le chapitre 10.** Une abstraction tirée d'un seul exemple n'est qu'une promesse. Pour la tenir, il faut un problème qui ne ressemble pas au morpion.

*Matière : [qu'est-ce qu'un ActorID ?](../explanation/agent.md), le commit [`b308e53`](https://github.com/owulveryck/alphazego/commit/b308e53). Le programme est dans `livre/chapitre09`.*

## Partie V : Premiers essais hors du morpion

### Chapitre 10. Seul face au puzzle

[Lire le brouillon du chapitre](chapitre10/index.html)

**Dans ce chapitre, nous allons voir comment** brancher le taquin sur le moteur sans y changer une ligne. Il n'y a plus d'adversaire : un seul acteur, et une limite de coups pour que les parties au hasard se terminent.

**À la fin du chapitre, vous aurez** un programme qui range les petits puzzles, et une mesure de sa limite. Voici les puzzles résolus sur 30, en 50 coups au plus et avec 2 000 essais par coup :

| Plateau | Mélangé par 15 glissements | Par 40 glissements | Par 100 glissements |
|---|---|---|---|
| 3 × 2 | 30 | 30 | 29 |
| 3 × 3 | 30 | 23 | 10 |
| 5 × 5 | 27 | 6 | 0 |

Ce qui compte est la distance, le plus petit nombre de coups pour ranger le puzzle. À 12 coups, le moteur en range 27 sur 30, à 16 coups 9, et à 20 coups aucun. Dix fois plus d'essais permettent d'aller environ quatre coups plus loin.

**Vers le chapitre 11.** Quand la solution est loin, une partie au hasard ne la rencontre presque jamais : la recherche avance dans le noir. Il lui manque un évaluateur, quelqu'un pour dire « tu chauffes ». Avant de le lui donner, il faut savoir quelle question lui poser, et pour cela confier au moteur une négociation : deux personnes à mettre d'accord.

*Matière : le package [`taquin`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board/samples/taquin). Le programme est dans `livre/chapitre10`.*

### Chapitre 11. Partager 1 000 €

[Lire le brouillon du chapitre](chapitre11/index.html)

**Dans ce chapitre, nous allons voir comment** décrire une première négociation : A propose un partage, B accepte, ou refuse et propose à son tour. Sans accord, chacun se rabat sur son autre option, sa [BATNA](../reference/glossaire.md#batna). Par exemple, un autre client qui rapporterait 150 €. L'abstraction tient, même quand la même personne refuse puis propose.

**À la fin du chapitre, vous aurez** un problème bien décrit et un échec net. Le moteur a 10 000 essais pour choisir entre onze partages, et il essaie chacun 909 ou 910 fois : il n'a aucune préférence. Pour lui, gagner 800 € ou 200 €, c'est toujours « match nul ».

**Vers le chapitre 12.** Au taquin, les essais au hasard ne trouvent rien. Ici, ils trouvent, mais le moteur ne sait pas lire le résultat. Les deux échecs ont le même remède : il faut quelqu'un pour dire ce que vaut une situation. La question à lui poser n'est pas « qui a gagné ? », mais « combien cette situation vaut-elle, pour chacun ? ».

*Matière : [négocier avec MCTS](../explanation/negociation.md#relier-la-négociation-au-moteur), le package [`negotiation`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/negotiation). Le programme est dans `livre/chapitre11`.*

## Partie VI : L'évaluateur

### Chapitre 12. Demander un avis

[Lire le brouillon du chapitre](chapitre12/index.html)

**Dans ce chapitre, nous allons voir comment** remplacer la partie au hasard par un avis. L'interface [`Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#Evaluator) en demande deux : ce que chacun peut espérer d'une situation (la [value](../reference/glossaire.md#value)), et quels coups essayer d'abord (la [policy](../reference/glossaire.md#policy)). Une interface voisine, [`TerminalEvaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#TerminalEvaluator), note les fins : 800 € valent enfin plus que 200 €.

**À la fin du chapitre, vous aurez** un moteur qui négocie : avec un évaluateur qui compte l'argent, il propose 700 €, puis 800 € si on lui laisse un million d'essais. Et une surprise au taquin : deux avis raisonnables, écrits à la main, font moins bien que le hasard, car ils se trompent toujours dans le même sens. Un avis qui se trompe au hasard, lui, suffit.

**Vers le chapitre 13.** La recherche reçoit maintenant deux avis, mais UCB1 ne sait se servir que du premier : il essaie encore chaque coup au moins une fois, même le plus absurde. Il faut une autre formule pour descendre dans l'arbre.

*Matière : [implémenter un Evaluator](../how-to/implementer-evaluator.md). Le programme est dans `livre/chapitre12`.*

### Chapitre 13. Écouter l'instinct, puis vérifier

[Lire le brouillon du chapitre](chapitre13/index.html)

**Dans ce chapitre, nous allons voir comment** la formule [PUCT](../reference/glossaire.md#puct) donne plus d'essais aux coups conseillés, puis de moins en moins à mesure qu'on les connaît. C'est la formule d'AlphaZero, et le chapitre raconte aussi le chemin qui y mène depuis AlphaGo, en 2016.

**À la fin du chapitre, vous aurez** toute la structure d'AlphaGo, la recherche, l'évaluation et l'instinct, et le second mode du moteur, [`NewAlphaMCTS`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#NewAlphaMCTS). Sur le partage à une seule offre, même sans instinct, il consacre 9 505 essais sur 10 000 à l'offre de 700 €, contre 7 546 au chapitre 12. Au morpion, un mauvais conseil lui coûte cher avec 10 essais, et plus rien avec 100.

**Vers le chapitre 14.** Un bon avis change tout, mais qui l'écrit ? Il faudrait un expert par problème. Or la recherche joue mieux que l'avis qu'elle reçoit, puisqu'elle le vérifie. Et si elle devenait le professeur ?

*Matière : [de MCTS à AlphaZero](../explanation/de-mcts-a-alphazero.md), [AlphaGo et les réseaux de neurones](../explanation/alphago-et-reseaux-de-neurones.md). Le programme est dans `livre/chapitre13`.*

## Partie VII : Apprendre

### Chapitre 14. Jouer contre soi-même

[Lire le brouillon du chapitre](chapitre14/index.html)

**Dans ce chapitre, nous allons voir comment** le programme tire ses propres leçons, au lieu de suivre un instinct écrit à la main. C'est l'[auto-jeu](../reference/glossaire.md#auto-jeu). Il joue les deux camps, note dans un cahier ce que la recherche a préféré et qui a gagné, puis s'en sert à la partie suivante. Le cahier est une [`Table`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Table), avec une page par situation.

**À la fin du chapitre, vous aurez** la boucle complète d'AlphaZero, sans aucun réseau de neurones. Après 1 500 parties, le cahier seul, sans recherche, fait match nul contre lui-même au morpion. Sans un peu de hasard mêlé à l'instinct, trois cahiers sur huit s'enferment dans une erreur ; avec un quart de hasard, aucun.

**Vers le chapitre 15.** Là où il a une page, le cahier trouve 99 coups parfaits sur 100. Sur les plateaux sans page, il reste à 43, à peine mieux qu'avant de jouer. Il a retenu, il n'a pas compris.

*Matière : [l'auto-jeu](../explanation/auto-jeu.md), le package [`selfplay`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay). Le programme est dans `livre/chapitre14`.*

### Chapitre 15. Un réseau de neurones, sans bibliothèque

[Lire le brouillon du chapitre](chapitre15/index.html)

**Dans ce chapitre, nous allons voir comment** remplacer le cahier par un calcul. Nous commençons par un seul neurone, qui apprend le prix de vélos d'occasion. Un [réseau de neurones](../reference/glossaire.md#réseau-de-neurones) est une formule à beaucoup de nombres réglables, 2 442 pour le morpion. Apprendre, c'est les corriger un peu à chaque leçon, dans le sens qui réduit l'erreur : ce sens s'appelle le [gradient](../reference/glossaire.md#gradient).

**À la fin du chapitre, vous aurez** un réseau écrit en Go pur, lisible en entier, et un test qui vérifie chaque gradient. Ce test compte autant que le réseau : un gradient faux n'empêche pas le programme de tourner, il le fait mal apprendre en silence. Avec un signe inversé, 340 nombres sur 2 442 sont mal corrigés, et pourtant l'erreur descend jusqu'à zéro.

**Vers le chapitre 16.** Le réseau a retenu une page du cahier, et cette leçon a changé ses réponses sur tous les autres plateaux. Est-ce un danger, ou une chance ? Avant de le laisser apprendre seul, donnons-lui un professeur que nous connaissons déjà : le cahier entier.

*Matière : [un réseau et ses gradients](../explanation/reseau-et-gradients.md), le package [`neural`](https://pkg.go.dev/github.com/owulveryck/alphazego/neural). Le programme est dans `livre/chapitre15`.*

### Chapitre 16. Apprendre n'est pas retenir

[Lire le brouillon du chapitre](chapitre16/index.html)

**Dans ce chapitre, nous allons voir comment** vérifier qu'un réseau [généralise](../reference/glossaire.md#généraliser), c'est-à-dire qu'il répond bien à des questions jamais posées. Le cahier du chapitre 14 devient le professeur du réseau. Puis on interroge l'élève sur des plateaux que le cahier n'a vus dans aucun sens, ni tournés, ni dans un miroir.

**À la fin du chapitre, vous aurez** une preuve mesurée. Sur les 690 plateaux nouveaux, le réseau trouve 96 coups parfaits sur 100, là où son professeur en trouve 42. Avec 30 essais de recherche en plus, il dépasse 99.

**Vers le chapitre 17.** L'élève a dépassé le maître sur ce que le maître ignorait. Il est temps d'enlever le maître.

*Matière : [du par cœur à la généralisation](../explanation/imitation.md). Le programme est dans `livre/chapitre16`.*

### Chapitre 17. Sans professeur

[Lire le brouillon du chapitre](chapitre17/index.html)

**Dans ce chapitre, nous allons voir comment** réunir la recherche, le réseau et l'auto-jeu. Le mélange ne prend pas tout seul. Un réseau oublie ce qu'il n'a pas revu, il lui faut donc une [mémoire](../reference/glossaire.md#mémoire) des parties récentes. Et il ne découvre que ce qu'il joue, il faut donc varier les positions de départ.

**À la fin du chapitre, vous aurez** un AlphaZero complet pour le morpion. Au départ, il perd 577 parties sur 1 000 contre un joueur qui joue au hasard. Après 3 000 parties contre lui-même, il n'en perd plus qu'une, et personne ne lui a montré un seul bon coup.

**Vers le chapitre 18.** Le morpion a rempli son rôle. Mais il est à [somme nulle](../reference/glossaire.md#somme-nulle) : ce que l'un gagne, l'autre le perd. Dans une négociation, les deux peuvent gagner, et les deux peuvent tout perdre. Revenons aux 1 000 € du chapitre 11.

*Matière : [un réseau apprend le morpion seul](../tutorials/apprendre-seul.md), [l'auto-jeu](../explanation/auto-jeu.md#varier-les-départs). Le programme est dans `livre/chapitre17`.*

## Partie VIII : Négocier

### Chapitre 18. Deux négociateurs parfaits

**Dans ce chapitre, nous allons voir comment** calculer ce que feraient deux personnes qui ne se trompent jamais. On part de la dernière offre et l'on remonte. Ce calcul démasque les bluffs : une menace que l'on n'aurait pas intérêt à tenir ne compte pas. Les économistes parlent d'[équilibre parfait en sous-jeux](../reference/glossaire.md#équilibre-parfait-en-sous-jeux).

**À la fin du chapitre, vous aurez** un nouvel arbitre, [`Equilibrium()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/negotiation#Negotiation.Equilibrium), qui note les négociateurs comme le calcul complet notait les joueurs de morpion. Et vous saurez que celui qui peut attendre obtient plus.

**Vers le chapitre 19.** L'arbitre est sévère. Avec trois offres possibles, la solution est 8/2. La recherche sans réseau propose 6/4, même après 10 millions d'essais. En trichant, c'est-à-dire en lui soufflant quelles offres essayer, elle atteint 7/3 en 10 000 essais. Elle manque donc d'instinct, et nous savons maintenant en fabriquer un.

*Matière : [négocier avec MCTS](../explanation/negociation.md#léquilibre-exact), [le partage de Rubinstein](../reference/formules.md#partage-de-rubinstein).*

### Chapitre 19. Le programme apprend à négocier

**Dans ce chapitre, nous allons voir comment** entraîner un réseau par auto-jeu, non sur une négociation, mais sur toute une famille : la patience, la solution de repli et le nombre d'offres changent à chaque partie. Deux choses changent par rapport au morpion. Le réseau prédit un gain pour chaque personne, et la recherche juge une situation sur son meilleur coup plutôt que sur la moyenne de ses essais.

**À la fin du chapitre, vous aurez** un programme qui négocie sans avoir jamais vu une solution. Dans 300 négociations nouvelles, sa première offre est parfaite 75 à 76 fois sur 100, contre 46 sans réseau.

**Vers le chapitre 20.** Ici, chacun connaît la patience et la solution de repli de l'autre. Le vendeur du vélo, lui, ne vous dira pas son prix minimum. Et il n'est pas parfait : il a des habitudes, et il peut se vexer.

*Matière : [un réseau qui apprend à négocier](../explanation/negociation.md#un-réseau-qui-apprend-à-négocier), [une valeur par acteur](../explanation/reseau-et-gradients.md#une-valeur-par-acteur).*

### Chapitre 20. L'autre a un secret

**Dans ce chapitre, nous allons voir comment** représenter quelqu'un qui n'est pas un adversaire. Ses réponses sont tirées au sort selon ses habitudes, grâce à [`ChanceState`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#ChanceState), et la recherche apprend à faire la moyenne au lieu d'espérer la meilleure réponse. Son secret se devine peu à peu : chaque réponse écarte des prix minimums devenus improbables. C'est la [règle de Bayes](../reference/glossaire.md#règle-de-bayes).

**À la fin du chapitre, vous aurez** un premier conseiller d'achat : une offre, puis une autre selon la réponse. Face à ce vendeur inventé, il atteint la meilleure stratégie possible, soit 165 € économisés en moyenne sur 1 000 €, contre 145 € en coupant la poire en deux.

**Vers le chapitre 21.** Le conseiller connaît les habitudes du vendeur. S'il se trompe sur elles, il s'effondre : face à un vendeur susceptible qu'il croit placide, il économise 53 € au lieu de 135 €. Peut-on deviner ces habitudes ?

*Matière : [acheter à un vendeur dont on ignore le secret](../explanation/vendeur-inconnu.md), [modéliser le hasard](../how-to/modeliser-le-hasard.md).*

### Chapitre 21. Deviner les habitudes

**Dans ce chapitre, nous allons voir comment** apprendre d'un passé très court, sans réseau. On imagine mille vendeurs différents, et l'on garde ceux qui auraient répondu comme le vrai.

**À la fin du chapitre, vous aurez** un conseiller qui s'adapte à la personne : avec une centaine de négociations passées, il obtient 97,5 % du gain possible. Vous aurez aussi vu un piège. Si l'on ne garde que les ventes conclues, plus il y a de données, plus les conseils sont mauvais : 65 % du gain après 300 ventes. C'est le [biais du survivant](../reference/glossaire.md#biais-du-survivant).

**Vers le chapitre 22.** Tout marche, mais tous ces vendeurs sortent de la même formule, et c'est nous qui l'avons écrite. Il est temps d'écouter les vrais.

*Matière : [deviner les habitudes d'un vendeur](../explanation/habitudes-vendeur.md).*

## Partie IX : Le monde réel

### Chapitre 22. Ce que font les vrais vendeurs

**Dans ce chapitre, nous allons voir comment** interroger 28 millions de négociations eBay sans se laisser tromper. Une offre basse semble bien marcher, mais c'est surtout qu'elle vise des objets affichés trop cher. Il faut donc comparer des acheteurs devant des exemplaires identiques. Et pour savoir si la méthode est bonne, on l'essaie d'abord dans un monde inventé où l'on connaît la réponse.

**À la fin du chapitre, vous aurez** une mesure fiable : entre 60 et 80 % du prix affiché, l'économie est presque la même, mais 80 % est bien plus souvent accepté. Vous aurez aussi vu ce projet se tromper, puis se corriger : il avait d'abord conseillé de 50 à 65 %.

**Vers le chapitre 23.** Notre vendeur inventé ne ressemble pas aux vrais. À une première offre de 60 %, il n'accepte jamais aussitôt, alors que les vrais acceptent 27 fois sur 100. Et cela ne vient pas des réglages : c'est la formule elle-même qui est fausse. Il faut un vendeur qui apprenne à répondre.

*Matière : [ce que font les vrais vendeurs](../explanation/vraies-negociations.md), le package [`ebay`](https://pkg.go.dev/github.com/owulveryck/alphazego/exp/ebay). Les données se téléchargent à part ; `-invented` permet de suivre sans elles.*

### Chapitre 23. Un réseau qui répond comme eux

**Dans ce chapitre, nous allons voir comment** le même réseau change de métier. Jouer contre soi-même n'apprend rien sur un vendeur : il faut des exemples dont on connaît la réponse. C'est l'[apprentissage supervisé](../reference/glossaire.md#apprentissage-supervisé), ici sur 33 millions de réponses. La sortie qui disait quel coup jouer dit maintenant ce que le vendeur va répondre.

**À la fin du chapitre, vous aurez** un vendeur appris, qui prédit mieux que la formule et qu'un tableau de moyennes, sur des vendeurs jamais vus. Il est aussi honnête : quand il annonce 25 % de chances, c'est 24 % en vrai.

**Vers le chapitre 24.** Il ne reste qu'à lancer la recherche contre lui. Première surprise : pour deux offres, elle conseille de commencer à 5 % du prix.

*Matière : [un réseau qui répond comme un vrai vendeur](../explanation/vendeur-appris.md), le package [`realseller`](https://pkg.go.dev/github.com/owulveryck/alphazego/exp/realseller).*

### Chapitre 24. Chercher dans un monde appris

**Dans ce chapitre, nous allons voir comment** une bonne recherche exploite les défauts d'un bon réseau. Presque personne n'a offert 5 % puis 65 % : le réseau inventait la suite, et la recherche, qui essaie tout, a trouvé l'endroit où il se trompait le plus. La parade tient en une règle, [`Known`](https://pkg.go.dev/github.com/owulveryck/alphazego/exp/realseller#Model.Known) : ne permettre que les offres dont la suite a été vue au moins 1 000 fois.

**À la fin du chapitre, vous aurez** la négociation complète : un vendeur appris, une recherche qui prépare la suite, et un conseil raisonnable. Pour un objet d'occasion affiché 1 000 $, avec trois offres permises, c'est 25, puis 55, puis 75 % du prix.

**Vers le chapitre 25.** Ce conseil est bon face au réseau. L'est-il face aux gens ?

*Matière : [le piège](../explanation/vendeur-appris.md#le-piège--un-acheteur-qui-exploite-les-erreurs-du-réseau), et ce que le programme conseille, sur la même page.*

### Chapitre 25. Et dans la vraie vie ?

**Dans ce chapitre, nous allons voir comment** juger un conseil sans croire le programme qui le donne. Certains acheteurs ont fait par hasard l'offre qu'il aurait conseillée : ont-ils gagné davantage ? Puis nous appliquerons la méthode à vos propres devis et achats, échecs compris.

**À la fin du chapitre, vous aurez** une réponse honnête : on ne peut pas conclure. L'écart avec la règle « toujours 65 % » est de -1,0 ± 1,6 point, sur 146 produits. Vous aurez aussi de quoi faire mieux : le protocole d'un essai réel, où l'on tire au sort entre le programme et votre règle habituelle.

**Vers la conclusion.** Il reste à revenir devant le vélo, avec tout ce que nous avons construit.

*Matière : [et dans la vraie vie ?](../explanation/vendeur-appris.md#et-dans-la-vraie-vie-), [apprendre de votre historique](../how-to/apprendre-de-votre-historique.md).*

## Conclusion : retour au vélo

[Lire le brouillon de la conclusion](conclusion/index.html)

**Dans cette conclusion, nous allons voir comment** répondre à la question de la première page, et ce que chaque brique apporte à la réponse. Le réseau apprend, la recherche décide, et le problème reste séparé des deux.

**À la fin du livre, vous aurez** un programme dont vous connaissez chaque ligne, une réponse pour le vélo, et une idée claire de ce qui est prouvé et de ce qui ne l'est pas.

**Et après ?** Trois portes restent ouvertes : le bluff, où chacun cache quelque chose ; les négociations à plusieurs enjeux, comme le prix, le délai et la garantie ; et l'essai avec de vrais acheteurs.

*Matière : [le bilan](../explanation/bilan.md).*

## Annexes

- **A. Faire raisonner un modèle de langage.** Le même moteur, avec un modèle qui propose des étapes et un autre qui les note. C'est un bel exemple d'évaluateur, mais il est expérimental, et ses résultats sont [à mesurer de nouveau](../explanation/mcts-genai.md#premiers-résultats-observés). Le mettre dans le récit ferait perdre le fil de la négociation.
- **B. Trois fois plus vite.** Comment le moteur est passé de 62 à 20 millisecondes pour 10 000 essais, d'après [les mesures](../reference/benchmark-mcts-performances.md).
- **C. Les mots et les formules.** [Le glossaire](../reference/glossaire.md) et [les formules](../reference/formules.md), repris tels quels.

## Ce qui reste à créer

L'essentiel de la matière existe. Il manque :

| Chapitre | À créer |
|---|---|
| 10 | Le programme qui mesure les réussites au taquin |
| 12 | L'évaluateur du taquin, et la mesure de ce qu'il change |

## À décider

1. **Le code avance-t-il avec le livre ?** Proposition : un dossier par chapitre, qui compile et se teste seul. Le dépôt actuel est l'arrivée, pas le chemin.
2. **Faut-il fournir le vendeur appris ?** Sans son fichier de poids, le lecteur doit télécharger 6 Go de données eBay et entraîner le réseau une vingtaine de minutes avant le chapitre 24.
