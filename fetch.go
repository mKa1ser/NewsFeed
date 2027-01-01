package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/mmcdole/gofeed"
)

const (
	maxAge          = 14 * 24 * time.Hour
	parallelFetches = 8
	fetchTimeout    = 30 * time.Second
	maxFeedBytes    = 10 << 20
	maxClockSkew    = 24 * time.Hour
)

// fetchAll loads every source in parallel. It returns the recent items, newest
// first and without duplicate links, and the names of the sources that failed.
func fetchAll(ctx context.Context, sources []Source, now time.Time) ([]Item, []string) {
	results := make([][]Item, len(sources))
	errs := make([]error, len(sources))

	var wg sync.WaitGroup
	// Limits parallel downloads: each fetch takes a slot and waits if none is free.
	fetchSlots := make(chan struct{}, parallelFetches)
	for i, source := range sources {
		wg.Go(func() {
			fetchSlots <- struct{}{}
			defer func() { <-fetchSlots }()
			results[i], errs[i] = fetch(ctx, source, now)
		})
	}
	wg.Wait()

	var items []Item
	var failed []string
	// Walk in config order, so the first listed source wins a duplicate.
	seen := map[string]bool{}
	for i, source := range sources {
		if errs[i] != nil {
			log.Printf("source %q failed: %v", source.Name, errs[i])
			failed = append(failed, source.Name)
			continue
		}
		for _, item := range results[i] {
			if seen[item.Link] {
				continue
			}
			seen[item.Link] = true
			items = append(items, item)
		}
	}
	slices.SortStableFunc(items, func(a, b Item) int { return b.Published.Compare(a.Published) })
	return items, failed
}

// fetch loads one source and returns its items from the last maxAge.
func fetch(ctx context.Context, source Source, now time.Time) ([]Item, error) {
	ctx, cancel := context.WithTimeout(ctx, fetchTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, source.URL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "feed-reader/1.0")

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %s", res.Status)
	}

	// Stop reading at maxFeedBytes, so a huge or endless response cannot fill the memory.
	feed, err := gofeed.NewParser().Parse(io.LimitReader(res.Body, maxFeedBytes))
	if err != nil {
		return nil, err
	}

	var items []Item
	for _, entry := range feed.Items {
		published := entry.PublishedParsed
		if published == nil {
			published = entry.UpdatedParsed
		}
		link := itemLink(entry.Link)
		// Without a date or a link an entry cannot be placed on the page.
		if published == nil || link == "" {
			continue
		}
		at := published.UTC()
		if at.Before(now.Add(-maxAge)) {
			continue
		}
		// A date far ahead is wrong and would keep the entry on top for good.
		if at.After(now.Add(maxClockSkew)) {
			continue
		}
		if at.After(now) {
			at = now.UTC()
		}
		// Feeds often send HTML, but the page shows plain text.
		title := sanitize(entry.Title)
		if title == "" {
			title = "(untitled)"
		}
		items = append(items, Item{
			Title:       title,
			Link:        link,
			Description: sanitize(entry.Description),
			Source:      source.Name,
			Category:    source.Category,
			Published:   at,
		})
	}
	return items, nil
}

// itemLink returns raw if it is an absolute http(s) link, or "" otherwise.
func itemLink(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return ""
	}
	return u.String()
}
