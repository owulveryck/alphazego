package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"math/rand"
	"strconv"
	"strings"
)

// Purchase est un achat noté dans le carnet : qui a conseillé l'offre, et ce qu'il a fait
// économiser, en part du prix affiché. Un achat manqué compte pour 0.
type Purchase struct {
	Program bool // vrai si le sort a désigné le programme, faux pour votre habitude
	Saved   float64
}

// Draw tire à pile ou face qui va conseiller la prochaine offre.
func Draw(rng *rand.Rand) bool { return rng.Intn(2) == 0 }

// Compare retourne ce que le programme a fait économiser de plus que l'habitude, en
// moyenne, et la marge d'erreur de cet écart.
func Compare(purchases []Purchase) (gap, margin float64) {
	var sum, squares, number [2]float64
	for _, p := range purchases {
		side := 0
		if p.Program {
			side = 1
		}
		sum[side] += p.Saved
		squares[side] += p.Saved * p.Saved
		number[side]++
	}
	variance := 0.0
	for side := range 2 {
		mean := sum[side] / number[side]
		variance += (squares[side]/number[side] - mean*mean) / (number[side] - 1)
		gap += mean * float64(2*side-1)
	}
	return gap, math.Sqrt(variance)
}

// Verdict dit ce que l'on a le droit de conclure : la vérité s'éloigne rarement de plus de
// deux marges.
func Verdict(gap, margin float64) string {
	switch {
	case gap > 2*margin:
		return "le programme fait mieux"
	case gap < -2*margin:
		return "l'habitude fait mieux"
	}
	return "on ne sait pas"
}

// Read lit un carnet : une ligne par achat, avec « programme » ou « habitude », le prix
// affiché, et le prix payé. Le prix payé est vide si l'achat ne s'est pas fait.
func Read(r io.Reader) ([]Purchase, error) {
	lines, err := csv.NewReader(r).ReadAll()
	if err != nil {
		return nil, err
	}
	var purchases []Purchase
	for i, line := range lines {
		if i == 0 {
			continue // les titres des colonnes
		}
		if len(line) != 3 || line[0] != "programme" && line[0] != "habitude" {
			return nil, fmt.Errorf("ligne %d : il faut « programme » ou « habitude », le prix affiché et le prix payé", i+1)
		}
		p := Purchase{Program: line[0] == "programme"}
		if paid := strings.TrimSpace(line[2]); paid != "" {
			listed, err1 := strconv.ParseFloat(strings.TrimSpace(line[1]), 64)
			price, err2 := strconv.ParseFloat(paid, 64)
			if err1 != nil || err2 != nil || listed <= 0 {
				return nil, fmt.Errorf("ligne %d : prix illisible", i+1)
			}
			p.Saved = 1 - price/listed
		}
		purchases = append(purchases, p)
	}
	return purchases, nil
}

// Market est un marché inventé pour savoir combien d'achats il faudrait. Une offre
// réussit une fois sur deux, et fait alors économiser de 0 à 40 %. Better est ce que le
// programme fait vraiment gagner de plus, en part du prix.
type Market struct{ Better float64 }

// Buy tire au sort le résultat d'un achat.
func (m Market) Buy(rng *rand.Rand) Purchase {
	p := Purchase{Program: Draw(rng)}
	if rng.Float64() < 0.5 {
		p.Saved = 0.4 * rng.Float64()
		if p.Program {
			p.Saved += 2 * m.Better // une offre sur deux réussit
		}
	}
	return p
}
