# Chapitre 7. Il joue, mais joue-t-il bien ?

> **In progress.** Ce chapitre est en cours d'écriture. Voici ce qu'il contiendra.

**Dans ce chapitre, nous allons voir comment** vérifier une recherche. Nous partirons de deux vraies erreurs de ce projet, corrigées en mars 2026. La première donnait la victoire au mauvais joueur : à celui dont c'est le tour, au lieu de celui qui vient de jouer. La seconde partageait un même nœud entre plusieurs chemins, et le résultat remontait par le mauvais. Avec la première, le programme compilait et tournait sans rien signaler. Le projet s'est pourtant arrêté deux ans, sur un commit nommé « event worse ».

**À la fin du chapitre, vous aurez** un arbitre : le calcul complet du morpion, qui connaît tous les coups parfaits. Il donne sa note au moteur : 92 % de coups parfaits avec seulement 30 essais, sur les positions où l'on peut se tromper.

**Vers le chapitre 8.** Le moteur est juste. Mais il est rempli de détails du morpion, et le vélo n'a pas neuf cases. Faut-il tout réécrire ?

## En attendant

Le code du projet est déjà là :

- [Les positions et les coups parfaits](https://pkg.go.dev/github.com/owulveryck/alphazego/exp/imitation)
