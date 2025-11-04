package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"
)

// MockConn is a mock implementation of net.Conn for testing purposes
type MockConn struct {
	data []byte
}

func (m *MockConn) Read(b []byte) (n int, err error) {
	if len(m.data) == 0 {
		return 0, fmt.Errorf("no more data")
	}

	n = copy(b, m.data)
	m.data = m.data[n:]
	return n, nil
}

func (m *MockConn) Write(b []byte) (n int, err error) {
	return len(b), nil // For testing, we just return the length written
}

func (m *MockConn) Close() error {
	return nil
}

func (m *MockConn) LocalAddr() net.Addr {
	return nil
}

func (m *MockConn) RemoteAddr() net.Addr {
	return nil
}

func (m *MockConn) SetDeadline(t time.Time) error {
	return nil
}

func (m *MockConn) SetReadDeadline(t time.Time) error {
	return nil
}

func (m *MockConn) SetWriteDeadline(t time.Time) error {
	return nil
}

func TestParseHTTPRequestValid(t *testing.T) {
	request := "GET /test HTTP/1.1\r\nHost: localhost\r\nUser-Agent: test\r\n\r\n"
	conn := &MockConn{data: []byte(request)}

	req, err := parseHTTPRequest(conn)
	if err != nil {
		t.Errorf("Expected no error, got: %v", err)
		return
	}

	if req.Method != "GET" {
		t.Errorf("Expected method GET, got: %s", req.Method)
	}

	if req.URI != "/test" {
		t.Errorf("Expected URI /test, got: %s", req.URI)
	}

	if req.Version != "HTTP/1.1" {
		t.Errorf("Expected version HTTP/1.1, got: %s", req.Version)
	}

	if req.Headers["Host"] != "localhost" {
		t.Errorf("Expected Host header localhost, got: %s", req.Headers["Host"])
	}

	if req.Headers["User-Agent"] != "test" {
		t.Errorf("Expected User-Agent header test, got: %s", req.Headers["User-Agent"])
	}
}

func TestParseHTTPRequestWithBody(t *testing.T) {
	request := "POST /api HTTP/1.1\r\nHost: localhost\r\nContent-Length: 11\r\n\r\nHello World"
	conn := &MockConn{data: []byte(request)}

	req, err := parseHTTPRequest(conn)
	if err != nil {
		t.Errorf("Expected no error, got: %v", err)
		return
	}

	if req.Method != "POST" {
		t.Errorf("Expected method POST, got: %s", req.Method)
	}

	if req.ContentLen != 11 {
		t.Errorf("Expected content length 11, got: %d", req.ContentLen)
	}

	if string(req.Body) != "Hello World" {
		t.Errorf("Expected body 'Hello World', got: %s", string(req.Body))
	}
}

func TestParseHTTPRequestInvalidStartLine(t *testing.T) {
	request := "GET /test\r\nHost: localhost\r\n\r\n" // Invalid start line (missing HTTP version)
	conn := &MockConn{data: []byte(request)}

	_, err := parseHTTPRequest(conn)
	if err == nil {
		t.Error("Expected error for invalid start line, got none")
	}

	if !strings.Contains(err.Error(), "invalid start line format") {
		t.Errorf("Expected error to contain 'invalid start line format', got: %v", err)
	}
}

func TestParseHTTPRequestInvalidMethod(t *testing.T) {
	request := "INVALID_METHOD /test HTTP/1.1\r\nHost: localhost\r\n\r\n"
	conn := &MockConn{data: []byte(request)}

	_, err := parseHTTPRequest(conn)
	if err == nil {
		t.Error("Expected error for invalid method, got none")
	}

	if !strings.Contains(err.Error(), "invalid HTTP method") {
		t.Errorf("Expected error to contain 'invalid HTTP method', got: %v", err)
	}
}

func TestParseHTTPRequestInvalidContentLength(t *testing.T) {
	request := "POST /api HTTP/1.1\r\nHost: localhost\r\nContent-Length: invalid\r\n\r\n"
	conn := &MockConn{data: []byte(request)}

	_, err := parseHTTPRequest(conn)
	if err == nil {
		t.Error("Expected error for invalid content length, got none")
	}

	if !strings.Contains(err.Error(), "invalid Content-Length header value") {
		t.Errorf("Expected error to contain 'invalid Content-Length header value', got: %v", err)
	}
}

func TestParseHTTPRequestNegativeContentLength(t *testing.T) {
	request := "POST /api HTTP/1.1\r\nHost: localhost\r\nContent-Length: -5\r\n\r\n"
	conn := &MockConn{data: []byte(request)}

	_, err := parseHTTPRequest(conn)
	if err == nil {
		t.Error("Expected error for negative content length, got none")
	}

	if !strings.Contains(err.Error(), "negative Content-Length") {
		t.Errorf("Expected error to contain 'negative Content-Length', got: %v", err)
	}
}

func TestParseHTTPRequestInvalidHeaderFormat(t *testing.T) {
	request := "GET /test HTTP/1.1\r\nInvalid Header Format\r\n\r\n"
	conn := &MockConn{data: []byte(request)}

	_, err := parseHTTPRequest(conn)
	if err == nil {
		t.Error("Expected error for invalid header format, got none")
	}

	if !strings.Contains(err.Error(), "invalid header format") {
		t.Errorf("Expected error to contain 'invalid header format', got: %v", err)
	}
}

func TestReadChunkedBody(t *testing.T) {
	// Create a reader with chunked body data
	chunkedData := "5\r\nHello\r\n5\r\n Worl\r\n1\r\nd\r\n0\r\n\r\n"
	reader := bufio.NewReader(strings.NewReader(chunkedData))

	body, err := readChunkedBody(reader)
	if err != nil {
		t.Errorf("Expected no error reading chunked body, got: %v", err)
		return
	}

	expected := "Hello World"
	if string(body) != expected {
		t.Errorf("Expected body '%s', got: '%s'", expected, string(body))
	}
}

func TestReadChunkedBodyInvalidChunkSize(t *testing.T) {
	// Create a reader with invalid chunk size
	chunkedData := "invalid\r\nHello\r\n0\r\n\r\n"
	reader := bufio.NewReader(strings.NewReader(chunkedData))

	_, err := readChunkedBody(reader)
	if err == nil {
		t.Error("Expected error for invalid chunk size, got none")
	}

	if !strings.Contains(err.Error(), "invalid chunk size") {
		t.Errorf("Expected error to contain 'invalid chunk size', got: %v", err)
	}
}

func TestIsValidHTTPMethod(t *testing.T) {
	// Test valid methods
	validMethods := []string{"GET", "POST", "PUT", "DELETE", "HEAD", "OPTIONS", "TRACE", "PATCH", "CONNECT"}
	for _, method := range validMethods {
		if !isValidHTTPMethod(method) {
			t.Errorf("Expected method '%s' to be valid", method)
		}
	}

	// Test invalid method
	if isValidHTTPMethod("INVALID") {
		t.Error("Expected method 'INVALID' to be invalid")
	}
}

func TestSendErrorResponse(t *testing.T) {
	conn := &MockConn{data: []byte{}}

	// Mock request
	req := &HTTPRequest{
		Method: "GET",
		URI:    "/test",
	}

	// Error that should result in 413 status
	err := fmt.Errorf("request body too large: 10000 bytes")
	sendErrorResponse(conn, req, err)

	// The response is written to the connection, which in our mock doesn't do anything
	// We could test that the write was called with the right content if we enhanced the mock,
	// but for now let's just verify it doesn't panic.
}
