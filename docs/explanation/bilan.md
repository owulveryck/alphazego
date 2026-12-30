# Bilan : ce que l'on a montré

Peut-on apprendre à une machine à négocier ? Cette page résume la réponse du projet, ce qui est prouvé, ce qui ne l'est pas, et la façon dont le programme apprend.

## En bref

**Une machine peut apprendre à négocier, et se débrouiller dans des négociations qu'elle n'a jamais vues.** On l'a montré dans un modèle simplifié. Face à de vrais vendeurs, elle prédit bien leurs réponses, mais rien ne montre encore que ses conseils battent une règle simple.

C'est donc une [preuve de concept](https://fr.wikipedia.org/wiki/Preuve_de_concept) : la méthode marche, l'outil reste à éprouver. Personne n'a encore acheté quoi que ce soit en suivant ses conseils.

## Qui fait quoi

| | Son rôle | Par exemple |
|---|---|---|
| **Le [réseau de neurones](../reference/glossaire.md#réseau-de-neurones)** | Il apprend, et donne un avis immédiat | « Cette offre a 25 % de chances d'être acceptée » |
| **La recherche, [MCTS](mcts.md)** | Elle décide, en imaginant les suites possibles | « S'il refuse 50 %, je proposerai 65 % : commençons donc par 50 » |

**MCTS n'apprend pas.** Il réfléchit à chaque décision, puis oublie. C'est le réseau qui garde ce qui a été appris, dans ses [poids](../reference/glossaire.md#poids). Il est petit : une ou deux couches cachées, soit 2 442 nombres pour le morpion.

## Comment il apprend

Il y a deux façons, selon ce que l'on connaît de l'autre.

### Contre lui-même : l'apprentissage par renforcement

Pour le morpion et la [négociation à deux](negociation.md), personne ne lui montre de bonne partie. Il joue les deux rôles, et la recherche trouve de meilleurs coups que l'avis du réseau. Le réseau apprend alors à imiter la recherche, et à prévoir le résultat. C'est l'[auto-jeu](auto-jeu.md).

Apprendre ainsi, en essayant et en regardant ce que cela rapporte, s'appelle l'**[apprentissage par renforcement](https://fr.wikipedia.org/wiki/Apprentissage_par_renforcement)**.

### D'après des exemples : l'apprentissage supervisé

Un vrai vendeur n'est pas un double du programme : jouer contre soi-même n'apprend rien sur lui. Le réseau apprend donc sur 33 millions de vraies réponses de [vendeurs d'eBay](vendeur-appris.md). Pour chaque offre passée, la bonne réponse est connue : c'est celle que le vendeur a donnée.

Apprendre d'exemples dont on connaît la réponse s'appelle l'**[apprentissage supervisé](https://fr.wikipedia.org/wiki/Apprentissage_supervis%C3%A9)**. Ensuite, pour choisir une offre, la recherche imagine les réponses de ce vendeur appris.

### Et le semi-supervisé ?

Ce n'est pas utilisé ici. L'**[apprentissage semi-supervisé](https://fr.wikipedia.org/wiki/Apprentissage_semi-supervis%C3%A9)** mélange quelques exemples dont on connaît la réponse et beaucoup d'autres dont on l'ignore. Par exemple, 100 courriels classés à la main et 10 000 non classés.

On peut s'y tromper, car l'auto-jeu ressemble au supervisé : le réseau y corrige ses erreurs sur des exemples, de la même façon. La différence est l'origine des réponses. Personne ne les a fournies : **le programme les fabrique lui-même**, en cherchant et en jouant.

### En résumé

| Problème | Ce que le réseau apprend | D'où viennent les exemples | Type |
|---|---|---|---|
| Morpion | Les bons coups, et qui va gagner | Ses propres parties | Renforcement |
| [Négociation à deux](negociation.md#un-réseau-qui-apprend-à-négocier) | Les bonnes offres, et ce que chacun obtiendra | Ses propres parties | Renforcement |
| [Vendeurs d'eBay](vendeur-appris.md) | Comment un vendeur répond | 33 millions de vraies réponses | Supervisé |
| [Votre historique](../how-to/apprendre-de-votre-historique.md) | Comment vos fournisseurs répondent | Vos négociations passées | Supervisé |
| [Habitudes d'un vendeur](habitudes-vendeur.md) | Rien : il n'y a pas de réseau | Ses négociations passées | Déduction, avec la [règle de Bayes](../reference/glossaire.md#règle-de-bayes) |

## Ce qui est montré

| Question | Réponse | Mesure |
|---|---|---|
| Le même moteur sert-il au morpion et à la négociation ? | Oui | Seule la description du problème change |
| Le réseau [généralise](../reference/glossaire.md#généraliser)-t-il au morpion ? | Oui | [92 à 95 % de coups parfaits](imitation.md) dans des positions cachées, contre 40 à 42 % au hasard. Ici, le réseau imite une table qui a appris par auto-jeu |
| Et en négociation ? | Oui, dans le modèle | [75 à 76 % de premières offres parfaites](negociation.md#un-réseau-qui-apprend-à-négocier) dans 300 négociations jamais vues, contre 46 % sans réseau |
| Prédit-il les réponses de vrais vendeurs ? | Oui | Quand il annonce [25 % de chances](vendeur-appris.md#fait-il-mieux-que-la-formule-du-vendeur-), c'est 24 % en vrai, sur des vendeurs jamais vus |
| Quelle première offre rapporte le plus sur eBay ? | De 60 à 80 %, presque pareil | À 80 %, l'économie est de [1,0 ± 0,3 point de plus](vraies-negociations.md#quelle-première-offre-rapporte-vraiment-le-plus-) qu'à 65 %, et l'offre est bien plus souvent acceptée |

## Ce qui ne l'est pas

- **Négocier mieux qu'une règle simple, en vrai.** Sur eBay, son conseil de première offre a rapporté [1,0 ± 1,6 point de moins](vendeur-appris.md#et-dans-la-vraie-vie-) que « toujours 65 % ». Une variante a rapporté 6,1 ± 4,1 points de plus. Avec 150 produits comparés environ, on ne peut pas conclure.
- **Faire gagner de l'argent à quelqu'un.** Cela demande un essai réel, avec un [tirage au sort](../how-to/apprendre-de-votre-historique.md#9-vérifier-avant-de-sy-fier) entre le programme et une règle habituelle.
- **Négocier autre chose qu'un prix.** Le délai, la garantie ou la confiance ne sont pas dans le modèle.
- **Bluffer.** Dans la négociation à deux, chacun connaît la patience et la solution de repli de l'autre. Le secret et le bluff demandent [d'autres méthodes](negociation.md#limites).

## Ce que l'on a corrigé

Ce projet a d'abord écrit que 50 à 65 % était la meilleure première offre sur eBay. C'était une illusion : les offres basses visent plus souvent des objets affichés trop cher. Un [banc d'essai](vraies-negociations.md#peut-on-croire-cette-mesure-), où l'on connaît la vérité, a montré l'erreur.

## Une formulation juste

> Un petit réseau de neurones apprend, et une recherche MCTS décide. En jouant contre lui-même, le programme apprend à négocier dans un modèle simplifié, et généralise à des négociations jamais vues. En apprenant de vraies réponses, il prédit bien les vendeurs d'eBay. Il reste à montrer qu'il aide vraiment un acheteur.
