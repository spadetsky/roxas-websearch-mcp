# roxas-websearch-mcp

A Model Context Protocol (MCP) server that provides DuckDuckGo web search capabilities for AI assistants. Built with Go for fast, single-binary deployment.

## Features

- **Web Search**: Search DuckDuckGo with rate limiting and result formatting
- **Web Fetch**: Fetch URLs and extract clean, LLM-friendly content using Mozilla Readability algorithm and HTML-to-Markdown conversion
- **Browser Impersonation**: Uses TLS/HTTP fingerprinting to bypass bot protection
- **SafeSearch Filtering**: Configure content filtering level (STRICT, MODERATE, OFF)
- **Region Support**: Set default region for search results
- **Rate Limiting**: 30 requests per minute to avoid hitting limits
- **LLM-Optimized Output**: Results formatted for AI consumption with minimal context window usage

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

### fetch

```json
{
    "url": "https://example.com/page",
    "max_tokens": 16384
}
```

Fetches a URL and extracts clean, LLM-friendly content using a multi-step pipeline:

1. **Browser Impersonation**: Uses `req/v3` with Chrome TLS/HTTP fingerprinting to bypass bot protection
2. **Content Extraction**: Uses Mozilla Readability algorithm to extract main article content (removes nav, ads, scripts, etc.)
3. **Markdown Conversion**: Converts HTML to clean Markdown preserving semantic structure (headers, lists, code blocks)
4. **Whitespace Normalization**: Collapses multiple blank lines and excessive spaces

**Parameters:**
- `url` (required): The URL to fetch (http:// or https://)
- `max_tokens` (optional): Maximum number of tokens to return (default: 16384). Content is truncated to approximately this limit.

**Returns:**
Formatted Markdown string containing the extracted content with metadata header.

**Example:**
```json
{
    "url": "https://qwen.readthedocs.io/en/latest/getting_started/quickstart.html",
    "max_tokens": 8000
}
```

**Returns:**
```
Fetched: https://qwen.readthedocs.io/en/latest/getting_started/quickstart.html
Title: Quickstart - Qwen

---

# Quickstart[¶](#quickstart "Link to this heading")

This guide helps you quickly start using Qwen3...
```

This tool is particularly useful for fetching pages that block standard HTTP clients or Claude's native fetch tool (e.g., sites returning 403 errors). The browser impersonation ensures successful access to protected content.

## Architecture

The server is built with Go and implements the MCP protocol over stdio transport:

- `main.go` - Entry point, handles transport and initialization
- `searcher.go` - DuckDuckGo search implementation using HTML scraping
- `fetcher.go` - Web fetch with browser impersonation and content extraction
- `rate_limiter.go` - Sliding-window rate limiter (30 req/min)
- `mcp/` - MCP protocol implementation (handler, transport, types)

## Key Dependencies

- `github.com/imroc/req/v3` - HTTP client with browser impersonation and TLS fingerprinting
- `github.com/mackee/go-readability` - Mozilla Readability algorithm for content extraction
- `github.com/JohannesKaufmann/html-to-markdown/v2` - HTML to Markdown conversion

## License

No licence. This code is provided as-is without any license terms.
