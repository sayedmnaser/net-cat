package main

import (
	"fmt"
	"log"
	"net-cat/server"
	"os"
)

const defaultPort = "8989"

func main() {
	port := defaultPort
	if len(os.Args) > 1 {
		port = os.Args[1]
	}

	chatServer := server.NewChatServer()
	defer chatServer.Close()

	log.Printf("Starting chat server on port %s", port)
	fmt.Printf("Server running on port: %s\n", port)

	if err := chatServer.Start(port); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
