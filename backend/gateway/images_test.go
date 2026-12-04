package gateway

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// fakeSite answers the requests a test's client makes, in the site's place.
type fakeSite func(*http.Request) (*http.Response, error)

func (f fakeSite) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// "Dload Image" saves a story's photo: the site's own, in any format (WebP
// too, which is not made smaller here), named as asked (what a file's name
// takes); the copy made here when the site does not give it; never another
// site's.
func TestPhotoDownload(t *testing.T) {
	gin.SetMode(gin.TestMode)
	e := NewEPImages(t.TempDir())
	photo := "https://www.thedailystar.net/sites/default/files/2026-12/fire.webp"
	online := true
	e.client = &http.Client{Transport: fakeSite(func(r *http.Request) (*http.Response, error) {
		if !online {
			return nil, errors.New("offline")
		}
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {"image/webp"}}, ContentLength: 4,
			Body: io.NopCloser(strings.NewReader("RIFF")), Request: r}, nil
	})}
	get := func(u, name string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodGet, "/epaper/photo?u="+url.QueryEscape(u)+"&name="+url.QueryEscape(name), nil)
		e.Download(c)
		c.Writer.WriteHeaderNow() // (as gin does after the handler)
		return w
	}
	w := get(photo, "DailyStar_2026-12-04_fire in/../the city")
	if w.Code != http.StatusOK || w.Body.String() != "RIFF" || w.Header().Get("Content-Type") != "image/webp" ||
		w.Header().Get("Content-Disposition") != `attachment; filename="DailyStar_2026-12-04_fire-in-the-city.webp"` {
		t.Errorf("the site's photo: %d %q %q %q", w.Code, w.Body.String(), w.Header().Get("Content-Type"), w.Header().Get("Content-Disposition"))
	}
	// The site not answering: the copy made here.
	online = false
	p := e.path(photo, epImgWidths[0])
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("JPEG"), 0o644); err != nil {
		t.Fatal(err)
	}
	if w := get(photo, ""); w.Code != http.StatusOK || w.Body.String() != "JPEG" ||
		w.Header().Get("Content-Disposition") != `attachment; filename="DailyStar-photo.jpg"` {
		t.Errorf("the copy made here: %d %q %q", w.Code, w.Body.String(), w.Header().Get("Content-Disposition"))
	}
	// No copy either: no photo. Another site's: not fetched.
	if w := get("https://www.thedailystar.net/sites/default/files/2026-12/none.jpg", "x"); w.Code != http.StatusBadGateway {
		t.Errorf("no photo: %d", w.Code)
	}
	if w := get("https://evil.example/x.jpg", "x"); w.Code != http.StatusBadRequest {
		t.Errorf("another site's photo: %d", w.Code)
	}
}
