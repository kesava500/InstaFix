package handlers

import (
	"bufio"
	scraper "instafix/handlers/scraper"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
)

var VideoProxyAddr string

func Videos(w http.ResponseWriter, r *http.Request) {
	postID := chi.URLParam(r, "postID")
	mediaNum, err := strconv.Atoi(chi.URLParam(r, "mediaNum"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	item, err := scraper.GetData(postID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if mediaNum < 1 || mediaNum > len(item.Medias) || !item.Medias[mediaNum-1].PlayableCandidate() {
		http.NotFound(w, r)
		return
	}
	videoURL := item.Medias[max(1, mediaNum)-1].URL

	method := http.MethodGet
	if r.Method == http.MethodHead {
		method = http.MethodHead
	}

	req, err := http.NewRequestWithContext(r.Context(), method, videoURL, nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	req.Header.Set("User-Agent", "Mozilla/5.0")
	if rangeHeader := r.Header.Get("Range"); rangeHeader != "" {
		req.Header.Set("Range", rangeHeader)
	}

	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		http.Error(w, "media unavailable", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	reader := bufio.NewReader(resp.Body)
	if resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusPartialContent {
		mime := strings.ToLower(resp.Header.Get("Content-Type"))
		if strings.HasPrefix(mime, "image/") || strings.HasPrefix(mime, "text/") {
			http.NotFound(w, r)
			return
		}
		// Never consume bytes or assume an MP4 header on a non-zero range.
		if method == http.MethodGet && resp.StatusCode == http.StatusOK {
			header, err := reader.Peek(8)
			if err != nil || string(header[4:8]) != "ftyp" {
				http.NotFound(w, r)
				return
			}
		}
	}

	for _, header := range []string{"Content-Type", "Content-Length", "Accept-Ranges", "Content-Range"} {
		if value := resp.Header.Get(header); value != "" {
			w.Header().Set(header, value)
		}
	}
	if w.Header().Get("Content-Type") == "" {
		w.Header().Set("Content-Type", "video/mp4")
	}
	w.WriteHeader(resp.StatusCode)

	if r.Method != http.MethodHead {
		_, _ = io.Copy(w, reader)
	}
}
