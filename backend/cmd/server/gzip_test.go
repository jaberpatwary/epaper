package main

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// The pages go gzipped to a browser that takes it; photos, parts of a file
// and browsers that do not take gzip get them as they are.
func TestGzipText(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(gzipText)
	page := strings.Repeat("<p>The Daily Star e-paper.</p>", 2000)
	r.GET("/page", func(c *gin.Context) { c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(page)) })
	r.GET("/photo", func(c *gin.Context) { c.Data(http.StatusOK, "image/jpeg", []byte("JPEGDATA")) })
	r.GET("/gone", func(c *gin.Context) { c.Status(http.StatusNotModified) })

	get := func(path, ae string, h map[string]string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		if ae != "" {
			req.Header.Set("Accept-Encoding", ae)
		}
		for k, v := range h {
			req.Header.Set(k, v)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}

	w := get("/page", "gzip, deflate, br", nil)
	if w.Header().Get("Content-Encoding") != "gzip" || !strings.Contains(w.Header().Get("Vary"), "Accept-Encoding") {
		t.Fatalf("page not gzipped: %v", w.Header())
	}
	zr, err := gzip.NewReader(w.Body)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(zr)
	if string(body) != page {
		t.Errorf("the page gzipped reads %d bytes, want %d", len(body), len(page))
	}
	if w.Body.Len() >= len(page)/10 {
		t.Errorf("gzipped %d bytes of %d", w.Body.Len(), len(page))
	}
	for _, c := range []struct {
		path, ae string
		h        map[string]string
	}{
		{"/page", "", nil}, {"/page", "gzip;q=0", nil}, {"/page", "gzip", map[string]string{"Range": "bytes=0-99"}},
		{"/photo", "gzip", nil}, {"/gone", "gzip", nil},
	} {
		if w := get(c.path, c.ae, c.h); w.Header().Get("Content-Encoding") != "" {
			t.Errorf("%s (Accept-Encoding %q, %v) gzipped", c.path, c.ae, c.h)
		}
	}
	if w := get("/page", "identity", nil); w.Body.String() != page {
		t.Error("the page as it is differs")
	}
}
