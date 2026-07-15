package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
)

type Server struct {
	tg        *TelegramClient
	publicURL string // e.g. http://localhost:8080, no trailing slash
	maxUpload int64  // bytes
}
