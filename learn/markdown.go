package learn

import (
	"html"
	"strings"

	"github.com/rohanthewiz/element"
)

// The Markdown lessons are written in, rendered to HTML on the server with
// element, as the rest of dbc web's HTML is. It is a deliberately small
// subset — what a lesson needs, and nothing a lesson author would have to
// look up:
//
//	block                         renders as
//	────────────────────────────  ─────────────────────────────────────────
//	## Heading / ### Sub          <h3> / <h4> (the pane's own title is the h2)
//	a paragraph, over lines       <p>, its lines joined
//	- item / * item               <ul><li>   (a line indented 2+ continues it)
//	1. item                       <ol><li>
//	> quoted (Markdown inside)    <blockquote>: a tip or a dialect note
//	| a | b | + |---|---|         <table> with a header row
//	```sql … ```                  <pre class="lcode" data-lang="sql"><code>
//
//	inline: `code`  **bold**  *em*  [text](https://…)
//
// Every piece of text and every attribute value is escaped here (esc):
// element writes what it is given as is. So a lesson can show "<" and "&"
// as typed, and no lesson can inject markup. A link must be http(s);
// anything else renders as its text.
//
// Code blocks carry their language for the page: learn.js colours them
// (dbc.hl) and gives a ```sql block ▶ Try and ⤓ Insert. Only ```sql is
// runnable; a block for another dialect (```pgsql, ```mysql) is shown, not
// offered, and the course tests run every ```sql block on the shop.

// RenderMarkdown renders md to HTML.
func RenderMarkdown(md string) string {
	b := element.AcquireBuilder()
	defer element.ReleaseBuilder(b)
	renderBlocks(b, strings.Split(strings.ReplaceAll(md, "\r\n", "\n"), "\n"))
	return b.String()
}

// CodeBlocks returns the code of every fenced block of language lang in
// md, in order (the tests run each ```sql one). A block inside a > quote
// counts too: the renderer draws it, ▶ Try and all, so it must run like any
// other. Quote marks are stripped from every line first, which is all a
// quote changes about a fence inside it.
func CodeBlocks(md, lang string) []string {
	var out []string
	lines := strings.Split(strings.ReplaceAll(md, "\r\n", "\n"), "\n")
	for i, l := range lines {
		for t := strings.TrimLeft(l, " "); strings.HasPrefix(t, ">"); t = strings.TrimLeft(l, " ") {
			l = strings.TrimPrefix(strings.TrimPrefix(t, ">"), " ")
		}
		lines[i] = l
	}
	for i := 0; i < len(lines); i++ {
		l := strings.TrimSpace(lines[i])
		if !strings.HasPrefix(l, "```") {
			continue
		}
		code, next := fencedBody(lines, i)
		if fenceLang(l) == lang {
			out = append(out, code)
		}
		i = next - 1
	}
	return out
}

// fenceLang is a fence line's language: "```sql" → "sql".
func fenceLang(fenceLine string) string {
	f := strings.Fields(strings.TrimPrefix(strings.TrimSpace(fenceLine), "```"))
	if len(f) == 0 {
		return ""
	}
	return strings.ToLower(f[0])
}

// fencedBody reads the fenced block opening at lines[i]: its code, and the
// index of the line after its closing fence (or len(lines) if unclosed).
// The code's lines keep their indentation relative to the fence's.
func fencedBody(lines []string, i int) (string, int) {
	indent := len(lines[i]) - len(strings.TrimLeft(lines[i], " "))
	var code []string
	j := i + 1
	for ; j < len(lines); j++ {
		if strings.HasPrefix(strings.TrimSpace(lines[j]), "```") {
			j++
			break
		}
		l := lines[j]
		// strip the fence's indentation (a block inside a list item)
		for k := 0; k < indent && strings.HasPrefix(l, " "); k++ {
			l = l[1:]
		}
		code = append(code, l)
	}
	return strings.Join(code, "\n"), j
}

// renderBlocks renders lines as blocks. It is called again on a quote's
// inner lines.
func renderBlocks(b *element.Builder, lines []string) {
	for i := 0; i < len(lines); {
		line := lines[i]
		t := strings.TrimSpace(line)
		switch {
		case t == "":
			i++

		case strings.HasPrefix(t, "```"):
			code, next := fencedBody(lines, i)
			b.PreClass("lcode", "data-lang", esc(fenceLang(t))).R(b.Code().T(esc(code)))
			i = next

		case strings.HasPrefix(t, "### "):
			b.H4().R(inline(b, strings.TrimPrefix(t, "### ")))
			i++
		case strings.HasPrefix(t, "## "), strings.HasPrefix(t, "# "):
			b.H3().R(inline(b, strings.TrimLeft(t, "# ")))
			i++

		case strings.HasPrefix(t, ">"):
			var inner []string
			for ; i < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i]), ">"); i++ {
				q := strings.TrimPrefix(strings.TrimSpace(lines[i]), ">")
				inner = append(inner, strings.TrimPrefix(q, " "))
			}
			b.BlockQuote().R(b.Wrap(func() { renderBlocks(b, inner) }))

		case isTableStart(lines, i):
			i = renderTable(b, lines, i)

		case bulletItem(t) != "" || orderedItem(t) != "":
			i = renderList(b, lines, i)

		default:
			// a paragraph: this line and the following ones up to a blank
			// line or the start of another block
			para := []string{t}
			for i++; i < len(lines); i++ {
				n := strings.TrimSpace(lines[i])
				if n == "" || startsBlock(n) || isTableStart(lines, i) {
					break
				}
				para = append(para, n)
			}
			b.P().R(inline(b, strings.Join(para, " ")))
		}
	}
}

// startsBlock is whether a trimmed line begins a block other than a
// paragraph, which ends the paragraph before it.
func startsBlock(t string) bool {
	return strings.HasPrefix(t, "```") || strings.HasPrefix(t, "#") || strings.HasPrefix(t, ">") ||
		bulletItem(t) != "" || orderedItem(t) != ""
}

// bulletItem is the text of a "- item" or "* item" line, or "".
func bulletItem(t string) string {
	if len(t) > 2 && (t[0] == '-' || t[0] == '*') && t[1] == ' ' {
		return strings.TrimSpace(t[2:])
	}
	return ""
}

// orderedItem is the text of a "1. item" line, or "".
func orderedItem(t string) string {
	n := 0
	for n < len(t) && t[n] >= '0' && t[n] <= '9' {
		n++
	}
	if n > 0 && n+1 < len(t) && t[n] == '.' && t[n+1] == ' ' {
		return strings.TrimSpace(t[n+2:])
	}
	return ""
}

// renderList renders the list starting at lines[i] and returns the index
// after it. Its kind (ul, ol) is its first item's. An item's text runs on
// over lines indented by two or more spaces; a ``` block indented like that
// belongs to the item too.
func renderList(b *element.Builder, lines []string, i int) int {
	ordered := orderedItem(strings.TrimSpace(lines[i])) != ""
	itemOf := bulletItem
	if ordered {
		itemOf = orderedItem
	}
	type item struct {
		text string
		code []struct{ lang, code string }
	}
	var items []item
	for i < len(lines) {
		t := strings.TrimSpace(lines[i])
		if txt := itemOf(t); txt != "" {
			items = append(items, item{text: txt})
			i++
			continue
		}
		indented := strings.HasPrefix(lines[i], "  ")
		if len(items) == 0 || t == "" || !indented {
			// a blank line ends the list unless an indented line follows,
			// continuing the last item
			if t == "" && i+1 < len(lines) && strings.HasPrefix(lines[i+1], "  ") && strings.TrimSpace(lines[i+1]) != "" && len(items) > 0 {
				i++
				continue
			}
			break
		}
		last := &items[len(items)-1]
		if strings.HasPrefix(t, "```") {
			code, next := fencedBody(lines, i)
			last.code = append(last.code, struct{ lang, code string }{fenceLang(t), code})
			i = next
			continue
		}
		last.text += " " + t
		i++
	}
	list := b.Ul
	if ordered {
		list = b.Ol
	}
	list().R(b.Wrap(func() {
		for _, it := range items {
			b.Li().R(
				inline(b, it.text),
				b.Wrap(func() {
					for _, c := range it.code {
						b.PreClass("lcode", "data-lang", esc(c.lang)).R(b.Code().T(esc(c.code)))
					}
				}),
			)
		}
	}))
	return i
}

// isTableStart is whether lines[i] is a table's header row: a "|" line with
// a separator row ("|---|:--:|") under it.
func isTableStart(lines []string, i int) bool {
	if i+1 >= len(lines) {
		return false
	}
	h, sep := strings.TrimSpace(lines[i]), strings.TrimSpace(lines[i+1])
	if !strings.HasPrefix(h, "|") || !strings.HasPrefix(sep, "|") {
		return false
	}
	for _, c := range sep {
		if !strings.ContainsRune("|-: ", c) {
			return false
		}
	}
	return strings.Contains(sep, "-")
}

// renderTable renders the table starting at lines[i] and returns the index
// after it.
func renderTable(b *element.Builder, lines []string, i int) int {
	head := tableCells(lines[i])
	i += 2 // the header and the separator
	var body [][]string
	for ; i < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i]), "|"); i++ {
		body = append(body, tableCells(lines[i]))
	}
	b.TableClass("ltable").R(
		b.THead().R(b.Tr().R(b.Wrap(func() {
			for _, c := range head {
				b.Th().R(inline(b, c))
			}
		}))),
		b.TBody().R(b.Wrap(func() {
			for _, row := range body {
				b.Tr().R(b.Wrap(func() {
					for _, c := range row {
						b.Td().R(inline(b, c))
					}
				}))
			}
		})),
	)
	return i
}

// tableCells splits a "| a | b |" row into its trimmed cells. A "|" inside
// `code` is part of the code (`a || b`), not a cell break.
func tableCells(line string) []string {
	t := strings.TrimSpace(line)
	t = strings.TrimPrefix(t, "|")
	t = strings.TrimSuffix(t, "|")
	var cells []string
	var cur strings.Builder
	inCode := false
	for i := 0; i < len(t); i++ {
		switch {
		case t[i] == '`':
			inCode = !inCode
			cur.WriteByte(t[i])
		case t[i] == '\\' && i+1 < len(t) && t[i+1] == '|':
			cur.WriteByte('|') // \| is a literal bar
			i++
		case t[i] == '|' && !inCode:
			cells = append(cells, strings.TrimSpace(cur.String()))
			cur.Reset()
		default:
			cur.WriteByte(t[i])
		}
	}
	return append(cells, strings.TrimSpace(cur.String()))
}

// inline renders a line's inline Markdown into b. It returns nil so it can
// sit among an element's children (element writes as it goes; the value
// is only a placeholder).
//
// One pass, left to right. At each mark it looks for the closing mark; a
// mark with no close is plain text, so a lone "*" in "SELECT *" stays as
// typed.
//
//	`…`        code: its content is literal (no marks inside)
//	**…**      bold, with inline marks inside
//	*…*        emphasis, likewise; "* " (a star then a space) is never one
//	[t](url)   a link, http(s) only; t gets inline marks
func inline(b *element.Builder, s string) any {
	var text strings.Builder
	flush := func() {
		if text.Len() > 0 {
			b.T(esc(text.String()))
			text.Reset()
		}
	}
	for i := 0; i < len(s); {
		c := s[i]
		switch {
		case c == '`':
			if j := strings.IndexByte(s[i+1:], '`'); j >= 0 {
				flush()
				b.Code().T(esc(s[i+1 : i+1+j]))
				i += j + 2
				continue
			}
		case c == '*' && strings.HasPrefix(s[i:], "**"):
			if j := strings.Index(s[i+2:], "**"); j > 0 {
				flush()
				inner := s[i+2 : i+2+j]
				b.Strong().R(inline(b, inner))
				i += j + 4
				continue
			}
		case c == '*' && i+1 < len(s) && s[i+1] != ' ' && s[i+1] != '*':
			if j := strings.IndexByte(s[i+1:], '*'); j > 0 && s[i+j] != ' ' {
				flush()
				b.Em().R(inline(b, s[i+1:i+1+j]))
				i += j + 2
				continue
			}
		case c == '[':
			if label, url, n, ok := link(s[i:]); ok {
				flush()
				b.A("href", esc(url), "target", "_blank", "rel", "noopener noreferrer").R(inline(b, label))
				i += n
				continue
			}
		}
		text.WriteByte(c)
		i++
	}
	flush()
	return nil
}

// link parses "[label](url)" at the start of s: the label, the url, and
// the bytes it spans. Only an http(s) url is a link.
func link(s string) (label, url string, n int, ok bool) {
	end := strings.IndexByte(s, ']')
	if end < 1 || end+1 >= len(s) || s[end+1] != '(' {
		return "", "", 0, false
	}
	close := strings.IndexByte(s[end+2:], ')')
	if close < 0 {
		return "", "", 0, false
	}
	url = s[end+2 : end+2+close]
	if !strings.HasPrefix(url, "https://") && !strings.HasPrefix(url, "http://") {
		return "", "", 0, false
	}
	return s[1:end], url, end + 3 + close, true
}

// esc escapes s for HTML text and for a double-quoted attribute value.
func esc(s string) string { return html.EscapeString(s) }
