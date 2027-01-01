package main

import (
	"math/rand"

	"github.com/owulveryck/alphazego/livre/chapitre11/sharing"
)

// Un carnet plat, puis le même carnet dans l'ordre inverse : le moteur prend toujours
// la première offre de la liste. Avec la règle du duel, il a une préférence, et tout
// le monde y perd.
func ExampleCompare() {
	Compare(1100, 1)
	// Output:
	// Un accord est un match nul, une seule offre, 1100 essais :
	//  A garde  essais  part des points
	//      0 €     100             50 %
	//    100 €     100             50 %
	//    200 €     100             50 %
	//    300 €     100             50 %
	//    400 €     100             50 %
	//    500 €     100             50 %
	//    600 €     100             50 %
	//    700 €     100             50 %
	//    800 €     100             50 %
	//    900 €     100             50 %
	//   1000 €     100             50 %
	// Ce que cela donne :
	//   A propose : 0 € pour A, 1000 € pour B
	//   B accepte : 0 € pour A, 1000 € pour B
	//
	// Les mêmes offres, dans l'ordre inverse, une seule offre, 1100 essais :
	//  A garde  essais  part des points
	//   1000 €     100             50 %
	//    900 €     100             50 %
	//    800 €     100             50 %
	//    700 €     100             50 %
	//    600 €     100             50 %
	//    500 €     100             50 %
	//    400 €     100             50 %
	//    300 €     100             50 %
	//    200 €     100             50 %
	//    100 €     100             50 %
	//      0 €     100             50 %
	// Ce que cela donne :
	//   A propose : 1000 € pour A, 0 € pour B
	//   B refuse, pas d'accord : 150 € chacun
	//
	// Celui qui obtient le plus a gagné, une seule offre, 1100 essais :
	//  A garde  essais  part des points
	//      0 €      28             12 %
	//    100 €      28             12 %
	//    200 €      28             12 %
	//    300 €      28             12 %
	//    400 €      28             12 %
	//    500 €     118             50 %
	//    600 €     166             55 %
	//    700 €     169             56 %
	//    800 €     169             56 %
	//    900 €     169             56 %
	//   1000 €     169             56 %
	// Ce que cela donne :
	//   A propose : 700 € pour A, 300 € pour B
	//   B refuse, pas d'accord : 150 € chacun
}

// En faisant de la négociation un duel, B refuse plus que ce qu'il aurait ailleurs.
func ExamplePlay_duel() {
	Play(duel{sharing.New(1)}, 10000, rand.New(rand.NewSource(1)))
	Play(duel{sharing.New(1).Offer(500)}, 1000, rand.New(rand.NewSource(1)))
	Play(duel{sharing.New(1).Offer(300)}, 1000, rand.New(rand.NewSource(1)))
	// Output:
	// A propose : 700 € pour A, 300 € pour B
	//   B refuse, pas d'accord : 150 € chacun
	//   B accepte : 500 € pour A, 500 € pour B
	//   B accepte : 300 € pour A, 700 € pour B
}
