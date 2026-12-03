package domain

import (
	"html"
	"net/url"
	"path"
	"regexp"
	"strings"
	"time"
)

// The site gives many stories a stock picture for a photo: an emblem (the
// Election Commission's on every election story), an icon ("Representational
// image": a flame for a fire), a map, a graphic of its own ("What to watch").
// The paper gives such a picture no place: the page's photos are of the news.

var (
	dsRepresentational = regexp.MustCompile(`(?i)\brepresentational\b|\bstock (photo|image)\b`)
	dsStockName        = regexp.MustCompile(`(?i)(^|[^a-z])(logo|icon|emblem|vector)([^a-z]|$)`)
	dsFileOnly         = regexp.MustCompile(`(?i)^(photo:\s*)?([a-z]+\s+)?file\s+(photo|image|visual)\.?$`)
	dsUploaded         = regexp.MustCompile(`/files/(?:styles/[^/]+/public/)?(\d{4})-(\d{2})/`)
	dsBodyImg          = regexp.MustCompile(`<img src="([^"]+)"`)
)

// dsReusedAfter is how far apart two stories with one photo are for it to be
// a picture the site gives again (one story's online and print versions,
// which have the same photo, come within a day).
const dsReusedAfter = 72 * time.Hour

// DSStockPhoto tells a story's photo (with its caption, the story's day and
// whether the site gave it to stories days apart: reused) is the site's
// stock picture, not a photograph of its news: one it calls
// representational; or, with no caption of its own (or "File photo" only),
// a logo, icon, emblem or vector, one given again, or one put up three
// months and more before the story. (A photo its caption credits to someone
// is a photograph, of a logo though it be.)
func DSStockPhoto(photo, caption string, published time.Time, reused bool) bool {
	if photo == "" {
		return false
	}
	caption = strings.TrimSpace(caption)
	if dsRepresentational.MatchString(caption) {
		return true
	}
	if caption != "" && !dsFileOnly.MatchString(caption) {
		return false
	}
	name := path.Base(photo)
	if n, err := url.PathUnescape(name); err == nil {
		name = n
	}
	if dsStockName.MatchString(strings.TrimSuffix(name, path.Ext(name))) || reused {
		return true
	}
	if caption == "" {
		if m := dsUploaded.FindStringSubmatch(photo); m != nil {
			up, err := time.Parse("2006-01", m[1]+"-"+m[2])
			if err == nil && !published.IsZero() && published.Sub(up) > 92*24*time.Hour {
				return true
			}
		}
	}
	return false
}

// DSReused tells, for each photo, whether the site gave it to stories days
// apart (dsReusedAfter), from each story's photo and day.
func DSReused(photos []string, published []time.Time) map[string]bool {
	first, last := map[string]time.Time{}, map[string]time.Time{}
	for i, p := range photos {
		t := published[i]
		if f, ok := first[p]; !ok || t.Before(f) {
			first[p] = t
		}
		if l, ok := last[p]; !ok || t.After(l) {
			last[p] = t
		}
	}
	out := map[string]bool{}
	for p, f := range first {
		out[p] = last[p].Sub(f) > dsReusedAfter
	}
	return out
}

// DSBodyPhotos are the photos set in a story's text (its Text View shows
// them).
func DSBodyPhotos(body string) []string {
	var out []string
	for _, m := range dsBodyImg.FindAllStringSubmatch(body, -1) {
		out = append(out, html.UnescapeString(m[1]))
	}
	return out
}
