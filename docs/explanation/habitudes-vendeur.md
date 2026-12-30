# Deviner les habitudes d'un vendeur

Un vendeur a déjà négocié plusieurs fois, et l'on sait comment cela s'est passé. Peut-on en déduire ses habitudes, et mieux négocier avec lui ? Et combien de négociations faut-il connaître ?

Cette page suit [Acheter à un vendeur dont on ignore le secret](vendeur-inconnu.md), qui décrit le vendeur simulé et la [formule qui le fait répondre](vendeur-inconnu.md#la-formule-du-vendeur-pas-à-pas). Là-bas, ses habitudes étaient connues. Ici, il faut les deviner.

> **Ce que ce modèle optimise** : la connaissance des habitudes d'un vendeur, à partir de ses négociations passées.
>
> **Ce qu'il ne faut pas lui demander** : de deviner un vendeur qui ne suit pas la formule. Tous ceux de cette page sont inventés.

## Noter une négociation passée

Une ligne suffit : le prix affiché, puis chaque offre suivie de la réponse.

```
1000 500 880 650 800 720 oui
800 400 non
450 300 420 340 390
```

Dans la première, le vendeur affichait 1 000 €. Il a répondu 880 à une offre de 500, puis 800 à 650, et accepté 720. Dans la deuxième, il a mis fin à la discussion. Dans la troisième, c'est l'acheteur qui s'est arrêté.

## Imaginer des vendeurs, garder les ressemblants

Il n'y a pas de réseau de neurones ici : les habitudes tiennent en sept nombres, les réglages de la [formule du vendeur](vendeur-inconnu.md#la-formule-du-vendeur-pas-à-pas), et un vendeur ne laisse que quelques dizaines d'exemples.

1. On **imagine** 1 000 vendeurs très différents : patients, susceptibles, sensibles ou non à l'ancrage.
2. Pour chaque négociation passée, on calcule pour chacun la probabilité qu'il ait répondu ainsi. Le prix minimum de l'objet vendu ce jour-là est inconnu : on fait la moyenne sur tous ceux qui sont possibles.
3. On **multiplie** ces probabilités. Les vendeurs qui expliquent mal les réponses deviennent peu plausibles. C'est la [règle de Bayes](../reference/glossaire.md#règle-de-bayes), comme pour le prix minimum. Par exemple, si le vendeur se fâche à la première offre basse, les vendeurs imaginaires très patients perdent presque toutes leurs chances.
4. Quand moins d'un quart des candidats reste plausible, on en **imagine d'autres** autour d'eux.

L'étape 4 est nécessaire. Sans elle, après 300 négociations, 2 candidats sur 10 000 ressemblaient encore au vrai vendeur, et les conseils plafonnaient à 97 % du gain possible.

Pour conseiller, on garde 24 candidats, avec leur probabilité, au lieu d'un seul « vendeur moyen ». Quand on ne sait encore rien du vendeur, cela rapporte 2,5 points de plus, car la recherche tient compte de ce qu'elle ignore. Après 10 négociations, l'écart devient trop petit pour être sûr. Pendant la discussion, chaque réponse précise à la fois ses habitudes et son prix minimum.

## Combien de négociations faut-il ?

Mesure sur 100 vendeurs virtuels aux habitudes cachées. 100 % est le gain obtenu en connaissant parfaitement leurs habitudes, mais pas leur prix minimum. Par exemple, si l'on pouvait économiser 160 € en les connaissant, 90 % veut dire que l'on en économise 144.

| Négociations connues | Part du gain possible |
|---|---|
| 0, avec les habitudes par défaut | 83,9 % |
| 0, en hésitant entre 24 vendeurs | 89,5 % |
| 3 | 90,7 % |
| 10 | 93,3 % |
| 30 | 94,7 % |
| 100 | 97,5 % |
| 300 | 98,7 % |

La marge d'erreur, c'est-à-dire l'écart que le hasard seul peut expliquer, est de 0,5 à 1 point environ jusqu'à 30 négociations, et de 0,2 à 0,3 point ensuite. **Une dizaine de négociations aide déjà, une centaine suffit.**

Toutes les habitudes ne se devinent pas aussi vite. Voici l'erreur moyenne sur chacune, selon le nombre de négociations connues. Par exemple, 0,06 pour la baisse veut dire que l'on croit 46 % quand la vérité est 40 % :

| Habitude | 0 | 10 | 100 | 300 |
|---|---|---|---|---|
| Baisse à chaque réponse | 0,15 | 0,06 | 0,03 | 0,02 |
| Influence de la première offre | 0,14 | 0,11 | 0,06 | 0,03 |
| Risque en plus si l'offre est vexante | 0,25 | 0,22 | 0,11 | 0,08 |

La baisse se voit à chaque contre-offre. Une rupture, elle, est rare, et peut venir de l'impatience ou de la vexation : il faut beaucoup d'exemples pour les distinguer.

## Les bonnes données comptent plus que leur nombre

La même mesure, avec d'autres passés :

| Négociations connues | Offres variées, échecs notés | Premières offres toutes à 75 % ou plus | Ventes conclues seulement |
|---|---|---|---|
| 0 | 89,5 % | 89,5 % | 89,5 % |
| 10 | 93,3 % | 90,1 % | 87,3 % |
| 100 | 97,5 % | 91,8 % | 69,5 % |
| 300 | 98,7 % | 92,4 % | **65,0 %** |

- **Sans offres basses, on progresse peu.** On ne peut pas savoir comment le vendeur réagit à une offre de 50 % si personne ne l'a essayée. L'erreur sur la vexation reste la même après 300 négociations.
- **Sans les échecs, plus on a de données, plus les conseils sont mauvais.** Si l'on ne voit que des ventes, le vendeur paraît ne jamais partir. Le programme en devient de plus en plus sûr, et conseille des offres trop basses : après 100 ventes connues, il commence en moyenne à 31 % du prix affiché au lieu de 48 %, et ne conclut que 35 % des achats au lieu de 66 % (42 vendeurs). C'est le **biais du survivant** : on ne regarde que ceux qui ont réussi. Pendant la Seconde Guerre mondiale, on étudiait ainsi les impacts sur les avions revenus de mission, alors que l'information utile était sur ceux qui n'étaient pas rentrés.

Avant de chercher plus de données, il faut donc vérifier qu'elles contiennent les échecs.

## Savoir ce que l'on ne sait pas

Le programme donne pour chaque habitude un intervalle, censé contenir la vraie valeur 8 fois sur 10 :

```
Habitudes devinées d'après 6 négociations (entre parenthèses, l'intervalle probable à 80 %) :
  baisse à chaque réponse                         32 %  (25 à 41 %)
  risque en plus si l'offre est vexante           67 %  (30 à 95 %)
```

Ici, la baisse est assez bien connue, la vexation presque pas. Sur 200 vendeurs virtuels, après 25 négociations, la vraie valeur est dans l'intervalle 77 fois sur 100 avec 1 000 candidats : le programme est un peu trop sûr de lui. Ce taux se rapproche de 80 % avec plus de candidats.

## Limites

- **Les vrais vendeurs ne suivent peut-être pas la [formule du vendeur](vendeur-inconnu.md#la-formule-du-vendeur-pas-à-pas).** Dans cette mesure, les vendeurs virtuels la suivent tous. C'est le cas le plus favorable : avec de vrais vendeurs, le résultat sera moins bon, et on ne sait pas de combien.
- **La population de départ est inventée.** Elle est tirée de la même façon que les vendeurs testés, ce qui avantage aussi le programme. De vraies données, comme celles d'eBay, donneraient une population réaliste.
- **Les habitudes sont supposées fixes.** Un vendeur pressé, ou qui vend un objet rare, ne se comporte pas comme d'habitude.

Un réseau de neurones pourrait [remplacer cette formule](vendeur-appris.md) et apprendre la façon de répondre directement. Il lui faudrait bien plus d'exemples que n'en laisse un seul vendeur, et il devra faire mieux que cette méthode pour être utile.

## Essayer

```bash
go run ./decision/samples/haggling/cmd -past vendeur.txt        # conseille, d'après le passé du vendeur
go run ./decision/samples/haggling/cmd -past vendeur.txt -demo  # un vendeur simulé de ce genre répond
go run ./exp/sellers/cmd                                        # la mesure, sur 40 vendeurs (moins d'une minute)
go run ./exp/sellers/cmd -sellers 100 -history 2                # avec les ventes conclues seulement
```
