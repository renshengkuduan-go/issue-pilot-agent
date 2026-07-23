package github

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"todo-agent/application"
)

func TestParseURL(t *testing.T) {
	issue, err := parseURL("https://github.com/acme/widget/issues/42")
	if err != nil {
		t.Fatal(err)
	}
	if issue.Owner != "acme" || issue.Repo != "widget" || issue.Number != 42 {
		t.Fatalf("unexpected issue: %+v", issue)
	}
	for _, raw := range []string{
		"http://github.com/acme/widget/issues/42",
		"https://example.com/acme/widget/issues/42",
		"https://github.com/acme/widget/pull/42",
	} {
		if _, err := parseURL(raw); err == nil {
			t.Fatalf("expected %q to be rejected", raw)
		}
	}
}

func TestFetchIssue(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/acme/widget/issues/42" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer secret" {
			t.Fatal("missing authorization header")
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"title": "Broken login", "body": "Steps", "HTMLURL": "https://github.com/acme/widget/issues/42"})
	}))
	defer server.Close()

	issue, err := New("secret", server.URL).FetchIssue(context.Background(), "https://github.com/acme/widget/issues/42")
	if err != nil {
		t.Fatal(err)
	}
	if issue.Title != "Broken login" || issue.Body != "Steps" {
		t.Fatalf("unexpected issue: %+v", issue)
	}
}

func TestPublishCommentIsIdempotent(t *testing.T) {
	posts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			_ = json.NewEncoder(w).Encode([]map[string]string{{"body": "<!-- issue-pilot-task:abc -->\nexisting", "html_url": "https://github.com/acme/widget/issues/42#issuecomment-1"}})
		case http.MethodPost:
			posts++
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{}`))
		}
	}))
	defer server.Close()

	client := New("secret", server.URL)
	issue := application.Issue{Owner: "acme", Repo: "widget", Number: 42}
	publishedURL, err := client.PublishComment(context.Background(), issue, "<!-- issue-pilot-task:abc -->\nnew result")
	if err != nil {
		t.Fatal(err)
	}
	if publishedURL != "https://github.com/acme/widget/issues/42#issuecomment-1" {
		t.Fatalf("unexpected published URL: %s", publishedURL)
	}
	if posts != 0 {
		t.Fatalf("expected no duplicate comment, got %d posts", posts)
	}
}
