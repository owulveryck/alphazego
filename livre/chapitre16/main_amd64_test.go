package main

// Le programme entier, sur un processeur Intel ou AMD : sur des plateaux nouveaux, le réseau
// dépasse son professeur. Un processeur ARM n'arrondit pas tout à fait pareil, et
// donne d'autres nombres : voir main_arm64_test.go.
func Example() {
	main()
	// Output:
	// Le cahier a 1721 pages. Le réseau les apprend.
	// Coups parfaits sur 100, à l'examen :
	//                           avec page  une autre face  nouveaux
	// plateaux                       1201       1236        754
	// le cahier                      98.8       43.7       43.2
	// le réseau,   0 passages        32.2       36.4       37.4
	// le réseau,   1 passages        48.4       50.3       58.4
	// le réseau,  10 passages        68.5       63.2       68.7
	// le réseau,  50 passages        92.8       86.9       87.1
	// le réseau, 200 passages        96.1       93.8       94.8
	//
	// Avec 30 essais de recherche :
	// sans conseil                   85.6       93.4       98.3
	// le cahier                      98.8       94.3       98.4
	// le réseau                      99.4       98.6       99.2
	//
	// Les mêmes leçons, 200 fois chacune, mais l'une après l'autre :
	// le réseau bachoteur            49.6       50.8       53.7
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
	//     X    O  18%
	//   27%  31%    X
	//    4%  16%   6%
}
