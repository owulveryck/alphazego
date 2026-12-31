# Chapitre 15. Un réseau de neurones, sans bibliothèque

> **In progress.** Ce chapitre est en cours d'écriture. Voici ce qu'il contiendra.

**Dans ce chapitre, nous allons voir comment** remplacer le cahier par un calcul. Un [réseau de neurones](../../reference/glossaire.md#réseau-de-neurones) est une formule à beaucoup de nombres réglables, 2 442 pour le morpion. Apprendre, c'est les corriger un peu à chaque exemple, dans le sens qui réduit l'erreur : ce sens s'appelle le [gradient](../../reference/glossaire.md#gradient).

**À la fin du chapitre, vous aurez** un réseau écrit en Go pur, lisible en entier, et un test qui vérifie chaque gradient. Ce test compte autant que le réseau : un gradient faux n'empêche pas le programme de tourner, il le fait mal apprendre en silence.

**Vers le chapitre 16.** Le réseau calcule juste, mais il ne sait rien. Avant de le laisser apprendre seul, donnons-lui un professeur que nous connaissons déjà : le cahier.

## En attendant

Ce sujet est déjà traité dans la documentation du projet, sous une autre forme :

- [Un réseau et ses gradients](../../explanation/reseau-et-gradients.md)
- Le package [`neural`](https://pkg.go.dev/github.com/owulveryck/alphazego/neural)
