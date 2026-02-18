package builtin

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"gogent/internal/tools"
)

func NewWebFetchTool() *tools.Tool {
	return &tools.Tool{
		Name:        "web_fetch",
		Description: "Fetch content from a URL using HTTP GET request.",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"url": map[string]any{
					"type":        "string",
					"description": "The URL to fetch",
				},
				"timeout": map[string]any{
					"type":        "integer",
					"description": "Timeout in seconds (default: 30)",
				},
			},
			"required": []string{"url"},
		},
		Source: "builtin",
		Execute: func(ctx context.Context, args map[string]any) (string, error) {
			rawURL, ok := args["url"].(string)
			if !ok {
				return "", fmt.Errorf("url must be a string")
			}

			timeoutSec := 30
			if t, ok := args["timeout"].(float64); ok {
				timeoutSec = int(t)
			}

			parsedURL, err := url.Parse(rawURL)
			if err != nil {
				return "", fmt.Errorf("invalid URL: %w", err)
			}

			if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
				return "", fmt.Errorf("URL must use http or https scheme")
			}

			client := &http.Client{
				Timeout: time.Duration(timeoutSec) * time.Second,
			}

			resp, err := client.Get(rawURL)
			if err != nil {
				return "", fmt.Errorf("failed to fetch URL: %w", err)
			}
			defer resp.Body.Close()

			body, err := io.ReadAll(resp.Body)
			if err != nil {
				return "", fmt.Errorf("failed to read response: %w", err)
			}

			if resp.StatusCode >= 400 {
				return "", fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
			}

			return string(body), nil
		},
	}
}

func NewWebSearchTool() *tools.Tool {
	return &tools.Tool{
		Name:        "web_search",
		Description: "Search the web using a search query. Returns search results.",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"query": map[string]any{
					"type":        "string",
					"description": "The search query",
				},
				"num_results": map[string]any{
					"type":        "integer",
					"description": "Number of results to return (default: 5)",
				},
			},
			"required": []string{"query"},
		},
		Source: "builtin",
		Execute: func(ctx context.Context, args map[string]any) (string, error) {
			query, ok := args["query"].(string)
			if !ok {
				return "", fmt.Errorf("query must be a string")
			}

			numResults := 5
			if n, ok := args["num_results"].(float64); ok {
				numResults = int(n)
			}

			encodedQuery := url.QueryEscape(query)
			searchURL := fmt.Sprintf("https://duckduckgo.com/html/?q=%s", encodedQuery)

			client := &http.Client{Timeout: 30 * time.Second}
			resp, err := client.Get(searchURL)
			if err != nil {
				return "", fmt.Errorf("search failed: %w", err)
			}
			defer resp.Body.Close()

			body, err := io.ReadAll(resp.Body)
			if err != nil {
				return "", fmt.Errorf("failed to read response: %w", err)
			}

			results := parseDDGResults(string(body), numResults)
			if len(results) == 0 {
				return "No results found", nil
			}

			jsonResults, _ := json.MarshalIndent(results, "", "  ")
			return string(jsonResults), nil
		},
	}
}

type SearchResult struct {
	Title   string `json:"title"`
	URL     string `json:"url"`
	Snippet string `json:"snippet"`
}

func parseDDGResults(html string, max int) []SearchResult {
	var results []SearchResult
	lines := strings.Split(html, "\n")

	var currentResult *SearchResult
	for _, line := range lines {
		if strings.Contains(line, "result__a") && currentResult == nil {
			currentResult = &SearchResult{}
			start := strings.Index(line, ">")
			if start != -1 {
				end := strings.Index(line[start:], "<")
				if end != -1 {
					currentResult.Title = strings.TrimSpace(line[start+1 : start+end])
				}
			}
		}
		if strings.Contains(line, "result__url") && currentResult != nil {
			start := strings.Index(line, "href=\"")
			if start != -1 {
				start += 6
				end := strings.Index(line[start:], "\"")
				if end != -1 {
					currentResult.URL = line[start : start+end]
				}
			}
		}
		if strings.Contains(line, "result__snippet") && currentResult != nil {
			start := strings.Index(line, ">")
			if start != -1 {
				end := strings.Index(line[start:], "<")
				if end != -1 {
					currentResult.Snippet = strings.TrimSpace(line[start+1 : start+end])
				}
			}
			if currentResult.Title != "" || currentResult.Snippet != "" {
				results = append(results, *currentResult)
				if len(results) >= max {
					break
				}
			}
			currentResult = nil
		}
	}

	return results
}
