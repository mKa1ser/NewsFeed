package main

import "time"

// Item is one entry shown on the page.
type Item struct {
	Title       string
	Link        string
	Description string // plain text, may be empty
	Source      string
	Category    string
	Published   time.Time
}
