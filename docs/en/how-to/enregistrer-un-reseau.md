# Save a network and load it back

Training can take hours. This guide shows how to keep the result, reuse it, and resume learning later.

## Save

A [`neural.Network`](https://pkg.go.dev/github.com/owulveryck/alphazego/neural#Network) is saved as JSON:

```go
data, err := json.Marshal(network)
if err != nil {
	log.Fatal(err) // a weight is no longer a number: learning has diverged
}
if err := os.WriteFile("tictactoe.json", data, 0o644); err != nil {
	log.Fatal(err)
}
```

## Load back

```go
data, err := os.ReadFile("tictactoe.json")
if err != nil {
	log.Fatal(err)
}
network := new(neural.Network)
if err := json.Unmarshal(data, network); err != nil {
	log.Fatal(err)
}
net := selfplay.NewNet(network)
best := mcts.NewAlphaMCTS(net, 1.5).RunMCTS(state, 100)
```

The network loaded back gives exactly the same answers. It can also **resume its learning**: give it to a [`Memory`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Memory) and to a [`Trainer`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Trainer), like a new network. The memory of the games, however, starts empty.

## Also save the meaning of the numbers

The file contains the weights, not what the inputs mean. If you change the order or the scale of [`Features`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board#Tensorizable.Features) after training, the network loaded back will answer nonsense, **without any error**.

As soon as the network has to be used for a long time, save this meaning next to the weights:

```go
type savedModel struct {
	Inputs  []string        `json:"inputs"`  // the name of each input, in order
	Trained string          `json:"trained"` // on what, and how many games
	Network *neural.Network `json:"network"`
}
```

When loading, compare the names with those of the program, and refuse the file if they differ. This is what [`exp/realseller`](https://github.com/owulveryck/alphazego/blob/main/exp/realseller/model.go) does for its learned seller.

## Good to know

- **Save during training**, every few hundred games. An interruption then does not lose everything.
- **A [`Table`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Table) cannot be saved.** It is meant for small problems, which are quickly learned again.
- **The file is small**: about 0.5 MB for the seller network, trained on 33 million answers.
