package ebay_test

import (
	"fmt"
	"strings"

	"github.com/owulveryck/alphazego/exp/ebay"
)

// Un objet est affiché 200 $. Un premier acheteur offre 120 $ et finit par payer
// 150 $. Un second offre aussi 120 $, et le vendeur refuse.
func ExampleReactions() {
	offers, err := ebay.ReadOffers(strings.NewReader(`anon_item_id,anon_byr_id,src_cre_date,offr_type_id,status_id,offr_price
1,10,03jul2012 18:00:00,0,7,120
1,10,03jul2012 19:00:00,2,1,150
1,11,02jul2012 09:00:00,0,2,120
`))
	if err != nil {
		fmt.Println(err)
		return
	}
	listings, err := ebay.ReadListings(strings.NewReader(`anon_item_id,start_price_usd,decline_price,meta_categ_id,anon_slr_id,fdbk_score_start,auct_start_dt,item_cndtn_id,ref_price3,ref_price4,anon_title_code
1,200,,281,5,120,28jun2012,3000,180,,9
`))
	if err != nil {
		fmt.Println(err)
		return
	}
	reactions, _ := ebay.Reactions(offers, listings, nil)
	for _, r := range reactions {
		if r.Count > 0 {
			fmt.Printf("à %.0f %% du prix : discute %.0f %%, refuse %.0f %%, vente %.0f %%\n",
				100*r.Offer, 100*r.Countered, 100*r.Declined, 100*r.Bought)
		}
	}
	// Output: à 60 % du prix : discute 50 %, refuse 50 %, vente 50 %
}
