package main

import (
	"bufio"
	"flag"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	directory := flag.String("directory", ".", "directory to serve file from")
	flag.Parse()

	l, err := net.Listen("tcp", "0.0.0.0:4221")
	if err != nil {
		fmt.Println("Failed to bind to port 4221")
		os.Exit(1)
	}

	for {
		conn, err := l.Accept()
		if err != nil {
			fmt.Println("Error accepting connection", err.Error())
		}

		go handleConnection(conn, *directory)
	}
}

func handleConnection(conn net.Conn, directory string) {
	defer conn.Close()

	reader := bufio.NewReader(conn)

	for {
		req, err := parseRequest(reader)
		if err != nil {
			return
		}

		response(conn, req, directory)
	}
}

type request struct {
	method  string
	path    string
	headers map[string]string
	body    []byte
}

func parseRequest(reader *bufio.Reader) (request, error) {
	requestLine, err := reader.ReadString('\n')

	if err != nil {
		return request{}, err
	}

	parts := strings.Fields(requestLine)
	if len(parts) < 2 {
		return request{}, fmt.Errorf("malformed request line: %q", requestLine)
	}

	headers := make(map[string]string)

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return request{}, err
		}

		line = strings.TrimRight(line, "\r\n")

		if line == "" {
			break
		}

		parts := strings.SplitN(line, ":", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])

			headers[strings.ToLower(key)] = value
		}
	}

	return request{
		method:  parts[0],
		path:    parts[1],
		headers: headers,
	}, nil
}

func response(conn net.Conn, req request, directory string) {
	fmt.Println(directory)
	switch {
	case req.path == "/":
		conn.Write([]byte("HTTP/1.1 200 OK\r\n\r\n"))

	case strings.HasPrefix(req.path, "/file/"):
		filename := strings.TrimPrefix(req.path, "/files/")

		fullPath := filepath.Join(directory, filename)

		data, err := os.ReadFile(fullPath)
		if err != nil {
			conn.Write([]byte("HTTP/1.1 404 Not Found\r\n\r\n"))
		}

		headerBlock := fmt.Sprintf(
			"HTTP/1.1 202 OK\r\nContent-Type: application/octet-stream\r\nContent-Length: %d\r\n\r\n",
			len(data),
		)

		conn.Write([]byte(headerBlock))
		conn.Write(data)

	default:
		conn.Write([]byte("HTTP/1.1 404 Not Found\r\n\r\n"))
	}
}
