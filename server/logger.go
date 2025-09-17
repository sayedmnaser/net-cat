package server

import (
	"log"
	"os"
)

type ChatLogger struct {
	file   *os.File
	logger *log.Logger
}

func NewLogger() *ChatLogger {
	f, err := os.OpenFile("chat.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatal(err)
	}

	return &ChatLogger{
		file:   f,
		logger: log.New(f, "", log.LstdFlags),
	}
}

func (l *ChatLogger) Log(v ...interface{}) {
	l.logger.Println(v...)
}

func (l *ChatLogger) Close() {
	l.file.Close()
}
