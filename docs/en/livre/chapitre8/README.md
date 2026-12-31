# Chapter 8. Five questions are enough

> **In progress.** This chapter is being written. Here is what it will contain.

**In this chapter, we will see how** to read the engine again, looking for what it really asks of tic-tac-toe. The answer fits in five methods, the [`State`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State) interface: who has to act, who has just acted, is it over, what can come next, and how to recognize this situation. The grid from chapter 1 has become code.

**At the end of the chapter, you will have** two packages that know nothing of each other, the rules on one side and the search on the other. The tic-tac-toe tests still pass, unchanged.

**Toward chapter 9.** One trace of tic-tac-toe resists. To know who had just played, the engine computed `3 - player`. This assumes two players, who take turns.

## In the meantime

The project documentation already covers this subject, in another form:

- [A generic decision framework](../../explanation/framework-generique.md)
