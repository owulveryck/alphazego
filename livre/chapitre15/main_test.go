package main

// Après mille ventes, le neurone a retrouvé la règle, à quelques euros près, et il
// estime un vélo qu'il n'a jamais vu.
func ExampleBikes() {
	Bikes([]int{0, 1, 1000}, 1)
	// Output:
	// ventes  départ  marque  récent  abîmé  vélo caché
	//      0       0       0       0      0           0
	//      1      96      96      96      0         287
	//   1000     303     400     294   -198         799
}

// Le programme entier. Le contrôle ne trouve aucun désaccord dans le bon calcul, et la
// perte ne montre pas que l'autre est faux.
func Example() {
	main()
	// Output:
	// Un neurone estime des vélos, en euros :
	// ventes  départ  marque  récent  abîmé  vélo caché
	//      0       0       0       0      0           0
	//      1      96      96      96      0         287
	//     10     219     123     186     44         571
	//    100     300     374     281   -176         779
	//   1000     303     400     294   -198         799
	//
	// Un réseau de 2442 nombres, tirés au hasard. Le piège :
	// case         2    3    4    6    7    8
	// instinct   30%   5%  13%  24%   9%  18%
	// valeur    croix 0.46, ronds 0.54
	// Le coin :
	// case         2    3    4    5    6    7    8    9
	// instinct   19%   5%  10%  16%  15%  11%  17%   6%
	// valeur    croix 0.31, ronds 0.69
	//
	// Le contrôle, nombre par nombre. Désaccords :
	// le bon calcul    0
	// l'erreur de signe 340
	//
	// La page du piège, montrée encore et encore :
	// corrections  perte  perte avec l'erreur de signe
	//           0  0.253  0.253
	//          10  0.001  0.019
	//         100  0.000  0.009
	//        1000  0.000  0.000
	//
	// Le piège :
	// case         2    3    4    6    7    8
	// instinct   12%   3%  33%  26%   5%  21%
	// valeur    croix 0.61, ronds 0.39
	// Le coin, dont on ne lui a jamais parlé :
	// case         2    3    4    5    6    7    8    9
	// instinct   11%   3%  23%  13%  16%   7%  21%   5%
	// valeur    croix 0.42, ronds 0.58
}
