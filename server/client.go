package server

import (
	"bufio"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Client struct {
	conn     net.Conn
	name     string
	joinedAt time.Time
}

func (s *ChatServer) getClientName(conn net.Conn) (string, error) {
	logoPath := filepath.Join("assets", "logo.txt")
	logo, err := os.ReadFile(logoPath)
	if err != nil {
		conn.Write([]byte("Welcome to TCP-Chat!\n[ENTER YOUR NAME]: "))
	} else {
		conn.Write([]byte("Welcome to TCP-Chat!\n"))
		conn.Write(logo)
		conn.Write([]byte("\n[ENTER YOUR NAME]: "))
	}

	reader := bufio.NewReader(conn)
	for {
		name, err := reader.ReadString('\n')
		if err != nil {
			return "", err
		}

		name = strings.TrimSpace(name)
		if name == "" {
			conn.Write([]byte("Name cannot be empty. Please enter your name: "))
			continue
		}

		if !s.isNameAvailable(name) {
			conn.Write([]byte("Name is taken. Choose another: "))
			continue
		}

		return name, nil
	}
}

func (s *ChatServer) isNameAvailable(name string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, client := range s.clients {
		if client.name == name {
			return false
		}
	}
	return true
}

func (s *ChatServer) removeClient(client *Client) {
	s.mu.Lock()
	delete(s.clients, client.conn)
	s.mu.Unlock()

	s.broadcastLeave(client)
	s.logger.Log("Client disconnected:", client.name)

	// Close connection gently
	client.conn.Close()
}

func (s *ChatServer) handleClientMessages(client *Client) {
	defer s.removeClient(client)

	reader := bufio.NewReader(client.conn)
	for {
		msg, err := reader.ReadString('\n')
		if err != nil {
			// This is normal when client disconnects
			break
		}

		msg = strings.TrimSpace(msg)
		if msg == "" {
			continue
		}

		s.broadcastMessage(client, msg)
	}
}
