// Commande train : apprend à un réseau à répondre comme les vendeurs d'eBay, et le
// compare à un tableau de moyennes et à la formule du package haggling.
//
// Les fichiers du NBER doivent être téléchargés à la main, voir le package ebay.
package main

import (
	"encoding/json"
	"flag"
	"log"
	"math/rand"
	"os"
	"time"

	"github.com/owulveryck/alphazego/exp/realseller"
)

func main() {
	cfg := realseller.DefaultConfig()
	dir := flag.String("data", ".", "dossier de anon_bo_threads.csv.gz et anon_bo_lists.csv.gz")
	out := flag.String("out", "vendeur.json", "fichier où enregistrer le réseau, à chaque passage")
	part := flag.Float64("part", 1, "part des vendeurs à apprendre, de 0 à 1 ; un vendeur sur dix reste réservé aux tests")
	flag.IntVar(&cfg.Epochs, "epochs", cfg.Epochs, "passages sur tous les exemples")
	flag.Float64Var(&cfg.Rate, "rate", cfg.Rate, "longueur des premiers pas de l'apprentissage")
	flag.Int64Var(&cfg.Seed, "seed", cfg.Seed, "graine du hasard")
	flag.Parse()

	start := time.Now()
	logf := func(format string, args ...any) {
		log.Printf("[%v] "+format, append([]any{time.Since(start).Round(time.Second)}, args...)...)
	}
	train, test, err := realseller.Read(*dir, *part)
	if err != nil {
		log.Fatal(err)
	}
	logf("%d réponses à apprendre, %d de vendeurs réservés aux tests", len(train), len(test))

	// Les adversaires du réseau. Quelques millions d'exemples leur suffisent.
	some := train[:min(len(train), 5_000_000)]
	simple := realseller.GroupedExamples(test)
	scores := map[string]float64{}
	record := func(name string, examples []realseller.Example, p realseller.Predictor) {
		scores[name] = realseller.Surprise(examples, p)
		logf("%s : surprise %.4f", name, scores[name])
	}
	table := realseller.NewTable(some)
	record("tableau", test, table.Predict)
	record("tableau, réponses simplifiées", simple, realseller.Grouped(table.Predict))
	habits, err := realseller.FitFormula(some, 6000, rand.New(rand.NewSource(cfg.Seed)))
	if err != nil {
		log.Fatal(err)
	}
	logf("formule ajustée : %+v", habits)
	formula, err := realseller.Formula(habits)
	if err != nil {
		log.Fatal(err)
	}
	record("formule ajustée, réponses simplifiées", simple, formula)

	invented, err := realseller.Formula(realseller.Invented())
	if err != nil {
		log.Fatal(err)
	}
	record("vendeur inventé, réponses simplifiées", simple, invented)

	_, err = realseller.Train(train, cfg, func(epoch int, m *realseller.Model) error {
		logf("passage %d sur %d", epoch, cfg.Epochs)
		record("réseau", test, m.Respond)
		record("réseau, réponses simplifiées", simple, realseller.Grouped(m.Respond))
		m.Scores = scores
		return save(*out, m)
	})
	if err != nil {
		log.Fatal(err)
	}
	logf("réseau enregistré dans %s", *out)
}

// save écrit le modèle à côté puis le renomme : une coupure pendant l'écriture ne détruit
// pas le précédent.
func save(path string, m *realseller.Model) error {
	data, err := json.Marshal(m)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path+".tmp", data, 0o644); err != nil {
		return err
	}
	return os.Rename(path+".tmp", path)
}
