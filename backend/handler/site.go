// Package handler is the e-paper's web side: its routes under /epaper, its
// pages drawn from frontend/templates, its files served from
// frontend/static, the readers' cookies and forms. What it shows comes from
// the usecases.
package handler

import (
	"context"
	"fmt"
	"html/template"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"epaper/backend/domain"
	"epaper/backend/gateway"
	"epaper/backend/usecase"
)

// Where the e-paper's pages and files are kept, from the e-paper's own
// folder (the server runs there; its Docker image keeps the same layout).
var (
	TemplateDir = "frontend/templates"
	StaticDir   = "frontend/static"
)

type site struct {
	viewer      *usecase.Viewer
	accounts    *usecase.Accounts
	images      *gateway.EPImages
	presets     *usecase.Presets
	presetToken string // the night's pre-setting's (EPAPER_PRESET_TOKEN; "": none)
	tpl         *template.Template
}

// Mount adds the e-paper (/epaper), its readers' panel and its files
// (/epaper/static); presetToken is what the night's pre-setting carries
// (preset.go).
func Mount(r *gin.Engine, viewer *usecase.Viewer, accounts *usecase.Accounts, images *gateway.EPImages, presets *usecase.Presets, presetToken string) error {
	tpl, err := template.New("").Funcs(funcs()).ParseGlob(TemplateDir + "/*.html")
	if err != nil {
		return fmt.Errorf("epaper: templates: %w", err)
	}
	s := &site{viewer: viewer, accounts: accounts, images: images, presets: presets, presetToken: presetToken, tpl: tpl}
	r.Static("/epaper/static", StaticDir)
	r.GET("/epaper", s.epaperHome)
	r.GET("/epaper/", s.epaperHome)
	r.GET("/epaper/DhakaEdition", s.epaper)
	r.GET("/epaper/faq", s.epaperFAQ)
	r.GET("/epaper/popular", s.epaperPopular)
	r.GET("/epaper/export", s.epaperExport)
	r.POST("/epaper/read/:id", s.epaperRead)
	// The readers' panel (accounts.go).
	r.GET("/epaper/login", s.signInPage)
	r.POST("/epaper/login", s.signInPost)
	r.POST("/epaper/logout", s.signOutPost)
	r.GET("/epaper/register", s.signUpPage)
	r.POST("/epaper/register", s.signUpPost)
	r.GET("/epaper/forgot", s.forgotPage)
	r.POST("/epaper/forgot", s.forgotPost)
	r.GET("/epaper/reset", s.resetPage)
	r.POST("/epaper/reset", s.resetPost)
	r.GET("/epaper/subscribe", s.subscribePage)
	r.POST("/epaper/subscribe", s.subscribePost)
	r.GET("/epaper/auth/:provider", s.oauthStart)
	r.GET("/epaper/auth/:provider/callback", s.oauthCallback)
	// A signed-in reader's own pages (readerpages.go).
	r.GET("/epaper/profile", s.profilePage)
	r.POST("/epaper/profile", s.profilePost)
	r.GET("/epaper/password", s.passwordPage)
	r.POST("/epaper/password", s.passwordPost)
	r.GET("/epaper/favourites", s.favouritesPage)
	r.POST("/epaper/fav/:id", s.favPost)
	r.GET("/epaper/editor", s.editorNotes) // the AI night editor's notes, this computer only
	r.GET("/epaper/img", s.images.Serve)   // the e-paper's photos, made smaller
	r.GET("/epaper/photo", s.photo)        // a story's photo to save ("Dload Image")
	// The editions as set at night, and their PDFs (preset.go).
	r.GET("/epaper/laid", s.laidGet)
	r.POST("/epaper/laid", s.laidPost)
	r.GET("/epaper/pdf", s.pdfGet)
	r.HEAD("/epaper/pdf", s.pdfGet)
	r.POST("/epaper/pdf", s.pdfPost)
	r.GET("/epaper/preset/due", s.presetDue)
	r.NoRoute(s.notFound) // the e-paper has the whole server to itself
	return nil
}

// render draws a page of the e-paper: with HomeURL, where its menu's "Home"
// goes, unless the page says.
func (s *site) render(c *gin.Context, code int, name string, data map[string]any) {
	if data == nil {
		data = map[string]any{}
	}
	if _, ok := data["HomeURL"]; !ok {
		data["HomeURL"] = s.homeURL()
	}
	c.Header("Content-Type", "text/html; charset=utf-8")
	c.Status(code)
	if err := s.tpl.ExecuteTemplate(c.Writer, name, data); err != nil {
		log.Printf("[epaper] %s: %v", name, err)
	}
}

// homeURL is where "Home" goes: The Daily Star's own site for the Daily Star
// edition; for a copy's own edition, the news portal its stories are from.
func (s *site) homeURL() string {
	if s.viewer.DS() {
		return domain.DSSite + "/"
	}
	return "/en/"
}

// photo is a story's photo for the reader to save ("Dload Image").
func (s *site) photo(c *gin.Context) {
	if !s.allowed(c, false) {
		return
	}
	s.images.Download(c)
}

func (s *site) notFound(c *gin.Context) {
	s.render(c, http.StatusNotFound, "ep_error.html", map[string]any{})
}

// epaperURL is the address of an edition's page, as The Daily Star's
// e-paper has it (view 2: the page with the story beside it).
func epaperURL(date string, page, view int) string {
	t, _ := time.Parse("2006-01-02", date)
	return fmt.Sprintf("/epaper/DhakaEdition?eid=1&edate=%s&pgid=%d&view=%d", url.QueryEscape(t.Format("02/01/2006")), page, view)
}

func (s *site) epaperHome(c *gin.Context) {
	if !s.allowed(c, true) {
		return
	}
	ed, _, err := s.viewer.For("")
	if err != nil {
		s.render(c, http.StatusOK, "en_epaper.html", s.withReader(c, map[string]any{"NoEdition": true, "View": 1, "Page": 1}))
		return
	}
	to := epaperURL(ed.Date, 1, 2)
	// Today's edition not there yet (its midnight's laying out not done, the
	// computer off at midnight): the latest, which says so.
	if today := time.Now().In(domain.Dhaka).Format("2006-01-02"); ed.Date < today {
		to += "&asked=" + today
	}
	c.Redirect(http.StatusFound, to)
}

// askedFor is what an edition shown in the place of one asked for that is
// not there (asked, the day's date) says: the day asked for; whether it is
// today, a day to come, or one before the first edition; its address once it
// is there. Nothing, when the day asked for has its edition or one before it.
func (s *site) askedFor(asked, shown string, view int) map[string]any {
	day, err := time.ParseInLocation("2006-01-02", asked, domain.Dhaka)
	if err != nil {
		return nil
	}
	if asked = day.Format("2006-01-02"); asked == shown {
		return nil
	}
	today := time.Now().In(domain.Dhaka).Format("2006-01-02")
	out := map[string]any{"Asked": day, "AskedToday": asked == today, "AskedLater": asked > today}
	ed, _, err := s.viewer.For(asked)
	switch {
	case err != nil:
		out["AskedEarlier"] = true
	case asked < shown:
		return nil
	case ed.Date == asked:
		out["AskedURL"] = epaperURL(asked, 1, view)
	}
	return out
}

// withReader adds the reader signed in (and the form token, to sign out)
// to an e-paper page's data.
func (s *site) withReader(c *gin.Context, data map[string]any) map[string]any {
	if r := s.reader(c); r != nil {
		data["Reader"], data["Token"] = r, s.csrf(c)
		if u := s.accounts.PaidUntil(r); !u.IsZero() {
			data["Until"] = u.In(domain.Dhaka)
		}
	}
	return data
}

func (s *site) epaper(c *gin.Context) {
	if !s.allowed(c, true) {
		return
	}
	date := ""
	if t, err := time.Parse("02/01/2006", c.Query("edate")); err == nil {
		date = t.Format("2006-01-02")
	}
	ed, pages, err := s.viewer.For(date)
	if err != nil {
		// A day before the first edition: the first, which says so.
		if dates := s.viewer.Dates(366); date != "" && len(dates) > 0 {
			c.Redirect(http.StatusFound, epaperURL(domain.Last(dates), 1, 2)+"&asked="+date)
			return
		}
		s.render(c, http.StatusOK, "en_epaper.html", s.withReader(c, map[string]any{"NoEdition": true, "View": 1, "Page": 1}))
		return
	}
	if date != "" && ed.Date != date {
		// (The latest before it, which says the one asked for is not there.)
		c.Redirect(http.StatusFound, epaperURL(ed.Date, 1, 2)+"&asked="+date)
		return
	}
	pg, _ := strconv.Atoi(c.DefaultQuery("pgid", "1"))
	if pg < 1 || pg > len(pages) {
		pg = 1
	}
	view, _ := strconv.Atoi(c.DefaultQuery("view", "2"))
	if view != 1 {
		view = 2 // the page with the story clip beside it, as The Daily Star opens
	}
	// Every story on every page, for the page drawings and the pop-ups.
	drawn, groups, main, ids := s.viewer.Draw(ed.Date, pages)
	dates := s.viewer.Dates(366)
	day, _ := time.ParseInLocation("2006-01-02", ed.Date, domain.Dhaka)
	data := map[string]any{
		"Date": ed.Date, "Day": day, "Pages": drawn, "Groups": groups, "Page": pg, "View": view, "Dates": dates,
		"PrevDate": domain.Neighbour(dates, ed.Date, 1), "NextDate": domain.Neighbour(dates, ed.Date, -1),
		"MinDate": domain.Last(dates), "MaxDate": domain.First(dates), "AID": c.Query("aid"),
		"Ticker": s.viewer.Ticker(), "BanglaDate": domain.BanglaDate(day), "PageCount": main,
		"InDesign": onThisComputer(c.Request), "DS": s.viewer.DS(), "Favs": s.accounts.FavouriteIDs(s.reader(c), ids),
		// The pages as laid out (the night's pre-setting keeps the pages it
		// set by it), the script's way of setting them, whether this is the
		// pre-setting itself.
		"Ver": usecase.EditionVer(ed.Date, pages), "JSLayout": jsLayout, "Keep": s.presetter(c),
	}
	for k, v := range s.askedFor(c.Query("asked"), ed.Date, view) {
		data[k] = v
	}
	s.render(c, http.StatusOK, "en_epaper.html", s.withReader(c, data))
}

// onThisComputer tells whether the page was asked for by a browser on the
// computer the e-paper runs on (http://localhost:8083, http://127.0.0.1:8083).
// Only there does the e-paper have its Id button: the InDesign bridge that
// button talks to runs on that computer (epaper/indd-bridge), and the hosted
// site leaves it out. On Render (which sets RENDER=true) it is never shown,
// whatever Host its proxy passes on.
func onThisComputer(r *http.Request) bool {
	if os.Getenv("RENDER") != "" {
		return false
	}
	host := r.Host
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	host = strings.Trim(host, "[]")
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// epaperRead counts one opening of an e-paper story (the reader's browser
// sends it when a story is opened), for "Most Popular Article".
func (s *site) epaperRead(c *gin.Context) {
	if !s.allowed(c, false) {
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	date := c.Query("date")
	if _, derr := time.Parse("2006-01-02", date); err != nil || derr != nil {
		c.Status(http.StatusBadRequest)
		return
	}
	if err := s.viewer.CountRead(date, id.String()); err != nil {
		c.Status(http.StatusNotFound)
		return
	}
	c.Status(http.StatusNoContent)
}

// epaperPopular lists a day's most opened e-paper stories (then the order
// they were printed in, while few have been read).
func (s *site) epaperPopular(c *gin.Context) {
	if !s.allowed(c, false) {
		return
	}
	if !s.viewer.DS() && s.popularFromMirror(c) { // a copy shows the hosted site's list
		return
	}
	c.JSON(http.StatusOK, s.viewer.Popular(c.Query("date")))
}

// popularFromMirror hands on the hosted site's "Most Popular Article", so a
// copy shows the same list; false when this is no copy or it cannot be had.
func (s *site) popularFromMirror(c *gin.Context) bool {
	base := s.viewer.MirrorBase()
	if base == "" {
		return false
	}
	u := base + "/epaper/popular"
	if d := c.Query("date"); d != "" {
		u += "?date=" + url.QueryEscape(d)
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return false
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return false
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil || res.StatusCode != http.StatusOK {
		return false
	}
	c.Data(http.StatusOK, "application/json; charset=utf-8", body)
	return true
}

// epaperExport hands out an edition (the latest, or the one of ?date=) with
// every story on its pages and the page plans they are set on.
func (s *site) epaperExport(c *gin.Context) {
	out, err := s.viewer.Export(c.Query("date"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "no edition"})
		return
	}
	c.Header("Cache-Control", "public, max-age=120")
	c.JSON(http.StatusOK, out)
}

// epaperFAQ answers readers' questions about the e-paper.
func (s *site) epaperFAQ(c *gin.Context) {
	s.render(c, http.StatusOK, "en_epaper_faq.html", map[string]any{})
}

// editorNotes is the AI editor's work on an edition, on this computer
// only (/epaper/editor?date=2026-11-28; the latest without a date): the
// stories it put on other desks, the front and back pages it chose, the
// problems it found.
func (s *site) editorNotes(c *gin.Context) {
	if !s.viewer.DS() || !onThisComputer(c.Request) {
		s.notFound(c)
		return
	}
	n := s.viewer.Notes(c.Query("date"))
	data := map[string]any{"Dates": n.Dates}
	if n.Found {
		data["Note"], data["Front"], data["Back"], data["Moved"], data["Issues"] = n.Note, n.Front, n.Back, n.Moved, n.Issues
	}
	s.accountPage(c, http.StatusOK, "en_ep_editor.html", data)
}
