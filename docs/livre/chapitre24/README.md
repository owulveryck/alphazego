# Chapitre 24. Chercher dans un monde appris

> **In progress.** Ce chapitre est en cours d'écriture. Voici ce qu'il contiendra.

**Dans ce chapitre, nous allons voir comment** une bonne recherche exploite les défauts d'un bon réseau. Presque personne n'a offert 5 % puis 65 % : le réseau inventait la suite, et la recherche, qui essaie tout, a trouvé l'endroit où il se trompait le plus. La parade tient en une règle, [`Known`](https://pkg.go.dev/github.com/owulveryck/alphazego/exp/realseller#Model.Known) : ne permettre que les offres dont la suite a été vue au moins 1 000 fois.

**À la fin du chapitre, vous aurez** la négociation complète : un vendeur appris, une recherche qui prépare la suite, et un conseil raisonnable. Pour un objet d'occasion affiché 1 000 $, avec trois offres permises, c'est 25, puis 55, puis 75 % du prix.

**Vers le chapitre 25.** Ce conseil est bon face au réseau. L'est-il face aux gens ?

## En attendant

Ce sujet est déjà traité dans la documentation du projet, sous une autre forme :

- [Le piège du réseau exploité par la recherche](../../explanation/vendeur-appris.md#le-piège--un-acheteur-qui-exploite-les-erreurs-du-réseau)
