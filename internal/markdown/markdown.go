// Package markdown renders the subset of Markdown that the year-in-review reports use:
// headings, one-line paragraphs, nested lists, links, strong text and emphasis with underscores.
// Everything else, including HTML, is rendered as text.
package markdown

import (
	"html"
	"regexp"
	"strconv"
	"strings"
)

var (
	heading  = regexp.MustCompile(`^(#{1,6}) +(.+)$`)
	listItem = regexp.MustCompile(`^( *)(-|\d+\.) +(.+)$`)

	link   = regexp.MustCompile(`\[([^\]]+)\]\(([^)]+)\)`)
	strong = regexp.MustCompile(`\*\*(.+?)\*\*`)
	// underscores inside words, such as user names, are not emphasis
	emphasis = regexp.MustCompile(`(^|[^\pL\pN_])_([^_]+)_($|[^\pL\pN_])`)
)

type item struct {
	indent     int
	tag        string // ul or ol
	text       string
	afterBlank bool
}

// ToHTML renders src as HTML.
func ToHTML(src string) string {
	var out strings.Builder
	var items []item // of the list being read
	flush := func() {
		writeLists(&out, items)
		items = nil
	}
	blank := false
	for line := range strings.Lines(src) {
		line = strings.TrimRight(line, " \r\n")
		if line == "" {
			blank = true
			continue
		}
		if m := listItem.FindStringSubmatch(line); m != nil {
			tag := "ol"
			if m[2] == "-" {
				tag = "ul"
			}
			items = append(items, item{len(m[1]), tag, inline(m[3]), blank})
		} else if m := heading.FindStringSubmatch(line); m != nil {
			flush()
			tag := "h" + strconv.Itoa(len(m[1]))
			out.WriteString("<" + tag + ">" + inline(m[2]) + "</" + tag + ">\n")
		} else {
			flush()
			out.WriteString("<p>" + inline(line) + "</p>\n")
		}
		blank = false
	}
	flush()
	return out.String()
}

// writeLists renders items, where those with a deeper indent belong to the item before them.
func writeLists(out *strings.Builder, items []item) {
	for len(items) > 0 {
		first := items[0]
		// a list ends where the marker changes on the same level
		end := 1
		loose := false
		for ; end < len(items); end++ {
			if it := items[end]; it.indent <= first.indent {
				if it.tag != first.tag {
					break
				}
				loose = loose || it.afterBlank
			}
		}
		list := items[:end]
		items = items[end:]

		out.WriteString("<" + first.tag + ">\n")
		for len(list) > 0 {
			next := 1
			for next < len(list) && list[next].indent > first.indent {
				next++
			}
			out.WriteString("<li>")
			if loose {
				out.WriteString("\n<p>" + list[0].text + "</p>\n")
			} else {
				out.WriteString(list[0].text)
				if next > 1 {
					out.WriteString("\n")
				}
			}
			writeLists(out, list[1:next])
			out.WriteString("</li>\n")
			list = list[next:]
		}
		out.WriteString("</" + first.tag + ">\n")
	}
}

func inline(text string) string {
	text = html.EscapeString(text)
	text = emphasis.ReplaceAllString(text, "$1<em>$2</em>$3")
	text = strong.ReplaceAllString(text, "<strong>$1</strong>")
	return link.ReplaceAllString(text, `<a href="$2">$1</a>`)
}
