# Chapitre 8. Cinq questions suffisent

> **In progress.** Ce chapitre est en cours d'écriture. Voici ce qu'il contiendra.

**Dans ce chapitre, nous allons voir comment** relire le moteur en cherchant ce qu'il demande vraiment au morpion. La réponse tient en cinq méthodes, l'interface [`State`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State) : qui doit agir, qui vient d'agir, est-ce fini, quelles sont les suites, et comment reconnaître cette situation. La grille du chapitre 1 est devenue du code.

**À la fin du chapitre, vous aurez** deux packages qui s'ignorent, les règles d'un côté et la recherche de l'autre. Les tests du morpion passent toujours, sans changement.

**Vers le chapitre 9.** Une trace du morpion résiste. Pour savoir qui vient de jouer, le moteur calculait `3 - joueur`. Cela suppose deux joueurs, qui jouent chacun leur tour.

## En attendant

Ce sujet est déjà traité dans la documentation du projet, sous une autre forme :

- [Un framework générique de décision](../../explanation/framework-generique.md)
