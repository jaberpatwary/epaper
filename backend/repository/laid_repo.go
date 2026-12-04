package repository

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"epaper/backend/domain"
)

// LaidRepository keeps the editions as set at night (ep_laid): one for a
// date, the latest.
type LaidRepository interface {
	Get(key string) (domain.LaidEdition, bool)
	ForDate(date string) []domain.LaidEdition
	// Save keeps l, the date's others dropped.
	Save(l domain.LaidEdition) error
	SetPDF(key, file string) error
	// Before are those of dates before date.
	Before(date string) []domain.LaidEdition
	Drop(keys []string) error
}

type laidRepository struct{ db *gorm.DB }

func NewLaidRepository(db *gorm.DB) LaidRepository { return &laidRepository{db: db} }

func (r *laidRepository) Get(key string) (domain.LaidEdition, bool) {
	var l domain.LaidEdition
	return l, r.db.Where("key = ?", key).First(&l).Error == nil
}

func (r *laidRepository) ForDate(date string) []domain.LaidEdition {
	var out []domain.LaidEdition
	r.db.Select("key", "date", "ver", "layout", "pdf", "created_at").Where("date = ?", date).Find(&out)
	return out
}

func (r *laidRepository) Save(l domain.LaidEdition) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("date = ? AND key <> ?", l.Date, l.Key).Delete(&domain.LaidEdition{}).Error; err != nil {
			return err
		}
		return tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "key"}},
			DoUpdates: clause.AssignmentColumns([]string{"date", "ver", "layout", "pages", "pdf", "created_at"})}).Create(&l).Error
	})
}

func (r *laidRepository) SetPDF(key, file string) error {
	return r.db.Model(&domain.LaidEdition{}).Where("key = ?", key).Update("pdf", file).Error
}

func (r *laidRepository) Before(date string) []domain.LaidEdition {
	var out []domain.LaidEdition
	r.db.Select("key", "date", "pdf").Where("date < ?", date).Find(&out)
	return out
}

func (r *laidRepository) Drop(keys []string) error {
	if len(keys) == 0 {
		return nil
	}
	return r.db.Where("key IN ?", keys).Delete(&domain.LaidEdition{}).Error
}
