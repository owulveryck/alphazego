package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"google.golang.org/genai"

	"github.com/owulveryck/alphazego/exp/benchmark/problems"
)

func TestRunMCTSReasoning_ModelDown(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer srv.Close()

	ctx := context.Background()
	// Serveur local et clé factice : aucun appel réel à Google.
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		Backend:     genai.BackendGeminiAPI,
		APIKey:      "test",
		HTTPOptions: genai.HTTPOptions{BaseURL: srv.URL},
	})
	if err != nil {
		t.Fatal(err)
	}

	answer, err := RunMCTSReasoning(ctx, client, "m", problems.All()[0], 5, &TokenStats{})
	if !errors.Is(err, errNoStep) || answer != "" {
		t.Errorf("answer = %q, err = %v ; want empty answer and errNoStep", answer, err)
	}
}
