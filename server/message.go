package server

import (
	"fmt"
	"time"
)

type Message struct {
	Time    time.Time
	Sender  string
	Content string
	MsgType string // "message", "join", "leave", "system"
}

func (s *ChatServer) sendWelcome(client *Client) {
	welcomeMsg := fmt.Sprintf("[%s] Welcome to the chat, %s!\n",
		time.Now().Format("2006-01-02 15:04:05"),
		client.name)
	client.conn.Write([]byte(welcomeMsg))
}

func (s *ChatServer) sendChatHistory(client *Client) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, msg := range s.messages {
		formatted := s.formatMessage(msg)
		client.conn.Write([]byte(formatted))
	}
}

func (s *ChatServer) broadcastMessage(sender *Client, content string) {
	msg := Message{
		Time:    time.Now(),
		Sender:  sender.name,
		Content: content,
		MsgType: "message",
	}
	s.addMessage(msg)
	s.broadcast(msg)
}

func (s *ChatServer) broadcastJoin(client *Client) {
	msg := Message{
		Time:    time.Now(),
		Sender:  client.name,
		Content: client.name + " has joined our chat...",
		MsgType: "join",
	}
	s.addMessage(msg)
	s.broadcast(msg)
}

func (s *ChatServer) broadcastLeave(client *Client) {
	msg := Message{
		Time:    time.Now(),
		Sender:  client.name,
		Content: client.name + " has left our chat...",
		MsgType: "leave",
	}
	s.addMessage(msg)
	s.broadcast(msg)
}

func (s *ChatServer) addMessage(msg Message) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if len(s.messages) >= 100 {
		s.messages = s.messages[1:]
	}
	s.messages = append(s.messages, msg)

	switch msg.MsgType {
	case "message":
		s.logger.Log("MESSAGE:", msg.Sender+":", msg.Content)
	case "join", "leave":
		s.logger.Log("SYSTEM:", msg.Content)
	}
}

func (s *ChatServer) broadcast(msg Message) {
	formatted := s.formatMessage(msg)

	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, client := range s.clients {
		if msg.MsgType != "message" && client.name == msg.Sender {
			continue
		}

		_, err := client.conn.Write([]byte(formatted))
		if err != nil {
			s.logger.Log("Error sending to", client.name+":", err.Error())
			go s.removeClient(client)
		}
	}
}

func (s *ChatServer) formatMessage(msg Message) string {
	switch msg.MsgType {
	case "message":
		return fmt.Sprintf("[%s][%s]: %s\n",
			msg.Time.Format("2006-01-02 15:04:05"),
			msg.Sender,
			msg.Content)
	case "join", "leave":
		return fmt.Sprintf("[%s] %s\n",
			msg.Time.Format("2006-01-02 15:04:05"),
			msg.Content)
	default:
		return fmt.Sprintf("[%s] %s\n",
			msg.Time.Format("2006-01-02 15:04:05"),
			msg.Content)
	}
}
