package logging

import (
	"fmt"
	"io"
	"log"
	"os"
	"time"

	"ultra-telegram-bot/internal/config"
)

func Setup() *os.File {
	file, err := os.OpenFile(config.LogFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Printf("Failed to open log file: %v", err)
		return nil
	}

	multiWriter := io.MultiWriter(os.Stdout, file)
	log.SetOutput(multiWriter)
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	return file
}

func SetupLogging() *os.File {
	file := Setup()
	if file == nil {
		log.Println("Failed to setup file logging, using stdout only")
	}
	return file
}

func RotateLogIfNeeded() {
	content, err := os.ReadFile(config.LogFile)
	if err != nil {
		return
	}

	lines := 0
	for _, b := range content {
		if b == '\n' {
			lines++
		}
	}

	if lines > config.MaxLogLines {
		contentStr := string(content)
		allLines := []rune(contentStr)
		newlineCount := 0
		keepFromIndex := 0

		for i, r := range allLines {
			if r == '\n' {
				newlineCount++
				if newlineCount == lines-config.MaxLogLines/2 {
					keepFromIndex = i + 1
					break
				}
			}
		}

		truncatedContent := string(allLines[keepFromIndex:])
		err = os.WriteFile(config.LogFile, []byte(fmt.Sprintf("=== Log rotated at %s ===\n%s", time.Now().Format("2006-01-02 15:04:05"), truncatedContent)), 0666)
		if err != nil {
			log.Printf("Failed to rotate log: %v", err)
		}
	}
}