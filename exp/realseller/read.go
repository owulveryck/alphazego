package realseller

import (
	"fmt"
	"runtime/debug"

	"github.com/owulveryck/alphazego/exp/ebay"
)

// Read lit les fichiers du NBER dans le dossier dir, voir [ebay.Read], et en tire les
// exemples à apprendre et ceux des vendeurs réservés aux tests. part est la part des
// autres vendeurs à apprendre, de 0 à 1.
func Read(dir string, part float64) (train, test []Example, err error) {
	defer debug.FreeOSMemory()                       // les fichiers lus ne servent plus
	defer debug.SetGCPercent(debug.SetGCPercent(20)) // comme [ebay.Read]

	offers, listings, err := ebay.Read(dir)
	if err != nil {
		return nil, nil, err
	}
	// each parcourt les négociations utiles.
	each := func(use func(offers []ebay.Offer, listing ebay.Listing, into *[]Example)) {
		for n := range ebay.Negotiations(offers) {
			listing, ok := listings.Of(n[0].Item)
			switch {
			case !ok:
			case Unseen(listing.Seller):
				use(n, listing, &test)
			case Chosen(listing.Seller, part):
				use(n, listing, &train)
			}
		}
	}
	// Compter d'abord évite d'agrandir plusieurs fois un tableau de quelques gigaoctets.
	sizes := map[*[]Example]int{}
	each(func(offers []ebay.Offer, _ ebay.Listing, into *[]Example) { sizes[into] += len(offers) })
	train, test = make([]Example, 0, sizes[&train]), make([]Example, 0, sizes[&test])
	each(func(offers []ebay.Offer, listing ebay.Listing, into *[]Example) {
		*into = append(*into, Examples(offers, listing)...)
	})
	if len(train) == 0 || len(test) == 0 {
		return nil, nil, fmt.Errorf("realseller: aucun exemple dans %s", dir)
	}
	return train, test, nil
}

// Unseen indique si un vendeur est réservé aux tests : un sur dix, jamais appris. Tester
// sur d'autres négociations des mêmes vendeurs serait trop facile, car un gros vendeur en
// a des milliers qui se ressemblent.
func Unseen(seller uint32) bool { return scatter(seller)%10 == 0 }

// Chosen indique si un vendeur fait partie d'un échantillon : une part, de 0 à 1, des
// vendeurs à apprendre. Une part plus grande contient toujours une plus petite.
func Chosen(seller uint32, part float64) bool {
	return !Unseen(seller) && float64(scatter(seller)/10%10000) < part*10000
}

// scatter disperse les numéros des vendeurs : deux numéros proches donnent des nombres
// sans rapport.
func scatter(x uint32) uint32 {
	x = (x ^ x>>16) * 0x45d9f3b
	x = (x ^ x>>16) * 0x45d9f3b
	return x ^ x>>16
}
