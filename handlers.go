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

const indexHTML = `<!doctype html>
<html lang="fr">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Telehost</title>
<style>
  :root {
    color-scheme: light dark;
    --bg: #f5f7fa; --card: #ffffff; --text: #1c1e21; --muted: #6b7280;
    --border: #d9dee3; --accent: #229ed9; --accent-hover: #1b87bd;
    --ok-bg: #eef9f1; --ok-border: #bfe6c9; --err-bg: #fdecec; --err-border: #f3b9b9;
  }
  @media (prefers-color-scheme: dark) {
    :root {
      --bg: #0f1115; --card: #181b21; --text: #e7e9ec; --muted: #9aa2af;
      --border: #2b2f38; --accent: #34a9e6; --accent-hover: #4ab5ee;
      --ok-bg: #10241a; --ok-border: #1e4430; --err-bg: #2a1414; --err-border: #4a1f1f;
    }
  }
  * { box-sizing: border-box; }
