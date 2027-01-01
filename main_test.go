package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// testTime is the fixed current time used in tests.
func testTime() time.Time {
	return time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
}

func entry(title, link string, at time.Time) string {
	return fmt.Sprintf("<item><title>%s</title><link>%s</link><pubDate>%s</pubDate></item>", title, link, at.Format(time.RFC1123Z))
}

func server(t *testing.T, feeds map[string]string) string {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, ok := feeds[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		fmt.Fprintf(w, `<rss version="2.0"><channel><title>t</title>%s</channel></rss>`, body)
	}))
	t.Cleanup(s.Close)
	return s.URL
}

func writeConfig(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "sources.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadConfigErrors(t *testing.T) {
	cases := map[string]string{
		"empty":         "sources: []",
		"unknown field": "sources: [{name: a, link: 'https://example.com'}]",
		"no name":       "sources: [{url: 'https://example.com'}]",
		"bad url":       "sources: [{name: a, url: example.com}]",
	}
	for name, content := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := loadConfig(writeConfig(t, content)); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestFetchAll(t *testing.T) {
	now := testTime()
	base := server(t, map[string]string{
		"/a": entry("old", "https://example.com/old", now.Add(-15*24*time.Hour)) +
			entry("shared", "https://example.com/shared", now.Add(-48*time.Hour)) +
			entry("oldest", "https://example.com/oldest", now.Add(-72*time.Hour)) +
			entry("script", "javascript:alert(1)", now) +
			entry("far future", "https://example.com/future", now.AddDate(1, 0, 0)),
		"/b": entry("shared again", "https://example.com/shared", now) +
			entry("newest", "https://example.com/new", now.Add(-time.Hour)),
	})
	sources := []Source{{Name: "A", URL: base + "/a"}, {Name: "B", URL: base + "/b"}, {Name: "Gone", URL: base + "/gone"}}

	items, failed := fetchAll(t.Context(), sources, now)

	var titles []string
	for _, item := range items {
		titles = append(titles, item.Title)
	}
	if got, want := strings.Join(titles, ","), "newest,shared,oldest"; got != want {
		t.Errorf("titles = %q, want %q", got, want)
	}
	if len(failed) != 1 || failed[0] != "Gone" {
		t.Errorf("failed = %v", failed)
	}
}

func TestItemLink(t *testing.T) {
	cases := map[string]string{
		" https://example.com/a ": "https://example.com/a",
		"/a":                      "",
		"":                        "",
		"  ":                      "",
		"https:foo":               "",
		"https:///x":              "",
		"javascript:alert(1)":     "",
	}
	for in, want := range cases {
		if got := itemLink(in); got != want {
			t.Errorf("itemLink(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestRun(t *testing.T) {
	now := time.Now()
	base := server(t, map[string]string{"/a": entry("&amp;lt;script&amp;gt;", "https://example.com/1", now)})
	out := t.TempDir()

	if err := run(t.Context(), writeConfig(t, "sources: [{name: A, url: '"+base+"/a'}]"), out); err != nil {
		t.Fatal(err)
	}
	page, err := os.ReadFile(filepath.Join(out, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(page), "<script>") || !strings.Contains(string(page), "&lt;script&gt;") {
		t.Errorf("title not escaped:\n%s", page)
	}

	// When every source fails, the earlier page must stay untouched.
	if err := run(t.Context(), writeConfig(t, "sources: [{name: A, url: '"+base+"/gone'}]"), out); err == nil {
		t.Fatal("expected an error")
	}
	after, _ := os.ReadFile(filepath.Join(out, "index.html"))
	if string(after) != string(page) {
		t.Error("page was overwritten")
	}
}

func TestPageDescriptions(t *testing.T) {
	now := time.Now()
	with := func(title, extra string) string {
		return strings.Replace(entry(title, "https://example.com/"+title, now), "</item>", extra+"</item>", 1)
	}
	base := server(t, map[string]string{"/a": with("html", `<description><![CDATA[<p onclick="x()">Hello <b>there</b></p><script>alert(1)</script><a href="javascript:alert(1)">bad</a>]]></description>`) +
		with("image", `<description><![CDATA[<img src="https://example.com/track.gif">]]></description>`) +
		with("escaped", "<description><![CDATA[&lt;script&gt;alert(2)&lt;/script&gt;]]></description>") +
		with("none", "")})
	out := t.TempDir()
	if err := run(t.Context(), writeConfig(t, "sources: [{name: A, url: '"+base+"/a'}]"), out); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(out, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	page := string(data)
	for _, want := range []string{`<p class="description">Hello there bad</p>`, `<p class="description">&lt;script&gt;alert(2)&lt;/script&gt;</p>`} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks %s:\n%s", want, page)
		}
	}
	for _, bad := range []string{"alert(1)", "onclick", "<img", "<script"} {
		if strings.Contains(page, bad) {
			t.Errorf("page contains %s:\n%s", bad, page)
		}
	}
	if n := strings.Count(page, `<p class="description">`); n != 2 {
		t.Errorf("got %d descriptions, want 2", n)
	}
}
