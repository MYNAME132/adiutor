package server

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"log"
	"net"
)

// Server accepts TCP connections and serves the line-delimited JSON protocol:
// one JSON request per \n-terminated line, one or more JSON response lines
// written back (streaming for "chat", single line for all other ops).
type Server struct {
	dispatcher *Dispatcher
}

func New(dispatcher *Dispatcher) *Server {
	return &Server{dispatcher: dispatcher}
}

func (s *Server) Listen(port int) error {
	addr := fmt.Sprintf("0.0.0.0:%d", port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}

	fmt.Printf("RAG service ready on port %d (TCP)\n", port)

	for {
		conn, acceptErr := ln.Accept()
		if acceptErr != nil {
			log.Printf("accept error: %v", acceptErr)
			continue
		}
		go s.handleConn(conn)
	}
}

func (s *Server) handleConn(conn net.Conn) {
	defer conn.Close()

	reader := bufio.NewReader(conn)
	for {
		line, err := reader.ReadBytes('\n')

		trimmed := bytes.TrimSpace(line)
		if len(trimmed) > 0 {
			s.processLine(conn, trimmed)
		}

		if err != nil {
			return
		}
	}
}

func (s *Server) processLine(conn net.Conn, line []byte) {
	s.dispatcher.Dispatch(context.Background(), conn, line)
}
