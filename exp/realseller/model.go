package realseller

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"slices"

	"github.com/owulveryck/alphazego/neural"
)

// Config règle l'apprentissage.
type Config struct {
	Hidden []int   // neurones de chaque couche cachée
	Epochs int     // passages sur tous les exemples
	Batch  int     // exemples par pas de gradient
	Rate   float64 // longueur des premiers pas ; elle baisse ensuite jusqu'à 1 % de Rate
	Seed   int64   // graine du hasard : la même redonne le même réseau
}

// DefaultConfig retourne des réglages adaptés à quelques millions d'exemples.
func DefaultConfig() Config {
	return Config{Hidden: []int{128, 64}, Epochs: 3, Batch: 256, Rate: 0.3, Seed: 1}
}

// Model est un vendeur appris. Il s'enregistre avec encoding/json : le fichier contient
// tout ce qu'il faut pour s'en resservir ou refaire le même apprentissage.
type Model struct {
	Inputs   []string // nom des entrées du réseau, dans l'ordre
	Replies  []string // nom des réponses, dans l'ordre
	Config   Config
	Examples int                // exemples d'apprentissage
	Seen     map[string]int     // exemples par sorte de situation, voir [Model.Known]
	Scores   map[string]float64 // résultats mesurés, à remplir par l'appelant
	Network  *neural.Network
}

// names retourne le sens des entrées et des sorties du réseau dans ce programme.
func names() (in, out []string) {
	for _, i := range inputs {
		in = append(in, i.name)
	}
	for r := range replies {
		out = append(out, Reply(r).String())
	}
	return in, out
}

// Train apprend à répondre comme les vendeurs des exemples, et à prédire l'économie
// finale de l'acheteur. À chaque passage, il appelle progress avec le modèle du moment,
// que l'on peut enregistrer ; une erreur de progress arrête tout.
func Train(examples []Example, cfg Config, progress func(epoch int, m *Model) error) (*Model, error) {
	if len(examples) == 0 || cfg.Epochs < 1 || cfg.Batch < 1 || !(cfg.Rate > 0) {
		return nil, errors.New("realseller: il faut des exemples, et Epochs, Batch et Rate positifs")
	}
	rng := rand.New(rand.NewSource(cfg.Seed))
	network, err := neural.New(len(inputs), cfg.Hidden, replies, 1, rng)
	if err != nil {
		return nil, err
	}
	m := &Model{Config: cfg, Examples: len(examples), Seen: map[string]int{}, Scores: map[string]float64{}, Network: network}
	m.Inputs, m.Replies = names()
	places := map[place]int{}
	for _, e := range examples {
		places[placeOf(e.Situation)]++
	}
	for p, count := range places {
		m.Seen[p.String()] = count
	}
	batches := (len(examples) + cfg.Batch - 1) / cfg.Batch
	batch := make([]neural.Sample, 0, cfg.Batch)
	for epoch := range cfg.Epochs {
		order := rng.Perm(len(examples))
		for b := range batches {
			batch = batch[:0]
			for _, i := range order[b*cfg.Batch : min((b+1)*cfg.Batch, len(order))] {
				batch = append(batch, examples[i].sample())
			}
			done := float64(epoch*batches+b) / float64(cfg.Epochs*batches)
			if _, err := network.Train(batch, cfg.Rate*(1-0.99*done), 0); err != nil {
				return nil, err
			}
		}
		if progress != nil {
			if err := progress(epoch+1, m); err != nil {
				return nil, err
			}
		}
	}
	return m, nil
}

// sample convertit un exemple pour le réseau.
func (e Example) sample() neural.Sample {
	policy := make([]float64, replies)
	policy[e.Reply] = 1
	return neural.Sample{Features: e.features(), Legal: e.legal(), Policy: policy, Values: []float64{float64(e.Saving)}}
}

// Predict retourne la probabilité de chaque réponse à l'offre en attente, et l'économie
// moyenne des acheteurs qui étaient dans cette situation, en part du prix affiché.
func (m *Model) Predict(s Situation) (probabilities []float64, saving float64) {
	policy, values := m.Network.Predict(s.features(), s.legal())
	return policy, values[0]
}

// Respond est un [Predictor] : la première partie de [Model.Predict].
func (m *Model) Respond(s Situation) []float64 {
	probabilities, _ := m.Predict(s)
	return probabilities
}

// enough est le nombre d'exemples à partir duquel une situation est connue. Avec 1 000
// exemples, une part observée se trompe rarement de plus de 3 points.
const enough = 1000

// Known indique si assez d'acheteurs ont fait une telle offre pour que la prédiction
// soit crédible. Une situation est « telle » si le niveau de l'offre, la réponse
// précédente, et le prix demandé ou l'offre précédente sont les mêmes.
//
// Sans ce contrôle, un programme qui cherche la meilleure offre trouve surtout les
// erreurs du réseau : il conseillerait par exemple d'offrir 5 %, puis 65 %, ce que
// presque personne n'a fait.
func (m *Model) Known(s Situation) bool { return m.Seen[placeOf(s).String()] >= enough }

// UnmarshalJSON relit un modèle. Il refuse un réseau dont les entrées ou les réponses
// n'ont pas le sens que leur donne ce programme : ses prédictions seraient fausses sans
// que rien ne le montre.
func (m *Model) UnmarshalJSON(data []byte) error {
	type plain Model // sans méthodes, pour ne pas revenir ici
	var read plain
	if err := json.Unmarshal(data, &read); err != nil {
		return fmt.Errorf("realseller: modèle illisible : %w", err)
	}
	in, out := names()
	if !slices.Equal(read.Inputs, in) || !slices.Equal(read.Replies, out) || read.Network == nil {
		return errors.New("realseller: ce modèle vient d'une autre version du programme")
	}
	*m = Model(read)
	return nil
}
