package main

import "testing"

func TestSanitize(t *testing.T) {
	cases := map[string]struct{ in, want string }{
		"empty":       {"", ""},
		"plain text":  {"a  b\n c 1 < 2", "a b c 1 < 2"},
		"paragraphs":  {"<p>One.</p><p>Two <b>bold</b> words</p>", "One. Two bold words"},
		"line break":  {"a<br>b", "a b"},
		"entities":    {"Q&amp;A isn&#8217;t &lt;b&gt;", "Q&A isn’t <b>"},
		"script":      {"a<script>x</script><style>y</style>", "a"},
		"only markup": {"<img src='x'>", ""},
		"broken tags": {"</div></ul>a <b>b", "a b"},
		"link":        {`<a href="https://example.com">a</a> b`, "a b"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if got := sanitize(c.in); got != c.want {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}
