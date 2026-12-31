# Chapitre 14. Jouer contre soi-même

> **In progress.** Ce chapitre est en cours d'écriture. Voici ce qu'il contiendra.

**Dans ce chapitre, nous allons voir comment** le programme fabrique ses propres exemples. C'est l'[auto-jeu](../../reference/glossaire.md#auto-jeu). Il joue les deux camps, note dans un cahier ce que la recherche a préféré et qui a gagné, puis s'en sert à la partie suivante. Le cahier est une [`Table`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Table), avec une page par situation.

**À la fin du chapitre, vous aurez** la boucle complète d'AlphaZero, sans aucun réseau de neurones. Après 1 500 parties, le cahier seul, sans recherche, fait match nul contre lui-même au morpion.

**Vers le chapitre 15.** Le cahier est presque parfait sur les positions qu'on lui a montrées, avec plus de 99 % de bons coups. Sur des positions tenues cachées, il tombe entre 62 et 70 %. Il a retenu, il n'a pas compris.

## En attendant

Ce sujet est déjà traité dans la documentation du projet, sous une autre forme :

- [L'auto-jeu](../../explanation/auto-jeu.md)
- Le package [`selfplay`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay)
