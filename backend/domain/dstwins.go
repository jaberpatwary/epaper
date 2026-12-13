package domain

import (
	"hash/fnv"
	"html"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

// The site puts some stories up twice: one story under two addresses (in two
// sections, the site's number of the story ending both:
// ".../business/news/...-4338676" and ".../top-news-center/news/...-4338676"),
// and at night the print edition's version of a story it ran in the day, under
// its own headline, with much the same text. The paper prints each story once.

var dsNodeRe = regexp.MustCompile(`-(\d{5,})/?$`)

// dsNode is the site's number of a story, the end of its address ("" if none).
func dsNode(url string) string {
	if m := dsNodeRe.FindStringSubmatch(url); m != nil {
		return m[1]
	}
	return ""
}

// twinText is what tells stories apart: the site's number, the text in runs
// of four words, the headline's words.
type twinText struct {
	node  string
	runs  map[uint64]struct{}
	head  map[string]struct{}
	views bool // an editorial or op-ed: one with another only under the same number
}

func dsWords(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
}

func newTwinText(s DSStory) twinText {
	t := twinText{node: dsNode(s.URL), runs: map[uint64]struct{}{}, head: map[string]struct{}{},
		views: s.Desk == DeskEditorial || s.Desk == DeskOpinion}
	w := dsWords(s.Title + " " + s.Lede + " " + html.UnescapeString(TagStrip.ReplaceAllString(s.Body, " ")))
	for i := 0; i+4 <= len(w); i++ {
		h := fnv.New64a()
		for _, x := range w[i : i+4] {
			h.Write([]byte(x))
			h.Write([]byte{' '})
		}
		t.runs[h.Sum64()] = struct{}{}
	}
	for _, x := range dsWords(s.Title) {
		t.head[x] = struct{}{}
	}
	return t
}

// twinIndex finds, for a text, the texts put in it that share its runs.
type twinIndex struct {
	texts []twinText
	runs  map[uint64][]int
	nodes map[string][]int
}

func newTwinIndex() *twinIndex {
	return &twinIndex{runs: map[uint64][]int{}, nodes: map[string][]int{}}
}

func (x *twinIndex) add(t twinText) {
	k := len(x.texts)
	x.texts = append(x.texts, t)
	for r := range t.runs {
		x.runs[r] = append(x.runs[r], k)
	}
	if t.node != "" {
		x.nodes[t.node] = append(x.nodes[t.node], k)
	}
}

// find is the first text put in (the order they came) that same says is
// one story with t; -1 if none.
func (x *twinIndex) find(t twinText, same func(a, b twinText, shared float64) bool) int {
	if l := x.nodes[t.node]; t.node != "" && len(l) > 0 {
		return l[0]
	}
	common := map[int]int{}
	for r := range t.runs {
		for _, k := range x.runs[r] {
			common[k]++
		}
	}
	best := -1
	for k, n := range common {
		o := x.texts[k]
		if best >= 0 && k > best {
			continue
		}
		if shorter := min(len(t.runs), len(o.runs)); shorter > 0 && same(t, o, float64(n)/float64(shorter)) {
			best = k
		}
	}
	return best
}

// headShare is how alike two headlines are: the words they share, of all
// their words.
func headShare(a, b twinText) float64 {
	n := 0
	for w := range a.head {
		if _, ok := b.head[w]; ok {
			n++
		}
	}
	if u := len(a.head) + len(b.head) - n; u > 0 {
		return float64(n) / float64(u)
	}
	return 0
}

// sameStory tells two stories of a day are one: four tenths of the shorter
// one's runs of four words in the other (a story put up again later in the
// day, under a new headline: 12 December 2026's Serbian blasts, 0.47), or
// three tenths of them under much the same headline; a story of a few lines
// needs half and a like headline. (An editorial
// or op-ed is one with another only under the same number.)
func sameStory(a, b twinText, shared float64) bool {
	if a.views || b.views {
		return false
	}
	if min(len(a.runs), len(b.runs)) < 12 {
		return shared >= 0.5 && headShare(a, b) >= 0.5
	}
	return shared >= 0.4 || (shared >= 0.3 && headShare(a, b) >= 0.3)
}

// printedBefore tells a story repeats one the edition before printed: six
// tenths of the shorter one's runs of four words in the other.
func printedBefore(a, b twinText, shared float64) bool {
	return !a.views && !b.views && min(len(a.runs), len(b.runs)) >= 12 && shared >= 0.6
}

// DSTwins leaves out of a day's stories those the paper would print twice.
// Of stories that are one story it keeps the one put up last (the print
// edition's version comes after the day's), and of one story under two
// addresses the one in a section of its desk's own, then the one read last;
// a story the edition before printed (before: the stories it was made from)
// it leaves out too. It returns the stories kept, in their order; for each
// story left out, the one kept in its place ("" for one printed before); and
// the home page's ranks with each story kept given its twins' best.
func DSTwins(stories, before []DSStory, ranks map[string]DSRank) ([]DSStory, map[string]string, map[string]DSRank) {
	order := make([]int, len(stories))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(x, y int) bool {
		a, b := stories[order[x]], stories[order[y]]
		if !a.PublishedAt.Equal(b.PublishedAt) {
			return a.PublishedAt.After(b.PublishedAt)
		}
		_, pa := deskOfPath(a.Path)
		_, pb := deskOfPath(b.Path)
		if pa != pb {
			return pa
		}
		if !a.FetchedAt.Equal(b.FetchedAt) {
			return a.FetchedAt.After(b.FetchedAt)
		}
		return a.Chars > b.Chars
	})
	prev := newTwinIndex()
	for _, s := range before {
		prev.add(newTwinText(s))
	}
	keptIdx := newTwinIndex()
	var keptAt []int // the stories kept, by their place in keptIdx
	twin := map[string]string{}
	for _, i := range order {
		t := newTwinText(stories[i])
		if k := keptIdx.find(t, sameStory); k >= 0 {
			twin[stories[i].ID.String()] = stories[keptAt[k]].ID.String()
			continue
		}
		if prev.find(t, printedBefore) >= 0 {
			twin[stories[i].ID.String()] = ""
			continue
		}
		keptIdx.add(t)
		keptAt = append(keptAt, i)
	}
	out := make(map[string]DSRank, len(ranks))
	for u, r := range ranks {
		out[u] = r
	}
	byID := map[string]DSStory{}
	for _, s := range stories {
		byID[s.ID.String()] = s
	}
	var kept []DSStory
	for _, s := range stories {
		k, left := twin[s.ID.String()]
		if !left {
			kept = append(kept, s)
			continue
		}
		t, ok := ranks[s.URL]
		if k == "" || !ok {
			continue
		}
		into := byID[k].URL
		r, had := out[into]
		if !had {
			t.URL = into
			out[into] = t
			continue
		}
		if t.Best > 0 && (r.Best == 0 || t.Best < r.Best) {
			r.Best = t.Best
		}
		r.Seen += t.Seen
		r.Score = max(r.Score, t.Score)
		r.Pick = r.Pick || t.Pick
		out[into] = r
	}
	return kept, twin, out
}

// DSOlder is the stories of the days before that an edition may print (on
// the page of a desk with nothing new, dated): those of the last few days
// (recent) and each desk's latest however old (latest), each once, the
// latest first; of one story the site put up twice the one put up last, and
// none that a story of the day (day) tells again.
func DSOlder(recent, latest, day []DSStory) []DSStory {
	seen := map[string]bool{}
	var all []DSStory
	for _, s := range append(append([]DSStory{}, recent...), latest...) {
		if id := s.ID.String(); !seen[id] {
			seen[id] = true
			all = append(all, s)
		}
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].PublishedAt.After(all[j].PublishedAt) })
	kept, _, _ := DSTwins(all, day, nil)
	return kept
}

// Through is the picks with each story left out as a twin replaced by the
// one kept in its place (a story printed before taken out).
func (p DSPicks) Through(twins map[string]string) DSPicks {
	m := func(ids []string) []string {
		var out []string
		seen := map[string]bool{}
		for _, id := range ids {
			if k, ok := twins[id]; ok {
				id = k
			}
			if id != "" && !seen[id] {
				seen[id] = true
				out = append(out, id)
			}
		}
		return out
	}
	return DSPicks{Front: m(p.Front), Back: m(p.Back)}
}
