# How to add a new problem to the benchmark

This guide explains how to add a scheduling problem to the [`exp/benchmark/problems`](https://pkg.go.dev/github.com/owulveryck/alphazego/exp/benchmark/problems) package, to include it in the MCTS + LLM benchmarks.

## Prerequisites

- Basic knowledge of Go
- Having read the [description of the existing problems](../explanation/problemes-benchmark.md)

## 1. Design the problem

A good benchmark problem has the following properties:

- **Computable critical path** — you must be able to work out the optimal makespan by hand
- **At least one trap** — a branch that looks critical but is not, or a subtle dependency that is easy to forget
- **Realistic names** — the tasks should evoke a concrete domain, to anchor the LLM's reasoning

### Compute the critical path

The critical path is the longest chain of dependencies. To find it:

1. Draw the dependency graph
2. For each task, compute the **earliest finish** (EF):
   - Without dependencies: `EF = duration`
   - Otherwise: `EF = max(EF of the dependencies) + duration`
3. The optimal makespan is the `max(EF)` of all the tasks

Example for a simple pipeline:

```
A(2) → C(3)      EF(A) = 2, EF(C) = 2+3 = 5
B(4) → C(3)      EF(B) = 4, EF(C) = max(2,4)+3 = 7   ← critical path
                  Optimal = 7
```

## 2. Add the problem to `All()`

Open `exp/benchmark/problems/problems.go` and add an entry to the slice returned by [`All()`](https://pkg.go.dev/github.com/owulveryck/alphazego/exp/benchmark/problems#All):

```go
// 11. Short description (N tasks) — Difficulty level
{
    Name: "Nom du problème",
    Tasks: []Task{
        {"Tâche A", 3, nil},                        // no dependency
        {"Tâche B", 2, []string{"Tâche A"}},        // depends on A
        {"Tâche C", 4, []string{"Tâche A"}},        // depends on A (parallel to B)
        {"Tâche D", 1, []string{"Tâche B", "Tâche C"}}, // waits for B and C
    },
    Optimal: 8, // critical path: A(3) → C(4) → D(1) = 8
},
```

### Rules to follow

| Rule | Why |
|-------|----------|
| Task names are unique `string`s | [`FormatPrompt()`](https://pkg.go.dev/github.com/owulveryck/alphazego/exp/benchmark/problems#Problem.FormatPrompt) prints them as they are, and the tests check that they are unique |
| Dependencies refer to existing names | The `TestAllProblems_DependenciesExist` test will fail otherwise |
| No self-dependency | The `TestAllProblems_NoCyclicSelfDep` test checks this |
| `Optimal > 0` | The `TestAllProblems_OptimalPositive` test checks this |
| [`Optimal`](https://pkg.go.dev/github.com/owulveryck/alphazego/exp/benchmark/problems#Problem.Optimal) = duration of the critical path | The `TestAllProblems_OptimalIsCriticalPath` test recomputes the critical path and compares |
| A task is declared after its dependencies | The same test goes through the tasks in declaration order |
| Keep the order of increasing difficulty | The number of tasks must not drop sharply compared with the previous problem |

### Tips for effective task names

- Use names in French, consistent with the existing problems
- Prefer short but evocative names ("Fondations", not "Couler les fondations en béton armé")
- Accents are accepted and encouraged ("Électricité", "Rénovation")

## 3. Update the comment of the `All()` function

The godoc comment of [`All()`](https://pkg.go.dev/github.com/owulveryck/alphazego/exp/benchmark/problems#All) mentions the number of problems ("All returns the 11 benchmark problems, by increasing difficulty"):

```go
// All retourne les 11 problèmes du benchmark, de difficulté croissante.
func All() []Problem {
```

Update the number if necessary.

## 4. Update the tests

### Adjust the counter in `problems_test.go`

The `TestAllProblems_Count` test checks the exact number of problems:

```go
func TestAllProblems_Count(t *testing.T) {
    probs := All()
    if got := len(probs); got != 11 { // ← update
        t.Errorf("All() retourne %d problèmes, attendu 11", got)
    }
}
```

### Adjust the example in `example_test.go`

The `ExampleAll` example prints the number of problems, the first one and the last one:

```go
func ExampleAll() {
    probs := problems.All()
    fmt.Printf("%d problèmes\n", len(probs))
    fmt.Printf("Premier: %s (%d tâches, optimal=%d)\n",
        probs[0].Name, len(probs[0].Tasks), probs[0].Optimal)
    fmt.Printf("Dernier: %s (%d tâches, optimal=%d)\n",
        probs[len(probs)-1].Name, len(probs[len(probs)-1].Tasks), probs[len(probs)-1].Optimal)
    // Output:
    // 11 problèmes                                    ← update
    // Premier: Chaîne linéaire (4 tâches, optimal=8)
    // Dernier: Nom du problème (N tâches, optimal=X)  ← update
}
```

## 5. Check

Run the tests from the root of the project:

```bash
go test ./exp/benchmark/problems/...
```

All the existing tests automatically check that the new problem is consistent:

- `TestAllProblems_OptimalPositive` — optimal > 0
- `TestAllProblems_HasTasks` — at least one task
- `TestAllProblems_DependenciesExist` — all dependencies point to existing tasks
- `TestAllProblems_NoCyclicSelfDep` — no task depends on itself
- `TestAllProblems_OptimalIsCriticalPath` — optimal = duration of the critical path, recomputed
- `TestAllProblems_DifficultyIncreasing` — the number of tasks does not drop sharply
- `TestFormatPrompt_ContainsTaskNames` — all the names appear in the generated prompt

## 6. Document the problem

Add a section to `docs/explanation/problemes-benchmark.md`, and to its English version in `docs/en/explanation/problemes-benchmark.md`, describing:

- The dependency graph (in ASCII art)
- The critical path with its calculation
- Why the problem is interesting (which aspect of reasoning it tests)

Update the summary table at the end of the document.

## Complete example

Here is an example of a problem testing dependencies that cross between teams. Task names stay in French, as in the code:

```go
// 11. Microservices development (8 tasks) — Hard
{
    Name: "Microservices",
    Tasks: []Task{
        {"Définir API contracts", 2, nil},
        {"Service auth", 4, []string{"Définir API contracts"}},
        {"Service paiement", 5, []string{"Définir API contracts"}},
        {"Service notification", 3, []string{"Définir API contracts"}},
        {"Gateway API", 2, []string{"Service auth"}},
        {"Intégration paiement-auth", 2, []string{"Service paiement", "Service auth"}},
        {"Tests E2E", 3, []string{"Gateway API", "Intégration paiement-auth", "Service notification"}},
        {"Mise en production", 1, []string{"Tests E2E"}},
    },
    Optimal: 14,
    // Critical path: Contracts(2) → Paiement(5) → Intégration(2) → ... no
    // Contracts(2) → Auth(4) → Intégration(2) → Tests E2E(3) → Prod(1) = 12? No.
    // Contracts(2) → Paiement(5) → Intégration(2) → Tests(3) → Prod(1) = 13
    // Check: EF(Contracts)=2, EF(Auth)=6, EF(Paiement)=7,
    //   EF(Notif)=5, EF(Gateway)=8, EF(Intég)=max(7,6)+2=9,
    //   EF(Tests)=max(8,9,5)+3=12, EF(Prod)=13
    // → Optimal = 13, not 14! Always check your calculation.
},
```

**Careful**: as this example shows, it is easy to get the critical path wrong. Always check by computing the earliest finish for **every** task.
