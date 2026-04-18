package ollama

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// tagsAPIResponse is the subset of GET /api/tags JSON we need.
type tagsAPIResponse struct {
	Models []struct {
		Name string `json:"name"`
	} `json:"models"`
}

// ListTagNames returns model names from GET {host}/api/tags (e.g. "llama3.2:3b", "phi3:latest").
func ListTagNames(ctx context.Context, baseURL string, hc *http.Client) ([]string, error) {
	if hc == nil {
		hc = NewHTTPClient(false)
	}
	_, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("ollama: invalid base URL: %w", err)
	}
	reqURL := strings.TrimRight(baseURL, "/") + "/api/tags"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := hc.Do(req)
	if err != nil {
		return nil, fmt.Errorf("ollama: GET /api/tags: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ollama: /api/tags: HTTP %s: %s", resp.Status, truncateForErr(body))
	}
	var tr tagsAPIResponse
	if err := json.Unmarshal(body, &tr); err != nil {
		return nil, fmt.Errorf("ollama: decode /api/tags: %w", err)
	}
	out := make([]string, 0, len(tr.Models))
	for _, m := range tr.Models {
		if m.Name != "" {
			out = append(out, m.Name)
		}
	}
	return out, nil
}

func truncateForErr(b []byte) string {
	const max = 200
	if len(b) <= max {
		return string(b)
	}
	return string(b[:max]) + "…"
}

// IsTagInstalled reports whether tags from the API include this catalog ollama_name
// (exact match or name with a tag suffix, e.g. llama3.2:3b vs llama3.2:3b:latest).
func IsTagInstalled(tags []string, ollamaName string) bool {
	if ollamaName == "" {
		return false
	}
	for _, t := range tags {
		if t == ollamaName {
			return true
		}
		if strings.HasPrefix(t, ollamaName+":") {
			return true
		}
	}
	return false
}
