package main

import "github.com/owulveryck/alphazego/livre/chapitre20/haggling"

func ExampleTalk() {
	Talk(700, haggling.Perfect(haggling.Average), 2)
	// Output:
	// Une discussion. Le minimum secret est de 700 €.
	//                        600  650  700  750  800  850  900  950
	// au départ              12%  12%  12%  12%  12%  12%  12%  12%
	// offre 450, il dit 850  34%  33%  32%    .    .    .    .    .
	// offre 500, il dit 800    .    . 100%    .    .    .    .    .
	// offre 600, il dit 750    .    . 100%    .    .    .    .    .
	// acheté 650 €
}

func ExampleCompare() {
	Compare(bike(haggling.Usual, 1000), []string{"1 000 essais"}, []haggling.Strategy{Advisor(1000)})
	// Output:
	// commence à  économie  achats
	// 1 000 essais                  650 €    150 €     75%
}

func ExampleMistaken() {
	placid, touchy := haggling.Usual, haggling.Usual
	placid.Offense, touchy.Offense = 0.1, 1
	Mistaken(placid, touchy)
	// Output:
	// le vendeur est     on le croit        économie
	// susceptible        susceptible           135 €
	// susceptible        placide                53 €
	// placide            placide               256 €
	// placide            susceptible           184 €
}

func ExampleWanted() {
	Wanted([]int{1000, 2000})
	// Output:
	// il vaut pour vous  première offre  achats  prix moyen payé
	//            1000 €           450 €     54%            694 €
	//            2000 €           900 €     97%            936 €
}
