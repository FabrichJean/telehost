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
  body {
    font-family: system-ui, -apple-system, sans-serif;
    max-width: 560px; margin: 4rem auto; padding: 0 1rem;
    background: var(--bg); color: var(--text);
  }
  h1 { font-size: 1.4rem; margin-bottom: 0.25rem; }
  .subtitle { color: var(--muted); font-size: 0.9rem; margin-top: 0; margin-bottom: 1.5rem; }
  .card { background: var(--card); border: 1px solid var(--border); border-radius: 14px; padding: 1.5rem; }
  #drop {
    border: 2px dashed var(--border); border-radius: 12px; padding: 2.5rem 1rem;
    text-align: center; cursor: pointer; transition: border-color .15s, background .15s;
  }
  #drop.drag { border-color: var(--accent); background: var(--ok-bg); }
  #drop p { margin: 0.25rem 0; }
  #drop .icon { font-size: 2rem; margin-bottom: 0.5rem; }
  #drop .browse { color: var(--accent); text-decoration: underline; }
  input[type=file] { display: none; }
  #picked { display: none; margin-top: 1rem; font-size: 0.9rem; color: var(--muted); }
  #picked strong { color: var(--text); }
  button {
    background: var(--accent); color: white; border: none; padding: 0.65rem 1.4rem;
    border-radius: 8px; font-size: 1rem; cursor: pointer; width: 100%; margin-top: 1rem;
  }
  button:hover { background: var(--accent-hover); }
  button:disabled { opacity: 0.6; cursor: not-allowed; }
  .progress-wrap { display: none; margin-top: 1rem; height: 8px; border-radius: 4px; background: var(--border); overflow: hidden; }
  .progress-bar { height: 100%; width: 0%; background: var(--accent); transition: width .1s linear; }
  #result { margin-top: 1.25rem; padding: 1rem; border-radius: 10px; font-size: 0.9rem; word-break: break-all; display: none; }
  #result.ok { display: block; background: var(--ok-bg); border: 1px solid var(--ok-border); }
  #result.err { display: block; background: var(--err-bg); border: 1px solid var(--err-border); }
  #result a { color: var(--accent); font-weight: 600; }
  .link-row { display: flex; gap: 0.5rem; align-items: center; margin-top: 0.5rem; }
  .link-row input { flex: 1; padding: 0.4rem 0.6rem; border-radius: 6px; border: 1px solid var(--border); background: var(--bg); color: var(--text); font-size: 0.85rem; }
  .link-row button { width: auto; margin-top: 0; padding: 0.4rem 0.8rem; font-size: 0.85rem; }
  .hint { color: var(--muted); font-size: 0.8rem; margin-top: 1.5rem; text-align: center; }
</style>
</head>
<body>
  <h1>Telehost</h1>
  <p class="subtitle">Héberge un fichier via Telegram, avec un lien public.</p>

  <div class="card">
    <form id="f">
      <div id="drop">
        <div class="icon">📎</div>
        <p><strong>Glisse un fichier ici</strong></p>
        <p>ou <span class="browse">parcourir</span></p>
        <input type="file" name="file" id="file" required>
      </div>
      <div id="picked"></div>
      <div class="progress-wrap" id="progressWrap"><div class="progress-bar" id="progressBar"></div></div>
      <button type="submit" id="submitBtn">Uploader</button>
    </form>
    <div id="result"></div>
  </div>

  <p class="hint">Le fichier est stocké dans Telegram ; ce serveur génère juste un lien public stable.</p>

  <script>
    const drop = document.getElementById('drop');
    const input = document.getElementById('file');
    const picked = document.getElementById('picked');
    const form = document.getElementById('f');
    const submitBtn = document.getElementById('submitBtn');
    const result = document.getElementById('result');
    const progressWrap = document.getElementById('progressWrap');
    const progressBar = document.getElementById('progressBar');

    function formatSize(bytes) {
      if (bytes < 1024) return bytes + ' o';
      const units = ['Ko', 'Mo', 'Go'];
      let v = bytes, i = -1;
      do { v /= 1024; i++; } while (v >= 1024 && i < units.length - 1);
      return v.toFixed(1) + ' ' + units[i];
    }

    function showPicked() {
      if (!input.files.length) { picked.style.display = 'none'; return; }
      const file = input.files[0];
      picked.innerHTML = '<strong>' + file.name + '</strong> — ' + formatSize(file.size);
      picked.style.display = 'block';
    }

    drop.addEventListener('click', () => input.click());
    input.addEventListener('change', showPicked);

    ;['dragenter', 'dragover'].forEach(evt => drop.addEventListener(evt, (e) => {
      e.preventDefault(); e.stopPropagation(); drop.classList.add('drag');
    }));
    ;['dragleave', 'drop'].forEach(evt => drop.addEventListener(evt, (e) => {
      e.preventDefault(); e.stopPropagation(); drop.classList.remove('drag');
    }));
    drop.addEventListener('drop', (e) => {
      if (e.dataTransfer.files.length) {
        input.files = e.dataTransfer.files;
        showPicked();
      }
    });

    function resetResult() {
      result.className = '';
      result.innerHTML = '';
    }

    function showError(msg) {
      result.className = 'err';
      result.textContent = 'Erreur : ' + msg;
    }

    function showSuccess(url) {
      result.className = 'ok';
      result.innerHTML =
        '✅ Fichier hébergé.' +
        '<div class="link-row">' +
        '<input type="text" readonly value="' + url + '" id="linkInput">' +
        '<button type="button" id="copyBtn">Copier</button>' +
        '</div>' +
        '<div style="margin-top:0.5rem"><a href="' + url + '" target="_blank" rel="noopener">Ouvrir le lien →</a></div>';
      document.getElementById('copyBtn').addEventListener('click', () => {
        const el = document.getElementById('linkInput');
        el.select();
        navigator.clipboard?.writeText(url);
        const btn = document.getElementById('copyBtn');
        btn.textContent = 'Copié !';
        setTimeout(() => { btn.textContent = 'Copier'; }, 1500);
      });
    }

    form.addEventListener('submit', (e) => {
      e.preventDefault();
      if (!input.files.length) return;
      resetResult();

      const xhr = new XMLHttpRequest();
      const fd = new FormData();
      fd.append('file', input.files[0]);

      submitBtn.disabled = true;
      submitBtn.textContent = 'Envoi en cours…';
      progressWrap.style.display = 'block';
      progressBar.style.width = '0%';

      xhr.upload.addEventListener('progress', (e) => {
        if (e.lengthComputable) {
          progressBar.style.width = Math.round((e.loaded / e.total) * 100) + '%';
        }
      });

      xhr.addEventListener('load', () => {
        submitBtn.disabled = false;
        submitBtn.textContent = 'Uploader';
        progressWrap.style.display = 'none';
        let data;
        try { data = JSON.parse(xhr.responseText); } catch { data = {}; }
        if (xhr.status >= 200 && xhr.status < 300 && data.url) {
          showSuccess(data.url);
        } else {
          showError(data.error || ('HTTP ' + xhr.status));
        }
      });

      xhr.addEventListener('error', () => {
        submitBtn.disabled = false;
        submitBtn.textContent = 'Uploader';
        progressWrap.style.display = 'none';
        showError('la requête a échoué');
      });

      xhr.open('POST', '/upload');
      xhr.send(fd);
    });
  </script>
</body>
</html>`

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	io.WriteString(w, indexHTML)
}

func (s *Server) writeJSONError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func (s *Server) handleUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		s.writeJSONError(w, http.StatusMethodNotAllowed, "POST only")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, s.maxUpload+1<<20) // small margin for multipart overhead
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		s.writeJSONError(w, http.StatusBadRequest, "fichier trop volumineux ou requête invalide")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		s.writeJSONError(w, http.StatusBadRequest, "champ 'file' manquant")
		return
	}
	defer file.Close()

	if header.Size > s.maxUpload {
		s.writeJSONError(w, http.StatusRequestEntityTooLarge,
			fmt.Sprintf("fichier trop volumineux (max %d MB)", s.maxUpload/(1<<20)))
		return
	}

	mimeType := header.Header.Get("Content-Type")
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}

	doc, err := s.tg.UploadDocument(header.Filename, mimeType, file)
	if err != nil {
		log.Printf("upload to telegram failed: %v", err)
		s.writeJSONError(w, http.StatusBadGateway, "échec de l'envoi vers Telegram")
		return
	}

	// Pas de base de données : le file_id Telegram (déjà un identifiant
	// unique et non devinable) sert directement de clé dans l'URL publique.
	publicLink := fmt.Sprintf("%s/f/%s/%s", s.publicURL, url.PathEscape(doc.FileID), url.PathEscape(header.Filename))

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"file_id": doc.FileID,
		"url":     publicLink,
	})
}

func (s *Server) handleDownload(w http.ResponseWriter, r *http.Request) {
	// Path is /f/{file_id} or /f/{file_id}/{filename}
	rest := strings.TrimPrefix(r.URL.Path, "/f/")
	rawID := rest
	fileName := ""
	if idx := strings.Index(rest, "/"); idx != -1 {
		rawID = rest[:idx]
		fileName = rest[idx+1:]
	}
	fileID, err := url.PathUnescape(rawID)
	if err != nil || fileID == "" {
		http.NotFound(w, r)
		return
	}
	if fileName != "" {
		if unescaped, err := url.PathUnescape(fileName); err == nil {
			fileName = unescaped
		}
	}

	filePath, err := s.tg.ResolveFilePath(fileID)
	if err != nil {
		log.Printf("resolve file path failed for %s: %v", fileID, err)
		http.Error(w, "fichier indisponible", http.StatusBadGateway)
		return
	}

	body, size, err := s.tg.OpenDownload(filePath)
	if err != nil {
		log.Printf("download failed for %s: %v", fileID, err)
		http.Error(w, "fichier indisponible", http.StatusBadGateway)
		return
	}
	defer body.Close()

	ct := mime.TypeByExtension(filepath.Ext(fileName))
	if ct == "" {
		ct = "application/octet-stream"
	}
	w.Header().Set("Content-Type", ct)
	if fileName != "" {
		w.Header().Set("Content-Disposition", fmt.Sprintf(`inline; filename=%q`, fileName))
	}
	if size > 0 {
		w.Header().Set("Content-Length", fmt.Sprintf("%d", size))
	}

	if _, err := io.Copy(w, body); err != nil {
		log.Printf("streaming to client failed for %s: %v", fileID, err)
	}
}
