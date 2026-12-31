# Chapter 7. It plays, but does it play well?

> **In progress.** This chapter is being written. Here is what it will contain.

**In this chapter, we will see how** to check a search. We will start from two real mistakes in this project, fixed in March 2026. The first one gave the win to the wrong player: the one whose turn it is, instead of the one who has just played. The second one shared the same node between several paths, and the result went back up the wrong one. With the first one, the program compiled and ran without reporting anything. Yet the project stopped for two years, on a commit named "event worse".

**At the end of the chapter, you will have** a referee: the full computation of tic-tac-toe, which knows every perfect move. It grades the engine: 92% of perfect moves with only 30 trials, on the positions where a mistake is possible.

**Toward chapter 8.** The engine is right. But it is full of tic-tac-toe details, and the bike does not have nine squares. Do we have to rewrite everything?

## In the meantime

The code of the project is already there:

- [The positions and the perfect moves](https://pkg.go.dev/github.com/owulveryck/alphazego/exp/imitation)
