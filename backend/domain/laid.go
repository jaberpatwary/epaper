package domain

import (
	"strings"
	"time"
)

// LaidEdition is an edition's pages as a browser on this computer set them
// at night (the pre-setting: tools/preset.ps1), given to every reader, so an
// edition opens at once the first time too; with the edition's PDF made
// then. Key is the pages' name as the browser makes it (epaper.js laidKey:
// the date, the pages' own markup, the script's way of setting them); Ver
// names the edition's pages as laid out when they were set (EditionVer);
// Layout is the script's way (its data-layout).
type LaidEdition struct {
	Key       string `gorm:"size:200;primaryKey"`
	Date      string `gorm:"size:10;index"`
	Ver       string `gorm:"size:40"`
	Layout    string `gorm:"size:20"`
	Pages     string `gorm:"type:text"` // JSON: each page's markup, as set
	PDF       string `gorm:"size:300"`  // the edition's PDF, a file of the e-paper's data ("" none yet)
	CreatedAt time.Time
}

func (LaidEdition) TableName() string { return "ep_laid" }

// LaidKeyOf tells a pages' name is one of a date's (it begins with it).
func LaidKeyOf(key, date string) bool {
	return len(key) > len(date)+1 && len(key) <= 200 && strings.HasPrefix(key, date+":") && !strings.ContainsAny(key, "/\\\r\n")
}
