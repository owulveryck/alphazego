# Chapitre 23. Un réseau qui répond comme eux

> **In progress.** Ce chapitre est en cours d'écriture. Voici ce qu'il contiendra.

**Dans ce chapitre, nous allons voir comment** le même réseau change de métier. Jouer contre soi-même n'apprend rien sur un vendeur : il faut des exemples dont on connaît la réponse. C'est l'[apprentissage supervisé](../../reference/glossaire.md#apprentissage-supervisé), ici sur 33 millions de réponses. La sortie qui disait quel coup jouer dit maintenant ce que le vendeur va répondre.

**À la fin du chapitre, vous aurez** un vendeur appris, qui prédit mieux que la formule et qu'un tableau de moyennes, sur des vendeurs jamais vus. Il est aussi honnête : quand il annonce 25 % de chances, c'est 24 % en vrai.

**Vers le chapitre 24.** Il ne reste qu'à lancer la recherche contre lui. Première surprise : pour deux offres, elle conseille de commencer à 5 % du prix.

## En attendant

Ce sujet est déjà traité dans la documentation du projet, sous une autre forme :

- [Un réseau qui répond comme un vrai vendeur](../../explanation/vendeur-appris.md)
- Le package [`realseller`](https://pkg.go.dev/github.com/owulveryck/alphazego/exp/realseller)
