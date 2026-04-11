package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/JohannesKaufmann/html-to-markdown/v2"
	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"github.com/imroc/req/v3"
	"github.com/mackee/go-readability"
)

// Fetcher handles web fetching with browser impersonation and content extraction
type Fetcher struct {
	client *req.Client
}

// FetchResult represents the result of a fetch operation
type FetchResult struct {
	URL     string
	Title   string
	Content string
}

// NewFetcher creates a new Fetcher with Chrome impersonation
func NewFetcher() *Fetcher {
	client := req.C().ImpersonateChrome()
	return &Fetcher{
		client: client,
	}
}

// Fetch fetches a URL, extracts main content, and returns clean Markdown
func (f *Fetcher) Fetch(url string, maxTokens int) (FetchResult, error) {
	// Sanitize URL to remove tracking parameters before fetching
	cleanURL := SanitizeURL(url)

	// Fetch HTML with browser impersonation
	resp, err := f.client.R().Get(cleanURL)
	if err != nil {
		return FetchResult{}, fmt.Errorf("fetch failed: %w", err)
	}

	if resp.StatusCode != 200 {
		return FetchResult{}, fmt.Errorf("HTTP status %d", resp.StatusCode)
	}

	htmlBody := resp.String()

	// Extract main content using Readability
	article, err := readability.Extract(htmlBody, readability.DefaultOptions())
	if err != nil {
		return FetchResult{}, fmt.Errorf("content extraction failed: %w", err)
	}

	if article.Root == nil {
		return FetchResult{}, fmt.Errorf("no content extracted (page may be blocked or empty)")
	}

	// Convert HTML to Markdown with domain for absolute URL conversion
	markdownContent, err := htmltomarkdown.ConvertString(
		readability.ToHTML(article.Root),
		converter.WithDomain(cleanURL),
	)
	if err != nil {
		return FetchResult{}, fmt.Errorf("markdown conversion failed: %w", err)
	}

	// Normalize whitespace and fix common issues
	markdownContent = normalizeWhitespace(markdownContent)
	markdownContent = fixMarkdownArtifacts(markdownContent)

	// Truncate to max tokens (approximate: 1 token ≈ 4 chars)
	maxChars := maxTokens * 4
	if len(markdownContent) > maxChars {
		markdownContent = truncateAtBoundary(markdownContent, maxChars)
	}

	return FetchResult{
		URL:     cleanURL,
		Title:   cleanTitle(article.Title),
		Content: markdownContent,
	}, nil
}

// truncateAtBoundary truncates at a line or sentence boundary
func truncateAtBoundary(s string, maxChars int) string {
	if len(s) <= maxChars {
		return s
	}
	truncated := s[:maxChars]
	// Try to truncate at a line boundary
	if lastNewline := strings.LastIndex(truncated, "\n"); lastNewline > maxChars/2 {
		truncated = truncated[:lastNewline]
	} else if lastSpace := strings.LastIndex(truncated, " "); lastSpace > maxChars/2 {
		truncated = truncated[:lastSpace]
	}
	return truncated + "\n\n[truncated...]"
}

// normalizeWhitespace collapses multiple blank lines and excessive spaces
func normalizeWhitespace(s string) string {
	// Replace multiple blank lines with a single blank line
	blankLineRegex := regexp.MustCompile(`\n{3,}`)
	s = blankLineRegex.ReplaceAllString(s, "\n\n")

	// Replace multiple spaces with a single space (but not in code blocks)
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		// Skip code blocks (lines starting with spaces or tabs)
		if strings.HasPrefix(line, "    ") || strings.HasPrefix(line, "\t") {
			continue
		}
		// Skip lines that look like they're in a code block
		if strings.Contains(line, "```") {
			continue
		}
		// Collapse multiple spaces
		multiSpace := regexp.MustCompile(` {2,}`)
		lines[i] = multiSpace.ReplaceAllString(line, " ")
	}

	return strings.Join(lines, "\n")
}

// fixMarkdownArtifacts cleans up common issues in converted Markdown
func fixMarkdownArtifacts(s string) string {
	// Fix double-encoded HTML entities first
	s = strings.Replace(s, "&amp;lt;", "&lt;", -1)
	s = strings.Replace(s, "&amp;gt;", "&gt;", -1)
	s = strings.Replace(s, "&amp;amp;", "&amp;", -1)
	s = strings.Replace(s, "&amp;#", "&#", -1)

	// Remove HTML comments
	commentRegex := regexp.MustCompile(`<!--[\s\S]*?-->`)
	s = commentRegex.ReplaceAllString(s, "")

	// Remove ref artifacts like [¶](#section "Link to this heading")
	refRegex := regexp.MustCompile(`\[¶\]\([^)]*"\s*"[^)]*\)`)
	s = refRegex.ReplaceAllString(s, "")

	// Fix literal \uXXXX patterns (Sphinx/rST escape sequences for Unicode)
	unicodeEscape := regexp.MustCompile(`\\u[0-9a-fA-F]{4}`)
	s = unicodeEscape.ReplaceAllStringFunc(s, func(match string) string {
		hex := match[2:]
		if val, err := strconv.ParseInt(hex, 16, 32); err == nil {
			return string(rune(int32(val)))
		}
		return match
	})

	// Remove inline link titles like [text](url "title") -> [text](url)
	// This handles "More Events" style titles on links
	s = removeLinkTitles(s)

	// Clean up >>> section markers (Sphinx/rST artifact) and similar HTML entities
	s = strings.Replace(s, "&gt;", ">", -1)
	s = strings.Replace(s, "&lt;", "<", -1)
	s = strings.Replace(s, "&amp;", "&", -1)
	// Remove standalone >>> at start of line after ## (with or without following space/content)
	s = strings.Replace(s, "## >>>", "##", -1)
	s = strings.Replace(s, "\n>>>", "\n", -1)
	// Also handle >>> that appears right before a link in header context
	s = strings.Replace(s, ">>> [", "[", -1)

	// Remove orphaned ## headers that are empty or just whitespace
	lines := strings.Split(s, "\n")
	cleaned := make([]string, 0, len(lines))
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		// Skip lines that are just "##" or "## " with nothing else
		if matched, _ := regexp.MatchString(`^##\s*$`, trimmed); matched {
			continue
		}
		cleaned = append(cleaned, line)
	}
	s = strings.Join(cleaned, "\n")

	return strings.TrimSpace(s)
}

// removeLinkTitles removes "title" attributes from markdown links
// e.g. [text](url "title") becomes [text](url)
func removeLinkTitles(s string) string {
	// Pattern: inline link with title like [text](url "title")
	// Replace with just [text](url)
	// Match: [ followed by stuff not ( or ), then ]( followed by stuff not ), then space, quoted string, then )
	re := regexp.MustCompile(`\[([^\]]+)\]\(([^)]+)\s+"[^"]+"\)`)
	return re.ReplaceAllString(s, "[$1]($2)")
}

// cleanTitle removes artifacts from extracted titles
func cleanTitle(t string) string {
	// Remove trailing " | Site Name" patterns
	if idx := strings.LastIndex(t, " | "); idx > 0 {
		t = t[:idx]
	}
	// Remove parenthetical suffixes like "(website)"
	if matched, _ := regexp.MatchString(`\s*\([^)]*\)$`, t); matched {
		t = regexp.MustCompile(`\s*\([^)]*\)$`).ReplaceAllString(t, "")
	}
	return strings.TrimSpace(t)
}

// FormatFetchResult formats a fetch result for LLM output
func (f *Fetcher) FormatFetchResult(result FetchResult) string {
	var builder strings.Builder
	builder.WriteString(fmt.Sprintf("Fetched: %s\n", result.URL))
	if result.Title != "" {
		builder.WriteString(fmt.Sprintf("Title: %s\n", result.Title))
	}
	builder.WriteString("\n---\n\n")
	builder.WriteString(result.Content)
	return builder.String()
}