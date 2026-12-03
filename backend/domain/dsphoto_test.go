package domain

import (
	"testing"
	"time"
)

// A stock picture gets no place on the page; a photograph of the news does.
func TestDSStockPhoto(t *testing.T) {
	day := time.Date(2026, 12, 2, 14, 0, 0, 0, Dhaka)
	files := "https://www.thedailystar.net/sites/default/files/"
	for _, c := range []struct {
		photo, caption string
		reused         bool
		stock          bool
	}{
		{files + "2026-06/Election-Commission_1.jpg", "", false, true},                         // the emblem, put up in June
		{files + "2026-11/fire_68.jpg", "Representational image", false, true},                 // an icon
		{files + "2026-12/dead%20body%20vector.webp", "", false, true},                         // a vector
		{files + "2026-12/Amazon%20logo.jpg", "Photo: Daniel Mainye/ Unsplash", false, false},  // a photograph, credited
		{files + "2026-11/khulna.jpg", "", true, true},                                         // a map given again
		{files + "2026-12/Saudi%20flag.jpg", "Reuters file photo", true, true},                 // "file photo" only, given again
		{files + "2026-12/What%20to%20watch_1.png", "", true, true},                            // the site's graphic
		{files + "2026-12/PM%20in%20Jashore.webp", "", false, false},                           // the day's photo
		{files + "2026-12/sons-executed.jpg", "", false, false},                                // one story's two versions share it
		{files + "2026-11/high%20court.jpg", "Photo: Firoz Ahmed/Star", true, false},           // a photographer's, given again
		{files + "2026-12/Humaiun%20Kobir.jpg", "Humaiun Kobir. Photo: BSS/File", true, false}, // a portrait, named
		{files + "styles/big_4/public/2026-12/rally.jpg", "Activists at a rally. Photo: Star", false, false},
		{"", "", false, false},
	} {
		if got := DSStockPhoto(c.photo, c.caption, day, c.reused); got != c.stock {
			t.Errorf("%s (%q, reused %v): stock %v", c.photo, c.caption, c.reused, got)
		}
	}
	// Given again: to stories days apart, not to one story's online and print
	// versions, a day apart.
	r := DSReused([]string{"a", "a", "b", "b"}, []time.Time{day, day.AddDate(0, 0, 9), day, day.Add(20 * time.Hour)})
	if !r["a"] || r["b"] {
		t.Errorf("reused: %v", r)
	}
	// A story whose photo is a stock picture is drawn with none.
	s := DSStory{Title: "EC to hold talks", Photo: files + "2026-06/Election-Commission_1.jpg", StockPhoto: true, PublishedAt: day}
	if a := s.Article(day); a.ImageURL != "" || a.PhotoCaption != "" {
		t.Errorf("a stock picture drawn: %q", a.ImageURL)
	}
	if got := DSBodyPhotos(`<p>a</p><figure><img src="https://www.thedailystar.net/x.jpg?a=1&amp;b=2" alt=""></figure>`); len(got) != 1 || got[0] != "https://www.thedailystar.net/x.jpg?a=1&b=2" {
		t.Errorf("the text's photos: %v", got)
	}
}
