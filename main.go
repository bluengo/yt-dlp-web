package main

import (
	"log"
	//	"os"

	"github.com/bluengo/yt-dlp-web/internal/server"
)

const (
	exampleURL = "https://www.youtube.com/watch?v=2wVTBOTsqmo"
	port       = 8080
)

func main() {
	log.Println("Starting yt-dlp-web...")

	s := server.NewServer(port)
	s.Start()
}
