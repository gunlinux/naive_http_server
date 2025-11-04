package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net"
	"strconv"
	"strings"
)

const (
	maxStartLine      = 8192
	maxHeaderLen      = 8192
	clientMaxBodySize = 1024 * 1024
)

// HTTPRequest represents an HTTP request
type HTTPRequest struct {
	Method           string
	URI              string
	Version          string
	Headers          map[string]string
	Body             []byte
	ContentLen       int
	TransferEncoding string
}

func ExampleListener() {
	l, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatal(err)
	}

	defer l.Close()

	for {
		conn, err := l.Accept()
		// Wait for a connection.
		if err != nil {
			log.Fatal(err)
		}
		// Handle the connection in a new goroutine.
		// The loop then returns to accepting, so that
		// multiple connections may be served concurrently.
		go func(c net.Conn) {
			defer c.Close()

			// Parse the HTTP request
			req, err := parseHTTPRequest(c)
			if err != nil {
				log.Printf("Error parsing request: %v", err)
				// Send an appropriate error response based on the error type
				sendErrorResponse(c, req, err)
				return
			}

			// Print the parsed request info
			fmt.Printf("Method: %s, URI: %s, Version: %s\n", req.Method, req.URI, req.Version)
			fmt.Printf("Headers: %+v\n", req.Headers)
			fmt.Printf("Body: %s\n", string(req.Body))

			// Generate and send an appropriate response based on the request
			response := generateResponse(req)
			c.Write([]byte(response))
		}(conn)
	}
}

// HTTPResponse represents an HTTP response
type HTTPResponse struct {
	Status  string
	Headers map[string]string
	Body    string
}

// Route represents a route in the HTTP server
type Route struct {
	Method  string
	Path    string
	Handler func(*HTTPRequest) *HTTPResponse
}

// Routes is a collection of routes
var Routes = []Route{
	{
		Method: "GET",
		Path:   "/",
		Handler: func(req *HTTPRequest) *HTTPResponse {
			return &HTTPResponse{
				Status: "200 OK",
				Headers: map[string]string{
					"Content-Type": "text/plain",
				},
				Body: "Welcome to the home page!",
			}
		},
	},
	{
		Method: "GET",
		Path:   "/test",
		Handler: func(req *HTTPRequest) *HTTPResponse {
			return &HTTPResponse{
				Status: "200 OK",
				Headers: map[string]string{
					"Content-Type": "application/json",
				},
				Body: `{"message": "This is a test endpoint", "method": "` + req.Method + `", "uri": "` + req.URI + `"}`,
			}
		},
	},
	{
		Method: "POST",
		Path:   "/api/data",
		Handler: func(req *HTTPRequest) *HTTPResponse {
			return &HTTPResponse{
				Status: "201 Created",
				Headers: map[string]string{
					"Content-Type": "application/json",
				},
				Body: `{"message": "Data received", "data": "` + string(req.Body) + `"}`,
			}
		},
	},
	{
		Method: "GET",
		Path:   "/health",
		Handler: func(req *HTTPRequest) *HTTPResponse {
			return &HTTPResponse{
				Status: "200 OK",
				Headers: map[string]string{
					"Content-Type": "text/plain",
				},
				Body: "Server is healthy",
			}
		},
	},
}

// generateResponse creates an appropriate HTTP response based on the request
func generateResponse(req *HTTPRequest) string {
	// Find a matching route
	response := findRouteAndHandle(req)

	// Construct the HTTP response string
	responseStr := fmt.Sprintf("HTTP/1.1 %s\r\n", response.Status)

	// Add headers
	for key, value := range response.Headers {
		responseStr += fmt.Sprintf("%s: %s\r\n", key, value)
	}

	// Add content length header
	responseStr += fmt.Sprintf("Content-Length: %d\r\n", len(response.Body))

	// End of headers
	responseStr += "\r\n"

	// Add body
	responseStr += response.Body
	fmt.Println(responseStr)

	return responseStr
}

// findRouteAndHandle finds a matching route and handles the request
func findRouteAndHandle(req *HTTPRequest) *HTTPResponse {
	for _, route := range Routes {
		if route.Method == req.Method && route.Path == req.URI {
			return route.Handler(req)
		}
	}

	// If no route matches, return a 404 response
	return &HTTPResponse{
		Status: "404 Not Found",
		Headers: map[string]string{
			"Content-Type": "text/plain",
		},
		Body: fmt.Sprintf("The requested URI '%s' with method '%s' was not found", req.URI, req.Method),
	}
}

// sendErrorResponse sends an appropriate HTTP error response based on the error type
func sendErrorResponse(conn net.Conn, req *HTTPRequest, err error) {
	// Determine the appropriate error code based on the error type
	errorCode := "400 Bad Request"

	// Check for specific error types to send more appropriate error codes
	errStr := err.Error()
	if strings.Contains(errStr, "start line too long") ||
		strings.Contains(errStr, "header line too long") ||
		strings.Contains(errStr, "request body too large") {
		errorCode = "413 Payload Too Large"
	} else if strings.Contains(errStr, "invalid HTTP method") {
		errorCode = "501 Not Implemented"
	} else if strings.Contains(errStr, "invalid Content-Length") ||
		strings.Contains(errStr, "negative Content-Length") {
		errorCode = "400 Bad Request"
	} else if strings.Contains(errStr, "invalid header format") {
		errorCode = "400 Bad Request"
	} else if strings.Contains(errStr, "error reading") {
		errorCode = "400 Bad Request"
	}

	// Send the error response
	response := fmt.Sprintf("HTTP/1.1 %s\r\nContent-Type: text/plain\r\n\r\nError: %s", errorCode, err.Error())
	conn.Write([]byte(response))
}

// parseHTTPRequest reads and parses an HTTP request from the connection
func parseHTTPRequest(conn net.Conn) (*HTTPRequest, error) {
	// Use a buffered reader for efficient reading
	reader := bufio.NewReader(conn)

	// Read the start line
	startLine, err := reader.ReadString('\n')
	if err != nil {
		return nil, fmt.Errorf("error reading start line: %v", err)
	}

	// Check if start line is too long
	if len(startLine) > maxStartLine {
		return nil, fmt.Errorf("start line too long: %d characters", len(startLine))
	}

	// Trim the newline characters
	startLine = strings.TrimRight(startLine, "\r\n")

	// Parse the start line into method, URI, and version
	parts := strings.SplitN(startLine, " ", 3)
	if len(parts) != 3 {
		return nil, fmt.Errorf("invalid start line format: %s", startLine)
	}

	method := parts[0]
	uri := parts[1]
	version := parts[2]

	// Validate HTTP method
	if !isValidHTTPMethod(method) {
		return nil, fmt.Errorf("invalid HTTP method: %s", method)
	}

	// Read headers
	headers := make(map[string]string)
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return nil, fmt.Errorf("error reading header: %v", err)
		}

		// Check if header line is too long
		if len(line) > maxHeaderLen {
			return nil, fmt.Errorf("header line too long: %d characters", len(line))
		}

		// Remove newline characters
		line = strings.TrimRight(line, "\r\n")

		// Empty line indicates end of headers
		if line == "" {
			break
		}

		// Check for valid header format (key: value)
		colonIndex := strings.Index(line, ":")
		if colonIndex == -1 {
			return nil, fmt.Errorf("invalid header format: %s", line)
		}

		key := strings.TrimSpace(line[:colonIndex])
		value := strings.TrimSpace(line[colonIndex+1:])

		// Validate header name (should not be empty)
		if key == "" {
			return nil, fmt.Errorf("empty header name in: %s", line)
		}

		headers[key] = value
	}

	// Determine content length and transfer encoding
	contentLen := 0
	transferEncoding := ""
	if contentLenStr, exists := headers["Content-Length"]; exists {
		// Parse content length as integer
		parsedContentLen, err := strconv.Atoi(contentLenStr)
		if err != nil {
			return nil, fmt.Errorf("invalid Content-Length header value: %s", contentLenStr)
		}
		if parsedContentLen < 0 {
			return nil, fmt.Errorf("negative Content-Length: %d", parsedContentLen)
		}
		contentLen = parsedContentLen
	}

	if transferEnc, exists := headers["Transfer-Encoding"]; exists {
		transferEncoding = strings.ToLower(strings.TrimSpace(transferEnc))
	}

	// Read the body if there is one
	body := []byte{}

	// Check if transfer encoding is chunked
	if transferEncoding == "chunked" {
		body, err = readChunkedBody(reader)
		if err != nil {
			return nil, fmt.Errorf("error reading chunked body: %v", err)
		}
	} else if contentLen > 0 {
		// Limit the size of the body we read to prevent memory exhaustion attacks
		if contentLen > clientMaxBodySize {
			return nil, fmt.Errorf("request body too large: %d bytes", contentLen)
		}

		body = make([]byte, contentLen)
		_, err := io.ReadFull(reader, body)
		if err != nil {
			return nil, fmt.Errorf("error reading request body: %v", err)
		}
	}

	return &HTTPRequest{
		Method:           method,
		URI:              uri,
		Version:          version,
		Headers:          headers,
		Body:             body,
		ContentLen:       contentLen,
		TransferEncoding: transferEncoding,
	}, nil
}

// isValidHTTPMethod checks if the HTTP method is valid
func isValidHTTPMethod(method string) bool {
	validMethods := map[string]bool{
		"GET":     true,
		"POST":    true,
		"PUT":     true,
		"DELETE":  true,
		"HEAD":    true,
		"OPTIONS": true,
		"TRACE":   true,
		"PATCH":   true,
		"CONNECT": true,
	}

	return validMethods[method]
}

// readChunkedBody reads the body of a chunked HTTP request
func readChunkedBody(reader *bufio.Reader) ([]byte, error) {
	var body []byte

	for {
		// Read the chunk size line
		chunkSizeLine, err := reader.ReadString('\n')
		if err != nil {
			return nil, err
		}

		// Trim the newline characters
		chunkSizeLine = strings.TrimRight(chunkSizeLine, "\r\n")

		// Parse the chunk size (in hexadecimal)
		chunkSize, err := strconv.ParseInt(chunkSizeLine, 16, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid chunk size: %v", err)
		}

		// If chunk size is 0, it's the end of the body
		if chunkSize == 0 {
			// Read the final CRLF after the last chunk
			_, err := reader.ReadString('\n') // Read final CRLF
			if err != nil {
				// If we can't read the final CRLF, it's still the end of the body
				break
			}
			break
		}

		// Read the chunk data
		chunk := make([]byte, chunkSize)
		_, err = io.ReadFull(reader, chunk)
		if err != nil {
			return nil, err
		}

		// Append to the body
		body = append(body, chunk...)

		// Read the CRLF after the chunk
		_, err = reader.ReadString('\n') // Read CRLF
		if err != nil {
			return nil, err
		}
	}

	return body, nil
}

func main() {
	fmt.Println("HTTP Server starting on :8080")
	ExampleListener()
}
