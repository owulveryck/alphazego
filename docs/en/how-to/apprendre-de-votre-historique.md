# Learn from your negotiation history

You have kept track of past negotiations: supplier quotes, purchases between companies. This guide builds a program that learns how your suppliers answer, then recommends which offer to make. It is the method [tried on eBay](../explanation/vendeur-appris.md), written for your data.

Everything stays on your computer: no data is sent anywhere.

## Do you have what it takes?

- **The offers and the answers**, one by one. The final price alone is not enough: it does not say what the supplier refused.
- **The failures too.** With agreements only, the program would believe that everyone says yes. This is [survivorship bias](../reference/glossaire.md#survivorship-bias).
- **Enough examples.** The program only recommends an offer if it knows at least 50 cases of it, at this round of the negotiation. So it needs many in total.

How many? We measured it with an invented history (step 8), where the offers range from 30 to 95% of the quote. The gain is counted in points: 1 point is worth 1% of the quote, that is €100 for €10,000.

| Answers learned | Average gain of the program |
|---|---|
| 1,000 | 3 to 9 points |
| 2,000 | 12 |
| 3,000 | 12 to 15 |
| 6,000 | 17 to 18 |
| 12,000 | 18 |
| None: always offer 50, then 65, then 80% | 14 |

**Below about 3,000 answers, a simple rule does better.** Fewer are needed if your offers always fall on the same levels, for example 80, 85 and 90%. Depending on what you have:

| You have | What to do |
|---|---|
| A few dozen negotiations with the same supplier | Guess their habits, with [`-past`](preparer-un-achat.md#take-into-account-what-you-know-about-the-seller) |
| Fewer than 3,000 answers, from various suppliers | Follow this guide to know your chances of getting a yes, with the `-offer` option. Keep a simple rule to decide |
| More | This whole guide |

## 1. Prepare the file

Create `history.csv`, a text file with columns that any spreadsheet can save. One line per offer, in the order they were made:

```
supplier,quote,amount,offer,answer
Durand,D-101,12000,9000,10800
Durand,D-101,12000,10000,yes
Martin,D-102,3500,2100,no
Martin,D-102,3500,2600,end
```

The answer is one of these four cases:

| Answer | Meaning | For example |
|---|---|---|
| `yes` | They accept | €10,000 for a quote of €12,000: deal done |
| `no` | They refuse, but you can continue | "I can't go down to that price" |
| `end` | They stop the discussion, or no longer answer | Two reminders, silence |
| a price | They ask for this price | `10800`: they lower their quote from €12,000 to €10,800 |

Write the amounts without spaces or "€", with a point for the cents. If your spreadsheet separates columns with semicolons, see [Adapt it to your case](#adapt-it-to-your-case). If these suppliers are individuals, replace their names with numbers.

## 2. Read the history

You need Go 1.26 or later. In an empty folder:

```bash
mkdir quotes && cd quotes
go mod init quotes
go get github.com/owulveryck/alphazego
```

The code of this guide goes into `main.go`, block after block. Prices are counted as a percentage of the quote, in steps of 5%: a quote of €500 and another of €50,000 become comparable.

```go
package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"hash/fnv"
	"log"
	"math"
	"math/rand"
	"os"
	"strconv"

	"github.com/owulveryck/alphazego/decision"
	"github.com/owulveryck/alphazego/mcts"
	"github.com/owulveryck/alphazego/neural"
	"github.com/owulveryck/alphazego/selfplay"
)

const (
	maxOffers = 3  // most offers for a single quote
	enough    = 50 // cases needed to believe a prediction
)

// The possible answers of the supplier.
const (
	yes     = iota // they accept
	no             // they refuse, but we can continue
	over           // they stop the discussion
	counter        // they ask 50% of the quote; counter+1: 55%, etc. up to 95%

	replies = counter + 10
)

// asked returns the price asked by an answer, in % of the quote.
func asked(reply int) int { return 50 + 5*(reply-counter) }

// percent gives a price in % of the quote, rounded to the nearest 5%.
func percent(price, quote float64) int { return 5 * int(math.Round(20*price/quote)) }

// Situation is what we know when the supplier must answer. Prices are in %
// of the quote.
type Situation struct {
	Quote float64 // amount of the quote, in euros
	Round int     // offers already refused
	Last  int     // the previous offer, 0 if there is none
	Ask   int     // what they ask: 100 at first
	Offer int     // the offer they must answer
}

// Example is a past situation, and the answer obtained.
type Example struct {
	Situation
	Supplier string
	Reply    int
}

// parse translates a written answer: yes, no, end, or the price asked.
func (s Situation) parse(word string) (int, error) {
	switch word {
	case "yes":
		return yes, nil
	case "no":
		return no, nil
	case "end":
		return over, nil
	}
	price, err := strconv.ParseFloat(word, 64)
	if err != nil {
		return 0, fmt.Errorf("unknown answer %q", word)
	}
	switch ask := max(percent(price, s.Quote), 50); {
	case ask >= s.Ask:
		return no, nil // they do not go down: it is a refusal
	case ask <= s.Offer:
		return yes, nil
	default:
		return counter + (ask-50)/5, nil
	}
}

// after returns the situation after a refusal or a new price.
func (s Situation) after(reply int) Situation {
	s.Round, s.Last = s.Round+1, s.Offer
	if reply >= counter {
		s.Ask = asked(reply)
	}
	return s
}

// read reads the file. Columns: supplier, quote, amount, offer, answer.
func read(path string) ([]Example, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return nil, err
	}
	var examples []Example
	open := map[string]Situation{} // where each quote stands
	for i, row := range rows {
		if i == 0 {
			continue // the column titles
		}
		if len(row) < 5 {
			return nil, fmt.Errorf("line %d: 5 columns are needed", i+1)
		}
		quote, err1 := strconv.ParseFloat(row[2], 64)
		offer, err2 := strconv.ParseFloat(row[3], 64)
		if err1 != nil || err2 != nil || quote <= 0 {
			return nil, fmt.Errorf("line %d: unreadable amount or offer", i+1)
		}
		s, ok := open[row[1]]
		if !ok {
			s = Situation{Quote: quote, Ask: 100}
		}
		s.Offer = percent(offer, quote)
		reply, err := s.parse(row[4])
		if err != nil {
			return nil, fmt.Errorf("ligne %d : %w", i+1, err)
		}
		examples = append(examples, Example{s, row[0], reply})
		open[row[1]] = s.after(reply)
	}
	return examples, nil
}
```

## 3. Set some suppliers aside

To know whether the program predicts well, we test it on suppliers **it has never seen**. Testing it on other quotes from the same ones would be too easy: it would already know them.

```go
// split sets one supplier in five aside. They will only be used for checking.
func split(examples []Example) (train, test []Example) {
	for _, e := range examples {
		h := fnv.New32a()
		h.Write([]byte(e.Supplier))
		if h.Sum32()%5 == 0 {
			test = append(test, e)
		} else {
			train = append(train, e)
		}
	}
	return train, test
}
```

## 4. Count: the table of averages

Start with the simplest method. In similar cases, what was the answer? For example, to a first offer of 60%, 27% of eBay sellers say yes. If the network does no better than this table, it is useless.

```go
// Predictor gives the probability of each answer.
type Predictor func(Situation) []float64

// kind groups the situations that look alike: same offer, same try number.
type kind struct{ offer, round int }

func (s Situation) kind() kind { return kind{s.Offer, min(s.Round, maxOffers-1)} }

// legal rules out absurd answers: asking less than the offer, or as much as before.
func (s Situation) legal() []bool {
	ok := make([]bool, replies)
	ok[yes], ok[no], ok[over] = true, true, true
	for r := counter; r < replies; r++ {
		ok[r] = asked(r) > s.Offer && asked(r) < s.Ask
	}
	return ok
}

// newTable predicts by counting similar cases.
func newTable(examples []Example) Predictor {
	all := make([]float64, replies)
	cases := map[kind][]float64{}
	for _, e := range examples {
		k := e.kind()
		if cases[k] == nil {
			cases[k] = make([]float64, replies)
		}
		cases[k][e.Reply]++
		all[e.Reply]++
	}
	return func(s Situation) []float64 {
		p, legal := make([]float64, replies), s.legal()
		var total float64
		for r := range p {
			if !legal[r] {
				continue
			}
			// Few cases? The average of all the examples fills in, and counts as 10.
			p[r] = 10 * (all[r] + 1) / float64(len(examples)+replies)
			if c := cases[s.kind()]; c != nil {
				p[r] += c[r]
			}
			total += p[r]
		}
		for r := range p {
			p[r] /= total
		}
		return p
	}
}

// surprise scores a Predictor: 0 for a mind reader, larger when it is wrong.
func surprise(examples []Example, predict Predictor) float64 {
	var sum float64
	for _, e := range examples {
		sum -= math.Log(max(predict(e.Situation)[e.Reply], 1e-9))
	}
	return sum / float64(len(examples))
}
```

## 5. Train the network

The table treats each kind of case separately. A network connects neighboring cases: what it learns at 60% helps it at 65%. The [`neural`](https://pkg.go.dev/github.com/owulveryck/alphazego/neural) package provides one.

`features` turns the situation into numbers. **This is the function to enrich** with what you know: the deadline requested, the end of the quarter, how long you have known the supplier.

```go
// features describes the situation to the network, with numbers between 0 and 1 or so.
func (s Situation) features() []float32 {
	f := make([]float32, 5+maxOffers)
	f[0] = float32(s.Offer) / 100
	f[1] = float32(s.Ask) / 100
	f[2] = float32(s.Last) / 100
	f[3] = float32(s.Ask-s.Offer) / 100
	f[4] = float32(math.Log10(s.Quote)) / 6 // 1 for a quote of one million
	f[5+min(s.Round, maxOffers-1)] = 1      // first offer, second, etc.
	return f
}

// learn trains a network to answer like the suppliers.
func learn(examples []Example, rng *rand.Rand) (Predictor, error) {
	const epochs, size = 20, 32 // passes over the history, examples learned together
	inputs := len(Situation{Quote: 1}.features())
	network, err := neural.New(inputs, []int{32}, replies, 1, rng)
	if err != nil {
		return nil, err
	}
	for epoch := range epochs {
		order := rng.Perm(len(examples))
		rate := 0.1 * (1 - float64(epoch)/epochs) // smaller and smaller steps
		for len(order) > 0 {
			n := min(size, len(order))
			batch := make([]neural.Sample, n)
			for i, index := range order[:n] {
				e := examples[index]
				policy := make([]float64, replies)
				policy[e.Reply] = 1 // the answer to imitate
				batch[i] = neural.Sample{
					Features: e.features(), Legal: e.legal(), Policy: policy,
					Values: []float64{0}, // the second output of the network is not used here
				}
			}
			if _, err := network.Train(batch, rate, 1e-4); err != nil {
				return nil, err
			}
			order = order[n:]
		}
	}
	return func(s Situation) []float64 {
		p, _ := network.Predict(s.features(), s.legal())
		return p
	}, nil
}
```

In AlphaZero, the [policy](../reference/glossaire.md#policy) says which move to play. Here, it says how the supplier will answer: it is the same output of the network, with another meaning.

## 6. Describe the negotiation to the search

The buyer decides, then the supplier answers **at random**, with the predicted probabilities. It is a [`decision.ChanceState`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#ChanceState), explained in [Model chance](modeliser-le-hasard.md).

```go
const Buyer decision.ActorID = 1

// Rules is what does not change during the negotiation.
type Rules struct {
	Predict Predictor
	Seen    map[kind]int // known cases of each kind
	Else    int          // what the other option would cost, in % of the quote
}

// Purchase is a negotiation in progress.
type Purchase struct {
	*Rules
	now     Situation
	last    decision.ActorID // who has just acted
	waiting bool             // the supplier must answer
	done    bool
	paid    int // price paid, in % of the quote, 0 without an agreement
	history string
}

func (p *Purchase) CurrentActor() decision.ActorID {
	if p.waiting {
		return decision.Nature
	}
	return Buyer
}

func (p *Purchase) PreviousActor() decision.ActorID { return p.last }

func (p *Purchase) Evaluate() decision.ActorID {
	if p.done {
		return decision.Stalemate // no winner: Gain is what scores the end
	}
	return decision.Undecided
}

func (p *Purchase) ID() string { return p.history }

// PossibleMoves: the buyer offers more than before, accepts the price asked, or leaves.
// Then the supplier answers.
func (p *Purchase) PossibleMoves() []decision.State {
	if p.done {
		return nil
	}
	var moves []decision.State
	if p.waiting {
		for reply, chance := range p.Predict(p.now) {
			if chance > 0 {
				moves = append(moves, p.answered(reply))
			}
		}
		return moves
	}
	for offer := p.now.Last + 5; offer < p.now.Ask && p.now.Round < maxOffers; offer += 5 {
		next := *p
		next.now.Offer, next.waiting, next.last = offer, true, Buyer
		next.history += fmt.Sprintf(" %d", offer)
		if p.Seen[next.now.kind()] >= enough { // only what the history knows
			moves = append(moves, &next)
		}
	}
	accept, leave := *p, *p
	accept.done, accept.last, accept.history = true, Buyer, p.history+" accepter"
	accept.paid = p.now.Ask
	leave.done, leave.last, leave.history = true, Buyer, p.history+" partir"
	return append(moves, &accept, &leave)
}

// answered returns the negotiation after an answer from the supplier.
func (p *Purchase) answered(reply int) *Purchase {
	next := *p
	next.waiting, next.last = false, decision.Nature
	next.history += fmt.Sprintf("/%d", reply)
	switch reply {
	case yes:
		next.done, next.paid = true, p.now.Offer
	case over:
		next.done = true
	default:
		next.now = p.now.after(reply)
	}
	return &next
}

// Probabilities follows the order of PossibleMoves.
func (p *Purchase) Probabilities() []float64 {
	if !p.waiting {
		return nil
	}
	var chances []float64
	for _, chance := range p.Predict(p.now) {
		if chance > 0 {
			chances = append(chances, chance)
		}
	}
	return chances
}
```

**The line `p.Seen[...] >= enough` is the most important one.** It forbids the offers that almost nobody has tried. Without it, the search mostly finds the network's errors: on eBay, it recommended offering 5%, then 65% ([the full story](../explanation/vendeur-appris.md#the-trap-a-buyer-who-exploits-the-networks-errors)).

## 7. Ask for advice

What is an agreement worth? What it makes you gain **compared with your other option**, your [BATNA](../reference/glossaire.md#batna). For example, if a competitor would cost you 95% of the quote, an agreement at 80% is worth 15 points, and an agreement at 100% is a loss.

```go
// Gain scores the end: what is saved compared with the other option.
type Gain struct{ selfplay.Uniform }

func (Gain) EvaluateTerminal(s decision.State) map[decision.ActorID]float64 {
	p := s.(*Purchase)
	if p.paid == 0 {
		return nil // no agreement: we take the other option, gain 0
	}
	return map[decision.ActorID]float64{Buyer: float64(p.Else-p.paid) / 100}
}

// advise looks for the best decision.
func advise(p *Purchase) *Purchase {
	search := mcts.NewAlphaMCTS(Gain{}, 4, mcts.WithBestMoveBackup())
	return search.RunMCTS(p, 100_000).(*Purchase)
}

func main() {
	path := flag.String("history", "history.csv", "past negotiations")
	quote := flag.Float64("quote", 10000, "amount of the quote, in euros")
	other := flag.Int("else", 95, "what the other option would cost, in % of the quote")
	offer := flag.Int("offer", 0, "only gives the chances of this first offer, in % of the quote")
	flag.Parse()

	examples, err := read(*path)
	if err != nil {
		log.Fatal(err)
	}
	train, test := split(examples)
	if len(train) == 0 || len(test) == 0 {
		log.Fatal("examples from at least ten suppliers or so are needed")
	}
	table := newTable(train)
	network, err := learn(train, rand.New(rand.NewSource(1)))
	if err != nil {
		log.Fatal(err)
	}
	a, b := surprise(test, table), surprise(test, network)
	fmt.Printf("%d answers learned, %d for checking\n", len(train), len(test))
	fmt.Printf("surprise: %.2f for the table, %.2f for the network\n", a, b)

	rules := &Rules{Predict: network, Seen: map[kind]int{}, Else: *other}
	if a < b {
		rules.Predict = table // the simplest one wins
	}
	for _, e := range train {
		rules.Seen[e.kind()]++
	}
	p := &Purchase{Rules: rules, last: Buyer, now: Situation{Quote: *quote, Ask: 100}}
	if *offer > 0 {
		p.now.Offer = *offer
		fmt.Printf("%d%% of the quote: %.0f%% chance of a yes\n", *offer, 100*p.Predict(p.now)[yes])
		return
	}
	for !p.done {
		p = advise(p)
		switch {
		case p.waiting:
			fmt.Printf("→ Offer €%.0f (%.0f%% chance of a yes). Their answer: ",
				*quote*float64(p.now.Offer)/100, 100*p.Predict(p.now)[yes])
			p = p.answered(listen(p.now))
		case p.paid > 0:
			fmt.Printf("→ Accept €%.0f.\n", *quote*float64(p.paid)/100)
		default:
			fmt.Println("→ Stop here: the other option is better.")
		}
	}
}

// listen reads the supplier's answer from the keyboard.
func listen(s Situation) int {
	for {
		var word string
		if _, err := fmt.Scan(&word); err != nil {
			log.Fatal("no more answers")
		}
		reply, err := s.parse(word)
		if err == nil {
			return reply
		}
		fmt.Printf("%v. Type yes, no, end, or a price: ", err)
	}
}
```

The second argument of [`NewAlphaMCTS`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#NewAlphaMCTS) is the curiosity of the search, [`cpuct`](../reference/glossaire.md#cpuct). It is higher than usual, 4 instead of 1.5. A good offer looks bad at first, as long as the search has not found what to do after a refusal: so it must insist. With 1, the advice lost up to 5 points of gain. With 4, it was equal to the best solution, computed exactly, in the 20 cases tested.

## 8. Try it without data

To see the program work before preparing your file, make up an **invented** history. Put this in `example/main.go`:

```go
// Command example: makes up an invented history of 5,000 quotes.
package main

import (
	"fmt"
	"log"
	"math/rand"

	"github.com/owulveryck/alphazego/decision"
	"github.com/owulveryck/alphazego/decision/samples/haggling"
)

func main() {
	rng := rand.New(rand.NewSource(1))
	fmt.Println("supplier,quote,amount,offer,answer")
	quotes := 0
	for supplier, habits := range haggling.Population(200, rng) { // 200 suppliers
		params := haggling.DefaultParams()
		params.MaxOffers, params.Habits = 3, habits
		start, err := haggling.New(params)
		if err != nil {
			log.Fatal(err)
		}
		for range 25 {
			quotes++
			amount := float64(1+rng.Intn(200)) * 100
			state, seller := start, haggling.NewSeller(start, rng)
			for state.Evaluate() == decision.Undecided {
				moves := state.PossibleMoves()
				next := moves[rng.Intn(len(moves))].(*haggling.Haggling)
				if next.CurrentActor() != decision.Nature {
					break // the buyer accepts the price asked, or leaves
				}
				state = seller.Answer(next)
				reply := fmt.Sprintf("%.0f", amount*state.Ask())
				if state.Bought() {
					reply = "yes"
				} else if state.Evaluate() != decision.Undecided {
					reply = "end"
				}
				offer, _ := next.Offer()
				fmt.Printf("F%03d,D%04d,%.0f,%.0f,%s\n", supplier, quotes, amount, amount*offer, reply)
			}
		}
	}
}
```

```bash
go run ./example > history.csv
go run . -quote 10000 -else 95
```

You type the answers, here `8500`, `7000`, then `yes`:

```
5966 answers learned, 1521 for checking
surprise: 1.62 for the table, 1.53 for the network
→ Offer €5000 (0% chance of a yes). Their answer: 8500
→ Offer €5500 (2% chance of a yes). Their answer: 7000
→ Offer €6000 (71% chance of a yes). Their answer: yes
```

**Why offer €5,000 with a 0% chance?** To bring down the price asked before the offer that counts, the third one. These invented suppliers lower their price at each round, and more so after a low first offer: this is [anchoring](../reference/glossaire.md#anchoring). On eBay, this effect does not appear for identical items. In your case, your history will tell.

[Surprise](../reference/glossaire.md#surprise) scores the prediction errors. The network's is smaller: so it is the one that plays the supplier during the search. The numbers may vary a little from one computer to another.

To know only the chances of a first offer, add `-offer`:

```bash
go run . -quote 10000 -offer 80
```

```
80% of the quote: 21% chance of a yes
```

This is consistent with the file: 21.7% of the first offers at 80% were accepted in it.

The suppliers come from the project's [simulated seller](../explanation/vendeur-inconnu.md). They are there to check that everything works, not to learn how to negotiate.

## 9. Check before relying on it

**The program is too optimistic.** It chooses the offer from which it expects the most, so often the one where it is wrong in your favor. We measured this with 6,000 invented answers, facing 4,000 suppliers never seen before, when the other option costs 95% of the quote:

| Strategy | Average gain, in points of the quote |
|---|---|
| A simple rule: 50, then 65, then 80% | 14.2 |
| The program, according to itself | 18.4 to 20.3 |
| **The program, facing them** | **17.4 to 17.6** |
| The best fixed plan, found afterwards | 17.7 |

So it learns well, but don't believe the gain it announces. And this invented world favors it. **On real eBay data, nothing shows that its advice for the first offer beats a simple rule.**

The only proof that counts is a trial of your own:

1. Choose your usual rule, for example "80%, then split the difference".
2. For each new quote, **flip a coin**: the program, or the rule. Without a random draw, you would keep the program for the easy cases, and the comparison would be worthless.
3. Record everything in `history.csv`, failures included. The program learns from these trials.
4. Compare the average gain of the two after several dozen quotes. A small gap proves nothing: to detect a 3-point gap, you need hundreds.

## Adapt it to your case

| Your case | What to change |
|---|---|
| Columns separated by semicolons | In `read`: `r := csv.NewReader(f)`, `r.Comma = ';'`, then `r.ReadAll()` |
| More than three offers per quote | `maxOffers`. Set the maximum of your history: the last offer is special, because the supplier often gives their best price there. Mixed with the others, it misleads the program |
| It recommends no offer, or always the same one | `enough` is too high for your history. At 50, an observed share is often off by 7 points: don't go much lower |
| Other information about the quote | Add it to `Situation`, to `read` and to `features` |
| A large history, slow to learn | [Save the network](enregistrer-un-reseau.md) |
| You are the one selling | The program is written for the buyer. It must be reversed: offers that go down, and a gain that is the price minus your cost |

## What this method cannot tell

- **Correlation is not [cause](../reference/glossaire.md#correlation-and-cause).** You may have offered little when the quote was inflated. The program then believes that low offers always work. The random draw of step 9 gradually corrects this.
- **A single issue, the price.** The deadline, the warranty and the volume can be negotiated too.
- **The relationship.** The program does not see that a supplier squeezed on every quote will end up inflating the next ones.

## Learn more

- [A network that answers like a real seller](../explanation/vendeur-appris.md): the same method on 33 million answers
- [`exp/realseller`](https://pkg.go.dev/github.com/owulveryck/alphazego/exp/realseller): its code, with the checks and the saving of the network
- [Guessing a seller's habits](../explanation/habitudes-vendeur.md): when you have few examples from the same supplier
