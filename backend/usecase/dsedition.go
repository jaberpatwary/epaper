package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"epaper/backend/domain"
	"epaper/backend/gateway"
	"epaper/backend/repository"
)

// DSEditions makes the Daily Star edition of each day, at midnight
// (Dhaka), from the stories its website published the day before.
type DSEditions struct {
	editions repository.EditionRepository // ds_editions
	stories  repository.DSStoryRepository
	fetcher  *DSFetcher
	editor   *DSEditor // nil: no AI editor
	plans    *Plans
	images   *gateway.EPImages // nil: the photos are made smaller when first asked for
}

// NewDSEditions makes the editions into editions, from stories as fetcher
// reads them, on plans' page plans; editor and images may be nil.
func NewDSEditions(editions repository.EditionRepository, stories repository.DSStoryRepository, fetcher *DSFetcher,
	editor *DSEditor, plans *Plans, images *gateway.EPImages) *DSEditions {
	return &DSEditions{editions: editions, stories: stories, fetcher: fetcher, editor: editor, plans: plans, images: images}
}

// Start makes each day's edition at midnight (Dhaka): half an hour before,
// the day's stories are read again as the site has them last; at midnight
// the last new ones are read and the edition is laid out, on the Star's
// latest plans of the weekday. When the Star's own plans of the day come
// (in the small hours, epbeta) it is laid out again on them. An edition
// missing (the computer was off at midnight) is made as soon as it is on.
// An edition of a day before, kept from older rules, is laid out again by
// today's (relayOld), one a minute.
func (d *DSEditions) Start() {
	refreshed, warmed, tried := map[string]bool{}, map[string]bool{}, map[string]bool{}
	oldDone := false
	go func() {
		time.Sleep(45 * time.Second)
		for {
			now := time.Now().In(domain.Dhaka)
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Minute)
			d.plans.Ensure(ctx, now)
			date := now.Format("2006-01-02")
			if now.Hour() == 23 && now.Minute() >= 30 && !refreshed[date] {
				refreshed[date] = true
				start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, domain.Dhaka)
				n, err := d.fetcher.Refresh(ctx, start)
				log.Printf("[ds] the day's %d stories read again before midnight (%v)", n, err)
			}
			if why := d.due(date); why != "" {
				d.fetcher.ReadNew(ctx)
				if n, err := d.Build(ctx, now); err != nil {
					log.Printf("[ds] edition %s (%s): %v", date, why, err)
				} else {
					log.Printf("[ds] edition %s laid out (%s): %d pages", date, why, n)
					warmed[date] = false
				}
			} else if !oldDone {
				oldDone = !d.relayOld(ctx, date, tried)
			}
			// The edition's photos are made smaller before its readers come.
			if d.images != nil && !warmed[date] {
				if urls := d.photos(date); len(urls) > 0 {
					warmed[date] = true
					d.images.Warm(urls)
				}
			}
			cancel()
			time.Sleep(time.Minute)
		}
	}()
}

// photos are the photos of the stories an edition prints: their own, and
// those set in their text (a story's Text View shows them).
func (d *DSEditions) photos(date string) []string {
	ed, ok := d.editions.Get(date)
	if !ok {
		return nil
	}
	var pages []domain.EditionPage
	if json.Unmarshal([]byte(ed.Pages), &pages) != nil {
		return nil
	}
	var ids []string
	for _, p := range pages {
		ids = append(ids, p.Stories...)
		ids = append(ids, p.Fillers...)
	}
	urls := d.stories.Photos(ids)
	for _, s := range d.stories.ByIDs(ids) {
		urls = append(urls, domain.DSBodyPhotos(s.Body)...)
	}
	return urls
}

// due says why the day's edition is to be laid out ("" if not): it is
// missing, made by older rules, or made on another day's plans while the
// Star's own of the day are here now.
func (d *DSEditions) due(date string) string {
	ed, ok := d.editions.Get(date)
	if !ok {
		return "new"
	}
	if ed.Layout < domain.DSEditionLayout {
		return "newer rules"
	}
	if domain.HasPrintDay(date) && !domain.OnOwnPlans(ed) {
		return "the day's own page plans"
	}
	return ""
}

// relayOld lays out again by today's rules one edition of a day before
// today laid out by older rules, the latest first: an edition kept as older
// rules laid it out is drawn by today's, whose continuation pages may not
// hold its stories' rest (the 2 December edition lost 114 paragraphs so). It
// is laid out on the Star's own plans of its day, fetched first when they
// are not here yet, and its photos made smaller. Each is tried once a run;
// it tells whether there was one to try.
func (d *DSEditions) relayOld(ctx context.Context, today string, tried map[string]bool) bool {
	for _, date := range d.editions.Dates(366) {
		if date >= today || tried[date] {
			continue
		}
		ed, ok := d.editions.Get(date)
		if !ok || ed.Layout >= domain.DSEditionLayout {
			continue
		}
		tried[date] = true
		day, err := time.ParseInLocation("2006-01-02", date, domain.Dhaka)
		if err != nil {
			return true
		}
		d.plans.Ensure(ctx, day)
		n, err := d.Build(ctx, day)
		if err != nil {
			log.Printf("[ds] edition %s, laid out again (newer rules): %v", date, err)
			return true
		}
		log.Printf("[ds] edition %s laid out again (newer rules): %d pages", date, n)
		if d.images != nil {
			if urls := d.photos(date); len(urls) > 0 {
				d.images.Warm(urls)
			}
		}
		return true
	}
	return false
}

// dsOlderEach is how many of each desk's latest stories an edition may
// print on the desk's page on a day it has nothing new.
const dsOlderEach = 12

// Build lays out the edition of day (Dhaka) from the stories the site
// published the day before, and keeps it; the AI editor (when there is
// one) sets the stories' unsure desks and chooses the front and back pages
// first, and reads the edition after.
func (d *DSEditions) Build(ctx context.Context, day time.Time) (int, error) {
	midnight := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, domain.Dhaka)
	// (The stories read since last are marked too: a stock picture, or one a
	// new story is given again, gets no place on the pages.)
	d.stories.MarkStockPhotos(domain.DSStockPhoto)
	stories := d.stories.Between(midnight.AddDate(0, 0, -1), midnight)
	if len(stories) < 8 {
		return 0, fmt.Errorf("only %d stories of %s read yet", len(stories), midnight.AddDate(0, 0, -1).Format("2 Jan"))
	}
	older := d.stories.Before(midnight.AddDate(0, 0, -1), 400)
	urls := make([]string, 0, len(stories))
	for _, s := range stories {
		urls = append(urls, s.URL)
	}
	ranks := d.stories.Ranks(urls)
	// A story the site put up twice (under two addresses; the print
	// edition's version beside the day's) is printed once, and one the
	// edition before printed (made from the stories of the day before) not
	// again.
	var before []domain.DSStory
	for _, s := range older {
		if !s.PublishedAt.Before(midnight.AddDate(0, 0, -2)) {
			before = append(before, s)
		}
	}
	all := len(stories)
	var twins map[string]string
	stories, twins, ranks = domain.DSTwins(stories, before, ranks)
	if len(twins) > 0 {
		log.Printf("[ds] edition %s: %d of %d stories left out, the same story twice or printed before", midnight.Format("2 Jan"), len(twins), all)
	}
	// A desk with nothing new prints its latest stories, dated, however old
	// (the last few days' 400 stories may hold none of a weekly desk's).
	older = domain.DSOlder(older, d.stories.LatestOfDesks(midnight.AddDate(0, 0, -1), dsOlderEach), stories)
	date := midnight.Format("2006-01-02")
	var picks domain.DSPicks
	if d.editor != nil {
		nf, nb := domain.DSFrontBack(day)
		picks = d.editor.prepare(ctx, date, stories, ranks, nf, nb).Through(twins)
	}
	pages := domain.LayoutDSEdition(stories, older, ranks, day, picks)
	if len(pages) == 0 {
		return 0, errors.New("no pages")
	}
	raw, err := json.Marshal(pages)
	if err != nil {
		return 0, err
	}
	err = d.editions.Upsert(domain.Edition{Date: date, Pages: string(raw), Layout: domain.DSEditionLayout, CreatedAt: time.Now()})
	if err == nil && d.editor != nil {
		d.editor.check(ctx, date, pages, stories, older)
	}
	return len(pages), err
}
