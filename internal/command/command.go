package command

import (
	"log"
	"os"
	"os/exec"
)

const command = "yt-dlp"

func RunCommand(link string, outputDir string) error {
	log.Println("Running yt-dlp command")
	log.Printf("Downloading %s...\n", link)
	cmd := exec.Command(
		command,
		"--no-playlist",
		"--restrict-filenames",
		"-x",
		"--audio-format", "mp3",
		"-o", outputDir+"/%(title)s.%(ext)s",
		link,
	)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}
