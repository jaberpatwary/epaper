package domain

import (
	"html"
	"regexp"
	"strings"

	xhtml "golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// Some stories' text on the site holds what is no part of the story: the
// site's code written out as text (an editor's "<a href=…>" pasted into a
// paragraph, "&nbsp;"), the "Read more" card of another story (pages read
// by the first rules: its photo, "Read more" and its linked headline), and
// the opinion pages' call to follow them ("Follow The Daily Star Opinion on
// Facebook …", "To contribute your article …"). The paper prints none of it.

var (
	// A tag written out as text: "<a href="…">", "</a>", "<br/>".
	dsCodeTag = regexp.MustCompile(`(?i)</?(?:a|b|i|u|em|strong|br|p|span|div|font|sup|sub|img|iframe|h[1-6]|li|ul|ol|blockquote|figure|figcaption|table|tbody|thead|tr|td|th|section|article|small|center|hr|script|style)(?:\s[^<>]*)?/?>`)
	// An entity written out as text ("&nbsp;", "&amp;"): escaped twice.
	dsCodeEntity = regexp.MustCompile(`&(?:#\d{1,6}|#[xX][0-9A-Fa-f]{1,6}|[A-Za-z]{2,8});`)
	// The site's calls to follow, add or write to its pages.
	dsPromo = regexp.MustCompile(`(?i)^(follow (the )?daily star\b|(tap|click) here to (add|follow|join|subscribe)\b|to contribute your article or letter to the daily star)`)
	// The head of another story's card in the text.
	dsReadMore = regexp.MustCompile(`(?i)^(read more|also read|read also)$`)
)

// CleanDSBody is a story's text, as cleanBody (gateway) writes it, with what
// is no part of the story taken out; and the length of its text.
func CleanDSBody(body string) (string, int) {
	ctx := &xhtml.Node{Type: xhtml.ElementNode, Data: "body", DataAtom: atom.Body}
	nodes, err := xhtml.ParseFragment(strings.NewReader(body), ctx)
	if err != nil {
		return body, len(PlainText(body))
	}
	var fix func(n *xhtml.Node)
	fix = func(n *xhtml.Node) {
		if n.Type == xhtml.TextNode {
			n.Data = dsCleanText(n.Data)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			fix(c)
		}
	}
	var blocks []*xhtml.Node
	for _, n := range nodes {
		if n.Type == xhtml.ElementNode {
			fix(n)
			blocks = append(blocks, n)
		}
	}
	var keep []*xhtml.Node
	for i := 0; i < len(blocks); i++ {
		n := blocks[i]
		t := OneLine(nodeText(n))
		switch {
		case n.Data != "figure" && t == "":
		case dsPromo.MatchString(t):
		case dsReadMore.MatchString(strings.Trim(t, " :.»›>")):
			// Another story's card: its photo before (no caption of its
			// own), its linked headline after.
			if k := len(keep) - 1; k >= 0 && keep[k].Data == "figure" && findNode(keep[k], "figcaption") == nil {
				keep = keep[:k]
			}
			if i+1 < len(blocks) && dsLinkLine(blocks[i+1]) {
				i++
			}
		default:
			keep = append(keep, n)
		}
	}
	var b strings.Builder
	chars := 0
	for _, n := range keep {
		var one strings.Builder
		if err := xhtml.Render(&one, n); err != nil {
			return body, len(PlainText(body))
		}
		// (An empty element written as the reading writes it, "<br>",
		// "<img …>": PlainText reads "<br>" as a space. A ">" in text or a
		// value is written "&gt;": "/>" ends a tag only.)
		b.WriteString(strings.ReplaceAll(one.String(), "/>", ">"))
		b.WriteString("\n")
		chars += textChars(n)
	}
	return b.String(), chars
}

// textChars is a block's length of text as the reading counts it: a list's
// items each on its own, a photo none.
func textChars(n *xhtml.Node) int {
	switch n.Data {
	case "figure":
		return 0
	case "ul", "ol":
		c := 0
		for li := n.FirstChild; li != nil; li = li.NextSibling {
			if li.Type == xhtml.ElementNode {
				c += len(OneLine(nodeText(li)))
			}
		}
		return c
	}
	return len(OneLine(nodeText(n)))
}

// dsCleanText is a text's words with the site's code written out in them
// taken out: twice-escaped entities read, tags dropped.
func dsCleanText(s string) string {
	if strings.Contains(s, "&") {
		s = dsCodeEntity.ReplaceAllStringFunc(s, html.UnescapeString)
	}
	if strings.Contains(s, "<") {
		s = dsCodeTag.ReplaceAllString(s, "")
	}
	return strings.ReplaceAll(s, " ", " ")
}

// dsLinkLine: a headline or line that is all one link (another story's).
func dsLinkLine(n *xhtml.Node) bool {
	switch n.Data {
	case "h2", "h3", "h4", "p":
	default:
		return false
	}
	a := findNode(n, "a")
	return a != nil && OneLine(nodeText(a)) == OneLine(nodeText(n))
}

// nodeText is the words of a node and all within it.
func nodeText(n *xhtml.Node) string {
	if n.Type == xhtml.TextNode {
		return n.Data
	}
	var b strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		b.WriteString(nodeText(c))
		if c.Type == xhtml.ElementNode && (c.Data == "li" || c.Data == "p" || c.Data == "br") {
			b.WriteString(" ")
		}
	}
	return b.String()
}

// findNode is the first element of a tag within n.
func findNode(n *xhtml.Node, tag string) *xhtml.Node {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == xhtml.ElementNode && c.Data == tag {
			return c
		}
		if f := findNode(c, tag); f != nil {
			return f
		}
	}
	return nil
}
