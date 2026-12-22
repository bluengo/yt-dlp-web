package downloader

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestNewDownloader(t *testing.T) {
	tests := []struct {
		dir     string
		wantErr bool
	}{
		{t.TempDir(), false},
		{filepath.Join(t.TempDir(), "non-existing-dir"), true},
	}

	for _, tt := range tests {
		if _, err := NewDownloader(tt.dir); (err != nil) != tt.wantErr {
			t.Errorf("NewDownloader(%q) error = %v, wantErr %v", tt.dir, err, tt.wantErr)
		}
	}
}

// worker must reject an invalid URL before it tries to run yt-dlp.
func TestWorkerInvalidURL(t *testing.T) {
	err := worker("https://non-youtube-url.com", t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "Invalid URL") {
		t.Errorf("worker() error = %v, want an \"Invalid URL\" error", err)
	}
}
