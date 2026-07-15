package main

import (
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
)

// TelegramClient talks to the Telegram Bot API to store files in a chat
// (used as free, generous storage) and to fetch them back on demand.
type TelegramClient struct {
	token  string
	chatID string
	http   *http.Client
}

func NewTelegramClient(token, chatID string) *TelegramClient {
	return &TelegramClient{
		token:  token,
		chatID: chatID,
		http:   &http.Client{},
	}
}

func (c *TelegramClient) apiURL(method string) string {
	return fmt.Sprintf("https://api.telegram.org/bot%s/%s", c.token, method)
}

func (c *TelegramClient) fileURL(filePath string) string {
	return fmt.Sprintf("https://api.telegram.org/file/bot%s/%s", c.token, filePath)
}
