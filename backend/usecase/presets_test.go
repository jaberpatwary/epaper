package usecase

import (
	"encoding/json"
	"errors"
	"os"
	"sort"
	"strings"
	"testing"

	"epaper/backend/domain"
)

// fakeEditions are editions in memory, by date.
type fakeEditions map[string][]domain.EditionPage

func (f fakeEditions) For(date string) (domain.Edition, []domain.EditionPage, error) {
	best := ""
	for d := range f {
		if (date == "" || d <= date) && d > best {
			best = d
		}
	}
	if best == "" {
		return domain.Edition{}, nil, errors.New("none")
	}
	raw, _ := json.Marshal(f[best])
	return domain.Edition{Date: best, Pages: string(raw)}, f[best], nil
}
func (f fakeEditions) Get(date string) (domain.Edition, bool) {
	ed, _, err := f.For(date)
	return ed, err == nil && ed.Date == date
}
func (f fakeEditions) OlderLayout(string, int) (domain.Edition, bool) { return domain.Edition{}, false }
func (f fakeEditions) Dates(limit int) []string {
	var out []string
	for d := range f {
		out = append(out, d)
	}
	sort.Sort(sort.Reverse(sort.StringSlice(out)))
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}
func (f fakeEditions) Create(domain.Edition) error        { return nil }
func (f fakeEditions) SetPages(string, string, int) error { return nil }
func (f fakeEditions) SetPagesOnly(string, string) error  { return nil }
func (f fakeEditions) Upsert(domain.Edition) error        { return nil }
func (f fakeEditions) DropMissing(string, []string) error { return nil }

// fakeLaid keeps pages as set in memory.
type fakeLaid map[string]domain.LaidEdition

func (f fakeLaid) Get(key string) (domain.LaidEdition, bool) { l, ok := f[key]; return l, ok }
func (f fakeLaid) ForDate(date string) []domain.LaidEdition {
	var out []domain.LaidEdition
	for _, l := range f {
		if l.Date == date {
			out = append(out, l)
		}
	}
	return out
}
func (f fakeLaid) Save(l domain.LaidEdition) error {
	for k, o := range f {
		if o.Date == l.Date && k != l.Key {
			delete(f, k)
		}
	}
	f[l.Key] = l
	return nil
}
func (f fakeLaid) SetPDF(key, file string) error { l := f[key]; l.PDF = file; f[key] = l; return nil }
func (f fakeLaid) Before(date string) []domain.LaidEdition {
	var out []domain.LaidEdition
	for _, l := range f {
		if l.Date < date {
			out = append(out, l)
		}
	}
	return out
}
func (f fakeLaid) Drop(keys []string) error {
	for _, k := range keys {
		delete(f, k)
	}
	return nil
}

// The night's pre-setting: the pages of an edition as laid out now are kept
// (by their name) and given back; those of an edition laid out again since
// are refused; the edition's PDF is kept with them; an edition is due until
// its pages and PDF are kept, set by the script's present way.
func TestPresets(t *testing.T) {
	eds := fakeEditions{
		"2026-12-03": {{No: 1, Name: "FRONT", Stories: []string{"a"}}},
		"2026-12-04": {{No: 1, Name: "FRONT", Stories: []string{"b"}}},
	}
	laid := fakeLaid{}
	p := NewPresets(laid, NewViewer(ViewerSources{DS: true, Editions: eds}), t.TempDir())
	if got := strings.Join(p.Due("60"), ","); got != "2026-12-04,2026-12-03" {
		t.Errorf("due at first: %s", got)
	}
	ver := EditionVer("2026-12-04", eds["2026-12-04"])
	pages := json.RawMessage(`["<section class=\"np-page\">set</section>"]`)
	key := "2026-12-04:abc:60:1"
	if err := p.Keep(key, "2026-12-04", "2026-12-04:old", "60", pages); !errors.Is(err, ErrStale) {
		t.Errorf("pages of an edition laid out again since: %v", err)
	}
	if err := p.Keep("2026-12-03:abc:60:1", "2026-12-04", ver, "60", pages); !errors.Is(err, ErrBadPreset) {
		t.Errorf("pages named for another day: %v", err)
	}
	if err := p.Keep(key, "2026-12-04", ver, "60", json.RawMessage(`[]`)); !errors.Is(err, ErrBadPreset) {
		t.Errorf("no pages: %v", err)
	}
	if err := p.Keep(key, "2026-12-04", ver, "60", pages); err != nil {
		t.Fatal(err)
	}
	if got, pdf, ok := p.Laid(key); !ok || got != string(pages) || pdf {
		t.Errorf("kept: %q pdf %v ok %v", got, pdf, ok)
	}
	if strings.Contains(strings.Join(p.Due("60"), ","), "2026-12-04") == false {
		t.Error("an edition with no PDF yet is not due")
	}
	if err := p.KeepPDF(key, strings.NewReader("not a pdf")); err == nil {
		t.Error("a file that is no PDF kept")
	}
	if err := p.KeepPDF(key, strings.NewReader("%PDF-1.7 the edition")); err != nil {
		t.Fatal(err)
	}
	file, date, ok := p.PDF(key)
	if b, _ := os.ReadFile(file); !ok || date != "2026-12-04" || string(b) != "%PDF-1.7 the edition" {
		t.Errorf("the PDF: %q %s %v", b, date, ok)
	}
	if got := strings.Join(p.Due("60"), ","); got != "2026-12-03" {
		t.Errorf("due once kept: %s", got)
	}
	if got := strings.Join(p.Due("61"), ","); got != "2026-12-04,2026-12-03" {
		t.Errorf("due after the script's way changed: %s", got)
	}
	// Laid out again: due again; the new pages kept, the old ones and their
	// PDF gone.
	eds["2026-12-04"] = []domain.EditionPage{{No: 1, Name: "FRONT", Stories: []string{"b", "c"}}}
	if got := strings.Join(p.Due("60"), ","); got != "2026-12-04,2026-12-03" {
		t.Errorf("due once laid out again: %s", got)
	}
	ver2 := EditionVer("2026-12-04", eds["2026-12-04"])
	if err := p.Keep("2026-12-04:def:60:1", "2026-12-04", ver2, "60", pages); err != nil {
		t.Fatal(err)
	}
	if _, _, ok := p.Laid(key); ok {
		t.Error("the pages of the edition before it was laid out again are still given")
	}
	if _, err := os.Stat(file); err == nil {
		t.Error("their PDF is still kept")
	}
}
