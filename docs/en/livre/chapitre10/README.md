# Chapter 10. Alone with the puzzle

> **In progress.** This chapter is being written. Here is what it will contain.

**In this chapter, we will see how** to plug the sliding puzzle into the engine without changing a line of it. There is no opponent anymore: a single actor, and a limit on the number of moves so that random games come to an end.

**At the end of the chapter, you will have** a program that solves small puzzles, and a measurement of its limit. Here are the puzzles solved out of 30, in 50 moves at most and with 2,000 trials per move:

| Board | Shuffled with 15 moves | With 40 moves | With 100 moves |
|---|---|---|---|
| 3 × 2 | 30 | 30 | 30 |
| 3 × 3 | 30 | 26 | 10 |
| 5 × 5 | 26 | 3 | 0 |

**Toward chapter 11.** When the solution is far away, a random game almost never runs into it: the search moves in the dark. Let's keep this problem in mind, and run a second trial, closer to the bike: two people who have to agree.

## In the meantime

The code of the project is already there:

- The package [`taquin`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board/samples/taquin)
