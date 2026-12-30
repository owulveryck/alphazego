package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/owulveryck/alphazego/exp/benchmark/ollama"
	"github.com/owulveryck/alphazego/exp/benchmark/problems"
)

// fakeOllama répond aux prompts de scoring par un nombre et aux autres par step.
// Quand step retourne "", le serveur répond 503.
func fakeOllama(t *testing.T, step func(prompt string) string) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Prompt string }
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
		}
		text := "0.8"
		if !strings.Contains(req.Prompt, "nombre décimal") {
			text = step(req.Prompt)
		}
		if text == "" {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_ = json.NewEncoder(w).Encode(ollama.GenerateResponse{Response: text, PromptEvalCount: 1, EvalCount: 1})
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestRunMCTSReasoning_Conclusion(t *testing.T) {
	url := fakeOllama(t, func(string) string { return "CONCLUSION: A, B, C, D (8 jours)" })
	tokens := &TokenStats{}
	answer, err := RunMCTSReasoning(context.Background(), url, "m", problems.All()[0], 5, tokens)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(answer, "CONCLUSION: A, B, C, D") {
		t.Errorf("answer = %q", answer)
	}
	if tokens.Total() == 0 {
		t.Error("tokens should be counted")
	}
}

func TestRunMCTSReasoning_ModelDown(t *testing.T) {
	url := fakeOllama(t, func(string) string { return "" })
	answer, err := RunMCTSReasoning(context.Background(), url, "m", problems.All()[0], 5, &TokenStats{})
	if !errors.Is(err, errNoStep) {
		t.Errorf("err = %v, want errNoStep", err)
	}
	if answer != "" {
		t.Errorf("answer = %q, want empty on failure", answer)
	}
}

func TestRunMCTSReasoning_ModelDownMidway(t *testing.T) {
	// Le modèle ne répond plus dès la deuxième étape : la réponse partielle ne
	// doit pas être présentée comme une réponse au juge.
	url := fakeOllama(t, func(prompt string) string {
		if strings.Contains(prompt, "Étape 1") {
			return ""
		}
		return "première étape"
	})
	answer, err := RunMCTSReasoning(context.Background(), url, "m", problems.All()[0], 5, &TokenStats{})
	if !errors.Is(err, errNoStep) || answer != "" {
		t.Errorf("answer = %q, err = %v ; want empty answer and errNoStep", answer, err)
	}
}
