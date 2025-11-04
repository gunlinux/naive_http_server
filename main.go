package main

import (
	"fmt"
	"io"
	"log"
	"net"
)

const (
	maxStartLine = 8192
	maxHeaderLen = 8192
)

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
			// Echo all incoming data.
			startLine := make([]byte, maxStartLine)
			c.Read(startLine)
			fmt.Printf("start_line: %s ", startLine)
			// headers
			fmt.Println("headers")
			
			buf := make([]byte, maxHeaderLen)
			headersCount := 0
			for {
				n, _ := c.Read(buf)
				headersCount += n
				if headersCount > maxHeaderLen * 8 {
					fmt.Printf("HEADER TO BIG")
					break
				}
				fmt.Printf("%s %d", buf, n)
			}

			io.Copy(c, c)
			// Shut down the connection.
			c.Close()
		}(conn)
	}
}

func main() {
	fmt.Println("hello world")
	ExampleListener()
}
