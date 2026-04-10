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

	// Create wrapper functions to match the expected signatures
	searchFunc := func(query string, maxResults int, region string) (any, error) {
		return searcher.Search(query, maxResults, region)
	}
	formatFunc := func(results any) string {
		return searcher.FormatResultsForLLM(results.([]SearchResult))
	}

	// Create handler with searcher callbacks
	handler := mcp.NewHandler(searchFunc, formatFunc)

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
