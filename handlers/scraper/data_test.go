package handlers

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadInstagramCookieHeader(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cookies.txt")
	contents := "# Netscape HTTP Cookie File\n" +
		"#HttpOnly_.instagram.com\tTRUE\t/\tTRUE\t0\tsessionid\tsecret-session\n" +
		".instagram.com\tTRUE\t/\tTRUE\t0\tcsrftoken\tcsrf-token\n" +
		".example.com\tTRUE\t/\tTRUE\t0\tignored\tvalue\n"
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}

	got := loadInstagramCookieHeader(path)
	want := "sessionid=secret-session; csrftoken=csrf-token"
	if got != want {
		t.Fatalf("loadInstagramCookieHeader() = %q, want %q", got, want)
	}
}
