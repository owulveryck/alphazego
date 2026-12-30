package neural_test

import (
	"encoding/json"
	"fmt"
	"math/rand"

	"github.com/owulveryck/alphazego/neural"
)

// Le réseau apprend deux situations opposées : selon l'entrée active, il doit
// choisir l'action 0 et gagner, ou l'action 1 et perdre.
func ExampleNetwork_Train() {
	n, err := neural.New(2, []int{8}, 3, 1, rand.New(rand.NewSource(1)))
	if err != nil {
		fmt.Println(err)
		return
	}
	legal := []bool{true, true, false} // l'action 2 est toujours interdite
	batch := []neural.Sample{
		{Features: []float32{1, 0}, Legal: legal, Policy: []float64{1, 0, 0}, Values: []float64{1}},
		{Features: []float32{0, 1}, Legal: legal, Policy: []float64{0, 1, 0}, Values: []float64{-1}},
	}
	for range 2000 {
		if _, err := n.Train(batch, 0.1, 0); err != nil {
			fmt.Println(err)
			return
		}
	}
	for _, s := range batch {
		policy, values := n.Predict(s.Features, s.Legal)
		fmt.Printf("policy %.1f, value %+.1f\n", policy, values[0])
	}
	// Output:
	// policy [1.0 0.0 0.0], value +1.0
	// policy [0.0 1.0 0.0], value -1.0
}

// Un réseau s'enregistre avec ce qui permet de s'en resservir : ici, le nom de ses
// entrées.
func ExampleNetwork_MarshalJSON() {
	type model struct {
		Inputs  []string
		Network *neural.Network
	}
	network, err := neural.New(2, []int{8}, 3, 1, rand.New(rand.NewSource(1)))
	if err != nil {
		fmt.Println(err)
		return
	}
	file, err := json.Marshal(model{Inputs: []string{"offre", "prix affiché"}, Network: network})
	if err != nil {
		fmt.Println(err)
		return
	}

	var read model
	if err := json.Unmarshal(file, &read); err != nil {
		fmt.Println(err)
		return
	}
	situation, legal := []float32{0.6, 1}, []bool{true, true, true}
	_, before := network.Predict(situation, legal)
	_, after := read.Network.Predict(situation, legal)
	fmt.Println(read.Inputs, before[0] == after[0])
	// Output: [offre prix affiché] true
}
