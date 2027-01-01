package main

import (
	_ "embed"
	"html/template"
	"io"
	"time"
)

//go:embed template.html
var pageHTML string

// Day groups the items published on one date (UTC).
type Day struct {
	Date  time.Time
	Items []Item
}

type page struct {
	Updated time.Time
	Days    []Day
	Failed  []string
}

// groupByDay expects items sorted newest first.
func groupByDay(items []Item) []Day {
	var days []Day
	for _, item := range items {
		date := item.Published.UTC().Truncate(24 * time.Hour)
		if len(days) == 0 || !days[len(days)-1].Date.Equal(date) {
			days = append(days, Day{Date: date})
		}
		days[len(days)-1].Items = append(days[len(days)-1].Items, item)
	}
	return days
}

func render(w io.Writer, items []Item, failed []string, now time.Time) error {
	pageTemplate, err := template.New("page").Parse(pageHTML)
	if err != nil {
		return err
	}
	return pageTemplate.Execute(w, page{Updated: now.UTC(), Days: groupByDay(items), Failed: failed})
}
