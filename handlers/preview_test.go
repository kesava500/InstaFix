package handlers

import (
	"github.com/go-chi/chi/v5"
	"github.com/kelindar/binary"
	bolt "go.etcd.io/bbolt"
	scraper "instafix/handlers/scraper"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestPreview(t *testing.T) {
	db, err := bolt.Open(filepath.Join(t.TempDir(), "test.db"), 0600, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	old := scraper.DB
	scraper.DB = db
	defer func() { scraper.DB = old }()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "video/mp4")
		if r.URL.Path == "/bad" {
			w.Write([]byte("\xff\xd8\xffnot-a-movie"))
			return
		}
		w.Write([]byte("0000ftypmp42mp4"))
	}))
	defer server.Close()
	record := scraper.InstaData{PostID: "DTest", Username: "fixture", Medias: []scraper.Media{
		{TypeName: "GraphVideo", URL: server.URL + "/cover.JPG?x=3"},
		{TypeName: "GraphImage", URL: server.URL + "/picture"},
		{TypeName: "GraphVideo", URL: server.URL + "/bad"},
		{TypeName: "GraphVideo", URL: server.URL + "/ok"},
		{TypeName: "GraphVideo"},
	}}
	buf, err := binary.Marshal(&record)
	if err != nil {
		t.Fatal(err)
	}
	if err = db.Update(func(tx *bolt.Tx) error {
		b, e := tx.CreateBucket([]byte("data"))
		if e != nil {
			return e
		}
		return b.Put([]byte(record.PostID), buf)
	}); err != nil {
		t.Fatal(err)
	}
	router := chi.NewRouter()
	router.Get("/p/{postID}", Embed)
	router.Get("/{username}/p/{postID}", Embed)
	oldTransport := http.DefaultTransport
	defer func() { http.DefaultTransport = oldTransport }()
	http.DefaultTransport = shareFixture{oldTransport}
	router.Get("/videos/{postID}/{mediaNum}", Videos)
	for _, tc := range []struct {
		path   string
		status int
		want   string
	}{
		{"/share/p/DTest?img_index=2", 200, "/images/DTest/2"},
		{"/p/DTest?img_index=1", 404, ""}, {"/p/DTest?img_index=2", 200, "/images/DTest/2"},
		{"/p/DTest?img_index=4", 200, "/videos/DTest/4"}, {"/p/DTest?img_index=5", 404, ""},
		{"/videos/DTest/3", 404, ""}, {"/videos/DTest/4", 200, "ftyp"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			r := httptest.NewRequest("GET", tc.path, nil)
			r.Header.Set("User-Agent", "python-httpx")
			router.ServeHTTP(w, r)
			if !strings.HasPrefix(tc.path, "/videos/") {
				count := w.Header().Get("X-InstaFix-Media-Count")
				if (tc.status == 200 && count != "5") || (tc.status != 200 && count != "") {
					t.Errorf("wrong carousel size header: %q", count)
				}
			}
			if w.Code != tc.status || !strings.Contains(w.Body.String(), tc.want) {
				t.Fatalf("wrong preview status or media: %d", w.Code)
			}
		})
	}
}

type shareFixture struct{ http.RoundTripper }

func (s shareFixture) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.URL.Host != "www.instagram.com" {
		return s.RoundTripper.RoundTrip(r)
	}
	location := "/accounts/login/"
	if r.URL.Path == "/share/p/DTest/" {
		location = "/p/DTest/"
	}
	return &http.Response{StatusCode: 302, Header: http.Header{"Location": {location}}, Body: io.NopCloser(strings.NewReader(""))}, nil
}
