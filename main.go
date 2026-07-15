package main

import (
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	// Charge .env s'il existe, sans écraser des variables déjà définies
	// dans l'environnement (utile en prod où la config vient d'ailleurs).
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		log.Printf("avertissement: échec du chargement de .env: %v", err)
	}

	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	chatID := os.Getenv("TELEGRAM_CHAT_ID")
	if token == "" || chatID == "" {
		log.Fatal("TELEGRAM_BOT_TOKEN et TELEGRAM_CHAT_ID sont requis (voir README)")
	}
