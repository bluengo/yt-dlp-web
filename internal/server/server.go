package server

import (
	"context"
	"embed"
	"io/fs"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/bluengo/yt-dlp-web/internal/downloader"
)

//go:embed assets
var assets embed.FS

type Server struct {
	folder string
	port   int
}

func NewServer(folder string, port int) *Server {
	return &Server{
		folder: folder,
		port:   port,
	}
}

func (s *Server) Start() {
	portStr := ":" + strconv.Itoa(s.port)

	assetsFS, err := fs.Sub(assets, "assets") // remove root folder
	if err != nil {
		log.Fatal(err)
	}

	fileServer := http.FileServer(http.FS(assetsFS))
	http.Handle("/", fileServer)
	http.HandleFunc("/download", s.downloadHandler)

	log.Printf("Starting server on %s...\n", portStr)

	err = http.ListenAndServe(portStr, nil)
	if err != nil {
		log.Fatal(err)
	}
}

func (s *Server) downloadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	urls := splitLines(r.FormValue("youtube-urls"))

	callDownloader(urls, s.folder)
	log.Printf("Finished downloading %v\n", urls)

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// splitLines returns the non-empty lines of text, without surrounding spaces
func splitLines(text string) []string {
	var lines []string

	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)

		if line != "" {
			lines = append(lines, line)
		}
	}

	return lines
}

// TODO: Remove coupling between server and downloader (func `callDownloader`)
// Use channels or a queue to communicate between them
func callDownloader(urls []string, folder string) {
	downloader, err := downloader.NewDownloader(folder)
	if err != nil {
		log.Printf("Error creating downloader: %v\n", err)
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Download the Links
	downloader.Download(ctx, urls)
}
