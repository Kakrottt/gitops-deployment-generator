package git

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path"
	"strings"
	"time"
)

// RepoMetadata contains essential information about a GitHub repository.
type RepoMetadata struct {
	Owner         string
	Name          string
	CloneURL      string
	DefaultBranch string
}

// FetchRepoMetadata retrieves GitHub repository metadata using the GitHub API.
// It gracefully degrades to URL parsing if the API is unavailable.
func FetchRepoMetadata(ctx context.Context, repoURL string) (*RepoMetadata, error) {
	owner, name, err := parseGitHubRepoURL(repoURL)
	if err != nil {
		return nil, fmt.Errorf("parse repo url: %w", err)
	}

	apiURL := fmt.Sprintf("https://api.github.com/repos/%s/%s", owner, name)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	if token := os.Getenv("GITHUB_TOKEN"); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "gitops-deployment-generator")

	httpClient := &http.Client{Timeout: 10 * time.Second}
	resp, err := httpClient.Do(req)
	if err != nil {
		// Fallback to basic metadata from URL.
		return &RepoMetadata{
			Owner:         owner,
			Name:          name,
			CloneURL:      repoURL,
			DefaultBranch: "main",
		}, nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		// Fallback on non-200 responses as well.
		return &RepoMetadata{
			Owner:         owner,
			Name:          name,
			CloneURL:      repoURL,
			DefaultBranch: "main",
		}, nil
	}

	var payload struct {
		CloneURL      string `json:"clone_url"`
		DefaultBranch string `json:"default_branch"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	if payload.CloneURL == "" {
		payload.CloneURL = repoURL
	}
	if payload.DefaultBranch == "" {
		payload.DefaultBranch = "main"
	}

	return &RepoMetadata{
		Owner:         owner,
		Name:          name,
		CloneURL:      payload.CloneURL,
		DefaultBranch: payload.DefaultBranch,
	}, nil
}

func parseGitHubRepoURL(raw string) (string, string, error) {
	if strings.HasPrefix(raw, "git@") {
		// git@github.com:owner/repo.git
		parts := strings.SplitN(raw, ":", 2)
		if len(parts) != 2 {
			return "", "", fmt.Errorf("invalid SSH URL: %s", raw)
		}
		p := strings.TrimSuffix(parts[1], ".git")
		segs := strings.Split(p, "/")
		if len(segs) != 2 {
			return "", "", fmt.Errorf("invalid SSH path: %s", p)
		}
		return segs[0], segs[1], nil
	}

	u, err := url.Parse(raw)
	if err != nil {
		return "", "", fmt.Errorf("parse url: %w", err)
	}

	segments := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(segments) < 2 {
		return "", "", fmt.Errorf("unable to extract owner/repo from path: %s", u.Path)
	}

	owner := segments[0]
	name := strings.TrimSuffix(segments[1], path.Ext(segments[1]))
	return owner, name, nil
}

