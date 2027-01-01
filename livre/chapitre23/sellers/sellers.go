// Package sellers contient ce qu'ont répondu de vrais vendeurs d'eBay à 35 millions
// d'offres, et un réseau qui apprend à répondre comme eux.
//
// Le fichier replies.csv ne contient que des totaux : aucune négociation, aucun vendeur,
// aucun objet. Une sorte de situation rencontrée moins de 20 fois en est absente. Les
// données complètes viennent du NBER :
// https://www.nber.org/research/data/best-offer-sequential-bargaining.
package sellers

import (
	_ "embed"
	"encoding/csv"
	"fmt"
	"strconv"
	"strings"
)

// Levels est le nombre de niveaux de prix, de 5 % en 5 % du prix affiché. Le niveau 13
// est 65 %.
const Levels = 20

// Before dit ce qui vient de se passer.
type Before int

const (
	Nothing Before = iota // c'est la première offre
	Refused               // le vendeur vient de refuser une offre, ou n'a pas répondu
	Asked                 // le vendeur vient de demander un autre prix
)

// Situation est ce que l'on sait au moment où le vendeur doit répondre.
type Situation struct {
	Band   int    // le prix affiché : 0 sous 20 $, 1 sous 100 $, 2 sous 500 $, 3 sous 2 000 $, 4 au-delà
	Before Before // ce qui vient de se passer
	Level  int    // le niveau de l'offre refusée, ou du prix demandé. 0 à la première offre
	Offer  int    // le niveau de l'offre
}

// Les réponses possibles sont numérotées : 0 pour oui, 1 pour non, puis une par niveau de
// prix demandé.
const (
	Yes     = 0
	No      = 1
	Replies = 2 + Levels
)

// Ask retourne le numéro de la réponse « je demande ce niveau de prix ».
func Ask(level int) int { return 1 + level }

// AskedLevel retourne le niveau du prix demandé, ou 0 si la réponse est oui ou non.
func AskedLevel(reply int) int { return max(0, reply-1) }

// Count est le nombre de fois où chaque réponse a été donnée dans une situation.
type Count struct {
	Situation
	Replies [Replies]float64
	Total   float64
}

//go:embed replies.csv
var file string

// Read retourne les totaux : ceux des vendeurs que le réseau étudiera, et ceux d'un
// vendeur sur dix, mis de côté pour l'examen.
func Read() (study, exam []Count, err error) {
	lines, err := csv.NewReader(strings.NewReader(file)).ReadAll()
	if err != nil {
		return nil, nil, err
	}
	for _, line := range lines[1:] {
		numbers := make([]int, len(line))
		for i, text := range line {
			if numbers[i], err = strconv.Atoi(text); err != nil {
				return nil, nil, fmt.Errorf("sellers: %w", err)
			}
		}
		c := Count{Situation: Situation{Before: Before(numbers[1]), Band: numbers[2], Level: numbers[3], Offer: numbers[4]}}
		for i, n := range numbers[5:] {
			c.Replies[i] = float64(n)
			c.Total += float64(n)
		}
		if numbers[0] == 1 {
			exam = append(exam, c)
		} else {
			study = append(study, c)
		}
	}
	return study, exam, nil
}
