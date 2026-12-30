// Package realseller apprend à un réseau de neurones à répondre comme un vrai vendeur
// d'eBay, puis cherche la meilleure façon d'acheter face à lui.
//
// # Le vendeur appris
//
// Chaque offre des données du package ebay donne un [Example] : ce que l'acheteur savait
// ([Situation]) et ce que le vendeur a répondu ([Reply]). [Train] en tire un [Model], qui
// donne la probabilité de chaque réponse. C'est la policy d'un réseau d'AlphaZero ; sa
// value est l'économie finale moyenne des vrais acheteurs.
//
// [Table] et [FitFormula] sont les adversaires à battre : un tableau de moyennes, et la
// formule du package haggling ajustée aux mêmes données. [Surprise] les départage sur
// des vendeurs jamais vus, choisis par [Unseen].
//
// # L'acheteur
//
// [Purchase] est un achat face à ce vendeur. [Solve] calcule la meilleure décision, et
// [Search] la cherche avec MCTS. [Model.Known] les empêche de profiter des situations
// que les données ne montrent presque jamais.
//
// # Limites
//
// Le modèle décrit ce qui a suivi une offre, pas ce qu'elle a causé. Les acheteurs qui
// reviennent après un refus, par exemple, avaient peut-être de bonnes raisons de le
// faire, comme un message du vendeur que les données ne contiennent pas.
package realseller
