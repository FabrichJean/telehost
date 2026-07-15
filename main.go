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

	port := getenv("PORT", "8080")
	publicURL := strings.TrimRight(getenv("PUBLIC_BASE_URL", "http://localhost:"+port), "/")

	maxUploadMB, err := strconv.ParseInt(getenv("MAX_UPLOAD_MB", "20"), 10, 64)
	if err != nil || maxUploadMB <= 0 {
		log.Fatalf("MAX_UPLOAD_MB invalide: %v", err)
	}

	srv := &Server{
		tg:        NewTelegramClient(token, chatID),
		publicURL: publicURL,
		maxUpload: maxUploadMB << 20,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", srv.handleIndex)
	mux.HandleFunc("/upload", srv.handleUpload)
	mux.HandleFunc("/f/", srv.handleDownload)

	log.Printf("telehost écoute sur :%s (lien public: %s)", port, publicURL)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatal(err)
	}
}
