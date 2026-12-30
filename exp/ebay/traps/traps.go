// Package traps invente des négociations dont on connaît la vérité, avec les pièges des
// vraies. Il sert à vérifier une mesure avant de lui faire confiance : si elle se trompe
// ici, elle peut se tromper sur eBay sans que rien ne le montre.
//
// # Les pièges
//
//   - Des objets affichés trop cher attirent des offres basses, et leurs vendeurs sont
//     prêts à baisser. Offrir peu semble donc marcher mieux qu'en vérité, et faire baisser
//     le prix demandé : un ancrage qui n'existe pas.
//   - Un objet quitte la vente dès qu'une offre est acceptée. Tous les acheteurs sauf le
//     dernier ont donc forcément échoué.
//   - Un objet invendu est remis en vente avec le même titre. Deux annonces identiques sont
//     donc souvent le même objet, et la première a forcément échoué.
//   - Certains vendeurs sont pressés, et leurs acheteurs le sentent. Ils reviennent plus
//     souvent après un refus : revenir semble plus efficace qu'en vérité.
//   - Avec [World.Drift], les vendeurs cèdent plus facilement au fil des mois, et les
//     acheteurs offrent moins.
//
// # La vérité
//
// Sur eBay, personne ne peut obliger tous les acheteurs à offrir 65 %. Ici, si : avec
// [World.First] ou [World.Plan], le même monde est rejoué avec des offres imposées. Le
// résultat ne dépend plus de qui a choisi d'offrir quoi : c'est la vraie réponse.
package traps

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"time"

	"github.com/owulveryck/alphazego/exp/ebay"
)

// World décrit les négociations à inventer. Chaque vendeur affiche en même temps plusieurs
// exemplaires d'un même produit, au même prix. Chaque mois, il remet en vente les invendus.
type World struct {
	Sellers int    // nombre de vendeurs
	Copies  int    // exemplaires affichés en même temps par chacun
	Months  int    // mises en vente au plus d'un exemplaire
	Buyers  int    // acheteurs au plus pour une annonce
	Seed    uint64 // la même graine redonne les mêmes vendeurs

	// Anchor est la force de l'ancrage : avec 0,3, offrir 10 points de moins fait demander
	// 3 points de moins.
	Anchor float64
	// Drift est ce que gagne chaque mois la probabilité d'accepter. Les offres baissent
	// d'autant.
	Drift float64

	// First impose la première offre de tous les acheteurs, en part du prix affiché. Ils
	// sont libres ensuite. À 0, ils choisissent.
	First float64
	// Plan impose toutes les offres : la suivante après chaque refus. L'acheteur accepte la
	// première contre-offre. S'il est vide, les acheteurs choisissent.
	Plan []float64
}

// Default retourne un monde assez grand pour que le hasard compte peu, sans ancrage ni
// évolution dans le temps.
func Default() World { return World{Sellers: 20000, Copies: 3, Months: 2, Buyers: 4, Seed: 1} }

// price est le prix affiché de tous les objets. Les offres sont en part de ce prix.
const price = 100

// Write écrit les offres et les annonces, au format des fichiers du NBER, voir
// [ebay.ReadOffers] et [ebay.ReadListings].
func (w World) Write(offers, listings io.Writer) error {
	o, l := bufio.NewWriter(offers), bufio.NewWriter(listings)
	// Une erreur d'écriture est retenue par bufio, et rendue par Flush à la fin.
	_, _ = fmt.Fprintln(o, "anon_item_id,anon_byr_id,src_cre_date,offr_type_id,status_id,offr_price")
	_, _ = fmt.Fprintln(l, "anon_item_id,anon_title_code,anon_slr_id,start_price_usd,decline_price,meta_categ_id,fdbk_score_start,auct_start_dt,item_cndtn_id,ref_price3,ref_price4")
	item, buyer := 0, 0
	for seller := range w.Sellers {
		// Chaque exemplaire a son propre hasard : le sort de l'un ne change pas les autres.
		hidden := rand.New(rand.NewPCG(w.Seed, uint64(seller)))
		inflated := hidden.Float64() // 1 : affiché bien trop cher
		for c := range w.Copies {
			rng := rand.New(rand.NewPCG(hidden.Uint64(), 0))
			sale := exemplar{World: w, rng: rng, out: o, inflated: inflated, hurried: rng.Float64() < 0.5}
			for month, sold := 0, false; month < w.Months && !sold; month++ {
				item++
				start := time.Date(2012, 6, 1+30*month+c, 0, 0, 0, 0, time.UTC)
				_, _ = fmt.Fprintf(l, "%d,%d,%d,%d,,1,100,%s,1000,,\n", item, seller+1, seller+1, price, start.Format("02Jan2006"))
				sale.item, sale.softer = item, w.Drift*float64(month)
				sale.at = start.Add(time.Duration(w.Copies*24+rng.IntN(100)) * time.Hour)
				for b := 0; b < w.Buyers && !sold; b++ { // une fois l'objet vendu, plus personne ne peut faire d'offre
					buyer++
					sold = sale.negotiate(buyer)
				}
			}
		}
	}
	return errors.Join(o.Flush(), l.Flush())
}

// exemplar est un objet en vente.
type exemplar struct {
	World
	rng      *rand.Rand
	out      io.Writer
	item     int
	at       time.Time
	inflated float64 // à quel point le prix affiché est trop haut
	hurried  bool    // le vendeur est pressé
	softer   float64 // ce que le temps ajoute à la probabilité d'accepter
}

// record écrit une offre et sa réponse, une heure après la précédente.
func (e *exemplar) record(buyer int, kind ebay.Kind, answer ebay.Answer, share float64) {
	e.at = e.at.Add(time.Hour)
	_, _ = fmt.Fprintf(e.out, "%d,%d,%s,%d,%d,%.2f\n", e.item, buyer, e.at.Format("02Jan2006 15:04:05"), kind, answer, share*price)
}

// chance retourne la probabilité que le vendeur accepte une offre. Elle ne dépend pas des
// offres précédentes : revenir après un refus n'aide que parce que l'offre est plus haute.
func (e *exemplar) chance(offer float64) float64 {
	p := offer - 0.5 + 0.5*e.inflated + e.softer
	if e.hurried {
		p += 0.15
	}
	return min(max(p, 0.02), 0.98)
}

// negotiate joue la négociation d'un acheteur. sold est vrai si l'objet est vendu.
func (e *exemplar) negotiate(buyer int) (sold bool) {
	offer := round(0.85 - 0.3*e.inflated - e.softer + 0.3*(e.rng.Float64()-0.5))
	if e.First > 0 {
		offer = e.First
	}
	for i := 0; ; i++ {
		if len(e.Plan) > 0 {
			offer = e.Plan[i]
		}
		if e.rng.Float64() < e.chance(offer) {
			e.record(buyer, ebay.First, ebay.Accepted, offer)
			return true
		}
		if e.rng.Float64() < 0.4 { // le vendeur demande un autre prix
			ask := round(0.95 - 0.25*e.inflated - e.Anchor*(0.7-offer) + 0.1*(e.rng.Float64()-0.5))
			ask = min(max(ask, offer+0.01), 1)
			e.record(buyer, ebay.First, ebay.Countered, offer)
			if len(e.Plan) > 0 || e.rng.Float64() < 0.3 {
				e.record(buyer, ebay.SellerCounter, ebay.Accepted, ask)
				return true
			}
			e.record(buyer, ebay.SellerCounter, ebay.Declined, ask)
			return false
		}
		e.record(buyer, ebay.First, ebay.Declined, offer)
		if len(e.Plan) > 0 {
			if i+1 == len(e.Plan) {
				return false
			}
			continue
		}
		again := 0.1
		if e.hurried {
			again = 0.7 // l'acheteur sent qu'il peut insister
		}
		if i == 2 || offer > 0.8 || e.rng.Float64() >= again {
			return false
		}
		offer = round(offer + 0.15)
	}
}

// round arrondit une offre à 1 % près.
func round(x float64) float64 { return math.Round(100*x) / 100 }

// Read invente les négociations et les lit comme celles d'eBay.
func (w World) Read() ([]ebay.Offer, ebay.Listings, error) {
	var o, l bytes.Buffer
	if err := w.Write(&o, &l); err != nil {
		return nil, nil, err
	}
	offers, err := ebay.ReadOffers(&o)
	listings, err2 := ebay.ReadListings(&l)
	return offers, listings, errors.Join(err, err2)
}

// Save enregistre les deux fichiers dans le dossier dir, sous les noms de ceux du NBER :
// tous les programmes qui lisent les données d'eBay peuvent s'en servir.
func (w World) Save(dir string) error {
	offers, err := os.Create(filepath.Join(dir, "anon_bo_threads.csv.gz"))
	if err != nil {
		return err
	}
	listings, err := os.Create(filepath.Join(dir, "anon_bo_lists.csv.gz"))
	if err != nil {
		return errors.Join(err, offers.Close())
	}
	o, l := gzip.NewWriter(offers), gzip.NewWriter(listings)
	return errors.Join(w.Write(o, l), o.Close(), l.Close(), offers.Close(), listings.Close())
}
