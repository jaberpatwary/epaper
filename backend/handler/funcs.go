package handler

import (
	"fmt"
	"html/template"
	"strings"
	"time"
	"unicode"

	"epaper/backend/domain"
)

// funcs are the helpers the e-paper's templates call.
func funcs() template.FuncMap {
	return template.FuncMap{
		"dict": func(kv ...any) map[string]any {
			m := map[string]any{}
			for i := 0; i+1 < len(kv); i += 2 {
				m[fmt.Sprint(kv[i])] = kv[i+1]
			}
			return m
		},
		"safeHTML":     func(s string) template.HTML { return template.HTML(s) },
		"year":         func() int { return time.Now().In(domain.Dhaka).Year() },
		"upper":        strings.ToUpper,
		"lower":        strings.ToLower,
		"subLabel":     domain.SubLabel,
		"dayLabel":     func(d string) string { t, _ := time.Parse("2006-01-02", d); return t.Format("2 Jan 2006") },
		"paperDate":    func(t time.Time) string { return domain.PaperDate(t.In(domain.Dhaka)) },
		"hijri":        func(t time.Time) string { return domain.HijriDate(t.In(domain.Dhaka)) },
		"volNo":        func(t time.Time) string { return domain.VolNo(t.In(domain.Dhaka)) },
		"jumpHead":     domain.JumpHead,
		"folioName":    domain.FolioName,
		"caption":      domain.Caption,
		"bylineOf":     domain.BylineOf,
		"photoCredit":  domain.PhotoCredit,
		"photoCaption": domain.PhotoCaption,
		"deckOf":       domain.DeckOf,
		"pagesLine":    domain.PagesLine,
		"teasers":      domain.FrontTeasers,
		"bizTeaser":    domain.BizTeaser,

		"storiesAndFillers": storiesAndFillers,
		"storyTemplates":    storyTemplates,
		"external":          func(u string) bool { return strings.HasPrefix(u, "https://") || strings.HasPrefix(u, "http://") },
		"epImg":             domain.EPImg,
		"textOnly":          textOnly,
		"smallPhotos":       smallPhotos,
		"initial":           initial,
	}
}

// initial is the first letter of a name, as the reader's round picture
// shows it ("J" for jaber).
func initial(name string) string {
	for _, r := range name {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return strings.ToUpper(string(r))
		}
	}
	return "?"
}

// storiesAndFillers are a page's stories and the older ones it may print.
func storiesAndFillers(p domain.DrawnPage) []domain.Article {
	return append(append([]domain.Article(nil), p.Stories...), p.Fillers...)
}

// pagedStory is a story with the page it is printed on.
type pagedStory struct {
	Page  int
	Story domain.Article
}

// storyTemplates are an edition's stories each once, with the page each is
// printed on, for the stories in full the page keeps (one per story: its
// search, its page). The Daily Star edition's IN PICTURES page shows the
// photos of stories other pages print: theirs is that other page.
func storyTemplates(pages []domain.DrawnPage) []pagedStory {
	seen := map[string]bool{}
	var out []pagedStory
	for _, photos := range []bool{false, true} {
		for _, p := range pages {
			if (p.Key == domain.DSPhotosKey) != photos {
				continue
			}
			for _, a := range storiesAndFillers(p) {
				if id := a.ID.String(); !seen[id] {
					seen[id] = true
					out = append(out, pagedStory{Page: p.No, Story: a})
				}
			}
		}
	}
	return out
}
