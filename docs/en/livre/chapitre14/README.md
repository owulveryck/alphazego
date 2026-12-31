# Chapter 14. Playing against oneself

> **In progress.** This chapter is being written. Here is what it will contain.

**In this chapter, we will see how** the program makes its own examples. This is [self-play](../../reference/glossaire.md#self-play). It plays both sides, writes down in a notebook what the search preferred and who won, then uses it in the next game. The notebook is a [`Table`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Table), with one page per situation.

**At the end of the chapter, you will have** AlphaZero's complete loop, without any neural network. After 1,500 games, the notebook alone, without search, draws against itself in tic-tac-toe.

**Toward chapter 15.** The notebook is almost perfect on the positions it was shown, with more than 99% of good moves. On positions kept hidden, it falls to between 62 and 70%. It has memorized, it has not understood.

## In the meantime

The project documentation already covers this subject, in another form:

- [Self-play](../../explanation/auto-jeu.md)
- The package [`selfplay`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay)
