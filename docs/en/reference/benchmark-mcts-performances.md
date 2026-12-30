# Performance comparison of BenchmarkRunMCTS_10000

## Context

Complete performance history of `BenchmarkRunMCTS_10000` (TicTacToe, pure MCTS)
from its introduction in v1.3.3 up to HEAD. All the measurements were taken
on the same machine (arm64, 8 cores), `go test -bench=BenchmarkRunMCTS_10000 -benchmem -count=3`.

## How to read the tables

- **ns/op**: the time of a search of 10,000 iterations, in billionths of a second. For example, 20,179,333 ns is 20 milliseconds.
- **B/op**: the memory requested during this search, in bytes. 3,343,051 bytes is 3.3 MB.
- **allocs/op**: the number of times the program requested memory. Each request costs time.
- **Rollout**: a game finished at random ([definition](glossaire.md#rollout)).

## Comparison table

| Commit | Version | Description | ns/op | B/op | allocs/op |
|--------|---------|-------------|------:|-----:|----------:|
| 55dbba3 | v1.3.3 | Baseline (benchmark introduced) | 62,290,399 | 12,408,979 | 267,498 |
| db5d47f | v1.3.4 | PossibleMoves cache on the nodes | 61,003,172 | 9,460,780 | 208,901 |
| f976bf4 | — | Expansion by index (duplicates removed) | 52,767,116 | 8,521,030 | 140,392 |
| 68e6ade | — | Perf audit round 1 (log cache, TicTacToe batch) | 33,264,438 | 6,022,402 | 69,933 |
| f520978 | — | RandomMover (simulate O(1)) | 21,418,416 | 3,174,313 | 53,710 |
| 5014598 | HEAD | Perf audit round 2 (inlining, batch alloc, cache) | 20,179,333 | 3,343,051 | 44,508 |

## Progress by commit (delta vs previous commit)

| Commit | Description | Time | Memory | Allocs |
|--------|-------------|------:|--------:|-------:|
| db5d47f | PossibleMoves cache | -2.1% | -23.8% | -21.9% |
| f976bf4 | Expansion by index | -13.5% | -9.9% | -32.8% |
| 68e6ade | Perf audit round 1 | -36.9% | -29.3% | -50.2% |
| f520978 | RandomMover | -35.6% | -47.3% | -23.2% |
| 5014598 | Perf audit round 2 | -5.8% | +5.3% | -17.1% |

## Overall result (v1.3.3 → HEAD)

| Metric | v1.3.3 (baseline) | HEAD | Improvement | Factor |
|----------|-------------------:|-----:|-----------:|--------:|
| Time (ns/op) | 62,290,399 | 20,179,333 | **-67.6%** | **3.1x** |
| Memory (B/op) | 12,408,979 | 3,343,051 | **-73.0%** | **3.7x** |
| Allocations | 267,498 | 44,508 | **-83.4%** | **6.0x** |

## Details of the optimizations by commit

### v1.3.3 → v1.3.4: PossibleMoves cache

- `getPossibleMoves()` caches the result of [`PossibleMoves()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.PossibleMoves) on the node
- Avoids repeated allocations in `isFullyExpanded()` and `expand()`
- Main impact on memory (-23.8%) and allocations (-21.9%)

### v1.3.4 → f976bf4: Expansion by index

- Replaces the duplicate detection (an O(n) loop over `children`) with an incremental index
- `expandedIndex` acts as a cursor in `cachedMoves`
- Massive reduction in allocations (-32.8%)

### f976bf4 → 68e6ade: Perf audit round 1 (largest impact)

- Caches `logVisits` on the parent node to avoid `math.Log()` in the selection loop
- Removes the inventory map in `selectChildUCB`
- Batch allocation in TicTacToe (fewer rollout allocations)
- **Largest improvement in absolute time: -19.5 ms/op**

### 68e6ade → f520978: RandomMover

- [`RandomMover`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#RandomMover) interface for O(1) generation of a random successor
- `simulate()` uses [`RandomMove(rng)`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#RandomMover.RandomMove) instead of `PossibleMoves()[rng(n)]`
- Eliminates the allocation of the intermediate slice at each rollout step
- **Largest improvement in memory: -47.3%**

### f520978 → 5014598: Perf audit round 2

- Direct inlining of `ucb1()` and `puct()` (function pointer `selectionFn` removed)
- Batch allocation of `mctsNode` in blocks of 256 (`allocNode()`)
- Caches `previousActor` on the node to avoid the interface call in `backpropagate()`
- `logVisits` updated incrementally in `backpropagate()`
- Memory increases slightly (+5.3%) because of the padding of the batches of 256 nodes

## Raw data

### 55dbba3 (v1.3.3)

```
BenchmarkRunMCTS_10000-8   28   63263044 ns/op   12377251 B/op   266509 allocs/op
BenchmarkRunMCTS_10000-8   18   65812444 ns/op   12470679 B/op   268482 allocs/op
BenchmarkRunMCTS_10000-8   19   62795708 ns/op   12379008 B/op   266504 allocs/op
```

### db5d47f (v1.3.4)

```
BenchmarkRunMCTS_10000-8   19   61031316 ns/op   9477473 B/op   209200 allocs/op
BenchmarkRunMCTS_10000-8   24   61655465 ns/op   9463688 B/op   208990 allocs/op
BenchmarkRunMCTS_10000-8   18   60322735 ns/op   9441179 B/op   208512 allocs/op
```

### f976bf4

```
BenchmarkRunMCTS_10000-8   24   55035000 ns/op   8525363 B/op   140441 allocs/op
BenchmarkRunMCTS_10000-8   22   53578094 ns/op   8544661 B/op   140842 allocs/op
BenchmarkRunMCTS_10000-8   24   49688253 ns/op   8493066 B/op   139894 allocs/op
```

### 68e6ade

```
BenchmarkRunMCTS_10000-8   33   35494788 ns/op   6014073 B/op   69835 allocs/op
BenchmarkRunMCTS_10000-8   31   33539811 ns/op   6043973 B/op   70160 allocs/op
BenchmarkRunMCTS_10000-8   50   30758714 ns/op   6009159 B/op   69803 allocs/op
```

### f520978

```
BenchmarkRunMCTS_10000-8   54   22745497 ns/op   3173169 B/op   53701 allocs/op
BenchmarkRunMCTS_10000-8   64   20264870 ns/op   3173066 B/op   53679 allocs/op
BenchmarkRunMCTS_10000-8   72   21244880 ns/op   3176704 B/op   53751 allocs/op
```

### 5014598 (HEAD)

```
BenchmarkRunMCTS_10000-8   51   20004368 ns/op   3339242 B/op   44462 allocs/op
BenchmarkRunMCTS_10000-8   62   19836506 ns/op   3342339 B/op   44492 allocs/op
BenchmarkRunMCTS_10000-8   50   20697126 ns/op   3347571 B/op   44571 allocs/op
```
