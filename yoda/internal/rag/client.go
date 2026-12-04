package rag

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
)

type Client struct {
	host string
	port string
}

func NewClient(host, port string) *Client {
	return &Client{host: host, port: port}
}

type LogEntry struct {
	SessionID   string `json:"sessionId"`
	TurnIndex   int    `json:"turnIndex"`
	Model       string `json:"model"`
	UserMessage string `json:"userMessage"`
	Response    string `json:"response"`
}

func (c *Client) Log(entry LogEntry) error {
	conn, err := net.Dial("tcp", net.JoinHostPort(c.host, c.port))
	if err != nil {
		return err
	}
	defer conn.Close()

	payload, err := json.Marshal(map[string]any{"op": "log", "entry": entry})
	if err != nil {
		return err
	}

	if _, err = fmt.Fprintf(conn, "%s\n", payload); err != nil {
		return err
	}

	scanner := bufio.NewScanner(conn)
	if !scanner.Scan() {
		if scanErr := scanner.Err(); scanErr != nil {
			return scanErr
		}
		return fmt.Errorf("RAG socket closed without response")
	}
	return nil
}
