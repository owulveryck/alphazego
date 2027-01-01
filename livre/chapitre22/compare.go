package main

// Comparison dit quels acheteurs on compare entre eux. Elle retourne un numéro de groupe,
// ou -1 pour laisser cette offre de côté.
type Comparison func(r Record) int

// Everyone compare tous les acheteurs.
func Everyone(Record) int { return 0 }

// SameItem compare les acheteurs d'un même exemplaire.
func SameItem(r Record) int { return r.Item }

// Twins compare les premiers acheteurs d'exemplaires identiques, affichés en même temps.
func Twins(r Record) int {
	if !r.First || r.Month > 0 {
		return -1
	}
	return r.Seller
}

// Gap dit ce que rapporte une offre de plus qu'une autre, en moyenne, là où les deux ont
// été faites dans un même groupe. Les groupes où elles l'ont souvent été comptent plus.
func Gap(records []Record, by Comparison, offer, other float64) float64 {
	type side struct{ saved, number float64 }
	groups := map[int]*[2]side{}
	for _, r := range records {
		group := by(r)
		if group < 0 || r.Offer != offer && r.Offer != other {
			continue
		}
		if groups[group] == nil {
			groups[group] = &[2]side{}
		}
		s := &groups[group][0]
		if r.Offer == other {
			s = &groups[group][1]
		}
		s.saved += r.Saved
		s.number++
	}
	sum, weights := 0.0, 0.0
	for _, g := range groups {
		a, b := g[0], g[1]
		if a.number == 0 || b.number == 0 {
			continue // ce groupe ne permet pas de comparer
		}
		weight := a.number * b.number / (a.number + b.number)
		sum += weight * (a.saved/a.number - b.saved/b.number)
		weights += weight
	}
	return sum / weights
}

// Truth rejoue le même marché deux fois, en imposant chaque offre à tous les acheteurs, et
// compare les premiers acheteurs des vendeurs où les deux offres ont vraiment été faites.
// Sur un vrai marché, personne ne peut le faire.
func Truth(w World, records []Record, offer, other float64) float64 {
	made := map[int][2]bool{}
	for _, r := range records {
		if Twins(r) >= 0 {
			m := made[r.Seller]
			made[r.Seller] = [2]bool{m[0] || r.Offer == offer, m[1] || r.Offer == other}
		}
	}
	var saved [2]float64
	number := 0.0
	for i, forced := range []float64{offer, other} {
		w.Forced = forced
		for _, r := range w.Trade() {
			if Twins(r) >= 0 && made[r.Seller] == [2]bool{true, true} {
				saved[i] += r.Saved
				number += 0.5
			}
		}
	}
	return (saved[0] - saved[1]) / number
}
