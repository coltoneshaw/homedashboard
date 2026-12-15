package calendar

import (
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

// dropped are the tags that only say how words look, or hold what is not
// words. Their words are kept and the tags are not.
var dropped = map[string]bool{
	"html": true, "head": true, "body": true, "span": true, "font": true, "b": true, "strong": true, "i": true,
	"em": true, "u": true, "s": true, "strike": true, "small": true, "big": true, "sub": true, "sup": true,
	"code": true, "pre": true, "blockquote": true, "table": true, "tbody": true, "thead": true, "td": true,
	"th": true, "img": true, "hr": true, "center": true, "wbr": true, "meta": true, "title": true,
}

// blankLines is three or more line ends in a row.
var blankLines = regexp.MustCompile(`\n{3,}`)

// plain is what a calendar says about an event as words alone. Google lets
// a description be HTML, and what is kept is never drawn as markup: a break
// or the end of a paragraph becomes a new line, a list item a dash, a link
// its words with where it goes after them, and tags that only say how
// words look are dropped. Anything else in angle brackets is not markup
// this knows, and is kept as it was written: "<https://...>" and
// "<name@host>" are words to the person who typed them.
func plain(words string) string {
	if !strings.ContainsAny(words, "<&") {
		return strings.TrimSpace(words)
	}
	var out strings.Builder
	var href string
	var linked int
	hidden := 0
	z := html.NewTokenizer(strings.NewReader(words))
	for {
		switch kind := z.Next(); kind {
		case html.ErrorToken:
			return strings.TrimSpace(blankLines.ReplaceAllString(out.String(), "\n\n"))
		case html.TextToken:
			if hidden == 0 {
				out.WriteString(z.Token().Data)
			}
		case html.CommentToken, html.DoctypeToken:
			// Neither is words.
		case html.StartTagToken, html.SelfClosingTagToken, html.EndTagToken:
			raw := string(z.Raw())
			token := z.Token()
			opens := kind != html.EndTagToken
			switch token.Data {
			case "script", "style":
				if kind == html.StartTagToken {
					hidden++
				} else if kind == html.EndTagToken && hidden > 0 {
					hidden--
				}
			case "br":
				out.WriteString("\n")
			case "li":
				if opens {
					out.WriteString("\n- ")
				}
			case "p", "div", "ul", "ol", "h1", "h2", "h3", "h4", "h5", "h6", "tr":
				out.WriteString("\n")
			case "a":
				if opens {
					href, linked = "", out.Len()
					for _, attr := range token.Attr {
						if attr.Key == "href" {
							href = attr.Val
						}
					}
				} else if href != "" && !strings.Contains(out.String()[min(linked, out.Len()):], href) {
					out.WriteString(" (" + href + ")")
				}
			default:
				if !dropped[token.Data] && hidden == 0 {
					out.WriteString(raw)
				}
			}
		}
	}
}
