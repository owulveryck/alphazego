package main

import "math/rand"

// World est un marché inventé. Chaque vendeur affiche trois exemplaires du même objet, au
// même prix. Ceux qui ne sont pas vendus le premier mois sont remis en vente.
type World struct {
	Sellers int     // combien de vendeurs
	Seed    int64   // le même hasard redonne les mêmes vendeurs
	Forced  float64 // impose à tous les acheteurs la même offre. 0 : ils choisissent
}

const (
	copies = 3 // les exemplaires que chaque vendeur affiche
	months = 2 // les mises en vente d'un exemplaire, au plus
	buyers = 4 // les acheteurs d'un exemplaire chaque mois, au plus
)

// Record est tout ce que l'on peut voir, de l'extérieur, d'une offre. Les prix sont en
// part du prix affiché.
type Record struct {
	Seller int
	Item   int     // un numéro par exemplaire et par mise en vente
	Month  int     // 0, ou 1 s'il a été remis en vente
	First  bool    // c'est la première offre reçue par cet exemplaire ce mois-là
	Offer  float64 // par exemple 0,65
	Saved  float64 // ce que l'acheteur a économisé, 0 s'il n'a pas acheté
}

// Trade fait vivre ce marché, et retourne toutes les offres.
func (w World) Trade() []Record {
	var records []Record
	item := 0
	for seller := range w.Sellers {
		rng := rand.New(rand.NewSource(w.Seed*1000003 + int64(seller)))
		inflated := rng.Float64() // le secret du vendeur : 1, son prix est bien trop haut
		for range copies {
			luck := rand.New(rand.NewSource(rng.Int63()))
			sold := false
			for month := 0; month < months && !sold; month++ {
				item++
				for b := 0; b < buyers && !sold; b++ {
					offer := w.Forced
					wish, answer, ask := luck.Float64(), luck.Float64(), luck.Float64()
					if offer == 0 {
						offer = choose(inflated, wish)
					}
					saved := reply(inflated, offer, answer, ask)
					sold = saved > 0
					records = append(records, Record{seller, item, month, b == 0, offer, saved})
				}
			}
		}
	}
	return records
}

// choose est l'offre d'un acheteur. Il voit bien quand un prix est exagéré, et offre alors
// une plus petite part.
func choose(inflated, luck float64) float64 {
	return round(0.85 - 0.3*inflated + 0.3*(luck-0.5))
}

// reply est la réponse du vendeur, et ce qu'elle fait économiser à un acheteur qui accepte
// toujours le prix qu'on lui demande. Le vendeur sait que son prix est exagéré : il cède
// alors plus facilement.
func reply(inflated, offer, luck, ask float64) (saved float64) {
	yes := min(max(offer-0.45+0.5*inflated, 0.02), 0.98)
	switch {
	case luck < yes:
		return 1 - offer
	case luck < yes+0.4*(1-yes): // il demande un autre prix
		return 1 - max(offer, round(0.95-0.25*inflated+0.1*(ask-0.5)))
	}
	return 0
}

// round arrondit de 5 % en 5 %.
func round(x float64) float64 { return float64(int(x*20+0.5)) / 20 }
