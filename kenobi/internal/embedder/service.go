package embedder

import (
	"bufio"
	"encoding/json"
	"errors"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Service is a persistent TCP client for the embedder sidecar. It speaks the
// same line-delimited JSON protocol as the Bun EmbedderService: each request
// is `{text, task_prefix}` and each response is `{embedding}` or `{error}`.
// Responses are matched to requests in FIFO order.
type Service struct {
	host string
	port int

	mu      sync.Mutex
	conn    net.Conn
	pending []chan result
}

type result struct {
	embedding []float64
	err       error
}

// NewService reads EMBEDDER_HOST (default "localhost") and EMBEDDER_PORT
// (default 3300). The connection is established lazily on the first Embed call.
func NewService() *Service {
	host := os.Getenv("EMBEDDER_HOST")
	if host == "" {
		host = "localhost"
	}

	port := 3300
	if v := os.Getenv("EMBEDDER_PORT"); v != "" {
		if p, err := strconv.Atoi(v); err == nil {
			port = p
		}
	}

	return &Service{host: host, port: port}
}

// Embed sends text (prefixed with taskPrefix on the embedder side) and returns
// the resulting vector.
func (s *Service) Embed(text, taskPrefix string) ([]float64, error) {
	ch := make(chan result, 1)

	s.mu.Lock()
	if s.conn == nil {
		if err := s.connect(); err != nil {
			s.mu.Unlock()
			return nil, err
		}
	}
	conn := s.conn

	payload, err := json.Marshal(map[string]string{"text": text, "task_prefix": taskPrefix})
	if err != nil {
		s.mu.Unlock()
		return nil, err
	}

	// Enqueue then write while holding the lock so the pending order always
	// matches the order requests hit the wire.
	s.pending = append(s.pending, ch)
	_, writeErr := conn.Write(append(payload, '\n'))
	s.mu.Unlock()

	if writeErr != nil {
		return nil, writeErr
	}

	res := <-ch
	return res.embedding, res.err
}

// connect must be called with s.mu held. It retries for up to 5 minutes so
// that RAG can start before the embedder has finished loading its model.
func (s *Service) connect() error {
	addr := net.JoinHostPort(s.host, strconv.Itoa(s.port))
	deadline := time.Now().Add(300 * time.Second)
	for {
		conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
		if err == nil {
			s.conn = conn
			go s.readLoop(conn)
			return nil
		}
		if time.Now().After(deadline) {
			return err
		}
		time.Sleep(1 * time.Second)
	}
}

func (s *Service) readLoop(conn net.Conn) {
	reader := bufio.NewReader(conn)
	for {
		line, err := reader.ReadString('\n')
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			s.deliver(trimmed)
		}
		if err != nil {
			s.failAll(errors.New("embedder connection closed"))
			return
		}
	}
}

func (s *Service) deliver(line string) {
	waiter := s.popPending()
	if waiter == nil {
		return
	}

	var msg struct {
		Embedding []float64 `json:"embedding"`
		Error     string    `json:"error"`
	}
	if err := json.Unmarshal([]byte(line), &msg); err != nil {
		waiter <- result{err: errors.New("failed to parse embedder response")}
		return
	}
	if msg.Error != "" {
		waiter <- result{err: errors.New(msg.Error)}
		return
	}
	if msg.Embedding != nil {
		waiter <- result{embedding: msg.Embedding}
		return
	}
	waiter <- result{err: errors.New("invalid response from embedder")}
}

func (s *Service) popPending() chan result {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.pending) == 0 {
		return nil
	}
	waiter := s.pending[0]
	s.pending = s.pending[1:]
	return waiter
}

func (s *Service) failAll(err error) {
	s.mu.Lock()
	drained := s.pending
	s.pending = nil
	s.conn = nil
	s.mu.Unlock()

	for _, w := range drained {
		w <- result{err: err}
	}
}

// VectorLiteral renders a vector as the pgvector text literal `[v1,v2,...]`,
// matching the `[${vec.join(',')}]` format the Bun service used.
func VectorLiteral(vec []float64) string {
	parts := make([]string, len(vec))
	for i, v := range vec {
		parts[i] = strconv.FormatFloat(v, 'g', -1, 64)
	}
	return "[" + strings.Join(parts, ",") + "]"
}
