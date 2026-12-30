# Tutorial: Tic-tac-toe step by step

In this tutorial, you will build a tic-tac-toe game playable against an MCTS AI, by implementing the [`decision.State`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State) interface from scratch.

## What you will build

- A 3x3 tic-tac-toe with win and draw detection
- An AI based on MCTS (Monte Carlo Tree Search)
- An interactive game loop in the terminal

A more complete version is in [`decision/board/samples/tictactoe`](https://github.com/owulveryck/alphazego/tree/main/decision/board/samples/tictactoe).

## Prerequisites

Go 1.26 or later, and an empty folder:

```bash
mkdir my-tictactoe && cd my-tictactoe
go mod init my-tictactoe
go get github.com/owulveryck/alphazego
mkdir tictactoe
```

There will be three files:

- `tictactoe/tictactoe.go`: the rules of the game
- `tictactoe/tictactoe_test.go`: the tests
- `main.go`: the game in the terminal

At each step, the command `goimports -w .` adds the missing imports.

## Step 1: The board

Tic-tac-toe is a 3x3 grid = 9 squares:

```
0 | 1 | 2
──┼───┼──
3 | 4 | 5
──┼───┼──
6 | 7 | 8
```

Each square contains `0` (empty), `1` (Actor1 / X) or `2` (Actor2 / O).

In `tictactoe/tictactoe.go`, define the struct and the constructor:

```go
package tictactoe

import "github.com/owulveryck/alphazego/decision"

const BoardSize = 9

type TicTacToe struct {
    board      []uint8
    actorTurn  decision.ActorID
    lastAction int
}

func New() *TicTacToe {
    return &TicTacToe{
        board:     make([]uint8, BoardSize),
        actorTurn: decision.ActorID(1),
    }
}
```

Three fields:
- `board`: the 9 squares of the board
- `actorTurn`: who must play (alternating Actor1/Actor2)
- `lastAction`: the action that led to this state (for the [`ActionRecorder`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board#ActionRecorder) interface)

## Step 2: `Evaluate()` -- detecting the end of the game

There are 8 winning combinations in tic-tac-toe: 3 rows, 3 columns, 2 diagonals.

```go
var winningPositions = [][]uint8{
    {0, 1, 2}, {3, 4, 5}, {6, 7, 8}, // rows
    {0, 3, 6}, {1, 4, 7}, {2, 5, 8}, // columns
    {0, 4, 8}, {2, 4, 6},             // diagonals
}

func (m *TicTacToe) Evaluate() decision.ActorID {
    for _, pos := range winningPositions {
        if m.board[pos[0]] != 0 &&
            m.board[pos[0]] == m.board[pos[1]] &&
            m.board[pos[1]] == m.board[pos[2]] {
            return decision.ActorID(m.board[pos[0]])
        }
    }
    // A draw if all the squares are taken
    for _, cell := range m.board {
        if cell == 0 {
            return decision.Undecided // game in progress
        }
    }
    return decision.Stalemate
}
```

**Check**: write the tests of the common cases in `tictactoe/tictactoe_test.go`.

```go
package tictactoe

import (
    "testing"

    "github.com/owulveryck/alphazego/decision"
)

func TestEvaluate_Actor1Wins(t *testing.T) {
    m := New()
    // X on top: positions 0, 1, 2
    m.board[0], m.board[1], m.board[2] = 1, 1, 1
    if m.Evaluate() != decision.ActorID(1) {
        t.Error("Actor1 should win with the top row")
    }
}

func TestEvaluate_Draw(t *testing.T) {
    m := New()
    m.board = []uint8{1, 2, 1, 1, 1, 2, 2, 1, 2}
    if m.Evaluate() != decision.Stalemate {
        t.Error("should be a draw")
    }
}

func TestEvaluate_InProgress(t *testing.T) {
    m := New()
    if m.Evaluate() != decision.Undecided {
        t.Error("empty board = game in progress")
    }
}
```

```bash
go test -v ./...
```

## Step 3: `PossibleMoves()` -- generating the child states

This is the most important method for MCTS. It returns a `[]decision.State` where each element is a board with one more move.

**Critical rule**: never change `m.board` directly. Each child state must be an independent copy.

```go
func (m *TicTacToe) PossibleMoves() []decision.State {
    if m.Evaluate() != decision.Undecided {
        return nil // a finished game has no continuation
    }
    var moves []decision.State
    for i := 0; i < BoardSize; i++ {
        if m.board[i] == 0 {
            // Copy the board
            newBoard := make([]uint8, BoardSize)
            copy(newBoard, m.board)
            newBoard[i] = uint8(m.actorTurn)
            moves = append(moves, &TicTacToe{
                board:      newBoard,
                actorTurn:  3 - m.actorTurn,
                lastAction: i,
            })
        }
    }
    return moves
}
```

Important points:
- We copy the slice with `copy()` -- without this, all the states share the same array
- We switch the actor with `3 - m.actorTurn` (1↔2)
- We record `lastAction` so that [`LastAction()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board#ActionRecorder.LastAction) works ([`ActionRecorder`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board#ActionRecorder) interface)

## Step 4: The other methods of State

```go
func (m *TicTacToe) CurrentActor() decision.ActorID {
    return m.actorTurn
}

func (m *TicTacToe) PreviousActor() decision.ActorID {
    return 3 - m.actorTurn
}

func (m *TicTacToe) ID() string {
    id := make([]byte, BoardSize+1)
    copy(id, m.board)
    id[BoardSize] = byte(m.actorTurn)
    return string(id)
}

func (m *TicTacToe) LastAction() int {
    return m.lastAction
}
```

The [`ID()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.ID) encodes the board + the current actor in a 10-byte string. This is enough to identify each position uniquely.

## Step 5: First MCTS test

Before building the user interface, let's check that MCTS works with our implementation. Add this test, which also needs the packages `alphazego/decision/board` and `alphazego/mcts`:

```go
func TestMCTS_FullGame(t *testing.T) {
    m := mcts.NewMCTS()
    game := New()

    moves := 0
    for game.Evaluate() == decision.Undecided {
        bestState := m.RunMCTS(game, 500)
        move := bestState.(board.ActionRecorder).LastAction()
        game.board[move] = uint8(game.actorTurn) // apply the move
        game.actorTurn = 3 - game.actorTurn
        moves++
    }

    if game.Evaluate() == decision.Undecided {
        t.Error("the game should be over")
    }
    if moves < 5 || moves > 9 {
        t.Errorf("invalid number of moves: %d", moves)
    }
}
```

```bash
go test -v -run TestMCTS ./...
```

## Step 6: `Play()` for human interaction

`Play()` is not in the [`State`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State) interface, but lets a human play:

```go
func (m *TicTacToe) Play(p uint8) error {
    if p >= BoardSize {
        return fmt.Errorf("position %d out of bounds (0-%d)", p, BoardSize-1)
    }
    if m.board[p] != 0 {
        return fmt.Errorf("position %d already taken", p)
    }
    if m.Evaluate() != decision.Undecided {
        return fmt.Errorf("the game is over")
    }
    m.board[p] = uint8(m.actorTurn)
    m.lastAction = int(p)
    m.actorTurn = 3 - m.actorTurn
    return nil
}
```

## Step 7: Displaying the board

For a pleasant display in the terminal, use ANSI colors:

```go
func (m *TicTacToe) String() string {
    symbols := map[uint8]string{
        0: " ",
        1: "\033[31mX\033[0m", // red
        2: "\033[34mO\033[0m", // blue
    }
    var b strings.Builder
    b.WriteString(" ┌───┬───┬───┐\n")
    for row := 0; row < 3; row++ {
        b.WriteString(" │")
        for col := 0; col < 3; col++ {
            b.WriteString(" " + symbols[m.board[row*3+col]] + " │")
        }
        b.WriteString("\n")
        if row < 2 {
            b.WriteString(" ├───┼───┼───┤\n")
        }
    }
    b.WriteString(" └───┴───┴───┘\n")
    return b.String()
}
```

## Step 8: The complete game loop

Put it all together in `main.go`, at the root:

```go
package main

import (
    "fmt"
    "log"
    "strconv"

    "my-tictactoe/tictactoe"

    "github.com/owulveryck/alphazego/decision"
    "github.com/owulveryck/alphazego/decision/board"
    "github.com/owulveryck/alphazego/mcts"
)

func main() {
    game := tictactoe.New()
    m := mcts.NewMCTS()

    for game.Evaluate() == decision.Undecided {
        fmt.Println(game)

        // The human's turn
        fmt.Print("Your move (0-8): ")
        var input string
        if _, err := fmt.Scan(&input); err != nil {
            log.Fatal(err)
        }
        val, err := strconv.ParseUint(input, 10, 8)
        if err != nil {
            fmt.Println("Invalid input")
            continue
        }
        if err := game.Play(uint8(val)); err != nil {
            fmt.Println("Invalid move:", err)
            continue
        }

        // Check whether the game is over
        if game.Evaluate() != decision.Undecided {
            break
        }

        // The AI's turn
        bestState := m.RunMCTS(game, 1000)
        aiMove := bestState.(board.ActionRecorder).LastAction()
        fmt.Printf("The AI plays %d\n", aiMove)
        if err := game.Play(uint8(aiMove)); err != nil {
            log.Fatal(err)
        }
    }

    // Result
    fmt.Println(game)
    switch game.Evaluate() {
    case decision.ActorID(1):
        fmt.Println("You won!")
    case decision.ActorID(2):
        fmt.Println("The AI won!")
    case decision.Stalemate:
        fmt.Println("It's a draw!")
    }
}
```

```bash
go run .
```

## To go further

- **Make the AI stronger**: increase the iterations, to 5,000 or 10,000
- **Have it learn the game**: [A network learns tic-tac-toe on its own](apprendre-seul.md)
- **Change opponents**: [What price should you offer?](quel-prix-proposer.md), facing someone who has habits
- **Change games**: [Implement a new game](../how-to/implementer-un-jeu.md)
- **Understand the search**: [The MCTS algorithm](../explanation/mcts.md)
