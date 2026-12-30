# The benchmark problems: task scheduling

## Why scheduling?

To test whether MCTS improves an LLM's reasoning (see [MCTS + generative AI](mcts-genai.md)), we need a domain that combines three properties:

1. **Verifiable solution** — the critical path can be computed, to check objectively whether the answer is correct
2. **Gradable difficulty** — adding tasks and dependencies increases the combinatorial complexity
3. **Understandable by an LLM** — project scheduling is a subject that language models have seen a lot of in their training data

Scheduling tasks under dependency constraints ticks all three boxes. Each problem comes down to: *given a set of tasks with durations and dependencies, find a schedule that minimizes the total time (makespan).*

In the code, the names of the problems and tasks are in French. They are translated here.

## Key concepts

### The makespan

The makespan is the total duration of the project, from the first task started to the last one finished. For example, for a meal ready at 8 p.m. whose shopping starts at 5 p.m., it is three hours. This is what we try to reduce.

```
Time →   0  1  2  3  4  5  6  7  8
         ┌──A──┐
                ┌────B────┐
                           ┌─C┐
                              ┌──D──┐
         makespan = 8
```

### The critical path

The [critical path](https://en.wikipedia.org/wiki/Critical_path_method) is the longest chain of tasks waiting for one another. For example, peel, then cook, then serve: setting the table at the same time saves nothing. It determines the optimal makespan — no schedule can do better, even with infinite parallelism.

```
         ┌──A──┐
                ┌────B────┐
                           ┌─────C─────┐   ← critical path: A→B→C = 10
         ┌───D───┐
                  ┌──E──┐               ← D→E = 5 (not critical)

         optimal makespan = 10
```

### The dependencies

A task can only start when **all** its dependencies are finished. Two tasks that do not depend on each other can run in parallel.

## The 10 problems

The problems are ordered by increasing difficulty, from 4 to 12 tasks.

### 1. Linear chain (4 tasks, optimal = 8)

The simplest form: a sequence A → B → C → D, with no possible parallelism.

```
A(2) → B(3) → C(1) → D(2)
makespan = 2 + 3 + 1 + 2 = 8
```

**Why it is interesting**: checks that the model understands sequential dependencies and can add up durations.

### 2. Parallel fork (5 tasks, optimal = 6)

One entry point (Init), three parallel branches, then a merge.

```
          ┌─ Branch1(3) ─┐
Init(1) ──┼─ Branch2(2) ─┼── Merge(1)
          └─ Branch3(4) ─┘
```

Critical path: Init → Branch3 → Merge = 1 + 4 + 1 = 6.

**Why it is interesting**: tests the understanding of parallelism. The LLM must identify that the bottleneck is Branch3, not the sum of the three branches.

### 3. Diamond (5 tasks, optimal = 10)

Two paths diverge, then converge.

```
Start(2) ──┬── Left(3) ───┬── Join(2) ── End(1)
           └── Right(5) ──┘
```

Critical path: Start → Right → Join → End = 2 + 5 + 2 + 1 = 10.

**Why it is interesting**: same fork structure but with a convergence point. The model must understand that Join waits for **both** branches, not only the fastest one.

### 4. House construction (6 tasks, optimal = 13)

A realistic problem with trades that depend on the structure.

```
Foundations(3) → Walls(5) ──┬── Roof(2) ─────────┐
                            ├── Electricity(3) ──┼── Finishing(2)
                            └── Plumbing(2) ─────┘
```

Critical path: Foundations → Walls → Electricity → Finishing = 3 + 5 + 3 + 2 = 13.

**Why it is interesting**: introduces realistic names that anchor the reasoning in a concrete domain. The model could use what it knows about construction.

### 5. Software deployment (7 tasks, optimal = 10)

A CI/CD pipeline with parallel steps and validation gates.

```
Build(2) ──┬── Unit tests(3) ─────────┐
           ├── Integration tests(4) ──┼── Build image(1) ──┐
           └── Code review(2) ────────┴── Staging deployment(2) ── Production deployment(1)
```

Critical path: Build → Integration tests → Build image → Staging → Production = 2 + 4 + 1 + 2 + 1 = 10.

**Why it is interesting**: a more complex dependency graph with nodes that have several dependencies. Build image waits for the unit tests **and** the integration tests; staging waits for Build image **and** the code review.

### 6. Event organization (7 tasks, optimal = 6)

Two independent chains that converge.

```
Book venue(1) ──┬── Invitations(1) ───────────────────┐
                └── Decoration(3) ── Set up sound(1) ─┼── Welcome guests(1)
Choose caterer(2) ── Prepare menu(2) ─────────────────┘
```

Critical path: Book venue → Decoration → Sound → Welcome = 1 + 3 + 1 + 1 = 6.

**Why it is interesting**: two independent sub-projects (venue and caterer) start in parallel. The model must identify the two chains and find the longest one.

### 7. Fullstack web project (8 tasks, optimal = 14)

A complete software project with frontend, backend and infrastructure.

```
Specs(2) ──┬── UI design(3) ── Frontend(4) ────┐
           ├── Infra setup(2) ── Database(3) ──┼── Integration(3) ── Acceptance(2)
           └── Backend API(5) ─────────────────┘
```

Critical path: Specs → UI design → Frontend → Integration → Acceptance = 2 + 3 + 4 + 3 + 2 = 14.

**Why it is interesting**: three parallel branches of different lengths with an integration point. The model must handle 8 tasks and identify the critical path. The trap is the backend: it is the longest task (5 days), but UI design followed by Frontend (7 days) takes longer.

### 8. ETL data pipeline (9 tasks, optimal = 12)

Three data sources extracted, cleaned, then merged.

```
Extract A(2) ── Clean A(2) ──┐
Extract B(3) ── Clean B(3) ──┼── Merge(2) ── Aggregate(3) ── Report(1)
Extract C(1) ── Clean C(1) ──┘
```

Critical path: Extract B → Clean B → Merge → Aggregate → Report = 3 + 3 + 2 + 3 + 1 = 12.

**Why it is interesting**: a symmetrical structure (3 parallel pipelines) followed by a bottleneck. The model must understand that the three sources are independent but that the merge waits for all three.

### 9. Apartment renovation (10 tasks, optimal = 18)

A renovation project with trades that depend on one another.

```
Demolition(3) ──┬── Debris removal(1) ───────────────────┐
                ├── Plumbing(4) ──┬── Tiling(2) ─────────┼── Final cleaning(1)
                └── Electricity(3) ┼── Insulation(2) ── Plastering(3) ── Painting(2) ── Carpentry(3) ──┘
                                   └───────────────┘
```

Critical path: Demolition → Plumbing → Insulation → Plastering → Painting → Carpentry → Cleaning = 3 + 4 + 2 + 3 + 2 + 3 + 1 = 18.

**Why it is interesting**: a dense dependency graph with nodes that have 2-3 predecessors. Insulation depends on Plumbing **and** Electricity; the final Cleaning depends on Carpentry **and** Tiling. This is the problem on which the benchmark showed its first positive results (flash-lite goes from 0.0 to 1.0 with MCTS).

### 10. Product launch (12 tasks, optimal = 25)

The most complex problem: a complete product launch.

```
Market study(3) ──┬── Prototype(5) ── User tests(3) ── Final design(2) ──┬── Development(6) ── QA tests(3) ──┐
                  │                                                      ├── Documentation(2) ───────────────┼── Training(2) ── Launch(1)
                  ├── Legal review(3) ───────────────────────────────────────────────────────────────────────┤
                  └── Marketing strategy(2) ── Content creation(4) ──────────────────────────────────────────┘
```

Critical path: Study → Prototype → Tests → Design → Development → QA → Training → Launch = 3 + 5 + 3 + 2 + 6 + 3 + 2 + 1 = 25.

**Why it is interesting**: 12 tasks with a branching and deep dependency graph. Several nearly critical paths coexist. The model must handle the combinatorial complexity without getting lost in it — this is the hardest test of the benchmark.

## How difficulty increases

| # | Problem | Tasks | Dependencies | Optimal | Difficulty |
|---|----------|--------|-------------|---------|------------|
| 1 | Linear chain | 4 | 3 | 8 | Easy |
| 2 | Parallel fork | 5 | 4 | 6 | Easy |
| 3 | Diamond | 5 | 4 | 10 | Easy |
| 4 | House construction | 6 | 5 | 13 | Medium |
| 5 | Software deployment | 7 | 8 | 10 | Medium |
| 6 | Event organization | 7 | 7 | 6 | Medium |
| 7 | Fullstack web project | 8 | 8 | 14 | Hard |
| 8 | ETL data pipeline | 9 | 6 | 12 | Hard |
| 9 | Apartment renovation | 10 | 9 | 18 | Hard |
| 10 | Product launch | 12 | 14 | 25 | Very hard |

Difficulty does not depend only on the number of tasks: the density of the dependency graph, the number of nearly critical paths and the presence of "traps" (short branches that look critical) play an important role.

## Why these specific problems?

Each problem was chosen to test a particular aspect of reasoning:

- **Problems 1-3**: basics (sequence, parallelism, convergence). A model that fails here does not understand dependencies.
- **Problems 4-6**: intermediate complexity with realistic names. Can the model call on what it knows about the domain (construction, CI/CD, events)?
- **Problems 7-9**: dense graphs. The model must keep 8-10 tasks and their interactions in working memory.
- **Problem 10**: saturation test. 12 tasks with a critical path of 8 steps — beyond what most small models handle in one-shot.

## Link with the benchmark

The [`exp/benchmark/problems`](https://pkg.go.dev/github.com/owulveryck/alphazego/exp/benchmark/problems) package exposes these 10 problems through the [`All()`](https://pkg.go.dev/github.com/owulveryck/alphazego/exp/benchmark/problems#All) function. Each problem provides [`FormatPrompt()`](https://pkg.go.dev/github.com/owulveryck/alphazego/exp/benchmark/problems#Problem.FormatPrompt) to automatically generate the natural-language description sent to the LLM. The [`Optimal`](https://pkg.go.dev/github.com/owulveryck/alphazego/exp/benchmark/problems#Problem.Optimal) makespan is the reference used by the judge for scoring.
