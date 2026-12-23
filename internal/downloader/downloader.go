package downloader

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/bluengo/yt-dlp-web/internal/command"
	"github.com/bluengo/yt-dlp-web/internal/url"
	//"golang.org/x/sync/errgroup"
)

const numWorkers = 3

type Downloader struct {
	folder     string
	maxWorkers int
	semaphore  chan struct{}
}

func NewDownloader(outputDir string) (*Downloader, error) {
	if _, err := os.Stat(outputDir); err != nil {
		return nil, err
	}

	return &Downloader{
		folder:     outputDir,
		maxWorkers: numWorkers,
		semaphore:  make(chan struct{}, numWorkers),
	}, nil
}

func (d *Downloader) Download(ctx context.Context, links []string) {
	// errgrp, ctx := errgroup.WithContext(ctx)

	// for _, link := range links {
	// 	errgrp.Go(func() error {
	// 		select {
	// 		case d.semaphore <- struct{}{}:
	// 			defer func() {
	// 				<-d.semaphore
	// 			}()
	// 		case <-ctx.Done():
	// 			return ctx.Err()
	// 		}

	// 		return worker(link, d.folder)
	// 	})
	// }
	for _, link := range links {
		worker(link, d.folder)
	}
}

func worker(link, folder string) error {
	if !url.ValidateURL(link) {
		return fmt.Errorf("Invalid URL: %s", link)
	}
	log.Printf("Downloading %s to %s... ▰▰▰▱\n", link, folder)

	// Run downloader command
	err := command.RunCommand(link, folder)
	if err != nil {
		return fmt.Errorf("Error downloading %s: %w", link, err)
	}

	return nil
}
