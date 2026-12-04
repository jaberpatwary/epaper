package usecase

import (
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"time"

	"epaper/backend/domain"
	"epaper/backend/repository"
)

var (
	// ErrStale: the pages were set of an edition laid out again since.
	ErrStale = errors.New("the edition was laid out again since its pages were set")
	// ErrBadPreset: no pages, or not of that date.
	ErrBadPreset = errors.New("no pages of that edition")
	// ErrNoPreset: no pages kept by that name.
	ErrNoPreset = errors.New("no pages kept by that name")
)

// presetDays is how many of the latest editions are set at night, with their
// PDFs: an older one is set by the browser that opens it, as before, and its
// PDF is the browser's print.
const presetDays = 14

// Presets keeps the editions as a browser on this computer set them at night
// (tools/preset.ps1), and their PDFs, for every reader: the pages set once,
// not again in every reader's browser (some ten seconds on a computer, a
// minute on a slow phone).
type Presets struct {
	laid   repository.LaidRepository
	viewer *Viewer
	dir    string // the PDFs
}

// NewPresets keeps the pages in laid and the PDFs in dir, of the editions
// viewer shows.
func NewPresets(laid repository.LaidRepository, viewer *Viewer, dir string) *Presets {
	return &Presets{laid: laid, viewer: viewer, dir: dir}
}

// EditionVer names an edition's pages as laid out: laid out again, it is
// another.
func EditionVer(date string, pages []domain.EditionPage) string { return drawKey(date, pages) }

// ver is the Ver of the edition of date ("" with none of that day).
func (p *Presets) ver(date string) string {
	ed, pages, err := p.viewer.For(date)
	if err != nil || ed.Date != date {
		return ""
	}
	return EditionVer(date, pages)
}

func (p *Presets) file(name string) string { return filepath.Join(p.dir, filepath.Base(name)) }

func (p *Presets) made(name string) bool {
	if name == "" {
		return false
	}
	_, err := os.Stat(p.file(name))
	return err == nil
}

// Laid is an edition's pages as set at night, by their name (JSON: each
// page's markup), and whether its PDF is made.
func (p *Presets) Laid(key string) (string, bool, bool) {
	l, ok := p.laid.Get(key)
	if !ok {
		return "", false, false
	}
	return l.Pages, p.made(l.PDF), true
}

// Keep keeps the pages a browser on this computer set of the edition of
// date: key their name, ver the edition's as it was laid out, layout the
// script's way of setting them, pages each page's markup (a JSON list). The
// date's others go, with their PDF, and so do those of the editions before
// the latest presetDays.
func (p *Presets) Keep(key, date, ver, layout string, pages json.RawMessage) error {
	var list []string
	if !domain.LaidKeyOf(key, date) || json.Unmarshal(pages, &list) != nil || len(list) == 0 {
		return ErrBadPreset
	}
	if now := p.ver(date); now == "" || now != ver {
		return ErrStale
	}
	for _, old := range p.laid.ForDate(date) {
		if old.Key != key && old.PDF != "" {
			os.Remove(p.file(old.PDF))
		}
	}
	if err := p.laid.Save(domain.LaidEdition{Key: key, Date: date, Ver: ver, Layout: layout, Pages: string(pages), CreatedAt: time.Now()}); err != nil {
		return err
	}
	p.prune()
	return nil
}

// KeepPDF keeps the edition's PDF made of the pages of key.
func (p *Presets) KeepPDF(key string, r io.Reader) error {
	l, ok := p.find(key)
	if !ok {
		return ErrNoPreset
	}
	h := sha1.Sum([]byte(key))
	name := l.Date + "-" + hex.EncodeToString(h[:6]) + ".pdf"
	if err := os.MkdirAll(p.dir, 0o755); err != nil {
		return err
	}
	tmp := p.file(name) + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	head := make([]byte, 5)
	n, _ := io.ReadFull(r, head)
	if !bytes.Equal(head[:n], []byte("%PDF-")) {
		f.Close()
		os.Remove(tmp)
		return errors.New("not a PDF")
	}
	if _, err := f.Write(head); err == nil {
		_, err = io.Copy(f, r)
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, p.file(name)); err != nil {
		return err
	}
	return p.laid.SetPDF(key, name)
}

// find is the pages kept by the name key, without their markup.
func (p *Presets) find(key string) (domain.LaidEdition, bool) {
	if len(key) < 11 {
		return domain.LaidEdition{}, false
	}
	for _, l := range p.laid.ForDate(key[:10]) {
		if l.Key == key {
			return l, true
		}
	}
	return domain.LaidEdition{}, false
}

// PDF is the file of the edition's PDF made of the pages of key, and its
// date.
func (p *Presets) PDF(key string) (string, string, bool) {
	l, ok := p.find(key)
	if !ok || !p.made(l.PDF) {
		return "", "", false
	}
	return p.file(l.PDF), l.Date, true
}

// Due are the dates of the latest editions the night's pre-setting is to
// set, the latest first: those not set as they are laid out now, by the
// script's way layout, or with no PDF.
func (p *Presets) Due(layout string) []string {
	out := []string{}
	for _, date := range p.viewer.Dates(presetDays) {
		ver, done := p.ver(date), false
		for _, l := range p.laid.ForDate(date) {
			done = done || (l.Ver == ver && l.Layout == layout && p.made(l.PDF))
		}
		if !done {
			out = append(out, date)
		}
	}
	return out
}

// prune drops the pages and PDFs of the editions before the latest
// presetDays.
func (p *Presets) prune() {
	dates := p.viewer.Dates(presetDays)
	if len(dates) < presetDays {
		return
	}
	var keys []string
	for _, l := range p.laid.Before(dates[len(dates)-1]) {
		keys = append(keys, l.Key)
		if l.PDF != "" {
			os.Remove(p.file(l.PDF))
		}
	}
	p.laid.Drop(keys)
}
