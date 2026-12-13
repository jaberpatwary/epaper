package domain

import (
	"fmt"
	"hash/fnv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

// twinStory is a story of the site with the given address, headline and
// text, put up at the given time.
func twinStory(url, path, desk, title, body string, at time.Time) DSStory {
	s := DSStory{ID: uuid.New(), URL: url, Path: path, Desk: desk, Title: title, Body: "<p>" + body + "</p>", PublishedAt: at, FetchedAt: at}
	s.Chars = len(body)
	return s
}

// A text of n sentences about a subject: the same subject the same words,
// another other words.
func twinBody(subject string, n int) string {
	words := strings.Fields(`government police court minister village market farmers river election school hospital road bridge
		factory workers students teachers prices rice fish power gas water city district union council party leader rally report
		survey data bank loan export import garment port ship train bus accident fire flood storm rain heat cold winter summer
		festival music film book game team match goal win loss`)
	h := fnv.New32a()
	h.Write([]byte(subject))
	x := h.Sum32()
	var b strings.Builder
	fmt.Fprintf(&b, "This is about %s. ", subject)
	for i := 0; i < n*14; i++ {
		x = x*1664525 + 1013904223
		b.WriteString(words[(x>>8)%uint32(len(words))])
		if i%14 == 13 {
			b.WriteString(". ")
		} else {
			b.WriteString(" ")
		}
	}
	return b.String()
}

// The same story put up twice is printed once: under two addresses (the
// one in its desk's own section kept), and the print edition's version
// beside the day's (the later kept, with the day's home page rank); two
// stories that only share a subject both are; a story the edition before
// printed is left out.
func TestDSTwins(t *testing.T) {
	day := time.Date(2026, 12, 2, 0, 0, 0, 0, Dhaka)
	at := func(h, m int) time.Time { return day.Add(time.Duration(h)*time.Hour + time.Duration(m)*time.Minute) }
	site := "https://www.thedailystar.net/"
	awards := twinBody("the business awards given last night", 12)
	hub := twinStory(site+"top-news-center/news/bangladesh-business-awards-celebrates-excellence-4338676", "top-news-center/news", DeskNational,
		"Bangladesh Business Awards celebrates excellence in business", awards, at(20, 27))
	biz := twinStory(site+"business/news/bangladesh-business-awards-celebrates-excellence-4338676", "business/news", DeskBusiness,
		"Bangladesh Business Awards celebrates excellence in business", awards, at(20, 27))
	cases := twinBody("the political cases filed in November", 14)
	online := twinStory(site+"news/news/political-cases-surge-15-fold-november-4338500", "news/news", DeskNational,
		"Political cases surge 15-fold in November", cases, at(14, 10))
	print := twinStory(site+"news/bangladesh/news/political-cases-surge-15-fold-nov-hrss-4338830", "news/bangladesh", DeskNational,
		"Political cases surge 15-fold in Nov: HRSS", cases+" The rights group's report says so.", at(23, 2))
	winner1 := twinStory(site+"24th-bangladesh-business-awards/news/kohinoor-kamal-honoured-4338700", "24th-bangladesh-business-awards/news", DeskBusiness,
		"Kohinoor Kamal honoured as Outstanding Woman in Business", twinBody("the businesswoman of the year", 10), at(20, 31))
	winner2 := twinStory(site+"24th-bangladesh-business-awards/news/anjan-chowdhury-honoured-4338701", "24th-bangladesh-business-awards/news", DeskBusiness,
		"Anjan Chowdhury honoured as Business Person of the Year", twinBody("the business person of the year", 10), at(21, 29))
	editorial := twinStory(site+"opinion/editorial/fully-implement-cht-peace-accord-4338900", "opinion/editorial", DeskEditorial,
		"Fully implement the CHT Peace Accord", twinBody("the political cases filed in November", 14), at(23, 30))
	repeat := twinStory(site+"news/bangladesh/news/bangladesh-despises-big-brother-attitude-4338100", "news/bangladesh", DeskNational,
		"Bangladesh despises India's 'big brother attitude'", twinBody("the speech on the big brother attitude", 12), at(2, 4))
	yesterday := twinStory(site+"news/politics/bangladesh-despises-indias-big-brother-attitude-4337900", "news/politics", DeskNational,
		"Bangladesh despises India's 'big brother attitude': Hafiz", twinBody("the speech on the big brother attitude", 12), day.Add(-3*time.Hour))
	stories := []DSStory{hub, biz, online, print, winner1, winner2, editorial, repeat}
	ranks := map[string]DSRank{
		online.URL: {URL: online.URL, Best: 2, Seen: 5, Score: 3.1, Pick: true},
		hub.URL:    {URL: hub.URL, Best: 9, Seen: 1, Score: 0.3},
	}
	kept, twins, merged := DSTwins(stories, []DSStory{yesterday}, ranks)

	ids := map[string]bool{}
	for _, s := range kept {
		ids[s.ID.String()] = true
	}
	for _, c := range []struct {
		s    DSStory
		kept bool
		into string
	}{
		{biz, true, ""}, {hub, false, biz.ID.String()},
		{print, true, ""}, {online, false, print.ID.String()},
		{winner1, true, ""}, {winner2, true, ""}, {editorial, true, ""},
		{repeat, false, ""},
	} {
		if ids[c.s.ID.String()] != c.kept {
			t.Errorf("%q (%s): kept %v, want %v", c.s.Title, c.s.Path, !c.kept, c.kept)
		}
		if into, left := twins[c.s.ID.String()]; !c.kept && (!left || into != c.into) {
			t.Errorf("%q: left out for %q (%v), want %q", c.s.Title, into, left, c.into)
		}
	}
	if len(kept) != 5 || kept[0].ID != biz.ID || kept[1].ID != print.ID {
		t.Errorf("the stories kept are not in their order: %d", len(kept))
	}
	// The print version takes the day's version's place on the home page.
	if r := merged[print.URL]; r.Best != 2 || !r.Pick || r.Score != 3.1 {
		t.Errorf("the print version's rank: %+v", r)
	}
	if r := merged[biz.URL]; r.Best != 9 {
		t.Errorf("the business section's copy's rank: %+v", r)
	}
	if _, ok := ranks[print.URL]; ok {
		t.Error("the ranks given are changed")
	}
	// The AI editor's choice follows: a twin's place goes to the story kept.
	p := DSPicks{Front: []string{online.ID.String(), winner1.ID.String(), repeat.ID.String()}, Back: []string{hub.ID.String()}}.Through(twins)
	if strings.Join(p.Front, ",") != print.ID.String()+","+winner1.ID.String() || len(p.Back) != 1 || p.Back[0] != biz.ID.String() {
		t.Errorf("picks through the twins: %+v", p)
	}
}

// A story put up again later in the day under a new headline, with much of
// its text and new paragraphs (12 December 2026: "Hundreds injured, many
// feared dead after blasts at Serbian factory", then "Massive blasts from
// Serbia factory kill 11, injure 1,600", 0.47 of the text shared), is
// printed once: the later.
func TestDSTwinsUpdatedStory(t *testing.T) {
	day := time.Date(2026, 12, 13, 0, 0, 0, 0, Dhaka)
	site := "https://www.thedailystar.net/news/world/news/"
	blasts := twinBody("the blasts at the factory", 9)
	first := twinStory(site+"hundreds-injured-many-feared-dead-after-blasts-serbian-factory-4358981", "news/world/news", DeskWorld,
		"Hundreds injured, many feared dead after blasts at Serbian factory", blasts+" "+twinBody("the first reports from the town", 11), day.Add(-13*time.Hour))
	later := twinStory(site+"massive-blasts-serbia-factory-kill-11-injure-1600-4359406", "news/world/news", DeskWorld,
		"Massive blasts from Serbia factory kill 11, injure 1,600", blasts+" "+twinBody("the toll the ministry gave", 12), day.Add(-4*time.Hour))
	other := twinStory(site+"serbias-president-visits-hospital-4359500", "news/world/news", DeskWorld,
		"Serbia's president visits the injured", twinBody("the president at the hospital", 8)+" "+twinBody("the blasts at the factory", 3), day.Add(-3*time.Hour))
	kept, twins, _ := DSTwins([]DSStory{first, later, other}, nil, map[string]DSRank{})
	if len(kept) != 2 || kept[0].ID != later.ID || kept[1].ID != other.ID || twins[first.ID.String()] != later.ID.String() {
		var titles []string
		for _, s := range kept {
			titles = append(titles, s.Title)
		}
		t.Errorf("kept %q", titles)
	}
}
