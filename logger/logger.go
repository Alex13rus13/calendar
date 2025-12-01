package logger

import (
	"fmt"
	"log"
	"os"
)

var (
	File        *os.File
	infoLogger  *log.Logger
	errorLogger *log.Logger
)

func InitLogger(filename string) error {
	File, err := os.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return fmt.Errorf("log file error: %w", err)
	}
	infoLogger = log.New(File, "INFO: ", log.Ldate|log.Ltime|log.Lshortfile)
	errorLogger = log.New(File, "ERROR: ", log.Ldate|log.Ltime|log.Lshortfile)

	return nil
}

func Info(message string) {
	err := infoLogger.Output(2, message)
	if err != nil {
		log.Println("ERROR:", "output error in the log file:", err)
	}
}

func Error(message string) {
	err := errorLogger.Output(2, message)
	if err != nil {
		log.Println("ERROR:", "output error in the log file:", err)
	}
}
