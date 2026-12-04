package gateway

import (
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	imgdraw "image/draw"
	_ "image/gif" // the site's photos: JPEG, PNG and now and then GIF
	"image/jpeg"
	_ "image/png"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"epaper/backend/domain"
)

// epImgWidths are the widths a photo is made in.
var epImgWidths = []int{1000, 300}

type EPImages struct {
	dir    string
	client *http.Client
	mu     sync.Mutex
	busy   map[string]*sync.WaitGroup
	failed map[string]time.Time // photos that could not be made (a format not read here: WebP, AVIF), when
	slots  chan struct{}        // two photos made at a time: the server keeps answering pages meanwhile
}

// epImgRetry is how long a photo that could not be made is sent from the
// site as it is, before it is tried again (each try fetches it whole).
const epImgRetry = 6 * time.Hour

func NewEPImages(dir string) *EPImages {
	if dir == "" {
		dir = "data/images"
	}
	return &EPImages{dir: filepath.Join(dir, "epaper"), client: &http.Client{Timeout: 40 * time.Second},
		busy: map[string]*sync.WaitGroup{}, failed: map[string]time.Time{}, slots: make(chan struct{}, 2)}
}

// gaveUp: the photo could not be made a little while ago.
func (e *EPImages) gaveUp(u string) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	at, ok := e.failed[u]
	return ok && time.Since(at) < epImgRetry
}

func (e *EPImages) path(u string, w int) string {
	h := sha1.Sum([]byte(u))
	k := hex.EncodeToString(h[:])
	return filepath.Join(e.dir, k[:2], k+"-"+strconv.Itoa(w)+".jpg")
}

// serve is /epaper/img: the photo made w wide, from the disk, made now if
// it is not there yet; the site's own photo when it cannot be (a format
// not read here).
func (e *EPImages) Serve(c *gin.Context) {
	u, w := c.Query("u"), domain.Atoi(c.Query("w"))
	ok := false
	for _, x := range epImgWidths {
		ok = ok || x == w
	}
	if !ok || !domain.EPImgHost(u) {
		c.Status(http.StatusBadRequest)
		return
	}
	p := e.path(u, w)
	if _, err := os.Stat(p); err != nil {
		// (One that could not be made goes from the site at once: it is not
		// fetched whole again for every page that shows it.)
		if e.gaveUp(u) {
			c.Header("Cache-Control", "public, max-age=3600")
			c.Redirect(http.StatusFound, u)
			return
		}
		if err := e.make(u); err != nil {
			log.Printf("[epaper] photo %s: %v", u, err)
			e.mu.Lock()
			e.failed[u] = time.Now()
			e.mu.Unlock()
			c.Header("Cache-Control", "public, max-age=3600")
			c.Redirect(http.StatusFound, u)
			return
		}
	}
	c.Header("Cache-Control", "public, max-age=31536000, immutable")
	c.File(p)
}

// photoTypes are the photos a story's "Dload Image" hands out, by their
// type, with the ending their file is given.
var photoTypes = map[string]string{"image/jpeg": ".jpg", "image/png": ".png", "image/gif": ".gif", "image/webp": ".webp", "image/avif": ".avif"}

// fileName keeps of a name only what any computer takes in a file's name.
var fileName = regexp.MustCompile(`[^A-Za-z0-9_-]+`)

// Download is /epaper/photo: a story's photo as the site has it, sent to be
// saved, not shown (the story's "Dload Image"), named name (its letters,
// digits, - and _): in any format, also one not made smaller here (WebP);
// should the site not give it, the copy made here, 1000 wide.
func (e *EPImages) Download(c *gin.Context) {
	u := c.Query("u")
	if !domain.EPImgHost(u) {
		c.Status(http.StatusBadRequest)
		return
	}
	name := strings.Trim(fileName.ReplaceAllString(c.Query("name"), "-"), "-")
	if name == "" {
		name = "DailyStar-photo"
	}
	if len(name) > 120 {
		name = name[:120]
	}
	attach := func(ext string) {
		c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s%s"`, name, ext))
		c.Header("Cache-Control", "private, max-age=3600")
	}
	req, err := http.NewRequestWithContext(c.Request.Context(), http.MethodGet, u, nil)
	if err == nil {
		req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/122.0.0.0 Safari/537.36")
		req.Header.Set("Accept", "image/avif,image/webp,image/jpeg,image/png,image/*;q=0.8")
		if res, err := e.client.Do(req); err == nil {
			defer res.Body.Close()
			ct := strings.ToLower(strings.TrimSpace(strings.Split(res.Header.Get("Content-Type"), ";")[0]))
			if ext, ok := photoTypes[ct]; ok && res.StatusCode == http.StatusOK && res.ContentLength <= 25<<20 {
				attach(ext)
				c.DataFromReader(http.StatusOK, res.ContentLength, ct, io.LimitReader(res.Body, 25<<20), nil)
				return
			}
		}
	}
	p := e.path(u, epImgWidths[0])
	if _, err := os.Stat(p); err != nil {
		c.Status(http.StatusBadGateway)
		return
	}
	attach(".jpg")
	c.File(p)
}

// make fetches a photo once and keeps it in every width (one at a time for
// a photo asked for twice at once).
func (e *EPImages) make(u string) error {
	e.mu.Lock()
	if wg, ok := e.busy[u]; ok {
		e.mu.Unlock()
		wg.Wait()
		if _, err := os.Stat(e.path(u, epImgWidths[0])); err != nil {
			return errors.New("not made")
		}
		return nil
	}
	wg := &sync.WaitGroup{}
	wg.Add(1)
	e.busy[u] = wg
	e.mu.Unlock()
	defer func() {
		e.mu.Lock()
		delete(e.busy, u)
		e.mu.Unlock()
		wg.Done()
	}()
	e.slots <- struct{}{}
	defer func() { <-e.slots }()
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/122.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "image/jpeg,image/png,image/gif;q=0.9,*/*;q=0.1")
	res, err := e.client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("%s", res.Status)
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, 25<<20))
	if err != nil {
		return err
	}
	src, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return err
	}
	for _, w := range epImgWidths {
		img := src
		if src.Bounds().Dx() > w {
			img = shrink(src, w)
		}
		var b bytes.Buffer
		if err := jpeg.Encode(&b, img, &jpeg.Options{Quality: 82}); err != nil {
			return err
		}
		p := e.path(u, w)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		tmp := p + ".tmp"
		if err := os.WriteFile(tmp, b.Bytes(), 0o644); err != nil {
			return err
		}
		if err := os.Rename(tmp, p); err != nil {
			return err
		}
	}
	return nil
}

// shrink makes an image w wide, each new pixel the mean of those it
// covers (a photo made smaller keeps its detail, without jagged edges).
func shrink(src image.Image, w int) image.Image {
	b := src.Bounds()
	sw, sh := b.Dx(), b.Dy()
	h := max(1, sh*w/sw)
	rgba := image.NewRGBA(image.Rect(0, 0, sw, sh))
	imgdraw.Draw(rgba, rgba.Bounds(), src, b.Min, imgdraw.Src)
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		y0, y1 := y*sh/h, max((y+1)*sh/h, y*sh/h+1)
		for x := 0; x < w; x++ {
			x0, x1 := x*sw/w, max((x+1)*sw/w, x*sw/w+1)
			var r, g, bl, a, n uint32
			for yy := y0; yy < y1; yy++ {
				i := yy*rgba.Stride + x0*4
				for xx := x0; xx < x1; xx++ {
					r += uint32(rgba.Pix[i])
					g += uint32(rgba.Pix[i+1])
					bl += uint32(rgba.Pix[i+2])
					a += uint32(rgba.Pix[i+3])
					n++
					i += 4
				}
			}
			j := y*dst.Stride + x*4
			dst.Pix[j], dst.Pix[j+1], dst.Pix[j+2], dst.Pix[j+3] = uint8(r/n), uint8(g/n), uint8(bl/n), uint8(a/n)
		}
	}
	return dst
}

// warm makes, one after another, the photos an edition shows, so its
// readers find them made.
func (e *EPImages) Warm(urls []string) {
	go func() {
		made := 0
		for _, u := range urls {
			if !domain.EPImgHost(u) {
				continue
			}
			if _, err := os.Stat(e.path(u, epImgWidths[0])); err == nil || e.gaveUp(u) {
				continue
			}
			if err := e.make(u); err == nil {
				made++
			} else {
				e.mu.Lock()
				e.failed[u] = time.Now()
				e.mu.Unlock()
			}
			time.Sleep(300 * time.Millisecond)
		}
		if made > 0 {
			log.Printf("[epaper] %d photos made smaller for the edition", made)
		}
	}()
}
