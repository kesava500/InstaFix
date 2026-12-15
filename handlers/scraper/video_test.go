package handlers

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

type fakeTransport func(*http.Request) (*http.Response, error)

func (f fakeTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestKeepCarouselPositionsWithoutPromotingThumbnails(t *testing.T) {
	old := transport
	defer func() { transport = old }()
	transport = fakeTransport(func(r *http.Request) (*http.Response, error) {
		body := "WatchOnInstagram"
		if r.Method == "POST" {
			body = `{"data":{"shortcode_media":{"edge_sidecar_to_children":{"edges":[
    {"node":{"__typename":"GraphVideo","display_url":"https://example.org/cover"}},
    {"node":{"__typename":"GraphImage","display_url":"https://example.org/photo"}},
    {"node":{"__typename":"GraphVideo","video_url":"https://example.org/movie.mp4"}}
   ]}}}}`
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	item := InstaData{PostID: "DTest"}
	if err := item.ScrapeData(); err != nil {
		t.Fatal(err)
	}
	if len(item.Medias) != 3 || item.Medias[0].URL != "" || item.Medias[1].URL != "https://example.org/photo" || item.Medias[2].URL != "https://example.org/movie.mp4" {
		t.Fatal("thumbnail promoted or index shifted")
	}
}
func TestVideoElementUsesVideoSource(t *testing.T) {
	raw, err := scrapeFromEmbedHTML([]byte(`<video class="EmbeddedMediaVideo" src="https://example.org/movie.mp4"></video>`))
	if err != nil || !strings.Contains(raw, `"video_url"`) {
		t.Fatal("missing video source")
	}
}
