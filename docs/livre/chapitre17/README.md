# Chapitre 17. Sans professeur

> **In progress.** Ce chapitre est en cours d'écriture. Voici ce qu'il contiendra.

**Dans ce chapitre, nous allons voir comment** réunir la recherche, le réseau et l'auto-jeu. Le mélange ne prend pas tout seul. Un réseau oublie ce qu'il n'a pas revu, il lui faut donc une [mémoire](../../reference/glossaire.md#mémoire) des parties récentes. Et il ne découvre que ce qu'il joue, il faut donc varier les positions de départ.

**À la fin du chapitre, vous aurez** un AlphaZero complet pour le morpion. Au départ, il perd 740 parties sur 1 000 contre un joueur qui joue au hasard. Une dizaine de secondes plus tard, il n'en perd plus aucune, et personne ne lui a montré un seul bon coup.

**Vers le chapitre 18.** Le morpion a rempli son rôle. Mais il est à [somme nulle](../../reference/glossaire.md#somme-nulle) : ce que l'un gagne, l'autre le perd. Dans une négociation, les deux peuvent gagner, et les deux peuvent tout perdre. Revenons aux 1 000 € du chapitre 11.

## En attendant

Ce sujet est déjà traité dans la documentation du projet, sous une autre forme :

- [Un réseau apprend le morpion seul](../../tutorials/apprendre-seul.md)
- [L'auto-jeu](../../explanation/auto-jeu.md#varier-les-départs)
