package server 

import (
	"fmt"
	"net"
	"sync"
	"time"
)

const (
	maxConnections = 10
)

type ChatServer struct {
	clients      map[net.Conn]*Client
	messages     []Message
	mu           sync.RWMutex
	logger       *ChatLogger
	listener     net.Listener
	shutdownChan chan struct{}
	wg           sync.WaitGroup
}

func NewChatServer() *ChatServer {
	return &ChatServer{
		clients:      make(map[net.Conn]*Client),
		messages:     make([]Message, 0, 100),
		logger:       NewLogger(),
		shutdownChan: make(chan struct{}),
	}
}

func (s *ChatServer) Start(port string) error {
	var err error
	s.listener, err = net.Listen("tcp", "0.0.0.0:"+port)
	if err != nil {
		return fmt.Errorf("failed to start server: %w", err)
	}

	s.logger.Log("Server started on port", port)
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			select {
			case <-s.shutdownChan:
				return nil // Graceful shutdown
			default:
				s.logger.Log("Accept error:", err.Error())
				continue
			}
		}

		s.wg.Add(1)
		go s.handleNewConnection(conn)
	}
}

func (s *ChatServer) handleNewConnection(conn net.Conn) {
	defer s.wg.Done()

	s.mu.Lock()
	if len(s.clients) >= maxConnections {
		conn.Write([]byte("Server is full (max 10 clients). Please try again later.\n"))
		conn.Close()
		s.mu.Unlock()
		return
	}

	// Register client immediately while holding lock
	client := &Client{
		conn:     conn,
		name:     fmt.Sprintf("Guest-%d", len(s.clients)+1), // fallback temporary name
		joinedAt: time.Now(),
	}
	s.clients[conn] = client
	s.mu.Unlock()

	// Now ask for name (this can happen outside lock)
	name, err := s.getClientName(conn)
	if err != nil {
		s.removeClient(client)
		return
	}
	client.name = name

	s.sendWelcome(client)
	s.sendChatHistory(client)
	s.broadcastJoin(client)

	s.handleClientMessages(client)
}

func (s *ChatServer) Shutdown() {
	close(s.shutdownChan)

	// Close listener first to stop new connections
	if s.listener != nil {
		s.listener.Close()
	}

	// Notify all clients gracefully
	s.mu.Lock()
	for _, client := range s.clients {
		client.conn.Write([]byte("Server is shutting down. Goodbye!\n"))
		client.conn.Close()
	}
	s.clients = make(map[net.Conn]*Client)
	s.mu.Unlock()

	// Wait for all handlers to finish
	s.wg.Wait()

	if s.logger != nil {
		s.logger.Close()
	}
}

func (s *ChatServer) Close() {
	s.Shutdown()
}
