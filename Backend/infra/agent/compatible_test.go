package agent

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCompatibleClassify(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
			t.Errorf("authorization = %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"{\"category\":\"bug\",\"priority\":\"high\",\"summary\":\"Login fails\"}"}}]}`))
	}))
	defer server.Close()

	client := NewCompatible(server.URL, "test-key", "test-model")
	result, err := client.Classify(context.Background(), "Login fails", "500 response")
	if err != nil {
		t.Fatal(err)
	}
	if result.Category != "bug" || result.Priority != "high" {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestCompatibleRejectsHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "rate limited", http.StatusTooManyRequests)
	}))
	defer server.Close()
	client := NewCompatible(server.URL, "test-key", "test-model")
	if _, err := client.Classify(context.Background(), "title", "body"); err == nil {
		t.Fatal("expected HTTP error")
	}
}
