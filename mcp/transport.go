package mcp

import (
	"bufio"
	"encoding/json"
	"os"
	"strings"
)

// Transport handles MCP transport over stdio
type Transport struct {
	reader *bufio.Reader
	writer *bufio.Writer
}

// NewTransport creates a new stdio transport
func NewTransport() *Transport {
	return &Transport{
		reader: bufio.NewReader(os.Stdin),
		writer: bufio.NewWriter(os.Stdout),
	}
}

// ReadRequest reads a JSON-RPC request from stdin
func (t *Transport) ReadRequest() (*JSONRPCRequest, error) {
	line, err := t.reader.ReadString('\n')
	if err != nil {
		return nil, err
	}

	// Remove trailing newline and whitespace
	line = strings.TrimSpace(line)
	if line == "" {
		return nil, nil
	}

	var req JSONRPCRequest
	if err := json.Unmarshal([]byte(line), &req); err != nil {
		return nil, err
	}

	return &req, nil
}

// WriteResponse writes a JSON-RPC response to stdout
func (t *Transport) WriteResponse(resp *JSONRPCResponse) error {
	data, err := json.Marshal(resp)
	if err != nil {
		return err
	}

	_, err = t.writer.Write(data)
	if err != nil {
		return err
	}
	err = t.writer.WriteByte('\n')
	if err != nil {
		return err
	}
	return t.writer.Flush()
}
