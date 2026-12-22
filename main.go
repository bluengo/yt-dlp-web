package main

import (
	"flag"
	"log"
	"os"

	"github.com/bluengo/yt-dlp-web/internal/server"
)

var (
	folder string
	port   int
)

func init() {
	defaultFolder := os.Getenv("HOME") + "/Downloads"

	flag.StringVar(&folder, "folder", defaultFolder, "Path to the folder where downloads will be placed")
	flag.IntVar(&port, "port", 8080, "TCP Port to expose the Web service")
	flag.Parse()
}

func main() {
	log.Println("Starting yt-dlp-web...")

	s := server.NewServer(folder, port)
	s.Start()
}
