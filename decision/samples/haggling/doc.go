// Package haggling modélise un achat dont on ignore le secret du vendeur : le prix
// minimum qu'il accepterait.
//
// L'acheteur fait quelques offres croissantes. À chacune, le vendeur accepte,
// demande un autre prix, ou met fin à la discussion. Une offre basse peut faire
// baisser son minimum (l'ancrage), mais aussi le vexer.
//
// # Différence avec le package negotiation
//
// Dans negotiation, tout est connu et l'adversaire joue parfaitement. Ici, le
// vendeur n'est pas un adversaire : il a des habitudes, dont on ne connaît que les
// probabilités. Ses réponses sont donc tirées au sort ([decision.ChanceState]), et
// chacune révèle un peu de son secret.
//
// # Deviner les habitudes du vendeur
//
// [New] suppose ses habitudes connues ; seul son prix minimum est secret. Un
// [Profile] les devine d'après ses négociations passées ([Record]), et [NewAgainst]
// crée un marchandage où l'acheteur hésite entre plusieurs vendeurs.
//
// # Un vendeur inventé
//
// Les règles du vendeur ([Params]) sont une hypothèse, pas une mesure. Elles
// servent à vérifier la méthode, car elles permettent de calculer la meilleure
// stratégie possible ([Solver]). Les prix conseillés ne valent pour un vrai achat
// que si le vrai vendeur leur ressemble.
package haggling
