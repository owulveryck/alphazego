package main

// Le programme entier, sur un processeur ARM : sur des plateaux nouveaux, le réseau
// dépasse son professeur. Un processeur Intel ou AMD n'arrondit pas tout à fait pareil, et
// donne d'autres nombres : voir main_amd64_test.go.
func Example() {
	main()
	// Output:
	// Le cahier a 1834 pages. Le réseau les apprend.
	// Coups parfaits sur 100, à l'examen :
	//                           avec page  une autre face  nouveaux
	// plateaux                       1281       1220        690
	// le cahier                      98.8       43.4       41.7
	// le réseau,   0 passages        37.8       42.8       41.3
	// le réseau,   1 passages        48.3       51.3       56.1
	// le réseau,  10 passages        63.4       59.1       65.4
	// le réseau,  50 passages        91.4       86.4       86.4
	// le réseau, 200 passages        97.3       94.0       96.1
	//
	// Avec 30 essais de recherche :
	// sans conseil                   85.0       94.5       98.7
	// le cahier                      98.9       95.1       98.6
	// le réseau                      99.8       99.3       99.9
	//
	// Les mêmes leçons, 200 fois chacune, mais l'une après l'autre :
	// le réseau bachoteur            49.8       52.2       52.2
	//
	// Le cahier, sur une page :
	//   11%    O    X
	//     X  44%   8%
	//   10%  20%   9%
	// Le cahier, sur la même, vue dans un miroir :
	//     X    O  17%
	//   17%  17%    X
	//   17%  17%  17%
	// Le réseau, sur la feuille dans le miroir :
	//     X    O   4%
	//    7%  52%    X
	//   18%  13%   6%
}
