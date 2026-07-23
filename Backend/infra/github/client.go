package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"todo-agent/application"
)

type Client struct {
	token, apiURL string
	http          *http.Client
}

func New(token, apiURL string) *Client {
	return &Client{token: token, apiURL: strings.TrimRight(apiURL, "/"), http: &http.Client{Timeout: 20 * time.Second}}
}

func (c *Client) Configured() bool { return strings.TrimSpace(c.token) != "" }

func (c *Client) FetchIssue(ctx context.Context, rawURL string) (application.Issue, error) {
	issue, err := parseURL(rawURL)
	if err != nil {
		return application.Issue{}, err
	}
	var response struct{ Title, Body, HTMLURL string }
	if err = c.doJSON(ctx, http.MethodGet, "/repos/"+issue.Owner+"/"+issue.Repo+"/issues/"+strconv.Itoa(issue.Number), nil, &response); err != nil {
		return application.Issue{}, err
	}
	issue.Title, issue.Body = response.Title, response.Body
	if response.HTMLURL != "" {
		issue.URL = response.HTMLURL
	}
	return issue, nil
}

func (c *Client) PublishComment(ctx context.Context, issue application.Issue, body string) (string, error) {
	if !c.Configured() {
		return "", errors.New("GITHUB_TOKEN is not configured")
	}
	var comments []struct {
		Body    string `json:"body"`
		HTMLURL string `json:"html_url"`
	}
	path := "/repos/" + issue.Owner + "/" + issue.Repo + "/issues/" + strconv.Itoa(issue.Number) + "/comments?per_page=100"
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &comments); err != nil {
		return "", err
	}
	marker := firstLine(body)
	for _, comment := range comments {
		if strings.Contains(comment.Body, marker) {
			return comment.HTMLURL, nil
		}
	}
	payload := map[string]string{"body": body}
	var created struct {
		HTMLURL string `json:"html_url"`
	}
	if err := c.doJSON(ctx, http.MethodPost, "/repos/"+issue.Owner+"/"+issue.Repo+"/issues/"+strconv.Itoa(issue.Number)+"/comments", payload, &created); err != nil {
		return "", err
	}
	return created.HTMLURL, nil
}

func (c *Client) doJSON(ctx context.Context, method, path string, payload any, output any) error {
	var reader io.Reader
	if payload != nil {
		data, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		reader = strings.NewReader(string(data))
	}
	req, err := http.NewRequestWithContext(ctx, method, c.apiURL+path, reader)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", "issue-pilot/1.0")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	response, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("GitHub request: %w", err)
	}
	defer response.Body.Close()
	data, err := io.ReadAll(io.LimitReader(response.Body, 4<<20))
	if err != nil {
		return err
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return fmt.Errorf("GitHub returned %s: %s", response.Status, strings.TrimSpace(string(data)))
	}
	if output != nil && len(data) > 0 {
		if err := json.Unmarshal(data, output); err != nil {
			return fmt.Errorf("decode GitHub response: %w", err)
		}
	}
	return nil
}

func parseURL(raw string) (application.Issue, error) {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || parsed.Scheme != "https" || parsed.Host != "github.com" {
		return application.Issue{}, errors.New("GitHub Issue URL must look like https://github.com/owner/repo/issues/123")
	}
	parts := strings.Split(strings.Trim(parsed.Path, "/"), "/")
	if len(parts) != 4 || parts[2] != "issues" {
		return application.Issue{}, errors.New("GitHub Issue URL must look like https://github.com/owner/repo/issues/123")
	}
	number, err := strconv.Atoi(parts[3])
	if err != nil || number <= 0 {
		return application.Issue{}, errors.New("GitHub Issue number is invalid")
	}
	return application.Issue{URL: "https://github.com/" + parts[0] + "/" + parts[1] + "/issues/" + parts[3], Owner: parts[0], Repo: parts[1], Number: number}, nil
}

func firstLine(body string) string {
	line := strings.SplitN(body, "\n", 2)[0]
	return strings.TrimSpace(line)
}
