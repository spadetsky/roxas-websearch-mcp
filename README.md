# roxas-websearch-mcp

A Model Context Protocol (MCP) server that provides DuckDuckGo web search capabilities for AI assistants. Built with Go for fast, single-binary deployment.

## Features

- **Web Search**: Search DuckDuckGo with rate limiting and result formatting
- **SafeSearch Filtering**: Configure content filtering level (STRICT, MODERATE, OFF)
- **Region Support**: Set default region for search results
- **Rate Limiting**: 30 requests per minute to avoid hitting limits
- **LLM-Optimized Output**: Results formatted for AI consumption

## Requirements

- Go 1.21 or later

## Installation

### Build from Source

```bash
git clone https://github.com/spadetsky/roxas-websearch-mcp.git
cd roxas-websearch-mcp
go build -o roxas-websearch-mcp
```

## Usage

### Running the Server

```bash
./roxas-websearch-mcp
```

The server communicates over stdio (standard input/output) and is designed to be used with MCP-compatible AI assistants.

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `DDG_SAFE_SEARCH` | SafeSearch filtering level | `MODERATE` |
| `DDG_REGION` | Default region/language code | (none) |

#### SafeSearch Options

- `STRICT` - Maximum content filtering
- `MODERATE` - Balanced filtering (default)
- `OFF` - No content filtering

#### Region Codes

Examples: `us-en` (United States), `cn-zh` (China), `jp-ja` (Japan), `wt-wt` (No specific region)

### Running with Claude Desktop

1. Download [Claude Desktop](https://claude.ai/download)
2. Create or edit your Claude Desktop configuration:
   - macOS: `~/Library/Application Support/Claude/claude_desktop_config.json`
   - Windows: `%APPDATA%\Claude\claude_desktop_config.json`

Add the following configuration:

```json
{
    "mcpServers": {
        "roxas-websearch": {
            "command": "/path/to/roxas-websearch-mcp"
        }
    }
}
```

**With SafeSearch and Region Configuration:**

```json
{
    "mcpServers": {
        "roxas-websearch": {
            "command": "/path/to/roxas-websearch-mcp",
            "env": {
                "DDG_SAFE_SEARCH": "STRICT",
                "DDG_REGION": "us-en"
            }
        }
    }
}
```

### Running with Claude Code

```bash
claude mcp add roxas-websearch /path/to/roxas-websearch-mcp
```

## Available Tools

### search

```json
{
    "query": "search query string",
    "max_results": 10,
    "region": "us-en"
}
```

Performs a web search on DuckDuckGo and returns formatted results.

**Parameters:**
- `query` (required): The search query string
- `max_results` (optional): Number of results to return (1-20, default: 10)
- `region` (optional): Region/language code to override the default

**Returns:**
Formatted string containing search results with titles, URLs, and snippets.

## Architecture

The server is built with Go and implements the MCP protocol over stdio transport:

- `main.go` - Entry point, handles transport and initialization
- `searcher.go` - DuckDuckGo search implementation using HTML scraping
- `rate_limiter.go` - Sliding-window rate limiter (30 req/min)
- `mcp/` - MCP protocol implementation (handler, transport, types)

## License

No licence. This code is provided as-is without any license terms.
