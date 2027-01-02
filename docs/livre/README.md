# Décider : du joueur au négociateur

**Construire une machine apprenante, brique par brique, avec les principes d'AlphaZero.**

> **In progress.** Le livre est en cours d'écriture. [L'introduction](introduction/index.html) et dix-sept chapitres sur vingt-cinq sont à lire, en brouillon : [le chapitre 1, « Qu'est-ce qu'une décision ? »](chapitre1/index.html), [le chapitre 2, « Tout calculer, et pourquoi cela ne suffit pas »](chapitre2/index.html), [le chapitre 3, « Essayer pour savoir »](chapitre3/index.html), [le chapitre 4, « Un arbre qui pousse »](chapitre4/index.html), [le chapitre 5, « Écrire les règles du morpion »](chapitre5/index.html), [le chapitre 6, « Le programme joue »](chapitre6/index.html), [le chapitre 7, « Il joue, mais joue-t-il bien ? »](chapitre7/index.html), [le chapitre 8, « Cinq questions suffisent »](chapitre8/index.html), [le chapitre 9, « Qui décide ? »](chapitre9/index.html), [le chapitre 10, « Seul face au puzzle »](chapitre10/index.html), [le chapitre 11, « Partager 1 000 € »](chapitre11/index.html), [le chapitre 12, « Demander un avis »](chapitre12/index.html), [le chapitre 13, « Écouter l'instinct, puis vérifier »](chapitre13/index.html), [le chapitre 14, « Jouer contre soi-même »](chapitre14/index.html), [le chapitre 15, « Un réseau de neurones, sans bibliothèque »](chapitre15/index.html), [le chapitre 16, « Apprendre n'est pas retenir »](chapitre16/index.html), et [le chapitre 17, « Sans professeur »](chapitre17/index.html). [La conclusion, « Retour au vélo »](conclusion/index.html), se lit déjà, avant les chapitres qui y mènent. Les autres pages disent ce que chaque chapitre contiendra, et [le plan de travail](plan.md) ce qui reste à faire.

Un vélo est affiché 1 000 €. Quel prix proposer ? Le livre pose cette question à la première page et y répond à la dernière. Entre les deux, le lecteur construit tout ce qu'il faut pour y répondre, en partant d'un dossier vide.

**Pour qui ?** Une personne qui sait lire du Go. Aucune connaissance en intelligence artificielle ou en économie n'est nécessaire : chaque mot technique est expliqué à sa première apparition, avec un exemple.

**Que pouvez-vous en faire ?** Le texte et les figures sont sous licence [Creative Commons BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/deed.fr). Vous pouvez les partager et les modifier, même pour les vendre, à deux conditions : citer l'auteur, et garder la même licence. **Par exemple**, vous pouvez traduire un chapitre pour vos cours, si vous dites d'où il vient, si vous signalez vos changements, et si votre traduction est elle aussi sous cette licence. Les programmes sont sous licence [MIT](https://github.com/owulveryck/alphazego/blob/main/LICENSE) : vous pouvez les réutiliser dans vos projets, en gardant la mention de la licence.

## Introduction

- [Un vélo à 1 000 €](introduction/index.html) -- *À lire, en brouillon*

## [Partie I : Décider](partie1/index.html)

Qu'est-ce qu'une décision ?

- [Chapitre 1. Qu'est-ce qu'une décision ?](chapitre1/index.html) -- *À lire, en brouillon*
- [Chapitre 2. Tout calculer, et pourquoi cela ne suffit pas](chapitre2/index.html) -- *À lire, en brouillon*

## [Partie II : MCTS](partie2/index.html)

Comment choisir sans tout calculer ?

- [Chapitre 3. Essayer pour savoir](chapitre3/index.html) -- *À lire, en brouillon*
- [Chapitre 4. Un arbre qui pousse](chapitre4/index.html) -- *À lire, en brouillon*

## [Partie III : Le jeu](partie3/index.html)

Est-ce que cela marche ?

- [Chapitre 5. Écrire les règles du morpion](chapitre5/index.html) -- *À lire, en brouillon*
- [Chapitre 6. Le programme joue](chapitre6/index.html) -- *À lire, en brouillon*
- [Chapitre 7. Il joue, mais joue-t-il bien ?](chapitre7/index.html) -- *À lire, en brouillon*

## [Partie IV : L'abstraction](partie4/index.html)

Qu'est-ce que la recherche a besoin de savoir ?

- [Chapitre 8. Cinq questions suffisent](chapitre8/index.html) -- *À lire, en brouillon*
- [Chapitre 9. Qui décide ?](chapitre9/index.html) -- *À lire, en brouillon*

## [Partie V : Premiers essais hors du morpion](partie5/index.html)

Le même moteur sert-il ailleurs ?

- [Chapitre 10. Seul face au puzzle](chapitre10/index.html) -- *À lire, en brouillon*
- [Chapitre 11. Partager 1 000 €](chapitre11/index.html) -- *À lire, en brouillon*

## [Partie VI : L'évaluateur](partie6/index.html)

Comment donner un avis à la recherche ?

- [Chapitre 12. Demander un avis](chapitre12/index.html) -- *À lire, en brouillon*
- [Chapitre 13. Écouter l'instinct, puis vérifier](chapitre13/index.html) -- *À lire, en brouillon*

## [Partie VII : Apprendre](partie7/index.html)

Le programme peut-il trouver cet avis seul ?

- [Chapitre 14. Jouer contre soi-même](chapitre14/index.html) -- *À lire, en brouillon*
- [Chapitre 15. Un réseau de neurones, sans bibliothèque](chapitre15/index.html) -- *À lire, en brouillon*
- [Chapitre 16. Apprendre n'est pas retenir](chapitre16/index.html) -- *À lire, en brouillon*
- [Chapitre 17. Sans professeur](chapitre17/index.html) -- *À lire, en brouillon*

## [Partie VIII : Négocier](partie8/index.html)

Peut-il apprendre à négocier ?

- [Chapitre 18. Deux négociateurs parfaits](chapitre18/README.md) -- *In progress*
- [Chapitre 19. Le programme apprend à négocier](chapitre19/README.md) -- *In progress*
- [Chapitre 20. L'autre a un secret](chapitre20/README.md) -- *In progress*
- [Chapitre 21. Deviner les habitudes](chapitre21/README.md) -- *In progress*

## [Partie IX : Le monde réel](partie9/index.html)

Et face à de vrais vendeurs ?

- [Chapitre 22. Ce que font les vrais vendeurs](chapitre22/README.md) -- *In progress*
- [Chapitre 23. Un réseau qui répond comme eux](chapitre23/README.md) -- *In progress*
- [Chapitre 24. Chercher dans un monde appris](chapitre24/README.md) -- *In progress*
- [Chapitre 25. Et dans la vraie vie ?](chapitre25/README.md) -- *In progress*

## Conclusion

- [Retour au vélo](conclusion/index.html) -- *À lire, en brouillon*

## Annexes

- [Trois compléments](annexes/README.md) -- *In progress*
