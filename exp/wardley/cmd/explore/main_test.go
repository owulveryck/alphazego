package main

import (
	"context"
	"errors"
	"testing"

	wardleyexp "github.com/owulveryck/alphazego/exp/wardley"
	"github.com/owulveryck/alphazego/mcts"
)

type failingProposer struct{}

func (failingProposer) Propose(context.Context, string, int) ([]wardleyexp.Candidate, error) {
	return nil, errors.New("proposer indisponible")
}

type constJudge struct{}

func (constJudge) Score(context.Context, string) (float64, error) { return 0.5, nil }

func TestMovedTo_NoMoveFound(t *testing.T) {
	ctx := context.Background()
	s := wardleyexp.NewState("App : III.5\n", "t", "q", 3, failingProposer{}, ctx)
	next := mcts.NewAlphaMCTS(wardleyexp.NewEvaluator(ctx, constJudge{}), 1.4).RunMCTS(s, 5)

	if ws, ok := movedTo(s, next); ok {
		t.Errorf("movedTo() = %v, true ; want false when RunMCTS returns the start state", ws)
	}
	if s.LastError() == nil {
		t.Error("LastError() should explain why no move was found")
	}
}

func TestMovedTo_Move(t *testing.T) {
	ctx := context.Background()
	s := wardleyexp.NewState("", "t", "q", 3, failingProposer{}, ctx)
	child := wardleyexp.NewState("", "t", "q", 3, failingProposer{}, ctx)
	if ws, ok := movedTo(s, child); !ok || ws != child {
		t.Errorf("movedTo() = %v, %v ; want child, true", ws, ok)
	}
	if _, ok := movedTo(s, nil); ok {
		t.Error("movedTo(nil) should be false")
	}
}

func TestParseCandidatesValid(t *testing.T) {
	text := `[{"description":"Evolve DB","wtg2":"App : III.5\nDB : III.5\n","confidence":0.8}]`
	candidates, err := parseCandidates(text)
	if err != nil {
		t.Fatal(err)
	}
	if len(candidates) != 1 {
		t.Fatalf("got %d candidates, want 1", len(candidates))
	}
	if candidates[0].Description != "Evolve DB" {
		t.Errorf("description = %q, want %q", candidates[0].Description, "Evolve DB")
	}
	if candidates[0].Confidence != 0.8 {
		t.Errorf("confidence = %f, want 0.8", candidates[0].Confidence)
	}
}

func TestParseCandidatesWithSurroundingText(t *testing.T) {
	text := `Voici mes propositions :
[{"description":"A","wtg2":"wtg2 content","confidence":0.5},{"description":"B","wtg2":"other","confidence":0.7}]
Bonne continuation.`
	candidates, err := parseCandidates(text)
	if err != nil {
		t.Fatal(err)
	}
	if len(candidates) != 2 {
		t.Fatalf("got %d candidates, want 2", len(candidates))
	}
}

func TestParseCandidatesClamp(t *testing.T) {
	text := `[{"description":"A","wtg2":"content","confidence":1.5}]`
	candidates, err := parseCandidates(text)
	if err != nil {
		t.Fatal(err)
	}
	if candidates[0].Confidence != 1.0 {
		t.Errorf("confidence = %f, want 1.0 (clamped)", candidates[0].Confidence)
	}
}

func TestParseCandidatesSkipsEmptyWTG2(t *testing.T) {
	text := `[{"description":"A","wtg2":"","confidence":0.5},{"description":"B","wtg2":"valid","confidence":0.7}]`
	candidates, err := parseCandidates(text)
	if err != nil {
		t.Fatal(err)
	}
	if len(candidates) != 1 {
		t.Fatalf("got %d candidates, want 1 (empty WTG2 filtered)", len(candidates))
	}
}

func TestParseCandidatesNoJSON(t *testing.T) {
	_, err := parseCandidates(`pas de tableau`)
	if err == nil {
		t.Error("expected error for missing JSON array")
	}
}

func TestParseCandidatesAllEmpty(t *testing.T) {
	text := `[{"description":"A","wtg2":"","confidence":0.5}]`
	_, err := parseCandidates(text)
	if err == nil {
		t.Error("expected error when all candidates have empty WTG2")
	}
}
