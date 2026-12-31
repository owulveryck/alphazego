# Chapter 9. Who decides?

> **In progress.** This chapter is being written. Here is what it will contain.

**In this chapter, we will see how** to replace "the player" with "the actor", a simple number: the [`ActorID`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#ActorID). It is up to the problem, not the engine, to say who [has just acted](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.PreviousActor). There can be one actor, two, or more, and the same one can act twice in a row.

**At the end of the chapter, you will have** an engine that knows neither how many they are, nor in which order they act. It only knows whom to credit with a win.

**Toward chapter 10.** An abstraction drawn from a single example is only a promise. To keep it, we need a problem that does not look like tic-tac-toe.

## In the meantime

The project documentation already covers this subject, in another form:

- [What is an ActorID?](../../explanation/agent.md)
