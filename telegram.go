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

type tgResponse[T any] struct {
	OK          bool   `json:"ok"`
	Description string `json:"description"`
	Result      T      `json:"result"`
}

type tgDocument struct {
	FileID   string `json:"file_id"`
	FileName string `json:"file_name"`
	MimeType string `json:"mime_type"`
	FileSize int64  `json:"file_size"`
}

type tgMessage struct {
	Document *tgDocument `json:"document"`
}

type tgFile struct {
	FileID   string `json:"file_id"`
	FilePath string `json:"file_path"`
	FileSize int64  `json:"file_size"`
}

// UploadDocument sends a file to the configured storage chat and returns
// the Telegram file_id that can later be used to fetch it back.
func (c *TelegramClient) UploadDocument(fileName, mimeType string, r io.Reader) (*tgDocument, error) {
	pr, pw := io.Pipe()
	mw := multipart.NewWriter(pw)

	go func() {
		var err error
		defer func() {
			if err != nil {
				pw.CloseWithError(err)
			} else {
				pw.Close()
			}
		}()

		if err = mw.WriteField("chat_id", c.chatID); err != nil {
			return
		}

		part, err := mw.CreatePart(map[string][]string{
			"Content-Disposition": {fmt.Sprintf(`form-data; name="document"; filename=%q`, fileName)},
			"Content-Type":        {mimeType},
		})
		if err != nil {
			return
		}
		if _, err = io.Copy(part, r); err != nil {
			return
		}
		err = mw.Close()
	}()

	req, err := http.NewRequest(http.MethodPost, c.apiURL("sendDocument"), pr)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var out tgResponse[tgMessage]
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	if !out.OK || out.Result.Document == nil {
		return nil, fmt.Errorf("telegram sendDocument failed: %s", out.Description)
	}
	return out.Result.Document, nil
}

// ResolveFilePath asks Telegram for the current download path of a
// previously stored file_id. The path is short-lived, so callers should
// fetch it fresh for every download rather than caching it.
func (c *TelegramClient) ResolveFilePath(fileID string) (string, error) {
	resp, err := c.http.Get(c.apiURL("getFile") + "?file_id=" + fileID)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var out tgResponse[tgFile]
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", err
	}
	if !out.OK {
		return "", fmt.Errorf("telegram getFile failed: %s", out.Description)
	}
	return out.Result.FilePath, nil
}

// OpenDownload streams the raw file bytes for a given Telegram file path.
// Callers must close the returned ReadCloser.
func (c *TelegramClient) OpenDownload(filePath string) (io.ReadCloser, int64, error) {
	resp, err := c.http.Get(c.fileURL(filePath))
	if err != nil {
		return nil, 0, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, 0, fmt.Errorf("telegram file download failed: HTTP %d", resp.StatusCode)
	}
	return resp.Body, resp.ContentLength, nil
}
