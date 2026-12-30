# Coupling MCTS and generative AI: an experimental exploration

> **Status**: experimental. The `exp/benchmark/` directory explores a line
> of research. The results are preliminary and the approach is likely
> to change.

## The observation

An LLM is a language model, like those behind the assistants people talk to. Called in a single pass (*one-shot*), it can produce impressive
answers, but it regularly makes reasoning mistakes
on combinatorial problems, where many possibilities
must be compared. For example, organizing a house move with ten tasks, some of
which must wait for others. It forgets a constraint, miscalculates a
critical path, or commits to a suboptimal line of reasoning with no
way to go back.

The smaller the model (7B, that is 7 billion parameters, or
flash-lite), the more frequent these mistakes are. Large models (pro,
more than 70 billion) do better, but
cost more and are slower.

## The hypothesis

**Tree search (MCTS) can compensate for the reasoning weaknesses
of small models** by systematically exploring several
decision paths, where a single call can commit to a path
of no return.

In concrete terms:

- A small model + MCTS should do **significantly better** than
  the same small model alone (B >> A)
- A small model + MCTS could compete with a large model alone
  (B ~= C)

## The mechanism

The coupling reuses the [`decision/reasoning`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/reasoning) framework, which models
reasoning as a sequential decision problem compatible with
the MCTS engine:

```
                    [Question]
                   /     |     \
          [Step A]   [Step B]   [Step C]     ← Generator produces 3 candidates
           /    \       |
    [Next A1]  [A2]  [Next B1]                ← MCTS exploration
       |
  [CONCLUSION]                                ← best solution found
```

The roles are assigned as follows:

| MCTS component      | LLM implementation                               |
|---------------------|--------------------------------------------------|
| **State**           | Reasoning context (question + steps)             |
| **PossibleMoves**   | The Generator produces N candidate steps          |
| **Evaluator**       | The Judge scores the quality of each path         |
| **Terminal**         | A step starting with `CONCLUSION:`, scored by the Judge |

At each level of the tree, MCTS:

1. Selects the most promising node (PUCT)
2. Asks the Generator for N new reasoning steps
3. Asks the Judge to evaluate each candidate (policy) and the current state (value)
4. Backpropagates the scores to refine future selection

A conclusion is not a win: the Judge scores it, like the other
steps. Otherwise, a hasty and wrong conclusion would bring the maximum score and
beat a longer but correct reasoning. A reasoning stopped at
the maximum depth without concluding keeps a neutral value. A failure of the Judge
or of the Generator is neutral too: it says nothing about the quality of the branch.
In the benchmarks, if the Generator no longer offers any step, the run is
marked `ERR` and excluded from the average, as for one-shot.

MCTS thus balances **exploration** (trying new approaches)
and **exploitation** (going deeper into promising leads), which
one-shot cannot do.

## The benchmark

To test the hypothesis, the benchmark uses
**task scheduling** problems (package [`exp/benchmark/problems`](https://pkg.go.dev/github.com/owulveryck/alphazego/exp/benchmark/problems)). This domain
is well suited because:

- The optimal solution can be computed (critical path)
- The scoring is objective (dependencies respected? optimal makespan?)
- The difficulty can be graded (4 to 12 tasks)

### Configurations tested

**Vertex AI** (`exp/benchmark/vertexai`) — 4 configurations:

| Config | Model             | Method   |
|--------|-------------------|----------|
| A      | flash-lite (small)| One-shot |
| B      | flash-lite (small)| MCTS     |
| C      | pro (large)       | One-shot |
| D      | pro (large)       | MCTS     |

**Ollama** (`exp/benchmark/ollama`) — 2 configurations:

| Config | Model             | Method   |
|--------|-------------------|----------|
| E      | local (e.g. 7B)   | One-shot |
| F      | local (e.g. 7B)   | MCTS     |

### Evaluation: LLM-as-Judge

Each solution is evaluated by a judge model that checks the dependencies
and the makespan:

- **1.0**: dependencies respected AND optimal makespan
- **0.5**: dependencies respected BUT makespan not optimal
- **0.0**: dependencies violated or answer impossible to understand

## First results observed

> These results were obtained before conclusions were scored by the
> Judge: at the time, MCTS credited every conclusion with a win. They need to be
> measured again.

On the "Apartment renovation" problem (10 tasks, optimal 18 days):

- **A (flash-lite alone)**: score 0.0 — violates the Tiling→Plumbing dependency
- **B (flash-lite + MCTS)**: score 1.0 — finds the optimal makespan of 18 days
- **C (pro alone)**: score 1.0
- **D (pro + MCTS)**: score 1.0

MCTS took the small model from 0% to 100% on this problem.

## Limits

- **Cost**: MCTS multiplies the LLM calls (typically ×50 to ×100
  compared with one-shot). The gain in quality must justify the extra cost.
- **Local judge**: when the same small model acts as the judge (Ollama),
  the reliability of the scoring is uncertain.
- **Narrow domain**: the benchmark only covers scheduling.
  The hypothesis remains to be validated on other kinds of reasoning.
- **Sample size**: the results come from a small number
  of runs, without statistical repetition.

## Link with the framework

The MCTS + LLM coupling is a direct application of the
[`decision`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision) framework:

- [`decision/reasoning`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/reasoning) provides the [`State`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State) and the [`Generator`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/reasoning#Generator)/[`Judge`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/reasoning#Judge) interfaces
- [`mcts`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts) provides the AlphaMCTS engine with PUCT
- `exp/benchmark/vertexai` and `exp/benchmark/ollama` implement the interfaces
  for concrete LLM providers
- [`exp/benchmark/problems`](https://pkg.go.dev/github.com/owulveryck/alphazego/exp/benchmark/problems) defines the evaluation problems

The architecture is decoupled on purpose: adding a new provider
(OpenAI, Anthropic, etc.) comes down to implementing `Generator` and `Judge`
in a new module.
