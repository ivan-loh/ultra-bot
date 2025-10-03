package logging

import (
	"fmt"
	"io"
	"log"
	"os"
	"time"

	"ultra-telegram-bot/internal/config"
)

func SetupLogging() *os.File {
	logFile, err := os.OpenFile(config.LogFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Printf("Failed to open log file: %v", err)
		return nil
	}

	multiWriter := io.MultiWriter(os.Stdout, logFile)
	log.SetOutput(multiWriter)
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	return logFile
}


func RotateLogIfNeeded() {
	logContent, err := os.ReadFile(config.LogFile)
	if err != nil {
		return
	}

	lineCount := 0
	for _, byteValue := range logContent {
		if byteValue == '\n' {
			lineCount++
		}
	}

	if lineCount <= config.MaxLogLines {
		return
	}

	contentAsRunes := []rune(string(logContent))
	newlinesSeen := 0
	keepFromIndex := 0

	linesToRemove := lineCount - config.MaxLogLines/2
	for index, runeValue := range contentAsRunes {
		if runeValue == '\n' {
			newlinesSeen++
			if newlinesSeen == linesToRemove {
				keepFromIndex = index + 1
				break
			}
		}
	}

	truncatedContent := string(contentAsRunes[keepFromIndex:])
	rotationTimestamp := time.Now().Format("2006-01-02 15:04:05")
	rotatedContent := fmt.Sprintf("=== Log rotated at %s ===\n%s", rotationTimestamp, truncatedContent)

	err = os.WriteFile(config.LogFile, []byte(rotatedContent), 0666)
	if err != nil {
		log.Printf("Failed to rotate log: %v", err)
	}
}
