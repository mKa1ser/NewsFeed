// Command newsfeed collects RSS and Atom feeds and renders them into a single
// web page.
package main

import (
	"bytes"
	"context"
	"errors"
	"log"
	"os"
	"path/filepath"
	"time"
)

func main() {
	if err := run(context.Background(), "sources.yaml", "public"); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, configPath, out string) error {
	config, err := loadConfig(configPath)
	if err != nil {
		return err
	}

	now := time.Now()
	items, failed := fetchAll(ctx, config.Sources, now)
	// Keep the previous page rather than publishing an empty one.
	if len(failed) == len(config.Sources) {
		return errors.New("all sources failed, page not written")
	}

	var page bytes.Buffer
	if err := render(&page, items, failed, now); err != nil {
		return err
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	path := filepath.Join(out, "index.html")
	if err := os.WriteFile(path, page.Bytes(), 0o644); err != nil {
		return err
	}
	log.Printf("wrote %s: %d items, %d of %d sources failed", path, len(items), len(failed), len(config.Sources))
	return nil
}
