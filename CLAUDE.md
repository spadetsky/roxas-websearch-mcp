# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

`roxas-websearch-mcp` is a Model Context Protocol (MCP) server that provides DuckDuckGo web search capabilities. Built with Go for fast, single-binary deployment.

## Commands

```bash
# Build the server
go build -o roxas-websearch-mcp

# Run the server
./roxas-websearch-mcp

# Run tests
go test ./...

# Run tests with coverage
go test -cover ./...
```

## Architecture

### Main Package
- `main.go` - Entry point, sets up MCP handler and stdio transport
- `searcher.go` - DuckDuckGo HTML scraping and result parsing
- `rate_limiter.go` - Sliding-window rate limiter (30 req/min)

### MCP Package (`mcp/`)
- `handler.go` - MCP request handler (initialize, tools/list, tools/call, ping)
- `transport.go` - Stdio transport for JSON-RPC 2.0
- `types.go` - JSON-RPC 2.0 and MCP protocol types

## Configuration

Environment variables read at startup:
- `DDG_SAFE_SEARCH`: `STRICT` | `MODERATE` (default) | `OFF`
- `DDG_REGION`: Region code like `us-en`, `cn-zh`, `jp-ja`, `wt-wt`

## Testing

- Unit tests for rate limiter and searcher logic
- MCP protocol integration via handler tests

## Key Dependencies

- `github.com/PuerkitoBio/goquery` - HTML parsing
