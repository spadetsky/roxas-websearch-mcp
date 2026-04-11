package main

import (
	"fmt"
	"log"
	"os"

	"github.com/spadetsky/roxas-websearch-mcp/mcp"
)

// SafeSearchFromEnv converts environment variable to SafeSearchMode
func SafeSearchFromEnv() SafeSearchMode {
	env := os.Getenv("DDG_SAFE_SEARCH")
	switch env {
	case "STRICT":
		return SafeSearchStrict
	case "OFF":
		return SafeSearchOff
	default: // MODERATE or empty
		return SafeSearchModerate
	}
}

func main() {
	safeSearch := SafeSearchFromEnv()
	region := os.Getenv("DDG_REGION")

	fmt.Fprintf(os.Stderr, "Roxas MCP Search Server initialized:\n")
	fmt.Fprintf(os.Stderr, "  SafeSearch: %v (kp=%d)\n", safeSearch, safeSearch)
	fmt.Fprintf(os.Stderr, "  Default Region: %s\n", region)

	searcher := NewSearcher(safeSearch, region)
	fetcher := NewFetcher()

	// Create wrapper functions to match the expected signatures
	searchFunc := func(query string, maxResults int, region string) (any, error) {
		return searcher.Search(query, maxResults, region)
	}
	formatFunc := func(results any) string {
		return searcher.FormatResultsForLLM(results.([]SearchResult))
	}
	fetchFunc := func(url string, maxTokens int) (string, error) {
		result, err := fetcher.Fetch(url, maxTokens)
		if err != nil {
			return "", err
		}
		return fetcher.FormatFetchResult(result), nil
	}

	// Create handler with searcher and fetcher callbacks
	handler := mcp.NewHandler(searchFunc, formatFunc, fetchFunc, func(s string) string { return s })

	transport := mcp.NewTransport()

	// Main loop - read requests and write responses
	for {
		req, err := transport.ReadRequest()
		if err != nil {
			log.Printf("Error reading request: %v", err)
			break
		}
		if req == nil {
			// Empty line, continue
			continue
		}

		resp := handler.Handle(req)
		if resp == nil {
			continue
		}

		if err := transport.WriteResponse(resp); err != nil {
			log.Printf("Error writing response: %v", err)
			break
		}
	}
}
