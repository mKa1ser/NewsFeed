package main

import (
	"html"
	"strings"

	"github.com/microcosm-cc/bluemonday"
)

// sanitize turns a title or description, which is often HTML, into one line of
// plain text. The result is not safe to use as HTML without escaping.
func sanitize(source string) string {
	policy := bluemonday.StrictPolicy()   // removes all tags
	policy.AddSpaceWhenStrippingTag(true) // keeps words from separate paragraphs apart
	text := html.UnescapeString(policy.Sanitize(source))
	return strings.Join(strings.Fields(text), " ")
}
