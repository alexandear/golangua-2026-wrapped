package markdown

import "testing"

func TestToHTML(t *testing.T) {
	tests := map[string]struct {
		src, want string
	}{
		"empty":               {"", ""},
		"headings":            {"# One\n## Two\n\n###### Six\n", "<h1>One</h1>\n<h2>Two</h2>\n<h6>Six</h6>\n"},
		"paragraphs":          {"one  \n\n\ntwo", "<p>one</p>\n<p>two</p>\n"},
		"CRLF":                {"# One\r\n\r\ntwo\r\n", "<h1>One</h1>\n<p>two</p>\n"},
		"strong and emphasis": {"**a** b, _c d_ **e**", "<p><strong>a</strong> b, <em>c d</em> <strong>e</strong></p>\n"},
		"link":                {"[a](https://go.dev/x_y_z)", `<p><a href="https://go.dev/x_y_z">a</a></p>` + "\n"},
		"nested inline": {
			"**[@a_b_c](https://t.me/a_b_c)** [_1 лип_](https://t.me/x/1)",
			`<p><strong><a href="https://t.me/a_b_c">@a_b_c</a></strong> <a href="https://t.me/x/1"><em>1 лип</em></a></p>` + "\n",
		},
		"escaping":       {"a < b & c > d", "<p>a &lt; b &amp; c &gt; d</p>\n"},
		"unordered list": {"- a\n- b\n", "<ul>\n<li>a</li>\n<li>b</li>\n</ul>\n"},
		"ordered list":   {"1. a\n2. b\n", "<ol>\n<li>a</li>\n<li>b</li>\n</ol>\n"},
		"loose list":     {"1. a\n\n2. b\n", "<ol>\n<li>\n<p>a</p>\n</li>\n<li>\n<p>b</p>\n</li>\n</ol>\n"},
		"nested list": {
			"- a\n  - b\n  - c\n- d\n",
			"<ul>\n<li>a\n<ul>\n<li>b</li>\n<li>c</li>\n</ul>\n</li>\n<li>d</li>\n</ul>\n",
		},
		"adjacent lists": {"- a\n\n1. b\n", "<ul>\n<li>a</li>\n</ul>\n<ol>\n<li>b</li>\n</ol>\n"},
		"list between":   {"a\n\n- b\n\nc\n", "<p>a</p>\n<ul>\n<li>b</li>\n</ul>\n<p>c</p>\n"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if got := ToHTML(tt.src); got != tt.want {
				t.Errorf("ToHTML(%q)\n got: %q\nwant: %q", tt.src, got, tt.want)
			}
		})
	}
}
