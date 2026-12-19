package handlers

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestCarouselImagesWithoutTypename(t *testing.T) {
	old := transport
	defer func() { transport = old }()
	transport = fakeTransport(func(r *http.Request) (*http.Response, error) {
		body := "WatchOnInstagram"
		if r.Method == "POST" {
			body = `{"data":{"shortcode_media":{"edge_sidecar_to_children":{"edges":[
				{"node":{"is_video":false,"display_url":"https://example.org/one.jpg"}},
				{"node":{"is_video":true,"display_url":"https://example.org/cover.jpg"}},
				{"node":{"is_video":false,"display_url":"https://example.org/three.jpg"}},
				{"node":{"is_video":false,"video_url":null,"display_url":"https://example.org/four.jpg"}},
				{"node":{"display_url":"https://example.org/unknown.jpg"}},
				{"node":{"is_video":null,"display_url":"https://example.org/null.jpg"}},
				{"node":{"is_video":"false","display_url":"https://example.org/string.jpg"}},
				{"node":{"is_video":false,"__typename":"GraphVideo","display_url":"https://example.org/cover.jpg"}},
				{"node":{"is_video":false,"video_url":"https://example.org/stream.mp4","display_url":"https://example.org/cover.jpg"}},
				{"node":{"is_video":false}}
			]}}}}`
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	item := InstaData{PostID: "DTest"}
	if err := item.ScrapeData(); err != nil {
		t.Fatal(err)
	}
	if len(item.Medias) != 10 {
		t.Fatal("carousel positions changed")
	}
	photos := map[int]string{1: "one.jpg", 3: "three.jpg", 4: "four.jpg"}
	for i, media := range item.Medias {
		name, photo := photos[i+1]
		if strings.Contains(media.TypeName, "Image") != photo || (photo && media.URL != "https://example.org/"+name) {
			t.Errorf("incorrect image classification or URL at slide %d", i+1)
		}
		if media.PlayableCandidate() != (i+1 == 9) {
			t.Errorf("incorrect stream at slide %d", i+1)
		}
	}
}
