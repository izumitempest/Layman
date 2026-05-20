package lsp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"sync"
)

// Request represents a JSON-RPC 2.0 request or notification message.
type Request struct {
	JsonRPC string           `json:"jsonrpc"`
	ID      *json.RawMessage `json:"id,omitempty"`
	Method  string           `json:"method"`
	Params  json.RawMessage  `json:"params,omitempty"`
}

// Response represents a JSON-RPC 2.0 response message.
type Response struct {
	JsonRPC string      `json:"jsonrpc"`
	ID      interface{} `json:"id"`
	Result  interface{} `json:"result,omitempty"`
	Error   *RPCError   `json:"error,omitempty"`
}

// Notification represents a JSON-RPC 2.0 notification.
type Notification struct {
	JsonRPC string      `json:"jsonrpc"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params"`
}

type RPCError struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

var (
	stdoutMu sync.Mutex
)

// WriteMessage writes a JSON-RPC 2.0 message to standard output with the proper LSP headers.
func WriteMessage(msg interface{}) error {
	stdoutMu.Lock()
	defer stdoutMu.Unlock()

	payload, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	// Format headers: Content-Length is required.
	var buf bytes.Buffer
	buf.WriteString(fmt.Sprintf("Content-Length: %d\r\n\r\n", len(payload)))
	buf.Write(payload)

	_, err = os.Stdout.Write(buf.Bytes())
	return err
}

// Connection represents a connection reading from an input stream.
type Connection struct {
	reader io.Reader
}

func NewConnection(r io.Reader) *Connection {
	return &Connection{reader: r}
}

// ReadMessage parses a single JSON-RPC message from Stdin.
// It reads the Content-Length header, then allocates exactly the needed buffer to avoid token limit errors.
func (c *Connection) ReadMessage() (*Request, error) {
	var contentLength int
	headerBuf := make([]byte, 1)

	// Read headers until we hit \r\n\r\n
	var headerBuilder strings.Builder
	for {
		_, err := c.reader.Read(headerBuf)
		if err != nil {
			return nil, err
		}
		headerBuilder.WriteByte(headerBuf[0])
		
		headerStr := headerBuilder.String()
		if strings.HasSuffix(headerStr, "\r\n\r\n") {
			// Parse headers
			lines := strings.Split(headerStr, "\r\n")
			for _, line := range lines {
				if strings.HasPrefix(line, "Content-Length:") {
					valStr := strings.TrimSpace(strings.TrimPrefix(line, "Content-Length:"))
					parsedLen, err := strconv.Atoi(valStr)
					if err != nil {
						return nil, fmt.Errorf("Invalid Content-Length: %w", err)
					}
					contentLength = parsedLen
				}
			}
			break
		}
	}

	if contentLength == 0 {
		return nil, fmt.Errorf("Missing or zero Content-Length header")
	}

	// Read exactly contentLength bytes
	payload := make([]byte, contentLength)
	_, err := io.ReadFull(c.reader, payload)
	if err != nil {
		return nil, fmt.Errorf("Failed to read payload: %w", err)
	}

	var req Request
	err = json.Unmarshal(payload, &req)
	if err != nil {
		return nil, fmt.Errorf("Failed to unmarshal JSON-RPC request: %w", err)
	}

	return &req, nil
}
