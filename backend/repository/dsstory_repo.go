package repository

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"epaper/backend/domain"
)

// DSStoryRepository is The Daily Star's stories as read from its website
// (ds_stories) and their places on its home page (ds_ranks).
type DSStoryRepository interface {
	ByIDs(ids []string) []domain.DSStory
	// Titles is the stories' id, title, desk and address only.
	Titles(ids []string) []domain.DSStory
	Exists(id string) bool
	Photos(ids []string) []string
	// MarkStockPhotos marks each story whose photo is the site's stock
	// picture by stock (given whether the site gave that photo to stories
	// days apart: domain.DSReused); it returns how many are, and how many
	// marks changed.
	MarkStockPhotos(stock func(photo, caption string, published time.Time, reused bool) bool) (int, int)
	// Between is the stories with text published from..to, not videos,
	// oldest first.
	Between(from, to time.Time) []domain.DSStory
	// Before is the latest n stories with text published before t, not
	// videos.
	Before(t time.Time, n int) []domain.DSStory
	// LatestOfDesks is each desk's latest n stories with text published
	// before t, not videos, however old.
	LatestOfDesks(t time.Time, n int) []domain.DSStory
	// Since is the stories published since t, not videos, oldest first.
	Since(t time.Time) []domain.DSStory
	// Latest is the n newest stories with text, not videos (the breaking
	// news of the Daily Star edition).
	Latest(n int) []domain.DSStory
	KnownURLs(urls []string) map[string]bool
	CountDesk(desk string, since time.Time) int
	ReadByOlderRules(rules, n int) []domain.DSStory
	// SetText keeps a story's text cleaned by newer rules, and their version.
	SetText(id uuid.UUID, body string, chars, rules int)
	Create(s *domain.DSStory) error
	Save(s *domain.DSStory) error
	SetRules(id uuid.UUID, rules int)
	// ForDesks is every story's address, byline, title, lede and desks.
	ForDesks() []domain.DSStory
	SetDesk(id uuid.UUID, desk string, sure bool)
	// SetEditorDesk is the AI editor's desk for a story: it stands.
	SetEditorDesk(id uuid.UUID, desk string)

	Ranks(urls []string) map[string]domain.DSRank
	// AddHomeSample adds one reading of the home page to the ranks.
	AddHomeSample(rows []domain.DSRank) error
}

type dsStoryRepository struct{ db *gorm.DB }

// NewDSStoryRepository is the Daily Star's stories kept.
func NewDSStoryRepository(db *gorm.DB) DSStoryRepository { return &dsStoryRepository{db: db} }

func (r *dsStoryRepository) ByIDs(ids []string) []domain.DSStory {
	var list []domain.DSStory
	if len(ids) > 0 {
		r.db.Where("id IN ?", ids).Find(&list)
	}
	return list
}

func (r *dsStoryRepository) Titles(ids []string) []domain.DSStory {
	var list []domain.DSStory
	if len(ids) > 0 {
		r.db.Select("id", "title", "desk", "url").Where("id IN ?", ids).Find(&list)
	}
	return list
}

func (r *dsStoryRepository) Exists(id string) bool {
	var n int64
	r.db.Model(&domain.DSStory{}).Where("id = ?", id).Count(&n)
	return n > 0
}

func (r *dsStoryRepository) Photos(ids []string) []string {
	var urls []string
	if len(ids) > 0 {
		r.db.Model(&domain.DSStory{}).Where("id IN ? AND photo <> '' AND NOT stock_photo", ids).Pluck("photo", &urls)
	}
	return urls
}

func (r *dsStoryRepository) MarkStockPhotos(stock func(photo, caption string, published time.Time, reused bool) bool) (int, int) {
	var rows []struct {
		ID           uuid.UUID
		Photo        string
		PhotoCaption string
		PublishedAt  time.Time
		StockPhoto   bool
	}
	r.db.Model(&domain.DSStory{}).Select("id", "photo", "photo_caption", "published_at", "stock_photo").Where("photo <> ''").Find(&rows)
	photos, days := make([]string, len(rows)), make([]time.Time, len(rows))
	for i, x := range rows {
		photos[i], days[i] = x.Photo, x.PublishedAt
	}
	reused := domain.DSReused(photos, days)
	var on, off []uuid.UUID
	n := 0
	for _, x := range rows {
		s := stock(x.Photo, x.PhotoCaption, x.PublishedAt, reused[x.Photo])
		if s {
			n++
		}
		switch {
		case s && !x.StockPhoto:
			on = append(on, x.ID)
		case !s && x.StockPhoto:
			off = append(off, x.ID)
		}
	}
	for _, set := range []struct {
		ids []uuid.UUID
		v   bool
	}{{on, true}, {off, false}} {
		for i := 0; i < len(set.ids); i += 500 {
			r.db.Model(&domain.DSStory{}).Where("id IN ?", set.ids[i:min(i+500, len(set.ids))]).Update("stock_photo", set.v)
		}
	}
	return n, len(on) + len(off)
}

func (r *dsStoryRepository) Between(from, to time.Time) []domain.DSStory {
	var list []domain.DSStory
	r.db.Where("published_at >= ? AND published_at < ? AND chars > 0 AND desk <> ?", from, to, domain.DeskVideo).
		Order("published_at").Find(&list)
	return list
}

func (r *dsStoryRepository) Before(t time.Time, n int) []domain.DSStory {
	var list []domain.DSStory
	r.db.Where("published_at < ? AND chars > 0 AND desk <> ?", t, domain.DeskVideo).
		Order("published_at desc").Limit(n).Find(&list)
	return list
}

func (r *dsStoryRepository) LatestOfDesks(t time.Time, n int) []domain.DSStory {
	var desks []string
	r.db.Model(&domain.DSStory{}).Where("published_at < ? AND chars > 0 AND desk <> ?", t, domain.DeskVideo).
		Distinct("desk").Pluck("desk", &desks)
	var out []domain.DSStory
	for _, d := range desks {
		var list []domain.DSStory
		r.db.Where("desk = ? AND published_at < ? AND chars > 0", d, t).Order("published_at desc").Limit(n).Find(&list)
		out = append(out, list...)
	}
	return out
}

func (r *dsStoryRepository) Since(t time.Time) []domain.DSStory {
	var list []domain.DSStory
	r.db.Where("published_at >= ? AND desk <> ?", t, domain.DeskVideo).Order("published_at").Find(&list)
	return list
}

func (r *dsStoryRepository) KnownURLs(urls []string) map[string]bool {
	known := map[string]bool{}
	if len(urls) == 0 {
		return known
	}
	var have []string
	r.db.Model(&domain.DSStory{}).Where("url IN ?", urls).Pluck("url", &have)
	for _, u := range have {
		known[u] = true
	}
	return known
}

func (r *dsStoryRepository) CountDesk(desk string, since time.Time) int {
	var n int64
	r.db.Model(&domain.DSStory{}).Where("desk = ? AND chars > 0 AND published_at > ?", desk, since).Count(&n)
	return int(n)
}

func (r *dsStoryRepository) ReadByOlderRules(rules, n int) []domain.DSStory {
	var list []domain.DSStory
	// (A story kept before the rules had a version has none: NULL.)
	r.db.Where("(rules IS NULL OR rules < ?) AND desk <> ?", rules, domain.DeskVideo).Order("published_at desc").Limit(n).Find(&list)
	return list
}

func (r *dsStoryRepository) SetText(id uuid.UUID, body string, chars, rules int) {
	r.db.Model(&domain.DSStory{}).Where("id = ?", id).Updates(map[string]any{"body": body, "chars": chars, "rules": rules})
}

func (r *dsStoryRepository) Create(s *domain.DSStory) error { return r.db.Create(s).Error }

func (r *dsStoryRepository) Save(s *domain.DSStory) error { return r.db.Save(s).Error }

func (r *dsStoryRepository) SetRules(id uuid.UUID, rules int) {
	r.db.Model(&domain.DSStory{}).Where("id = ?", id).Update("rules", rules)
}

func (r *dsStoryRepository) ForDesks() []domain.DSStory {
	var list []domain.DSStory
	r.db.Select("id", "path", "byline", "title", "lede", "desk", "desk_sure", "desk_ai").Find(&list)
	return list
}

func (r *dsStoryRepository) SetDesk(id uuid.UUID, desk string, sure bool) {
	r.db.Model(&domain.DSStory{}).Where("id = ?", id).Updates(map[string]any{"desk": desk, "desk_sure": sure})
}

func (r *dsStoryRepository) SetEditorDesk(id uuid.UUID, desk string) {
	r.db.Model(&domain.DSStory{}).Where("id = ?", id).Updates(map[string]any{"desk": desk, "desk_sure": true, "desk_ai": desk})
}

func (r *dsStoryRepository) Ranks(urls []string) map[string]domain.DSRank {
	ranks := map[string]domain.DSRank{}
	if len(urls) == 0 {
		return ranks
	}
	var rl []domain.DSRank
	r.db.Where("url IN ?", urls).Find(&rl)
	for _, x := range rl {
		ranks[x.URL] = x
	}
	return ranks
}

func (r *dsStoryRepository) AddHomeSample(rows []domain.DSRank) error {
	return r.db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "url"}},
		DoUpdates: clause.Assignments(map[string]any{
			"best":      gorm.Expr("LEAST(ds_ranks.best, EXCLUDED.best)"),
			"seen":      gorm.Expr("ds_ranks.seen + 1"),
			"score":     gorm.Expr("ds_ranks.score + EXCLUDED.score"),
			"pick":      gorm.Expr("ds_ranks.pick OR EXCLUDED.pick"),
			"last_seen": gorm.Expr("EXCLUDED.last_seen"),
		}),
	}).Create(&rows).Error
}

// EditorNoteRepository is the AI night editor's notes on each edition
// (ds_editor_notes).
type EditorNoteRepository interface {
	// Get is a day's note ("": the latest).
	Get(date string) (domain.DSEditorNote, bool)
	Dates(limit int) []string
	// SaveChoices keeps the editor's choices before the layout: the desks
	// it set, the front and back pages.
	SaveChoices(note domain.DSEditorNote) error
	// SaveReview keeps its reading of the laid-out edition.
	SaveReview(note domain.DSEditorNote) error
}

type editorNoteRepository struct{ db *gorm.DB }

// NewEditorNoteRepository is the AI editor's notes kept.
func NewEditorNoteRepository(db *gorm.DB) EditorNoteRepository { return &editorNoteRepository{db: db} }

func (r *editorNoteRepository) Get(date string) (domain.DSEditorNote, bool) {
	var note domain.DSEditorNote
	q := r.db.Order("date desc")
	if date != "" {
		q = q.Where("date = ?", date)
	}
	return note, q.First(&note).Error == nil
}

func (r *editorNoteRepository) Dates(limit int) []string {
	var dates []string
	r.db.Model(&domain.DSEditorNote{}).Order("date desc").Limit(limit).Pluck("date", &dates)
	return dates
}

func (r *editorNoteRepository) SaveChoices(note domain.DSEditorNote) error {
	return r.db.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "date"}}, DoUpdates: clause.AssignmentColumns([]string{"model", "front", "back", "desks", "updated_at"})}).Create(&note).Error
}

func (r *editorNoteRepository) SaveReview(note domain.DSEditorNote) error {
	return r.db.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "date"}}, DoUpdates: clause.AssignmentColumns([]string{"issues", "reviewed", "model", "updated_at"})}).Create(&note).Error
}

func (r *dsStoryRepository) Latest(n int) []domain.DSStory {
	var list []domain.DSStory
	r.db.Where("chars > 0 AND desk <> ?", domain.DeskVideo).Order("published_at desc").Limit(n).Find(&list)
	return list
}
