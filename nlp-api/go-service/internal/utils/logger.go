package utils

import (
	"log"
	"time"
)

func LogInfo(msg string) {
	log.Printf(" [%s] %s\n", time.Now().Format("15:04:05"), msg)
}

func LogError(msg string) {
	log.Printf(" [%s] %s\n", time.Now().Format("15:04:05"), msg)
}
