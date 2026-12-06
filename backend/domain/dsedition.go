package domain

import (
	"math"
	"regexp"
	"sort"
	"strings"
	"time"
)

// dsEditionLayout is the version of these rules: an edition made by older
// ones is laid out again (the day's at once, those of the days before one a
// minute: usecase relayOld).
const DSEditionLayout = 25

// dsEditionsTable keeps the Daily Star editions, apart from the editions of
// the copy's own (or the hosted site's) e-paper.
const DSEditionsTable = "ds_editions"

// The plans each desk's pages are set by: the titles of the Star's pages
// that print its stories, best first.
var dsDeskTitles = map[string][]string{
	DeskNational:  {"NEWS"},
	DeskCity:      {"CITY"},
	DeskDistrict:  {"NEWS"},
	DeskWorld:     {"INTERNATIONAL"},
	DeskEditorial: {"EDITORIAL"},
	DeskOpinion:   {"OPINION"},
	DeskArts:      {"ART&ENT", "SHOWBIZ"},
	DeskSports:    {"SPORT"},
	DeskBooks:     {"LITERATURE", "DS"},
	DeskLaw:       {"LAW"},
	DeskHealth:    {"HEALTH"},
	DeskSlowReads: {"UNHEARD", "BIG", "GEOPOLITICAL", "INFOCUS"},
	DeskDS:        {"ROUNDTABLE", "DS"},
	DeskWeekend:   {"WEEKEND"},
	DeskTech:      {"NEWS"},
	DeskBusiness:  {"BIZFRONT", "BIZINNER", "BIZINNER", "BIZBACK"},
	DeskLifestyle: {"LS"},
	DeskYouth:     {"RS", "CAMPUS"},
}

// The desks of the weekly pages, after Art & Entertainment, in this order.
var dsWeeklyDesks = []string{DeskBooks, DeskLaw, DeskHealth, DeskSlowReads, DeskDS, DeskWeekend, DeskTech, DeskPhoto}

// The supplements: their desk, and the edition of the Star's that holds
// their plans.
var dsSupplements = []struct{ group, desk, edition string }{
	{"Business", DeskBusiness, "Business"},
	{"Rising Star", DeskYouth, "Rising Star"},
	{"Lifestyle", DeskLifestyle, "Lifestyle"},
}

// dsPageTitle is the title a desk's page prints in its folio.
func dsPageTitle(desk, planTitle string) string {
	switch desk {
	case DeskTech:
		return "TECH & STARTUP"
	case DeskPhoto:
		return "IN PICTURES"
	case DeskSlowReads:
		return "SLOW READS"
	case DeskBooks:
		if planTitle == "DS" {
			return "BOOKS"
		}
	case DeskDS:
		if planTitle == "DS" {
			return "STAR FEATURES"
		}
	}
	return planTitle
}

// planRef is one of the Star's page plans, by its key.
type planRef struct {
	key  string
	page printPage
}

// dsPlans finds the plans of the Star's pages: of the day's paper first,
// then of the other days known, the latest first.
type dsPlans struct {
	day  PrintDay
	days []PrintDay // the others, the latest first
}

func newDSPlans(day time.Time) dsPlans {
	pd := printDayFor(day)
	var others []PrintDay
	all := allPrintDays()
	for i := len(all) - 1; i >= 0; i-- {
		if all[i].Date != pd.Date {
			others = append(others, all[i])
		}
	}
	return dsPlans{day: pd, days: others}
}

// edition is the pages of the edition named ed, in their order: the day's,
// else of the latest day that had it; then, for more pages, the other days'
// inside pages (all but the edition's first, and its back page: the
// Business supplement has one BIZBACK).
func (p dsPlans) edition(ed string) []planRef {
	var out []planRef
	first := true
	for _, d := range append([]PrintDay{p.day}, p.days...) {
		for ei, e := range d.Eds {
			if e.Name != ed {
				continue
			}
			for i, pg := range e.Pages {
				if pg.capacity() == 0 || (!first && (i == 0 || (i == len(e.Pages)-1 && dsBackPage(pg.Title)))) {
					continue
				}
				out = append(out, planRef{layoutKey(d, ei, pg.No), dsClean(pg)})
			}
			if len(out) > 0 {
				first = false
			}
		}
	}
	return out
}

// dsBackPage: a page title that is a supplement's back page (BIZBACK).
func dsBackPage(title string) bool { return strings.HasSuffix(title, "BACK") }

// titled are the pages titled t, in edition ed ("" any): the day's first,
// in its order, then the other days'.
func (p dsPlans) titled(ed, t string) []planRef {
	var out []planRef
	for _, d := range append([]PrintDay{p.day}, p.days...) {
		for ei, e := range d.Eds {
			if ed != "" && e.Name != ed {
				continue
			}
			for _, pg := range e.Pages {
				if pg.Title == t && pg.capacity() > 0 {
					out = append(out, planRef{layoutKey(d, ei, pg.No), dsClean(pg)})
				}
			}
		}
	}
	return out
}

// bylineOf is a byline as the paper prints it: the names in capitals, a place
// as it is, several names joined by "and" ("JAGARAN CHAKMA and REFAYET ULLAH
// MIRDHA", "OUR CORRESPONDENT, Gazipur").
func BylineOf(byline string) string {
	var parts []string
	for _, p := range strings.Split(byline, "|") {
		p = strings.TrimSpace(p)
		if len([]rune(p)) <= 2 { // a writer's initial, set in place of a photo
			continue
		}
		name, place, ok := strings.Cut(p, ",")
		if ok {
			p = strings.ToUpper(strings.TrimSpace(name)) + ", " + strings.TrimSpace(place)
		} else {
			p = strings.ToUpper(p)
		}
		parts = append(parts, p)
	}
	return strings.Join(parts, " and ")
}

var creditRe = regexp.MustCompile(`(?i)\b(?:file\s+)?(?:photos?|visual|illustration|images?|graphics?)\s*:`)

// creditOf splits a photo's caption into the caption and the credit it ends
// with: the last "Photo: …" (or "Visual:", "Illustration:" …) of it, if
// short ("File photo: A drone on show. Photo: Reuters" is credited
// "Photo: Reuters"); a caption that is no more than "File photo" is that.
func creditOf(caption string) (string, string) {
	caption = strings.TrimSpace(caption)
	if m := creditRe.FindAllStringIndex(caption, -1); len(m) > 0 {
		at := m[len(m)-1][0]
		if c := strings.TrimSpace(caption[at:]); len([]rune(c)) <= 60 {
			return strings.TrimSpace(caption[:at]), c
		}
	}
	if strings.EqualFold(strings.Trim(caption, " ."), "file photo") {
		return "", "File photo"
	}
	return caption, ""
}

// photoCredit is the credit a photo's caption ends with, as the paper prints
// it ("PHOTO: RAJIB RAIHAN"); "" when the caption gives none.
func PhotoCredit(a Article) string {
	if !a.FromDS {
		return "PHOTO: COLLECTED"
	}
	_, c := creditOf(a.PhotoCaption)
	return strings.ToUpper(c)
}

// photoCaption is a photo's caption without its credit; a story's first
// sentence when its photo has none.
func PhotoCaption(a Article) string {
	if a.FromDS {
		if c, _ := creditOf(a.PhotoCaption); c != "" {
			return c
		}
	}
	return Caption(a)
}

// dsPhotograph tells a story's picture is a photograph, its caption's
// credit says ("Photo: Star", "File photo"), not a graphic or a map.
func dsPhotograph(s DSStory) bool {
	_, c := creditOf(s.PhotoCaption)
	c = strings.ToLower(c)
	return strings.HasPrefix(c, "photo") || strings.HasPrefix(c, "file photo")
}

// dsScore is how much a story counts: its weight on the site's home page,
// more for an Editor's Pick; a story the home page never showed counts 0.
func DSScore(s DSStory, ranks map[string]DSRank) float64 {
	r := ranks[s.URL]
	v := r.Score
	if r.Pick {
		v += 0.5
	}
	return v
}

// dsBuilder lays out one edition.
type dsBuilder struct {
	plans  dsPlans
	byDesk map[string][]DSStory // the day's stories not placed yet, by desk, the most counted first
	older  map[string][]DSStory // each desk's stories of the days before, the latest first
	photos []DSStory            // the day's stories with a photo, the most counted first
	date   string               // the edition's
	byID   map[string]Article   // every story it may print, as drawn
}

// measure is how a page's stories sit in its boxes, the page drawn alone as
// the e-paper draws it: its boxes grown over the room the Star's page gave
// its advertisements, so it holds much more than the plan's own text.
func (b *dsBuilder) measure(p EditionPage) dsFit {
	fits, _ := dsMeasure(b.date, []EditionPage{p}, b.byID)
	if len(fits) == 0 {
		return dsFit{}
	}
	return fits[0]
}

// dsFull is when a page drawn holds about all it can: less room left than a
// tenth of its text's (and at least 600 characters).
func dsFull(f dsFit) bool { return f.left() <= max(600, f.room/10) }

// left is the room a page's boxes leave that its stories set under others
// (the day's, and the older ones that fill a page's room) do not take.
func (f dsFit) left() int { return f.free - min(f.free, f.spare+f.under) }

// used is the text a page drawn holds: its room but what is left.
func (f dsFit) used() int { return f.room - f.left() }

// dsTooMuch is when a page drawn has more text than it holds by more than a
// quarter of its room (what goes on in the continuation pages).
func dsTooMuch(f dsFit) bool { return f.over > f.room/4 }

// takeIDs takes the stories of ids, in their order, at most n (those of the
// day not placed yet).
func (b *dsBuilder) takeIDs(ids []string, n int) []DSStory {
	var out []DSStory
	for _, id := range ids {
		if len(out) >= n {
			break
		}
		for d, list := range b.byDesk {
			for i, s := range list {
				if s.ID.String() == id {
					out = append(out, s)
					b.byDesk[d] = append(list[:i:i], list[i+1:]...)
					break
				}
			}
		}
	}
	return out
}

func (b *dsBuilder) take(desks []string, n int) []DSStory {
	if n <= 0 {
		return nil
	}
	var cands []DSStory
	for _, d := range desks {
		cands = append(cands, b.byDesk[d]...)
	}
	sort.SliceStable(cands, func(i, j int) bool { return cands[i].Score > cands[j].Score })
	if n > len(cands) {
		n = len(cands)
	}
	picked := cands[:n]
	taken := map[string]bool{}
	for _, s := range picked {
		taken[s.ID.String()] = true
	}
	for _, d := range desks {
		var rest []DSStory
		for _, s := range b.byDesk[d] {
			if !taken[s.ID.String()] {
				rest = append(rest, s)
			}
		}
		b.byDesk[d] = rest
	}
	return picked
}

// dsLeast is how many stories a page takes at least: three fifths of its
// boxes, so no page is left to one or two long stories while the desk has
// more (what its boxes cannot hold goes on in the continuation pages).
func dsLeast(capacity int) int { return max(1, (capacity*3+4)/5) }

// deskPages sets a desk's stories on as many pages as they need: each page,
// drawn as the e-paper draws it, takes the next stories (at least dsLeast of
// them; more than its boxes are set under stories too short for theirs)
// until it is full, as long as what goes on in the continuation pages stays
// under a quarter of its room. A last page its stories would
// fill less than half of is no page of its own: they go on the page before
// (under its stories, or on in the continuation pages), not a page of gaps.
func (b *dsBuilder) deskPages(desk, group string, plans []planRef, max int) []EditionPage {
	list := b.byDesk[desk]
	b.byDesk[desk] = nil
	var out []EditionPage
	if len(plans) == 0 {
		return out
	}
	for i := 0; len(list) > 0 && i < max; i++ {
		pr := plans[min(i, len(plans)-1)]
		if i >= len(plans) && len(plans) > 1 {
			pr = plans[1+(i-1)%(len(plans)-1)] // more inside pages, not another front
		}
		cp := pr.page.capacity()
		least := dsLeast(cp)
		p := dsPage(desk, group, pr, nil)
		// (The Star's boxes grow over its advertisements' room: a page holds
		// more stories than its plan has boxes, set under one another.)
		for len(list) > 0 && len(p.Stories) < 3*cp+2 {
			p.Stories = append(p.Stories, list[0].ID.String())
			if len(p.Stories) <= least {
				list = list[1:]
				continue
			}
			f := b.measure(p)
			if dsTooMuch(f) {
				p.Stories = p.Stories[:len(p.Stories)-1]
				break
			}
			list = list[1:]
			if dsFull(f) {
				break
			}
		}
		out = append(out, p)
	}
	if len(list) > 0 && len(out) > 0 { // past the most pages: the rest goes on the last page, then on the continuation pages
		last := &out[len(out)-1]
		for _, s := range list {
			last.Stories = append(last.Stories, s.ID.String())
		}
	}
	return b.joinLast(out)
}

// joinLast joins a desk's last page to the one before while its stories
// would fill less than half of it, or its boxes have no room for their text
// at all (a page the Star kept for other pages' rest, its one story taken by
// its photo box: its text would go to another page, the page left empty).
func (b *dsBuilder) joinLast(out []EditionPage) []EditionPage {
	for n := len(out); n >= 2; n = len(out) {
		f := b.measure(out[n-1])
		if f.room > 0 && f.used()*2 >= f.room {
			break
		}
		out[n-2].Stories = append(out[n-2].Stories, out[n-1].Stories...)
		out = out[:n-1]
	}
	return out
}

// lend gives a desk's page that its own stories of the day would fill less
// than seven tenths of (the city's, on a day Dhaka has little), drawn as the
// e-paper draws it, stories of the day of desk from until it is about full:
// those of Dhaka's own places first (cityStory), then the least counted;
// from keeps its keep most counted for its own first page.
func (b *dsBuilder) lend(to string, plans []planRef, from string, keep int) {
	if len(plans) == 0 || len(b.byDesk[from]) <= keep {
		return
	}
	p := dsPage(to, "", plans[0], b.byDesk[to])
	if f := b.measure(p); f.room == 0 || dsFull(f) || f.used()*10 >= f.room*7 {
		return
	}
	cands := append([]DSStory{}, b.byDesk[from][keep:]...)
	city := func(s DSStory) bool { return cityStory(s.Title + " " + s.Lede) }
	sort.SliceStable(cands, func(i, j int) bool {
		if ci, cj := city(cands[i]), city(cands[j]); ci != cj {
			return ci
		}
		return cands[i].Score < cands[j].Score
	})
	lent := map[string]bool{}
	for _, s := range cands {
		p.Stories = append(p.Stories, s.ID.String())
		f := b.measure(p)
		if dsTooMuch(f) {
			p.Stories = p.Stories[:len(p.Stories)-1]
			continue
		}
		b.byDesk[to] = append(b.byDesk[to], s)
		lent[s.ID.String()] = true
		if dsFull(f) {
			break
		}
	}
	var rest []DSStory
	for _, s := range b.byDesk[from] {
		if !lent[s.ID.String()] {
			rest = append(rest, s)
		}
	}
	b.byDesk[from] = rest
	l := b.byDesk[to]
	sort.SliceStable(l, func(i, j int) bool { return l[i].Score > l[j].Score })
}

func dsPage(desk, group string, pr planRef, stories []DSStory) EditionPage {
	p := EditionPage{Name: dsPageTitle(desk, pr.page.Title), Group: group, Layout: pr.key, Desk: desk, Stories: []string{}}
	if p.Name != pr.page.Title {
		p.Title = p.Name
	}
	for _, s := range stories {
		p.Stories = append(p.Stories, s.ID.String())
	}
	return p
}

// olderPage is a desk's page on a day it has nothing new: its latest
// stories, dated (fitOlder sets them); or, with none at all, the desk's
// page, empty.
func (b *dsBuilder) olderPage(desk, group string, plans []planRef) []EditionPage {
	if len(plans) == 0 {
		return nil
	}
	p := dsPage(desk, group, plans[0], nil)
	p.Older = true
	return []EditionPage{p}
}

// fitOlder sets each desk's page of older stories with the desk's latest
// stories that its boxes hold whole (drawn as the e-paper draws them), the
// latest first, until it is about full: an older story goes on in no
// continuation page. Should none fit, the shortest is set (and goes on).
func (b *dsBuilder) fitOlder(pages []EditionPage) {
	for i := range pages {
		p := &pages[i]
		if !p.Older || p.Desk == DeskEditorial {
			continue
		}
		cands := b.older[p.Desk]
		var kept []string
		var rest []DSStory
		shortest, full, spares := -1, false, 0
		for k, s := range cands {
			if full {
				rest = append(rest, s)
				continue
			}
			if shortest < 0 || s.Chars < cands[shortest].Chars {
				shortest = k
			}
			q := *p
			q.Stories = append(append([]string{}, kept...), s.ID.String())
			f := b.measure(q)
			// (One set under another, or a kept one a longer story takes the
			// box of, only with a fifth of the page's room left besides: else
			// it might find none.)
			if f.room == 0 || f.over > 0 || (len(f.spares) > spares && f.left()*5 < f.room) {
				rest = append(rest, s)
				continue
			}
			kept, spares = q.Stories, len(f.spares)
			full = dsFull(f)
		}
		if len(kept) == 0 && shortest >= 0 {
			kept = []string{cands[shortest].ID.String()}
			rest = append(append([]DSStory{}, cands[:shortest]...), cands[shortest+1:]...)
		}
		p.Stories = append([]string{}, kept...)
		b.older[p.Desk] = rest
	}
}

// dsRoomFrom is how many of its desks' latest older stories a page with room
// may take from.
const dsRoomFrom = 24

// roomDesks are the desks whose older stories a page with room may print:
// its own desk's; the back page's, the Bangladesh desks'; the editorial
// page's, the editorials' and op-eds'. The front page, the photo page and
// the continuation pages take none.
func roomDesks(p EditionPage) []string {
	switch {
	case p.Cont, p.Layout == DSPhotosKey, p.Desk == "", p.Desk == "front", p.Desk == DeskPhoto:
		return nil
	case p.Desk == "back":
		return []string{DeskNational, DeskCity, DeskDistrict}
	case p.Desk == DeskEditorial:
		return []string{DeskEditorial, DeskOpinion}
	}
	return []string{p.Desk}
}

// takeOlder takes the latest older stories of desks, at most n, out of the
// desks' lists (none is printed twice), the latest first.
func (b *dsBuilder) takeOlder(desks []string, n int) []DSStory {
	var all []DSStory
	for _, d := range desks {
		all = append(all, b.older[d]...)
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].PublishedAt.After(all[j].PublishedAt) })
	if len(all) > n {
		all = all[:n]
	}
	taken := map[string]bool{}
	for _, s := range all {
		taken[s.ID.String()] = true
	}
	for _, d := range desks {
		var rest []DSStory
		for _, s := range b.older[d] {
			if !taken[s.ID.String()] {
				rest = append(rest, s)
			}
		}
		b.older[d] = rest
	}
	return all
}

// putBack returns older stories not printed to their desks' lists.
func (b *dsBuilder) putBack(list []DSStory) {
	for _, s := range list {
		b.older[s.Desk] = append(b.older[s.Desk], s)
	}
	for d := range b.older {
		l := b.older[d]
		sort.SliceStable(l, func(i, j int) bool { return l[i].PublishedAt.After(l[j].PublishedAt) })
	}
}

// fillRoom leaves no page with room it does not fill: a page whose stories
// of the day (and those the other news pages had no room for: topUp) leave
// room takes its desks' latest older stories, dated (roomDesks): the boxes
// no story of the day took take those they hold whole, the shortest first,
// each the next biggest box; then more are set under the stories in the
// room their boxes leave (Under): half again what that room seems to hold,
// and on every page a share of its room at least (the page as the browser
// sets it may have room this measure does not see: a feature's photo
// smaller, its headline shorter). epaper.js sets those that fit whole, the
// day's stories first, and prints no other. The day's stories keep the
// biggest boxes (fillBoxes). (Business on a Saturday has one story of
// Friday's: the desk's latest fill its pages.)
func (b *dsBuilder) fillRoom(pages []EditionPage, older bool) {
	for i := range pages {
		p := &pages[i]
		desks := roomDesks(*p)
		if len(desks) == 0 || p.Older != older {
			continue
		}
		f := b.measure(*p)
		if f.room == 0 {
			continue
		}
		cands := b.takeOlder(desks, dsRoomFrom)
		sort.SliceStable(cands, func(i, j int) bool { return cands[i].Chars < cands[j].Chars })
		var under, rest []DSStory
		full := dsFull(f)
		for _, s := range cands {
			if full {
				under = append(under, s)
				continue
			}
			q := *p
			q.Stories = append(append([]string{}, p.Stories...), s.ID.String())
			g := b.measure(q)
			if g.over > f.over || len(g.spares) > len(f.spares) {
				under = append(under, s) // (no box of its own holds it whole)
				continue
			}
			p.Stories, f = q.Stories, g
			full = dsFull(g)
		}
		need := max(f.left()*3/2, f.room/dsRoomShare)
		for _, s := range under {
			if need <= 0 {
				rest = append(rest, s)
				continue
			}
			p.Under = append(p.Under, s.ID.String())
			need -= s.Chars + dsHeadChars
		}
		b.putBack(rest)
	}
}

// dsRoomShare: a page's older stories set under others (Under) are, at the
// least, a fourth of its room.
const dsRoomShare = 4

// endFillers gives the last of a run of continuation pages its desks' latest
// older stories, dated (Fillers), a fifth more than a page holds: epaper.js
// sets after everything of the day those that fit whole, so the last page
// ends full, and prints no other.
func (b *dsBuilder) endFillers(c []EditionPage, desks []string, group string) {
	if len(c) == 0 {
		return
	}
	last := &c[len(c)-1]
	need := dsContRoom(group) * 6 / 5
	var rest []DSStory
	for _, s := range b.takeOlder(desks, dsRoomFrom) {
		if need <= 0 {
			rest = append(rest, s)
			continue
		}
		last.Fillers = append(last.Fillers, s.ID.String())
		need -= s.Chars + dsHeadChars
	}
	b.putBack(rest)
}

// dsBusinessPages is how many pages the Business supplement has every day,
// as the paper prints it: its front, two inside pages, its back.
const dsBusinessPages = 4

// fourPages gives the Business supplement its four pages: a day its stories
// fill fewer (a Saturday's, of a Friday's two or three), the rest of its
// plans' (an inside page, the back) print the desk's latest older stories,
// dated, as a desk with nothing new does (fitOlder, fillRoom).
func (b *dsBuilder) fourPages(pages []EditionPage, desk, group string, plans []planRef) []EditionPage {
	for i := len(pages); i < dsBusinessPages && i < len(plans); i++ {
		p := dsPage(desk, group, plans[i], nil)
		p.Older = true
		pages = append(pages, p)
	}
	return pages
}

// editorialPage is the editorial page: the day's editorials (else the
// latest two, dated), then the op-eds it has room for, the opinion page
// keeping one of the day's at least.
func (b *dsBuilder) editorialPage(plans []planRef) []EditionPage {
	if len(plans) == 0 {
		return nil
	}
	pr := plans[0]
	eds := b.byDesk[DeskEditorial]
	b.byDesk[DeskEditorial] = nil
	older := len(eds) == 0
	if older {
		n := min(2, len(b.older[DeskEditorial]))
		eds = append(eds, b.older[DeskEditorial][:n]...)
		b.older[DeskEditorial] = b.older[DeskEditorial][n:]
	}
	if room := min(pr.page.capacity()-len(eds), len(b.byDesk[DeskOpinion])-1); room > 0 {
		eds = append(eds, b.take([]string{DeskOpinion}, room)...)
	}
	p := dsPage(DeskEditorial, "", pr, eds)
	p.Older = older
	return []EditionPage{p}
}

// dsNews are the news desks: their pages may print each other's stories of
// the day that their own pages have no room for (dsShares).
var DSNews = map[string]bool{DeskNational: true, DeskCity: true, DeskDistrict: true, DeskWorld: true}

// dsShares says whether a page of desk to may print a story of the day that
// a page of desk from has no room for: one of its own desk; the Bangladesh
// desks (national, city, district) each other's; the back page any news
// desk's. (The world's news stays on the world's pages, the features,
// views, sport and business on their own.)
func dsShares(to, from string) bool {
	bd := func(d string) bool { return d == DeskNational || d == DeskCity || d == DeskDistrict }
	return to == from || (bd(to) && bd(from)) || (to == "back" && DSNews[from])
}

// topUp gives a news page (or the back page) whose boxes its stories leave
// with room (long stories in small boxes and short ones in big boxes) the
// stories of the day other news pages have no box for and no room for
// either (dsShares), for epaper.js to set in that room (under a story, going
// on to the continuation pages if need be). No page takes an older story to
// fill room: the edition prints no story a paper before printed, but on the
// page of a desk with nothing new (fitOlder).
func (b *dsBuilder) topUp(pages []EditionPage, fits []dsFit, chars map[string]int) {
	gap := func(i int) int {
		g := fits[i].free
		for _, id := range fits[i].spares {
			g -= chars[id] + dsHeadChars
		}
		return g
	}
	need := func(i int) int { // room worth filling: a tenth of the page's text
		pg, ok := DSPlanByKey(pages[i].Layout)
		if !ok {
			return 1 << 30
		}
		return max(600, pg.textNeed()/10)
	}
	news := func(p EditionPage) bool { return DSNews[p.Desk] && !p.Older && !p.Cont }
	move := func(from, to int, id string) {
		st := pages[from].Stories
		for k, x := range st {
			if x == id {
				pages[from].Stories = append(st[:k:k], st[k+1:]...)
				break
			}
		}
		pages[to].Stories = append(pages[to].Stories, id)
		var sp []string
		for _, x := range fits[from].spares {
			if x != id {
				sp = append(sp, x)
			}
		}
		fits[from].spares = sp
		fits[from].over -= min(fits[from].over, chars[id])
		fits[to].spares = append(fits[to].spares, id)
	}
	for i := range pages {
		p := pages[i]
		if p.Cont || p.Layout == DSPhotosKey || p.Desk == "front" || p.Desk == DeskPhoto {
			continue
		}
		if !DSNews[p.Desk] && p.Desk != "back" {
			continue
		}
		for gap(i) > need(i) {
			// A story another news page has no box for, and no room left
			// for either: that page loses no room it would fill, and keeps a
			// story at least (it is no page of its desk with nothing on it).
			from, id := -1, ""
			for j := range pages {
				if j == i || !news(pages[j]) || !dsShares(p.Desk, pages[j].Desk) || len(pages[j].Stories) <= 1 {
					continue
				}
				for _, x := range fits[j].spares {
					if gap(j)+chars[x]+dsHeadChars <= 0 && (id == "" || chars[x] > chars[id]) {
						from, id = j, x
					}
				}
			}
			if id == "" {
				break
			}
			move(from, i, id)
		}
	}
}

// leftovers are the day's stories no page has taken (there should be none),
// by desk.
func (b *dsBuilder) leftovers() []string {
	desks := make([]string, 0, len(b.byDesk))
	for d := range b.byDesk {
		desks = append(desks, d)
	}
	sort.Strings(desks)
	var out []string
	for _, d := range desks {
		for _, s := range b.byDesk[d] {
			out = append(out, s.ID.String())
		}
		b.byDesk[d] = nil
	}
	return out
}

// dsHeadChars is about how much room a headline set over a story under
// another takes, in characters of text.
const dsHeadChars = 80

// dsFit is how a page's text sits in its boxes, drawn: about how much goes
// on to the continuation pages, how much room its boxes leave, and the
// stories no box took.
type dsFit struct {
	over, free int
	spares     []string
	room       int // the text its story and IN BRIEF boxes hold
	spare      int // the spares' text, with their headlines (the day's stories set under others: may go on)
	under      int // the older stories' set under others (whole, or not at all: they go on nowhere)
}

// dsMeasure draws pages as the e-paper draws them and tells, for each, about
// how much of its text its boxes will not hold (what a box's story, or IN
// BRIEF column, has more than the box holds, and the spares no box has room
// left to take whole) and how much room they leave; and whose photos the
// pages show.
func dsMeasure(date string, pages []EditionPage, byID map[string]Article) ([]dsFit, map[string]bool) {
	drawn, _, _ := DrawPagesWith(date, pages, byID, DSPlanByKey, true)
	fits := make([]dsFit, len(drawn))
	shown := map[string]bool{}
	for i, d := range drawn {
		if d.Key == DSPhotosKey {
			continue
		}
		rest, free, spare := 0, 0, 0
		for _, b := range d.Boxes {
			if !b.Has {
				continue
			}
			area, n := b.W*b.H, 0
			switch b.Kind {
			case "photo":
				shown[b.Story.ID.String()] = true
				continue
			case "story":
				if b.Story.ImageURL != "" && len(b.Pics) > 0 {
					shown[b.Story.ID.String()] = true
					for _, q := range b.Pics {
						area -= q[2] * q[3]
					}
				}
				n = textLen(b.Story)
			case "brief":
				for _, a := range b.Briefs {
					n += textLen(a) + dsHeadChars
				}
			default:
				continue
			}
			room := int(float64(area) * textPerArea)
			fits[i].room += room
			if n > room {
				rest += n - room
			} else {
				free += room - n
			}
		}
		under := 0
		for _, a := range d.Spares {
			if a.Dated != "" { // (an older story: set whole where it fits, else not at all)
				under += textLen(a) + dsHeadChars
			} else {
				spare += textLen(a) + dsHeadChars
			}
			fits[i].spares = append(fits[i].spares, a.ID.String())
		}
		// (A spare of the day set in a box's room goes on with its rest
		// there; about a tenth of that room stays empty.)
		fits[i].over = rest + max(0, spare-free*9/10)
		fits[i].free = free
		fits[i].spare = spare
		fits[i].under = under
	}
	return fits, shown
}

// layoutDSEdition lays out the edition of day from its stories (the day
// before's), the desks' older stories and the home page's ranks.
func LayoutDSEdition(stories, older []DSStory, ranks map[string]DSRank, day time.Time, picks DSPicks) []EditionPage {
	byID := map[string]Article{}
	b := &dsBuilder{plans: newDSPlans(day), byDesk: map[string][]DSStory{}, older: map[string][]DSStory{},
		date: day.Format("2006-01-02"), byID: byID}
	for _, s := range stories {
		if s.Chars <= 0 || s.Desk == DeskVideo {
			continue
		}
		s.Score = DSScore(s, ranks)
		b.byDesk[s.Desk] = append(b.byDesk[s.Desk], s)
		byID[s.ID.String()] = s.Article(day)
		if s.Photo != "" && !s.StockPhoto {
			b.photos = append(b.photos, s)
		}
	}
	for d := range b.byDesk {
		l := b.byDesk[d]
		sort.SliceStable(l, func(i, j int) bool {
			if l[i].Score != l[j].Score {
				return l[i].Score > l[j].Score
			}
			return l[i].Chars > l[j].Chars
		})
	}
	sort.SliceStable(b.photos, func(i, j int) bool { return b.photos[i].Score > b.photos[j].Score })
	for _, s := range older {
		if _, dup := byID[s.ID.String()]; dup || s.Chars <= 0 || s.Desk == DeskVideo {
			continue
		}
		b.older[s.Desk] = append(b.older[s.Desk], s)
		byID[s.ID.String()] = s.Article(day)
	}
	date := day.Format("2006-01-02")
	dhaka := "Dhaka Edition"
	first := func(t string) []planRef { return b.plans.titled(dhaka, t) }
	news := first("NEWS")

	// The front page: the day's top stories, the lead first; the back page:
	// the next.
	// The AI editor's choice first (usecase/editor.go), the rest by the home page.
	var front, back []EditionPage
	if fp := first("FRONT"); len(fp) > 0 {
		cp := fp[0].page.capacity()
		top := b.takeIDs(picks.Front, cp)
		top = append(top, b.take([]string{DeskNational, DeskCity, DeskDistrict, DeskBusiness, DeskWorld}, cp-len(top))...)
		front = append(front, dsPage("front", "", fp[0], top))
	}
	if bp := first("BACK"); len(bp) > 0 {
		cp := bp[0].page.capacity()
		top := b.takeIDs(picks.Back, cp)
		top = append(top, b.take([]string{DeskNational, DeskCity, DeskDistrict, DeskWorld, DeskTech}, cp-len(top))...)
		back = append(back, dsPage("back", "", bp[0], top))
	}
	// Each desk's pages, in the paper's order; a desk no page of the papers
	// known is titled for has news pages.
	pagesOf := func(desk, group string, plans []planRef) []EditionPage {
		if len(plans) == 0 {
			plans = news
		}
		if len(b.byDesk[desk]) == 0 {
			return b.olderPage(desk, group, plans)
		}
		return b.deskPages(desk, group, plans, 12)
	}
	// The day's news pages: the first (page 2) and the third on (page 9) are
	// the national desk's, the second (page 4) the districts'.
	var natPlans, district []planRef
	switch {
	case len(news) >= 3:
		natPlans = append(append(natPlans, news[0]), news[2:]...)
		district = news[1:2]
	case len(news) == 2:
		natPlans, district = news[:1], news[1:2]
	default:
		natPlans, district = news, news
	}
	// The city's page, on a day Dhaka has too little to fill it, takes
	// national stories of the day (the national desk keeps those of its own
	// first page): no page of gaps.
	if len(natPlans) > 0 {
		b.lend(DeskCity, first("CITY"), DeskNational, natPlans[0].page.capacity())
	}
	nat := pagesOf(DeskNational, "", natPlans)
	var natFirst, natRest []EditionPage
	if len(nat) > 0 {
		natFirst, natRest = nat[:1], nat[1:]
	}
	city := pagesOf(DeskCity, "", first("CITY"))
	dist := pagesOf(DeskDistrict, "", append(append([]planRef{}, district...), news...))
	world := pagesOf(DeskWorld, "", first("INTERNATIONAL"))
	edPlans := first("EDITORIAL")
	if len(edPlans) == 0 {
		edPlans = news
	}
	editorial := b.editorialPage(edPlans)
	opinion := pagesOf(DeskOpinion, "", first("OPINION"))
	arts := pagesOf(DeskArts, "", append(first("ART&ENT"), first("SHOWBIZ")...))
	var weekly []EditionPage
	for _, d := range dsWeeklyDesks {
		var plans []planRef
		for _, t := range dsDeskTitles[d] {
			plans = append(plans, b.plans.titled(dhaka, t)...)
		}
		switch d {
		case DeskTech:
			plans = news
		case DeskPhoto:
			// The desk's own photo stories, whole, then the day's photographs.
			if len(b.byDesk[DeskPhoto]) > 0 {
				weekly = append(weekly, b.deskPages(DeskPhoto, "", news, 12)...)
			}
			weekly = append(weekly, EditionPage{Name: dsPageTitle(DeskPhoto, ""), Title: dsPageTitle(DeskPhoto, ""),
				Layout: DSPhotosKey, Desk: DeskPhoto, Stories: []string{}})
			continue
		}
		weekly = append(weekly, pagesOf(d, "", plans)...)
	}
	sport := pagesOf(DeskSports, "", first("SPORT"))
	var supps [][]EditionPage
	for _, sp := range dsSupplements {
		plans := b.plans.edition(sp.edition)
		if sp.desk == DeskYouth {
			plans = append(plans, b.plans.edition("Campus")...)
		}
		pages := pagesOf(sp.desk, sp.group, plans)
		if sp.desk == DeskBusiness {
			pages = b.fourPages(pages, sp.desk, sp.group, plans)
		}
		for i := range pages {
			pages[i].Group = sp.group
		}
		supps = append(supps, pages)
	}
	// A story of the day no page took (there should be none) goes on with
	// the news pages' spares.
	if left := b.leftovers(); len(left) > 0 {
		var host *EditionPage
		switch {
		case len(natRest) > 0:
			host = &natRest[len(natRest)-1]
		case len(natFirst) > 0:
			host = &natFirst[0]
		case len(front) > 0:
			host = &front[0]
		}
		if host != nil {
			host.Stories = append(host.Stories, left...)
		}
	}
	// The pages drawn as the e-paper draws them tell where boxes have room
	// left (and the page more stories to set there), how much text goes on
	// to the continuation pages, and whose photos are shown already.
	var inside []EditionPage
	for _, list := range [][]EditionPage{natFirst, city, dist, world, editorial, opinion, arts, natRest, weekly} {
		inside = append(inside, list...)
	}
	end := append(append([]EditionPage{}, sport...), back...)
	all := append(append(append([]EditionPage{}, front...), inside...), end...)
	for _, s := range supps {
		all = append(all, s...)
	}
	chars := map[string]int{}
	for _, s := range append(append([]DSStory{}, stories...), older...) {
		chars[s.ID.String()] = s.Chars
	}
	fits, _ := dsMeasure(date, all, byID)
	b.topUp(all, fits, chars)
	// Room left: on the pages of the day's stories, their desks' latest
	// older stories; then the pages of older stories (a desk with nothing
	// new, Business's added pages) take theirs whole, and what room they
	// leave, more.
	b.fillRoom(all, false)
	b.fitOlder(all)
	b.fillRoom(all, true)
	fits, shown := dsMeasure(date, all, byID)
	// The photo page: the day's photographs no other page shows, the most
	// counted stories' first, then those shown; photographs before a
	// graphic, a map or an illustration.
	for i := range all {
		if all[i].Layout != DSPhotosKey {
			continue
		}
		for _, again := range []bool{false, true} {
			for _, real := range []bool{true, false} {
				for _, s := range b.photos {
					if len(all[i].Stories) < dsPhotoCount && shown[s.ID.String()] == again && dsPhotograph(s) == real {
						all[i].Stories = append(all[i].Stories, s.ID.String())
					}
				}
			}
		}
	}
	sum := func(from, to int) int {
		n := 0
		for _, f := range fits[from:to] {
			n += f.over
		}
		return n
	}

	// The continuation pages: the front page's after it, the Dhaka Edition's
	// others before the Sport page (one run through them all, in the pages'
	// order), each supplement's at its end. Room left on the last takes its
	// desks' latest older stories that fit whole (endFillers), then slightly
	// larger type (epaper.js). A supplement
	// with less to go on than six tenths of a page (a weekly's few stories)
	// has none of its own: it goes on in the Dhaka Edition's, after its own
	// (dsContinue), not on a page mostly empty.
	nf, ni, ne := len(front), len(inside), len(end)
	room := dsContRoom("")
	frontOver, dhakaOver := sum(0, nf), sum(0, nf+ni+ne)
	suppOver, ownConts := make([]int, len(dsSupplements)), make([]bool, len(dsSupplements))
	for k, sp := range dsSupplements {
		from := nf + ni + ne
		for _, s := range supps[:k] {
			from += len(s)
		}
		suppOver[k] = sum(from, from+len(supps[k]))
		if ownConts[k] = suppOver[k]*10 >= dsContRoom(sp.group)*6; !ownConts[k] {
			dhakaOver += suppOver[k]
		}
	}
	n := dsContCount(dhakaOver, room)
	nFront := 0
	if frontOver > 0 && n > 0 {
		nFront = min(n, max(1, int(math.Round(float64(frontOver)/float64(room)))))
	}
	conts := dsContPages("", n)
	b.endFillers(conts, []string{DeskNational, DeskCity, DeskDistrict}, "")
	out := append([]EditionPage{}, all[:nf]...)
	out = append(out, conts[:nFront]...)
	out = append(out, all[nf:nf+ni]...)
	out = append(out, conts[nFront:]...)
	out = append(out, all[nf+ni:nf+ni+ne]...)
	at := nf + ni + ne
	for k, sp := range dsSupplements {
		pages := all[at : at+len(supps[k])]
		at += len(pages)
		var c []EditionPage
		if ownConts[k] {
			c = dsContPages(sp.group, dsContCount(suppOver[k], dsContRoom(sp.group)))
			b.endFillers(c, []string{sp.desk}, sp.group)
		}
		// The supplement's back page ends it: its inside pages, then the
		// continuation pages, then BIZBACK.
		var inner, backPage []EditionPage
		for _, p := range pages {
			if len(backPage) == 0 && dsBackPage(p.Name) {
				backPage = append(backPage, p)
			} else {
				inner = append(inner, p)
			}
		}
		out = append(out, inner...)
		out = append(out, c...)
		out = append(out, backPage...)
	}
	for i := range out {
		out[i].No = i + 1
	}
	return out
}

// The synthetic plans: the continuation pages' one box that the rest of
// stories run through, column by column, and the photo page's grid.
const (
	dsContKey    = "ds/cont"
	DSPhotosKey  = "ds/photos"
	dsPhotoCount = 6
)

// dsPageSize is a group's page size and where its stories start: the
// broadsheet's, or the weekly tabloids'.
func dsPageSize(group string) (w, h, top, margin int) {
	switch group {
	case "Rising Star", "Lifestyle", "Campus":
		return 792, 1008, 60, 24
	case "Business":
		return 1008, 1548, 112, 36
	}
	return 1008, 1548, 100, 36
}

// dsContRoom is about how much text a continuation page of a group holds.
func dsContRoom(group string) int {
	w, h, top, m := dsPageSize(group)
	return int(float64((w-2*m)*(h-top-m)) * textPerArea)
}

// dsContCount is how many continuation pages about over characters of text
// take, room a page, with some to spare: what goes on is more than drawn
// here (stories set under others in the pages' room go on too), and room
// left over is filled by larger type, while too little room only smaller
// type can help.
func dsContCount(over, room int) int {
	if over <= 0 || room <= 0 {
		return 0
	}
	return max(1, int(math.Ceil(float64(over)*1.15/float64(room))))
}

// dsContPages are n continuation pages of a group.
func dsContPages(group string, n int) []EditionPage {
	var out []EditionPage
	name := "NEWS"
	switch group {
	case "Business":
		name = "BIZINNER"
	case "Rising Star", "Lifestyle":
		name = group
	}
	for i := 0; i < n; i++ {
		out = append(out, EditionPage{Name: name, Group: group, Layout: dsContKey + "/" + group, Cont: true, Stories: []string{}})
	}
	return out
}

// dsPlanByKey is a page's plan: one of the Star's, or a synthetic one.
func DSPlanByKey(key string) (printPage, bool) {
	switch {
	case strings.HasPrefix(key, dsContKey):
		group := strings.TrimPrefix(strings.TrimPrefix(key, dsContKey), "/")
		w, h, top, m := dsPageSize(group)
		title := "NEWS"
		switch group {
		case "Business":
			title = "BIZINNER"
		case "Rising Star":
			title = "RS"
		case "Lifestyle":
			title = "LS"
		}
		return printPage{Title: title, W: w, H: h, Top: top, Boxes: []printBox{{X: m, Y: top, W: w - 2*m, H: h - top - m, Kind: "flow"}}}, true
	case key == DSPhotosKey:
		w, h, top, m := dsPageSize("")
		p := printPage{Title: "IN PICTURES", W: w, H: h, Top: top}
		cw, gap := (w-2*m-22)/2, 22
		rows := dsPhotoCount / 2
		rh := (h - top - m - gap*(rows-1)) / rows
		for r := 0; r < rows; r++ {
			for c := 0; c < 2; c++ {
				x, y := m+c*(cw+gap), top+r*(rh+gap)
				p.Boxes = append(p.Boxes, printBox{X: x, Y: y, W: cw, H: rh, Kind: "photo", Pics: [][4]int{{x, y, cw, rh - 70}}})
			}
		}
		return p, true
	}
	p, ok := printPageByKey(key)
	return dsClean(p), ok
}

// dsClean leaves out of a Star's plan a story or IN BRIEF box that the text
// boxes set over it cover the most of (the frame of an IN BRIEF column drawn
// round two stories), or too small to hold a headline and some lines (a
// teaser of another page's story): it would have no room for a story's text.
func dsClean(p printPage) printPage {
	text := func(b printBox) bool { return b.Kind == "story" || b.Kind == "brief" || b.Kind == "jump" }
	var keep []printBox
	for i, b := range p.Boxes {
		if text(b) && !p.inMast(b) && (b.H < 150 || b.W*b.H < 40000) {
			continue
		}
		if text(b) {
			cov := 0
			for j, o := range p.Boxes {
				if i == j || !text(o) || o.W*o.H >= b.W*b.H {
					continue
				}
				w := min(b.X+b.W, o.X+o.W) - max(b.X, o.X)
				h := min(b.Y+b.H, o.Y+o.H) - max(b.Y, o.Y)
				if w > 0 && h > 0 {
					cov += w * h
				}
			}
			if cov*10 >= b.W*b.H*6 {
				continue
			}
		}
		keep = append(keep, b)
	}
	p.Boxes = keep
	return p
}

// dsFrontBack is how many stories the front and back pages of day take.
func DSFrontBack(day time.Time) (int, int) {
	p := newDSPlans(day)
	nf, nb := 0, 0
	if fp := p.titled("Dhaka Edition", "FRONT"); len(fp) > 0 {
		nf = fp[0].page.capacity()
	}
	if bp := p.titled("Dhaka Edition", "BACK"); len(bp) > 0 {
		nb = bp[0].page.capacity()
	}
	return nf, nb
}
