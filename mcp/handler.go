package mcp

import (
	"encoding/json"
)

// Handler handles MCP requests
type Handler struct {
	searchFunc func(query string, maxResults int, region string) (any, error)
	formatFunc func(results any) string
	fetchFunc  func(url string, maxTokens int) (string, error)
	fetchFmtFunc func(result string) string
}

// SearchResult represents a single search result (used by searcher)
type SearchResult struct {
	Title    string
	Link     string
	Snippet  string
	Position int
}

// NewHandler creates a new MCP handler with search and fetch callbacks
func NewHandler(
	searchFunc func(query string, maxResults int, region string) (any, error),
	formatFunc func(results any) string,
	fetchFunc func(url string, maxTokens int) (string, error),
	fetchFmtFunc func(result string) string,
) *Handler {
	return &Handler{
		searchFunc:   searchFunc,
		formatFunc:   formatFunc,
		fetchFunc:    fetchFunc,
		fetchFmtFunc: fetchFmtFunc,
	}
}

// Handle processes an MCP request and returns a response
func (h *Handler) Handle(req *JSONRPCRequest) *JSONRPCResponse {
	id := req.ID

	switch req.Method {
	case "initialize":
		return h.handleInitialize(id)
	case "initialized":
		// Notification only — no response needed
		return nil
	case "tools/list":
		return h.handleToolsList(id)
	case "tools/call":
		return h.handleToolsCall(req.Params, id)
	case "ping":
		return h.handlePing(id)
	default:
		// Notifications (no id) should not get error responses
		if id == nil {
			return nil
		}
		return newErrorResponse(id, CodeMethodNotFound, "Method not found")
	}
}

func (h *Handler) handleInitialize(id interface{}) *JSONRPCResponse {
	result := InitializeResult{
		ProtocolVersion: "2024-11-05",
		Capabilities:    json.RawMessage(`{"tools":{}}`),
		ServerInfo: ServerInfo{
			Name:    "roxas-websearch-mcp",
			Version: "0.2.0",
		},
	}

	resultJSON, err := json.Marshal(result)
	if err != nil {
		return newErrorResponse(id, CodeInternalError, "Failed to marshal result")
	}

	return &JSONRPCResponse{
		JSONRPC: "2.0",
		Result:  resultJSON,
		ID:      id,
	}
}

func (h *Handler) handleToolsList(id interface{}) *JSONRPCResponse {
	searchSchema := json.RawMessage(`{
		"type": "object",
		"properties": {
			"query": {
				"type": "string",
				"description": "The search query string. Be specific for better results."
			},
			"max_results": {
				"type": "integer",
				"description": "Maximum number of results to return, between 1 and 20 (default: 10).",
				"default": 10
			},
			"region": {
				"type": "string",
				"description": "Optional region/language code (e.g., 'us-en', 'cn-zh', 'jp-ja'). Leave empty for default."
			}
		},
		"required": ["query"]
	}`)

	fetchSchema := json.RawMessage(`{
		"type": "object",
		"properties": {
			"url": {
				"type": "string",
				"description": "The URL to fetch (http:// or https://)"
			},
			"max_tokens": {
				"type": "integer",
				"description": "Maximum number of tokens to return (default: 16384). Content will be truncated to this limit.",
				"default": 16384
			}
		},
		"required": ["url"]
	}`)

	tools := []Tool{
		{
			Name:        "search",
			Description: "Search the web using DuckDuckGo. Returns a list of results with titles, URLs, and snippets.",
			InputSchema: searchSchema,
		},
		{
			Name:        "fetch",
			Description: "Fetches a URL and extracts clean, LLM-friendly content using Mozilla Readability algorithm. Uses browser impersonation to bypass bot protection. Returns Markdown-formatted content stripped of navigation, ads, and scripts.",
			InputSchema: fetchSchema,
		},
	}

	result := ToolsListResult{Tools: tools}
	resultJSON, err := json.Marshal(result)
	if err != nil {
		return newErrorResponse(id, CodeInternalError, "Failed to marshal result")
	}

	return &JSONRPCResponse{
		JSONRPC: "2.0",
		Result:  resultJSON,
		ID:      id,
	}
}

func (h *Handler) handleToolsCall(paramsJSON json.RawMessage, id interface{}) *JSONRPCResponse {
	var params ToolCallParams
	if err := json.Unmarshal(paramsJSON, &params); err != nil {
		return newErrorResponse(id, CodeInvalidParams, "Invalid params")
	}

	switch params.Name {
	case "search":
		return h.handleSearch(params.Arguments, id)
	case "fetch":
		return h.handleFetch(params.Arguments, id)
	default:
		return newErrorResponse(id, CodeMethodNotFound, "Unknown tool: "+params.Name)
	}
}

func (h *Handler) handleSearch(argsJSON json.RawMessage, id interface{}) *JSONRPCResponse {
	var args struct {
		Query      string `json:"query"`
		MaxResults int    `json:"max_results"`
		Region     string `json:"region"`
	}

	args.MaxResults = 10

	if argsJSON != nil {
		if err := json.Unmarshal(argsJSON, &args); err != nil {
			return newErrorResponse(id, CodeInvalidParams, "Invalid search arguments")
		}
	}

	if args.Query == "" {
		return newErrorResponse(id, CodeInvalidParams, "Query is required")
	}

	if args.MaxResults <= 0 || args.MaxResults > 20 {
		args.MaxResults = 10
	}

	results, err := h.searchFunc(args.Query, args.MaxResults, args.Region)
	if err != nil {
		return newToolError(id, "Search failed: "+err.Error())
	}

	output := h.formatFunc(results)

	toolResult := ToolCallResult{
		Content: []TextContent{
			{Type: "text", Text: output},
		},
	}

	resultJSON, err := json.Marshal(toolResult)
	if err != nil {
		return newErrorResponse(id, CodeInternalError, "Failed to marshal result")
	}

	return &JSONRPCResponse{
		JSONRPC: "2.0",
		Result:  resultJSON,
		ID:      id,
	}
}

func (h *Handler) handlePing(id interface{}) *JSONRPCResponse {
	return &JSONRPCResponse{
		JSONRPC: "2.0",
		Result:  json.RawMessage(`{}`),
		ID:      id,
	}
}

func (h *Handler) handleFetch(argsJSON json.RawMessage, id interface{}) *JSONRPCResponse {
	var args struct {
		URL       string `json:"url"`
		MaxTokens int    `json:"max_tokens"`
	}

	args.MaxTokens = 16384 // default

	if argsJSON != nil {
		if err := json.Unmarshal(argsJSON, &args); err != nil {
			return newErrorResponse(id, CodeInvalidParams, "Invalid fetch arguments")
		}
	}

	if args.URL == "" {
		return newToolError(id, "URL is required")
	}

	result, err := h.fetchFunc(args.URL, args.MaxTokens)
	if err != nil {
		return newToolError(id, "Fetch failed: "+err.Error())
	}

	output := h.fetchFmtFunc(result)

	toolResult := ToolCallResult{
		Content: []TextContent{
			{Type: "text", Text: output},
		},
	}

	resultJSON, err := json.Marshal(toolResult)
	if err != nil {
		return newErrorResponse(id, CodeInternalError, "Failed to marshal result")
	}

	return &JSONRPCResponse{
		JSONRPC: "2.0",
		Result:  resultJSON,
		ID:      id,
	}
}

func newErrorResponse(id interface{}, code int, message string) *JSONRPCResponse {
	return &JSONRPCResponse{
		JSONRPC: "2.0",
		Error: &JSONRPCError{
			Code:    code,
			Message: message,
		},
		ID: id,
	}
}

func newToolError(id interface{}, message string) *JSONRPCResponse {
	toolResult := ToolCallResult{
		Content: []TextContent{
			{Type: "text", Text: message},
		},
		IsError: true,
	}

	resultJSON, err := json.Marshal(toolResult)
	if err != nil {
		return newErrorResponse(id, CodeInternalError, "Failed to marshal error result")
	}

	return &JSONRPCResponse{
		JSONRPC: "2.0",
		Result:  resultJSON,
		ID:      id,
	}
}
