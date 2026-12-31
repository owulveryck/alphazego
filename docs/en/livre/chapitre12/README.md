# Chapter 12. Asking for an opinion

> **In progress.** This chapter is being written. Here is what it will contain.

**In this chapter, we will see how** to replace the random game with an opinion. The [`Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#Evaluator) interface asks for two: what each side can hope for in a situation (the [value](../../reference/glossaire.md#value)), and which moves to try first (the [policy](../../reference/glossaire.md#policy)). A neighboring interface, [`TerminalEvaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#TerminalEvaluator), grades the endings: €800 is finally worth more than €200.

**At the end of the chapter, you will have** two hand-written evaluators: one counts the misplaced tiles of the puzzle, the other gives the real gains of the negotiation.

**Toward chapter 13.** The search now receives two opinions, but UCB1 can only use the first: it still tries each move at least once, even the most absurd. Going down the tree requires another formula.

## In the meantime

The project documentation already covers this subject, in another form:

- [Implement an Evaluator](../../how-to/implementer-evaluator.md)
