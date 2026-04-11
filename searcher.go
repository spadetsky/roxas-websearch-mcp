package main

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

// SafeSearchMode represents DuckDuckGo SafeSearch modes
type SafeSearchMode int

const (
	SafeSearchStrict   SafeSearchMode = 1   // kp=1: Strict filtering
	SafeSearchModerate SafeSearchMode = -1  // kp=-1: Moderate filtering (default)
	SafeSearchOff      SafeSearchMode = -2  // kp=-2: No filtering
)

// SearchResult represents a single search result
type SearchResult struct {
	Title    string
	Link     string
	Snippet  string
	Position int
}

// Searcher handles DuckDuckGo search operations
type Searcher struct {
	rateLimiter  *RateLimiter
	safeSearch   SafeSearchMode
	defaultRegion string
	baseURL      string
	client       *http.Client
}

// NewSearcher creates a new DuckDuckGo searcher
func NewSearcher(safeSearch SafeSearchMode, region string) *Searcher {
	return &Searcher{
		rateLimiter:  NewRateLimiter(30), // 30 requests per minute for search
		safeSearch:   safeSearch,
		defaultRegion: region,
		baseURL:      "https://html.duckduckgo.com/html",
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Search performs a DuckDuckGo search
func (s *Searcher) Search(query string, maxResults int, region string) ([]SearchResult, error) {
	s.rateLimiter.Acquire()

	// Use provided region or fall back to default
	effectiveRegion := region
	if effectiveRegion == "" {
		effectiveRegion = s.defaultRegion
	}

	// Build form data
	formData := url.Values{}
	formData.Set("q", query)
	formData.Set("b", "")
	formData.Set("kl", effectiveRegion)
	formData.Set("kp", fmt.Sprintf("%d", s.safeSearch))

	// Make POST request with proper headers
	req, err := http.NewRequest("POST", s.baseURL, strings.NewReader(formData.Encode()))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "text/html")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("HTTP status %d", resp.StatusCode)
	}

	// Parse HTML response
	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to parse HTML: %w", err)
	}

	results := make([]SearchResult, 0)
	doc.Find(".result").Each(func(i int, selection *goquery.Selection) {
		if len(results) >= maxResults {
			return
		}

		// Find title element
		titleElem := selection.Find(".result__title")
		if titleElem.Length() == 0 {
			return
		}

		linkElem := titleElem.Find("a")
		if linkElem.Length() == 0 {
			return
		}

		href, exists := linkElem.Attr("href")
		if !exists {
			return
		}

		// Skip ad results
		if strings.Contains(href, "y.js") {
			return
		}

		// Clean DuckDuckGo redirect URLs
		if strings.HasPrefix(href, "//duckduckgo.com/l/?uddg=") {
			encodedURL := strings.TrimPrefix(href, "//duckduckgo.com/l/?uddg=")
			parts := strings.SplitN(encodedURL, "&", 2)
			decoded, err := url.QueryUnescape(parts[0])
			if err == nil {
				href = decoded
			}
		}

		// Sanitize URL to remove tracking parameters
		href = SanitizeURL(href)

		title := strings.TrimSpace(linkElem.Text())

		// Find snippet
		snippetElem := selection.Find(".result__snippet")
		snippet := ""
		if snippetElem.Length() > 0 {
			snippet = strings.TrimSpace(snippetElem.Text())
		}

		results = append(results, SearchResult{
			Title:    title,
			Link:     href,
			Snippet:  snippet,
			Position: len(results) + 1,
		})
	})

	return results, nil
}

// FormatResultsForLLM formats search results in a human-readable way for LLMs
func (s *Searcher) FormatResultsForLLM(results []SearchResult) string {
	if len(results) == 0 {
		return "No results were found for your search query. This could be due to DuckDuckGo's bot detection or the query returned no matches. Please try rephrasing your search or try again in a few minutes."
	}

	var builder strings.Builder
	builder.WriteString(fmt.Sprintf("Found %d search results:\n\n", len(results)))

	for _, result := range results {
		builder.WriteString(fmt.Sprintf("%d. %s\n", result.Position, result.Title))
		builder.WriteString(fmt.Sprintf("   URL: %s\n", result.Link))
		builder.WriteString(fmt.Sprintf("   Summary: %s\n", result.Snippet))
		builder.WriteString("\n")
	}

	return strings.TrimSpace(builder.String())
}
