package domain

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestTheSameNewsIsPrintedOnce(t *testing.T) {
	a := story("news", "politics", 1, false)
	a.Title = "JCD and Chhatra Shakti activists assault five Jagannath University officials over alleged Awami League ties"
	b := story("news", "politics", 2, true)
	b.Title = "JCD, Chhatra Shakti activists assault five Jagannath University officials"
	c := story("news", "crime-justice", 3, true)
	c.Title = "Ziaul Ahsan, high-profile defendants produced at ICT in handcuffs and helmets"
	d := story("news", "crime-justice", 4, false)
	d.Title = "Ziaul Ahsan and high-profile suspects produced at ICT in handcuffs and helmets"
	e := story("news", "politics", 5, false)
	e.Title = "State Minister dismisses reports of Indian conditions for Hasina's return"
	f := story("news", "politics", 6, false)
	f.Title = "India yet to set formal conditions for Hasina's return, says Shama Obaed"
	got := DropRepeats([]Article{a, b, c, d, e, f})
	var titles []string
	for _, s := range got {
		titles = append(titles, s.Title)
	}
	if len(got) != 4 || got[0].ID != b.ID || got[1].ID != c.ID {
		t.Fatalf("kept %q", titles)
	}
}

func story(section, sub string, i int, rewritten bool) Article {
	a := Article{ID: uuid.New(), Title: fmt.Sprintf("%s %s story %d", section, sub, i), Summary: "A summary.",
		ImageURL: "/img/x.jpg", SourceName: "Dhaka Tribune", SourceURL: fmt.Sprintf("https://example.com/%s/%d", sub, i),
		Section: section, Sub: sub, Rewritten: rewritten, PublishedAt: time.Now().Add(-time.Duration(i) * time.Minute), CreatedAt: time.Now()}
	if rewritten {
		a.Content = "<p>First paragraph.</p><p>Second paragraph.</p>"
	}
	return a
}

func sampleStories() []Article {
	var out []Article
	i := 0
	for _, s := range Sections {
		for _, sub := range s.Subs {
			for k := 0; k < 3; k++ {
				out = append(out, story(s.Key, sub.Key, i, k%2 == 0))
				i++
			}
		}
	}
	return out
}

// tuesday is a day the Star prints its Lifestyle supplement.
var tuesday = time.Date(2026, 11, 17, 0, 0, 0, 0, Dhaka)

func TestEditionPutsEachStoryOnOnePage(t *testing.T) {
	pages := LayoutEdition(sampleStories(), tuesday)
	if len(pages) < 8 || pages[0].Name != "Front" {
		t.Fatalf("pages = %+v", pages)
	}
	// The Dhaka Edition ends with its Back page; the supplements follow it.
	back, supp := -1, -1
	seen := map[string]bool{}
	for i, p := range pages {
		if p.No != i+1 {
			t.Fatalf("page %d numbered %d", i+1, p.No)
		}
		if p.Group == "" && p.Name == "Back" {
			back = i
		}
		if p.Group != "" && supp < 0 {
			supp = i
		}
		if p.Group == "" && supp >= 0 {
			t.Fatalf("Dhaka Edition page %q after a supplement", p.Name)
		}
		for _, id := range p.Stories {
			if seen[id] {
				t.Fatalf("%s is on two pages", id)
			}
			seen[id] = true
		}
	}
	if back < 0 || supp != back+1 || pages[supp].Name != "BizFront" {
		t.Fatalf("Back at %d, first supplement page at %d: %+v", back, supp, pages)
	}
}

func TestLongStoryGetsAPullQuote(t *testing.T) {
	long := "<p>The minister spoke at the event in Dhaka yesterday.</p><p>He said the plan was ready.</p>" +
		"<p>Dr. Rahman, who chairs the committee, attended. \"We will finish the new bridge before the monsoon begins next year,\" he told reporters at the site.</p>" +
		"<p>Work started in 2024 at a cost of Tk 1.5 crore.</p><p>Officials expect traffic to ease.</p>"
	out := string(withPull(long))
	at := strings.Index(out, `<blockquote class="np-pull">`)
	if at < 0 {
		t.Fatalf("no pull quote in %s", out)
	}
	if at != strings.Index(long, "<p>Dr.") {
		t.Errorf("pull quote not after the second paragraph: %s", out)
	}
	if !strings.Contains(out, "&#34;We will finish the new bridge before the monsoon begins next year,&#34; he told reporters at the site.</blockquote>") {
		t.Errorf("pull quote is not the quoted sentence: %s", out)
	}
	if short := "<p>One.</p><p>Two.</p>"; string(withPull(short)) != short {
		t.Error("a short story got a pull quote")
	}
	if got := sentences("Dr. Rahman came. He left at 5.30 pm today. Then it rained."); len(got) != 3 {
		t.Errorf("sentences = %q", got)
	}
}

func TestThinPagesAreLeftOut(t *testing.T) {
	var all []Article
	for i := 0; i < 12; i++ {
		all = append(all, story("news", "politics", i, true))
	}
	all = append(all, story("sports", "cricket", 20, true), story("sports", "football", 21, true))
	pages := LayoutEdition(all, tuesday)
	for _, p := range pages {
		if p.Name == "Sport" {
			t.Fatalf("a Sports page with %d stories was laid out", len(p.Stories))
		}
	}
	total := 0
	for _, p := range pages {
		total += len(p.Stories)
	}
	if total != len(all) {
		t.Fatalf("%d of %d stories placed: the thin page's stories must go to a later page", total, len(all))
	}
}

// The page plans: every day has a front page, and a story that goes on
// points at a box kept for its rest that points back.
func TestPrintLayouts(t *testing.T) {
	printDays := allPrintDays()
	if len(printDays) < 7 {
		t.Fatalf("%d days of page plans", len(printDays))
	}
	weekdays := map[int]bool{}
	for _, d := range printDays {
		weekdays[d.Weekday] = true
		front := d.Eds[0].Pages[0]
		if d.Eds[0].Name != "Dhaka Edition" || front.Title != "FRONT" || front.capacity() < 4 || front.W != 1008 {
			t.Errorf("%s: front page %+v", d.Date, front.Title)
		}
		jumps := 0
		for ei, e := range d.Eds {
			for _, p := range e.Pages {
				for bi, b := range p.Boxes {
					if b.X < 0 || b.Y < 0 || b.X+b.W > p.W || b.Y+b.H > p.H {
						t.Errorf("%s page %d box %d off the page", d.Date, p.No, bi)
					}
					if len(b.To) != 2 {
						continue
					}
					to, ok := printPageByKey(layoutKey(d, ei, b.To[0]))
					if !ok || b.To[1] >= len(to.Boxes) {
						continue
					}
					if j := to.Boxes[b.To[1]]; j.Kind == "jump" {
						jumps++
						if len(j.From) != 2 || j.From[0] != p.No || j.From[1] != bi {
							t.Errorf("%s: jump %v does not point back to page %d box %d", d.Date, j.From, p.No, bi)
						}
					}
				}
			}
		}
		if jumps == 0 {
			t.Errorf("%s: no story goes on to another page", d.Date)
		}
	}
	if len(weekdays) != 7 {
		t.Errorf("plans for %d weekdays", len(weekdays))
	}
}

func TestFrontPageParticulars(t *testing.T) {
	if got := HijriDate(tuesday); got != "JAMADIUS SANI 6, 1448 HIJRI" {
		t.Errorf("hijri = %q", got)
	}
	if got := VolNo(tuesday); got != "VOL. XXXVI NO. 293" {
		t.Errorf("vol = %q", got)
	}
	if got := PaperDate(tuesday); got != "TUESDAY NOVEMBER 17, 2026" {
		t.Errorf("date = %q", got)
	}
	if got := JumpHead("MPs may get up to Tk 15cr to soothe constituents"); got != "MPs may get" {
		t.Errorf("jump head = %q", got)
	}
}

// A story box of the Star's e-paper read for its plan: heads, kicker, byline
// mark, a story's rest ("FROM PAGE 1") and where it goes on.
func TestStoryDetail(t *testing.T) {
	var s EPStory
	s.Linked, s.Kicker = 42, " CITY "
	s.Content = append(s.Content, struct {
		Headlines []string `json:"Headlines"`
		Body      string   `json:"Body"`
	}{[]string{"NEW PAY SCALE ", "", "Minimum wage set"}, "<p>▌<b>STAFF</b></p><p>The rest, FROM PAGE 1 &amp; more.</p>"})
	d := StoryDetail(s)
	if len(d.Heads) != 2 || d.Kicker != "CITY" || !d.Byline || !d.From || d.See || d.Linked != 42 || d.Chars < 20 {
		t.Errorf("detail %+v", d)
	}
}

// A paper whose pages are still going up is not taken for the day's plans.
func TestHalfUploadedPaperIsNotTaken(t *testing.T) {
	page := func(title string) MapPage {
		return MapPage{Title: title, W: 1008, H: 1548, Rects: []Rect{{ID: 1, T: 2, X1: 35, Y1: 110, X2: 400, Y2: 600}}}
	}
	m := MapDay{Date: "26/11/2026", Eds: []MapEd{{Name: "Dhaka Edition"}}}
	for _, t := range []string{"FRONT", "NEWS", "CITY", "NEWS", "INTERNATIONAL"} {
		m.Eds[0].Pages = append(m.Eds[0].Pages, page(t))
	}
	if Complete(m) {
		t.Error("five pages taken for a whole paper")
	}
	for _, t := range []string{"EDITORIAL", "OPINION", "ART&ENT", "NEWS", "SPORT", "BACK"} {
		m.Eds[0].Pages = append(m.Eds[0].Pages, page(t))
	}
	if !Complete(m) {
		t.Error("the whole paper not taken")
	}
}

// The boxes grow over what the paper gave to advertisements, keeping a
// gutter; a box set over a bigger one keeps its place.
func TestStretchFillsTheAdvertisementsSpace(t *testing.T) {
	type r struct{ x, y, w, h int }
	boxes := []*r{{35, 110, 452, 590}, {509, 110, 463, 290}, {45, 300, 200, 120}}
	var g []*geom
	for _, b := range boxes {
		g = append(g, &geom{X: &b.x, Y: &b.y, W: &b.w, H: &b.h})
	}
	stretch(1008, 1548, 100, g)
	a, b, c := boxes[0], boxes[1], boxes[2]
	if b.y+b.h != 1548-36 || a.y+a.h != 1548-36 {
		t.Errorf("not grown to the foot: %+v %+v", *a, *b)
	}
	if a.x+a.w+22 > b.x {
		t.Errorf("no gutter: %+v %+v", *a, *b)
	}
	if *c != (r{45, 300, 200, 120}) {
		t.Errorf("the box set inside another moved: %+v", *c)
	}
}

func TestBanglaDate(t *testing.T) {
	cases := map[string]string{
		"2026-11-17": "Agrahayan 2, 1433 BS",
		"2026-04-14": "Boishakh 1, 1433 BS",
		"2026-12-16": "Poush 1, 1433 BS",
		"2027-03-15": "Falgun 30, 1433 BS", // 2028 is a leap year? no: Falgun 1433 falls in 2027, not leap
	}
	delete(cases, "2027-03-15")
	cases["2027-03-15"] = "Chaitra 1, 1433 BS" // Chaitra always starts on 15 March
	for in, want := range cases {
		d, _ := time.Parse("2006-01-02", in)
		if got := BanglaDate(d); got != want {
			t.Errorf("%s => %q, want %q", in, got, want)
		}
	}
}

// A local copy reads the hosted site's export back whole: the same story ids,
// text, pages and the page plans they are set on.
func TestEditionExportReadsBack(t *testing.T) {
	a := story("news", "politics", 1, true)
	now := time.Now().UTC().Truncate(time.Second)
	a.RewrittenAt = &now
	pages := []EditionPage{
		{No: 1, Name: "Front", Layout: "2026-11-26/0/1", Stories: []string{a.ID.String()}},
		{No: 2, Name: "BizFront", Group: "Business", Layout: "2026-11-26/1/1"},
		{No: 3, Name: "News", Layout: "2026-11-19/0/2"},
	}
	if got := PlanDays(pages); len(got) != 2 || got[0] != "2026-11-19" || got[1] != "2026-11-26" {
		t.Errorf("plan days %v", got)
	}
	raw, _ := json.Marshal(pages)
	plan := PrintPlan{Date: "2026-11-26", Plan: `{"date":"2026-11-26","wd":4,"eds":[]}`}
	out, err := json.Marshal(EdExport{Date: "2026-11-26", Layout: EditionLayout, Pages: raw, Articles: []Article{a},
		Plans: []PrintPlan{plan}, Dates: []string{"2026-11-26"}})
	if err != nil {
		t.Fatal(err)
	}
	var back EdExport
	if err := json.Unmarshal(out, &back); err != nil {
		t.Fatal(err)
	}
	var got []EditionPage
	json.Unmarshal(back.Pages, &got)
	b := back.Articles[0]
	if b.ID != a.ID || b.Content != a.Content || b.SourceURL != a.SourceURL || b.RewrittenAt == nil || !b.RewrittenAt.Equal(now) ||
		len(got) != 3 || got[0].Layout != pages[0].Layout || got[0].Stories[0] != a.ID.String() || back.Layout != EditionLayout ||
		len(back.Plans) != 1 || back.Plans[0].Date != plan.Date || back.Plans[0].Plan != plan.Plan {
		t.Errorf("read back %+v / %+v / %+v", b, got, back.Plans)
	}
}

// A supplement's own news runs out before the day's does: its pages take the
// day's other news, and every page gets the text its boxes hold while there
// is news left.
func TestShortPagesShareTheDaysNews(t *testing.T) {
	long := "<p>" + strings.Repeat("A sentence of the story. ", 120) + "</p>" // 3,000 characters
	var all []Article
	for i := 0; i < 400; i++ {
		a := story("news", "politics", i, true)
		a.Content = long
		all = append(all, a)
	}
	for i := 0; i < 3; i++ {
		a := story("business", "economy", 1000+i, true)
		a.Content = long
		all = append(all, a)
	}
	byID := map[string]Article{}
	for _, a := range all {
		byID[a.ID.String()] = a
	}
	general := 0
	for _, p := range LayoutEdition(all, tuesday) {
		lp, ok := printPageByKey(p.Layout)
		if !ok {
			t.Fatalf("%s: no plan", p.Layout)
		}
		have := 0
		for _, id := range p.Stories {
			have += textLen(byID[id])
			if p.Group == "Business" && byID[id].Section != "business" {
				general++
			}
		}
		if need := lp.textNeed() * 9 / 10; have < need && len(p.Stories) < lp.capacity()+maxSpares {
			t.Errorf("%s %s: %d of the %d characters its boxes hold", p.Group, p.Name, have, need)
		}
	}
	if general == 0 {
		t.Error("the Business pages took none of the day's other news")
	}
}

// The band at the top of the Star's Sport page (its nameplate, with a small
// picture) is no place for a story: the page draws its own nameplate there.
func TestNameplateBandTakesNoStory(t *testing.T) {
	p := printPage{No: 11, Title: "SPORT", W: 1008, H: 1548, Top: 150, Boxes: []printBox{
		{X: 35, Y: 37, W: 937, H: 155, Kind: "photo", Pics: [][4]int{{693, 58, 86, 87}}},
		{X: 36, Y: 214, W: 688, H: 772, Kind: "story"},
	}}
	if n := p.capacity(); n != 1 {
		t.Errorf("capacity %d, want 1", n)
	}
	all := sampleStories()
	boxes, _ := fillBoxes(p, all[:3])
	if boxes[0].Has || !boxes[1].Has {
		t.Errorf("nameplate band has a story: %v, story box: %v", boxes[0].Has, boxes[1].Has)
	}
}

// A quote box the paper set inside another (both in one story) does not
// repeat the story's quote.
func TestAStoryIsQuotedOnce(t *testing.T) {
	a := story("sports", "cricket", 1, true)
	a.Content = "<p>One.</p><p>Two.</p><p>Three.</p><p>“We know that conditions are tough, and our batters could not adapt to them,” he said.</p><p>Five.</p>"
	p := printPage{No: 11, Title: "SPORT", W: 1008, H: 1548, Top: 150, Boxes: []printBox{
		{X: 36, Y: 214, W: 688, H: 772, Kind: "story"},
		{X: 210, Y: 609, W: 339, H: 370, Kind: "quote"},
		{X: 230, Y: 826, W: 300, H: 134, Kind: "quote"},
	}}
	boxes, _ := fillBoxes(p, []Article{a})
	if boxes[1].Quote == "" {
		t.Fatal("the story's quote box has no quote")
	}
	if boxes[2].Has {
		t.Errorf("the inner quote box repeats the quote %q", boxes[2].Quote)
	}
}

// Each story goes to the desk whose pages print it, as The Daily Star's
// printed paper does (cases from the site's stories of 26–28 Nov 2026).
func TestDeskOf(t *testing.T) {
	cases := []struct {
		path, byline, title, lede string
		desk                      string
	}{
		{"opinion/editorial", "", "Act now to curb antibiotic resistance", "", DeskEditorial},
		{"opinion/views", "Altaf Parvez", "Bangladesh’s problems are rooted in systemic inequalities", "", DeskOpinion},
		{"sports/cricket", "AFP, Sydney", "Lyon dropped from Australia Test squad", "", DeskSports},
		{"business/organisation-news", "Star Business Desk", "KFC Bangladesh opens 50th restaurant in Dhaka", "", DeskBusiness},
		{"culture/books-literature", "Nazia Manzoor", "The unspoken and misheard", "", DeskBooks},
		{"culture/books", "Subhoranjan Dasgupta", "Mahasweta Devi on literature", "", DeskBooks},
		{"culture/entertainment", "Arts & Entertainment Desk", "Australian WWE star Bronson Reed dies at 38", "", DeskArts},
		{"life-living/travel", "Zawad Arif Arian", "Planning an international holiday?", "", DeskLifestyle},
		{"rising-stars/news", "Shoumik Zubyer", "Metacognition and systems thinking", "", DeskYouth},
		{"campus/news", "", "NSU School of Business and Economics earns accreditation", "", DeskYouth},
		{"youth/careers", "Mokammel Shuvo", "The sea shaped Nasima’s childhood", "", DeskYouth},
		{"weekend-read/news", "Pinaki Roy", "Against the tide, for the children of Tindu", "", DeskWeekend},
		{"slow-reads/big-picture", "Karar Zunaid Ahsan", "The dangers of a fragmented health system", "", DeskSlowReads},
		{"ds/my-Dhaka", "Jawwad Sami Neogi", "The making of an archive", "", DeskDS},
		{"ds/law-our-rights", "", "Rights of the accused", "", DeskLaw},
		{"health/news", "", "Beyond TB: the hidden danger of a lingering cough", "", DeskHealth},
		{"news/technology", "Tech & Startup Desk", "WhatsApp users can now schedule messages", "", DeskTech},
		{"star-multimedia/news", "", "How much further could gold prices drop?", "", DeskVideo},
		{"chattogram/news", "Staff Correspondent, Ctg", "20 brokers fined Tk 2.59 lakh at CMCH", "", DeskDistrict},
		{"news/world", "Reuters", "Canada's top court upholds Quebec law", "", DeskWorld},
		{"news/news", "AFP, Paris", "Marquez to end storied career", "", DeskWorld},
		{"news/crime-justice", "Our Correspondent, Lalmonirhat", "Two held over auto-rickshaw driver’s death", "", DeskDistrict},
		{"news/politics", "Staff Correspondent, Ctg", "‘We won’t accept any foreign hegemony’", "", DeskDistrict},
		{"news/news", "BSS, Rajshahi", "Mango growers count losses", "", DeskDistrict},
		{"news/news", "BSS, Dhaka", "PM joins National University principals' conference", "", DeskNational},
		{"news/crime-justice", "Staff Correspondent", "Hotel manager hacked to death in Wari", "", DeskCity},
		{"news/bangladesh", "Shaheen Mollah", "Last week’s rain nearly doubles veggie prices", "Prices of most vegetables have nearly doubled in the capital’s kitchen markets", DeskCity},
		{"news/politics", "Staff Correspondent", "Month of victory: BNP, Jamaat, NCP line up rallies to resist sabotage", "", DeskNational},
		{"news/news", "FM Mizanur Rahaman", "Chattogram traffic police put on night duty amid sabotage fears", "", DeskDistrict},
		{"news/bangladesh", "Mahmudul Hasan", "Meta plans own setup in Bangladesh", "", DeskNational},
		// (2 Dec 2026) The business awards' own pages are Business; the prime
		// minister at a district's parade is national news, not a district's;
		// a murder in Khulna is.
		{"24th-bangladesh-business-awards/news", "Star Business Report", "Kohinoor Kamal honoured as Outstanding Woman in Business", "", DeskBusiness},
		{"news/bangladesh", "Our Correspondent, Jashore", "PM asks new Air Force officers to put national interests above all", "", DeskNational},
		{"news/news", "Staff Correspondent, Jashore", "124 BGB platoons deployed in 10 districts", "", DeskNational},
		{"news/crime-justice", "Our Correspondent, Khulna", "Man hacked to death inside home in Khulna", "", DeskDistrict},
	}
	for _, c := range cases {
		if got, _ := DeskOf(c.path, c.byline, c.title, c.lede); got != c.desk {
			t.Errorf("%s / %q / %q: desk %q, want %q", c.path, c.byline, c.title, got, c.desk)
		}
	}
	// A district's story naming the country's leaders is the national desk's
	// by a guess: the AI editor decides.
	if _, sure := DeskOf("news/bangladesh", "Our Correspondent, Jashore", "PM heads to Jashore for BAF parade", ""); sure {
		t.Error("the prime minister at a district's parade is sure national news")
	}
	if _, sure := DeskOf("news/crime-justice", "Our Correspondent, Khulna", "Man hacked to death inside home in Khulna", ""); !sure {
		t.Error("a murder in Khulna is not sure district news")
	}
}

// Business is its four pages, its back page (BIZBACK) last; the business
// stories they have no room for are in More Business, which has no back
// page.
func TestDSSupplementBackPageLast(t *testing.T) {
	day := time.Date(2026, 12, 2, 0, 0, 0, 0, Dhaka)
	yesterday := day.AddDate(0, 0, -1).Add(9 * time.Hour)
	var stories []DSStory
	for i := 0; i < 70; i++ {
		desk := DeskBusiness
		if i%3 == 0 {
			desk = DeskNational
		}
		stories = append(stories, dsTestStory(i+1, desk, yesterday.Add(time.Duration(i)*time.Minute), 2500+(i*937)%5000, i%2 == 0))
	}
	pages := LayoutDSEdition(stories, nil, map[string]DSRank{}, day, DSPicks{})
	var biz []EditionPage
	moreBiz, moreBacks := 0, 0
	for _, p := range pages {
		switch p.Group {
		case "Business":
			biz = append(biz, p)
		case dsMoreBusiness:
			moreBiz++
			if dsBackPage(p.Name) {
				moreBacks++
			}
		}
	}
	backs := 0
	for i, p := range biz {
		if dsBackPage(p.Name) {
			backs++
			if i != len(biz)-1 {
				t.Errorf("Business page %d of %d is %s", i+1, len(biz), p.Name)
			}
		}
	}
	if len(biz) != dsBusinessPages || backs != 1 {
		t.Errorf("%d Business pages, %d back pages: want four, one back page", len(biz), backs)
	}
	if moreBiz == 0 || moreBacks > 0 {
		t.Errorf("More Business: %d pages, %d back pages: want the rest, no back page", moreBiz, moreBacks)
	}
}

// dsTestStory is a story of the site's, of about chars characters of text in
// paragraphs of 300.
func dsTestStory(n int, desk string, at time.Time, chars int, photo bool) DSStory {
	var body strings.Builder
	for left := chars; left > 0; left -= 300 {
		w := min(left, 300) / 6
		body.WriteString("<p>" + strings.TrimSpace(strings.Repeat("words ", max(1, w))) + ".</p>")
	}
	s := DSStory{ID: uuid.New(), URL: fmt.Sprintf("https://www.thedailystar.net/news/%s/story-%d", desk, n), Desk: desk,
		Title: fmt.Sprintf("Story %d of the %s desk", n, desk), Body: body.String(), PublishedAt: at}
	s.Chars = len(TagStrip.ReplaceAllString(s.Body, ""))
	if photo {
		s.Photo = fmt.Sprintf("https://tds-images.thedailystar.net/%d.jpg", n)
		s.PhotoCaption = "A caption. Photo: Star"
	}
	return s
}

// A photo's credit is the last "Photo: …" of its caption, when short.
func TestCreditOf(t *testing.T) {
	for _, c := range []struct{ in, caption, credit string }{
		{"Police at the scene. Photo: Star", "Police at the scene.", "Photo: Star"},
		{"File photo: An Iranian drone on show in Tehran, July 26, 2026. Photo: Reuters", "File photo: An Iranian drone on show in Tehran, July 26, 2026.", "Photo: Reuters"},
		{"Photo: Collected", "", "Photo: Collected"},
		{"File photo", "", "File photo"},
		{"Visual: Star", "", "Visual: Star"},
		{"AI generated image", "AI generated image", ""},
	} {
		if caption, credit := creditOf(c.in); caption != c.caption || credit != c.credit {
			t.Errorf("%q: %q, %q", c.in, caption, credit)
		}
	}
}

// The edition prints every story of the day once, whole, on its desk's
// pages; every desk the day's paper has a page of has it, a desk with nothing
// new its older stories (dated), and every desk with stories of the day its
// pages; the text no box holds goes on in continuation pages (the Dhaka
// Edition's in More News').
func TestLayoutDSEdition(t *testing.T) {
	day := time.Date(2026, 11, 28, 0, 0, 0, 0, Dhaka)
	yesterday := day.AddDate(0, 0, -1).Add(9 * time.Hour)
	counts := map[string]int{DeskNational: 18, DeskCity: 4, DeskDistrict: 20, DeskSports: 27, DeskArts: 7, DeskOpinion: 3,
		DeskEditorial: 2, DeskSlowReads: 3, DeskTech: 1, DeskYouth: 1, DeskBusiness: 6, DeskPhoto: 1}
	var stories, older []DSStory
	ranks := map[string]DSRank{}
	n := 0
	for _, desk := range []string{DeskNational, DeskCity, DeskDistrict, DeskSports, DeskArts, DeskOpinion, DeskEditorial,
		DeskSlowReads, DeskTech, DeskYouth, DeskBusiness, DeskPhoto} {
		for i := 0; i < counts[desk]; i++ {
			n++
			s := dsTestStory(n, desk, yesterday.Add(time.Duration(n)*time.Minute), 1200+(n*937)%7000, n%3 != 0)
			stories = append(stories, s)
			if n%4 == 0 {
				ranks[s.URL] = DSRank{URL: s.URL, Score: float64(n%7) / 7}
			}
		}
	}
	// The world desk and Lifestyle have nothing new, but older stories; Law,
	// Health, Books, Star Features and Weekend Read have none at all. (Desks
	// with new stories have older ones too: printed by no page.)
	for _, desk := range []string{DeskWorld, DeskWorld, DeskWorld, DeskLifestyle, DeskNational, DeskNational, DeskNational, DeskDistrict,
		DeskArts, DeskArts, DeskSports, DeskBusiness, DeskBusiness, DeskTech} {
		n++
		older = append(older, dsTestStory(n, desk, day.AddDate(0, 0, -3).Add(time.Duration(n)*time.Minute), 2500, true))
	}
	pages := LayoutDSEdition(stories, older, ranks, day, DSPicks{})

	day1 := map[string]bool{}
	for _, s := range stories {
		day1[s.ID.String()] = true
	}
	olderDesk := map[string]string{}
	for _, s := range older {
		olderDesk[s.ID.String()] = s.Desk
	}
	placed := map[string]int{}
	desks := map[string]bool{}
	conts := map[string]int{}
	for i, p := range pages {
		if p.No != i+1 {
			t.Fatalf("page %d is numbered %d", i+1, p.No)
		}
		desks[p.Desk] = true
		if p.Cont {
			conts[p.Group]++
			if !strings.HasPrefix(p.Layout, dsContKey) || len(p.Stories) > 0 {
				t.Errorf("continuation page %d: layout %q, %d stories", p.No, p.Layout, len(p.Stories))
			}
		}
		// Older stories end only the last of a run of continuation pages:
		// the run's desks' (endFillers).
		lastCont := p.Cont && (i == len(pages)-1 || !pages[i+1].Cont || pages[i+1].Group != p.Group)
		for _, id := range p.Fillers {
			runDesks := map[string][]string{"": {DeskNational, DeskCity, DeskDistrict},
				dsMoreNews: {DeskNational, DeskCity, DeskDistrict, DeskWorld}, dsMoreSport: {DeskSports}, dsFeatures: dsWeeklyDesks,
				"Business": {DeskBusiness}, dsMoreBusiness: {DeskBusiness}, "Rising Star": {DeskYouth}, "Campus": {DeskYouth},
				"Lifestyle": {DeskLifestyle}}[p.Group]
			if day1[id] || !lastCont || !slices.Contains(runDesks, olderDesk[id]) {
				t.Errorf("page %d (%s, cont %v) ends on a story of the %s desk", p.No, p.Name, p.Cont, olderDesk[id])
			}
			placed[id]++
		}
		if p.Layout == DSPhotosKey { // the photographs of stories printed elsewhere
			continue
		}
		for _, id := range append(append([]string{}, p.Stories...), p.Under...) {
			placed[id]++
			// An older story only in room of a page of its desk's (roomDesks):
			// its own; the back page's, a Bangladesh desk's; the editorial
			// page's, an editorial's or op-ed's. (No story a paper before
			// printed fills the front page or another desk's room.)
			if !day1[id] && !slices.Contains(roomDesks(p), olderDesk[id]) {
				t.Errorf("page %d (%s) prints an older story of the %s desk", p.No, p.Desk, olderDesk[id])
			}
		}
	}
	for _, s := range stories {
		if placed[s.ID.String()] != 1 {
			t.Errorf("%s (%s) is on %d pages", s.Title, s.Desk, placed[s.ID.String()])
		}
	}
	for _, s := range older {
		if placed[s.ID.String()] > 1 {
			t.Errorf("older %s is printed %d times", s.Title, placed[s.ID.String()])
		}
	}
	slots, _ := newDSPlans(day).paper(day)
	want := []string{DeskPhoto}
	for _, s := range slots {
		want = append(want, s.desk)
	}
	for d := range counts {
		want = append(want, d)
	}
	for _, d := range want {
		if !desks[d] {
			t.Errorf("no page of the %s desk", d)
		}
	}
	if conts[""] > 0 || conts[dsMoreNews] == 0 {
		t.Errorf("continuation pages %v: want the Dhaka Edition's in More News", conts)
	}
	if pages[0].Name != "FRONT" || len(pages[0].Stories) == 0 {
		t.Fatalf("the first page is %q with %d stories", pages[0].Name, len(pages[0].Stories))
	}
	for _, p := range pages {
		if p.Desk == DeskWorld && (!p.Older || len(p.Stories) == 0) {
			t.Errorf("the world page should print the older world stories: older=%v, %d stories", p.Older, len(p.Stories))
		}
	}
	// A page of older stories holds them whole: none goes on in the
	// continuation pages (but a page's one story that fits nowhere).
	byID0 := map[string]Article{}
	for _, s := range append(append([]DSStory{}, stories...), older...) {
		byID0[s.ID.String()] = s.Article(day)
	}
	for _, p := range pages {
		if !p.Older || len(p.Stories) < 2 {
			continue
		}
		if f, _ := dsMeasure(day.Format("2006-01-02"), []EditionPage{p}, byID0); f[0].over > 0 {
			t.Errorf("page %d (%s, older stories): %d characters go on", p.No, p.Desk, f[0].over)
		}
	}

	// Drawn as the e-paper draws it, every story of the day is set once in
	// a box with its text (a story box, the IN BRIEF column or among a page's
	// spares): a news photo box never takes a story's text away.
	byID := map[string]Article{}
	for _, s := range append(append([]DSStory{}, stories...), older...) {
		byID[s.ID.String()] = s.Article(day)
	}
	drawn, _, _ := DrawPagesWith(day.Format("2006-01-02"), pages, byID, DSPlanByKey, true)
	text := map[string]int{}
	boxed, photoOlder := map[string]bool{}, map[string]int{}
	for _, d := range drawn {
		if d.Key == DSPhotosKey {
			continue
		}
		for _, b := range d.Boxes {
			if b.Has && (b.Kind == "story" || b.Kind == "brief") {
				boxed[b.Story.ID.String()] = true
				for _, a := range b.Briefs {
					boxed[a.ID.String()] = true
				}
			}
			// (A photo box shows an older story's photo only when its text
			// has a box of its own: set apart, whole or not at all, it might
			// not be printed.)
			if b.Has && b.Kind == "photo" && b.Story.Dated != "" {
				photoOlder[b.Story.ID.String()] = d.No
			}
			switch {
			case !b.Has:
			case b.Kind == "story":
				text[b.Story.ID.String()]++
			case b.Kind == "brief":
				for _, a := range b.Briefs {
					text[a.ID.String()]++
				}
			case b.Kind == "jump":
				t.Errorf("page %d: a box kept for another page's story", d.No)
			}
			if b.Has && b.Kind == "story" && !d.Cont && b.JumpKey == "" && conts[d.Group] > 0 {
				t.Errorf("page %d: a story box that cannot go on", d.No)
			}
		}
		for _, a := range d.Spares {
			text[a.ID.String()]++
		}
	}
	for _, s := range stories {
		if text[s.ID.String()] != 1 {
			t.Errorf("%s (%s) is set %d times", s.Title, s.Desk, text[s.ID.String()])
		}
	}
	for id, no := range photoOlder {
		if !boxed[id] {
			t.Errorf("page %d: a photo box shows an older story whose text has no box", no)
		}
	}
}

// No page of gaps: the city's page, on a day Dhaka has little, takes
// national stories of the day (those of Dhaka's places first); a desk's last
// page its stories would fill less than half of is joined to the one before.
func TestDSFullPages(t *testing.T) {
	day := time.Date(2026, 12, 3, 0, 0, 0, 0, Dhaka)
	at := day.AddDate(0, 0, -1).Add(9 * time.Hour)
	var stories []DSStory
	n := 0
	add := func(desk string, k, chars int) []DSStory {
		var out []DSStory
		for i := 0; i < k; i++ {
			n++
			s := dsTestStory(n, desk, at.Add(time.Duration(n)*time.Minute), chars+(n*389)%1500, n%2 == 0)
			stories = append(stories, s)
			out = append(out, s)
		}
		return out
	}
	add(DeskCity, 1, 900)
	add(DeskNational, 38, 2500)
	// Two national stories of Dhaka's places, short (the front and back pages,
	// laid out first, take the longest).
	add(DeskNational, 2, 700)
	stories[len(stories)-2].Title, stories[len(stories)-1].Title = "Waterlogging in the capital after rain", "Metro rail runs late at night"
	add(DeskWorld, 7, 2600)
	add(DeskDistrict, 12, 2200)
	pages := LayoutDSEdition(stories, nil, map[string]DSRank{}, day, DSPicks{})
	byID := map[string]DSStory{}
	for _, s := range stories {
		byID[s.ID.String()] = s
	}
	var city *EditionPage
	perDesk := map[string][]EditionPage{}
	for i, p := range pages {
		if p.Desk == DeskCity {
			city = &pages[i]
		}
		if !p.Cont && !p.Older && p.Desk != "front" && p.Desk != "back" && p.Layout != DSPhotosKey {
			perDesk[p.Desk] = append(perDesk[p.Desk], p)
		}
	}
	if city == nil {
		t.Fatal("no city page")
	}
	lent := map[string]bool{}
	for _, id := range city.Stories {
		if byID[id].Desk == DeskNational {
			lent[byID[id].Title] = true
		}
	}
	if len(city.Stories) < 3 || !lent["Waterlogging in the capital after rain"] || !lent["Metro rail runs late at night"] {
		t.Errorf("the city page: %d stories, national ones %v (want more, Dhaka's first)", len(city.Stories), lent)
	}
	arts := map[string]Article{}
	for _, s := range stories {
		arts[s.ID.String()] = s.Article(day)
	}
	for desk, list := range perDesk {
		if len(list) < 2 {
			continue
		}
		last := list[len(list)-1]
		f, _ := dsMeasure(day.Format("2006-01-02"), []EditionPage{last}, arts)
		if used := f[0].used(); used*2 < f[0].room {
			t.Errorf("the %s desk's last page holds %d characters, room for %d", desk, used, f[0].room)
		}
	}
	// A desk's pages but its last are mostly full (epaper.js fills the rest:
	// photos, type).
	for _, list := range perDesk {
		for _, p := range list[:len(list)-1] {
			f, _ := dsMeasure(day.Format("2006-01-02"), []EditionPage{p}, arts)
			if used := f[0].used(); used*10 < f[0].room*7 {
				t.Errorf("page %d (%s): its stories fill %d of %d characters' room", p.No, p.Desk, used, f[0].room)
			}
		}
	}
}

// A supplement with no continuation page of its own goes on in the Dhaka
// Edition's, after the Dhaka Edition's own, "FROM RISING STAR PAGE 1".
func TestDSContinueIntoDhaka(t *testing.T) {
	story := func(title string) drawnBox {
		return drawnBox{Kind: "story", Has: true, Story: Article{ID: uuid.New(), Title: title}}
	}
	drawn := []DrawnPage{
		{No: 1, GNo: 1, Boxes: []drawnBox{story("Front")}},
		{No: 2, GNo: 2, Cont: true, Boxes: []drawnBox{{Kind: "flow"}}},
		{No: 3, GNo: 1, Group: "Business", Boxes: []drawnBox{story("Biz")}},
		{No: 4, GNo: 2, Group: "Business", Cont: true, Boxes: []drawnBox{{Kind: "flow"}}},
		{No: 5, GNo: 1, Group: "Rising Star", Boxes: []drawnBox{story("Viva")}},
	}
	dsContinue(drawn)
	var got []string
	for _, f := range drawn[1].Boxes[0].Flow {
		got = append(got, fmt.Sprintf("%s from %s %d", f.Title, f.FromGroup, f.FromPage))
	}
	if strings.Join(got, "; ") != "Front from  1; Viva from Rising Star 1" {
		t.Errorf("the Dhaka Edition's continuation: %v", got)
	}
	if b := drawn[4].Boxes[0]; b.JumpKey == "" || b.JumpPage != 2 {
		t.Errorf("the Rising Star story goes on at page %d (key %q)", b.JumpPage, b.JumpKey)
	}
	if f := drawn[3].Boxes[0].Flow; len(f) != 1 || f[0].Title != "Biz" {
		t.Errorf("Business keeps its own continuation page: %v", f)
	}
}

// A page with room takes a story of the day another page has none for only
// from its own desk; the Bangladesh desks share, the back page takes any
// news; the world's, the features, sport and business keep to their own.
func TestDSShares(t *testing.T) {
	for _, c := range []struct {
		to, from string
		ok       bool
	}{
		{DeskCity, DeskNational, true}, {DeskNational, DeskDistrict, true}, {DeskWorld, DeskWorld, true},
		{"back", DeskWorld, true}, {"back", DeskCity, true},
		{DeskNational, DeskWorld, false}, {DeskWorld, DeskNational, false}, {DeskCity, DeskTech, false},
		{DeskArts, DeskLifestyle, false}, {"back", DeskSports, false},
	} {
		if dsShares(c.to, c.from) != c.ok {
			t.Errorf("dsShares(%s, %s) = %v", c.to, c.from, !c.ok)
		}
	}
}

// The stories of the days before an edition may print: each desk's latest
// however old, each once, the latest first; of one story put up twice the
// later; none a story of the day tells again.
func TestDSOlder(t *testing.T) {
	day := time.Date(2026, 12, 3, 0, 0, 0, 0, Dhaka)
	at := func(days int) time.Time { return day.AddDate(0, 0, -days).Add(10 * time.Hour) }
	story := func(id, desk, title, subject string, when time.Time) DSStory {
		return twinStory("https://www.thedailystar.net/"+desk+"/news/"+id, desk+"/news", desk, title, twinBody(subject, 12), when)
	}
	recent := []DSStory{story("ferry", DeskNational, "Ferry capsizes in Meghna river", "ferry", at(2))}
	lawOld := story("tenants", DeskLaw, "Rights of tenants under the new law", "tenants", at(9))
	lawOlder := story("bail", DeskLaw, "Bail in cyber cases explained", "bail", at(16))
	// The site's online version and the print one of a health story.
	online := story("dengue-online", DeskHealth, "Dengue cases rise in Dhaka", "dengue", at(5))
	print := story("dengue-print", DeskHealth, "Dengue cases rise again in the capital", "dengue", at(5).Add(10*time.Hour))
	// An older story the day's tells again.
	told := story("floods", DeskWorld, "Floods hit Pakistan", "floods", at(4))
	today := []DSStory{story("floods-dead", DeskWorld, "Floods hit Pakistan, many dead", "floods", day.Add(-5*time.Hour))}
	got := DSOlder(recent, []DSStory{lawOld, lawOlder, online, print, told, recent[0]}, today)
	var titles []string
	for _, s := range got {
		titles = append(titles, s.Title)
	}
	want := []string{"Ferry capsizes in Meghna river", "Dengue cases rise again in the capital", "Rights of tenants under the new law", "Bail in cyber cases explained"}
	if strings.Join(titles, " | ") != strings.Join(want, " | ") {
		t.Errorf("older stories:\n got %v\nwant %v", titles, want)
	}
}

// A story is saved with the page it begins on, as the page list names it:
// the Dhaka Edition's pages by their number, a supplement's by its own.
func TestStoryPage(t *testing.T) {
	pages := []EditionPage{
		{No: 1, Name: "Front Page", Stories: []string{"a", "b"}},
		{No: 2, Name: "City", Stories: []string{"c"}, Fillers: []string{"old"}},
		{No: 3, Name: "BizFront", Group: "Business", Stories: []string{"d"}},
		{No: 4, Name: "Markets", Group: "Business", Stories: []string{"e"}},
	}
	for id, want := range map[string]struct {
		no    int
		label string
	}{"b": {1, "1: FRONT"}, "c": {2, "2: CITY"}, "old": {2, "2: CITY"}, "d": {3, "Business 1: BIZFRONT"}, "e": {4, "Business 2: MARKETS"}} {
		no, label, ok := StoryPage(pages, id)
		if !ok || no != want.no || label != want.label {
			t.Errorf("%s: page %d %q %v, want %d %q", id, no, label, ok, want.no, want.label)
		}
	}
	if _, _, ok := StoryPage(pages, "none"); ok {
		t.Error("a story not in the edition has a page")
	}
}

func TestEmailAndPassword(t *testing.T) {
	for e, ok := range map[string]bool{"reader@example.com": true, "a.b+c@mail.example.bd": true, "no-at.example.com": false,
		"two@@example.com": false, "space @example.com": false, "x@localhost": false, "Name <x@example.com>": false} {
		if ValidEmail(e) != ok {
			t.Errorf("ValidEmail(%q) = %v", e, !ok)
		}
	}
	if NormEmail("  Reader@Example.COM ") != "reader@example.com" {
		t.Error("an email is kept in small letters, without spaces")
	}
	for _, c := range []struct{ p, again, want string }{
		{"short", "short", "short"}, {"long enough", "long enough", ""}, {"long enough", "long enougH", "mismatch"},
		{strings.Repeat("x", 73), strings.Repeat("x", 73), "long"},
	} {
		if got := PasswordProblem(c.p, c.again); got != c.want {
			t.Errorf("PasswordProblem(%q) = %q, want %q", c.p, got, c.want)
		}
	}
	for _, p := range []string{"01711623910", "+880 1711-623910"} {
		if !PhoneRe.MatchString(p) {
			t.Errorf("%q is a mobile number", p)
		}
	}
	if PhoneRe.MatchString("call me") {
		t.Error("words are no mobile number")
	}
}

func TestPlans(t *testing.T) {
	if p, ok := PlanByID(5); !ok || p.Taka != 350 || p.Days != 90 {
		t.Errorf("plan 5: %+v", p)
	}
	if _, ok := PlanByID(2); ok {
		t.Error("there is no plan 2")
	}
	if PlanOf("13") == nil || PlanOf("x") != nil || PlanOf("") != nil {
		t.Error("planOf")
	}
}

// The front page's strip points to four pages: the Business front's lead
// (B1), then the leads of the City, International and Sport pages, in page
// order; whether the pages are named as the English edition names them or as
// the Star's plans do (the Daily Star edition: "CITY"). Each opens its story.
func TestFrontTeasers(t *testing.T) {
	lead := func(title string) []drawnBox {
		return []drawnBox{{Kind: "story", Has: true, Story: Article{ID: uuid.New(), Title: title}}}
	}
	for _, names := range [][]string{
		{"News", "City", "International", "Opinion", "Sport", "Back"},
		{"NEWS", "CITY", "INTERNATIONAL", "OPINION", "SPORT", "BACK"},
	} {
		pages := []DrawnPage{{No: 1, GNo: 1, Name: "FRONT", Boxes: lead("Front lead")}}
		for i, n := range names {
			pages = append(pages, DrawnPage{No: i + 2, GNo: i + 2, Name: n, Boxes: lead(strings.ToLower(n) + " lead")})
		}
		pages = append(pages, DrawnPage{No: 9, GNo: 1, Name: "BIZFRONT", Group: "Business", Boxes: lead("business lead")})
		var got []string
		for _, x := range FrontTeasers(pages) {
			got = append(got, x.Code+" "+x.Title)
			if x.ID == "" {
				t.Errorf("%s: no story", x.Code)
			}
		}
		if s := strings.Join(got, " | "); s != "B1 business lead | P3 city lead | P4 international lead | P6 sport lead" {
			t.Errorf("%s pages: teasers %s", names[0], s)
		}
	}
}

// The front page's stories start under its strip of teasers, though the
// day's plan has boxes higher up (a day the paper printed no strip there):
// such a box is cut at its top, and its picture with it.
func TestFrontBoxesUnderTheTeasers(t *testing.T) {
	a, b, c := story("news", "politics", 1, true), story("news", "politics", 2, true), story("news", "politics", 3, true)
	plan := printPage{Title: "FRONT", W: 1008, H: 1548, Top: frontStoriesTop, Boxes: []printBox{
		{X: 409, Y: 206, W: 563, H: 391, Kind: "story", Heads: 1, Pics: [][4]int{{409, 206, 563, 280}}},
		{X: 36, Y: 206, W: 344, H: 391, Kind: "story", Heads: 1},
		{X: 36, Y: 620, W: 936, H: 880, Kind: "story", Heads: 1},
	}}
	byID := map[string]Article{a.ID.String(): a, b.ID.String(): b, c.ID.String(): c}
	pages := []EditionPage{{No: 1, Name: "Front", Layout: "x", Stories: []string{a.ID.String(), b.ID.String(), c.ID.String()}}}
	drawn, _, _ := DrawPagesWith("2026-12-03", pages, byID, func(string) (printPage, bool) { return plan, true }, false)
	n := 0
	for _, x := range drawn[0].Boxes {
		if !x.Has {
			continue
		}
		n++
		if x.Y < frontStoriesTop+8 {
			t.Errorf("a box at %d, over the teasers", x.Y)
		}
		if len(x.Pics) > 0 && (x.Pics[0][1] != 0 || x.Pics[0][3] != 280-(frontStoriesTop+8-206)) {
			t.Errorf("its picture %v, not cut with it", x.Pics[0])
		}
	}
	if n != 3 {
		t.Errorf("%d boxes with a story, want 3", n)
	}
}

// A story is on the page that prints it, not on IN PICTURES, which shows its
// photo (and may come before it): its favourite and Most Popular open there,
// and Most Popular lists it once.
func TestStoryPageNotThePhotoPage(t *testing.T) {
	pages := []EditionPage{
		{No: 1, Name: "FRONT", Stories: []string{"a"}},
		{No: 2, Name: "IN PICTURES", Layout: DSPhotosKey, Stories: []string{"b", "c"}},
		{No: 3, Name: "SPORT", Stories: []string{"b"}},
		{No: 4, Name: "BIZFRONT", Group: "Business", Stories: []string{"d"}},
	}
	if no, label, ok := StoryPage(pages, "b"); !ok || no != 3 || label != "3: SPORT" {
		t.Errorf("b on %d %q", no, label)
	}
	if no, label, ok := StoryPage(pages, "c"); !ok || no != 2 || label != "2: IN PICTURES" {
		t.Errorf("c (only on the photo page) on %d %q", no, label)
	}
	if no, label, _ := StoryPage(pages, "d"); no != 4 || label != "Business 1: BIZFRONT" {
		t.Errorf("d on %d %q", no, label)
	}
	if got := strings.Join(StoriesOnce(pages), ","); got != "a,b,d,c" {
		t.Errorf("each once: %s", got)
	}
}

// newsKey is the key of a news page of the Star's plans shipped with the
// e-paper.
func newsKey(t *testing.T) string {
	for _, d := range allPrintDays() {
		for ei, e := range d.Eds {
			for _, p := range e.Pages {
				if e.Name == "Dhaka Edition" && p.Title == "NEWS" {
					return layoutKey(d, ei, p.No)
				}
			}
		}
	}
	t.Fatal("no news page in the plans")
	return ""
}

// No desk's page is left with nothing on it: a last page whose boxes have no
// room for its stories' text (a page the Star kept for other pages' rest,
// its one story taken by its photo box) is joined to the one before; a page
// with room takes another's story that has no box only while that page keeps
// one (2 December 2026: a NEWS page of the national desk printed nothing).
func TestDSNoEmptyDeskPage(t *testing.T) {
	day := time.Date(2026, 12, 2, 0, 0, 0, 0, Dhaka)
	key := newsKey(t)
	s1, s2 := uuid.New().String(), uuid.New().String()
	b := &dsBuilder{date: day.Format("2006-01-02"), byID: map[string]Article{
		s1: {ID: uuid.MustParse(s1), Title: "One", Content: "<p>" + strings.Repeat("Text. ", 200) + "</p>"},
		s2: {ID: uuid.MustParse(s2), Title: "Two", Content: "<p>" + strings.Repeat("Text. ", 200) + "</p>"},
	}}
	out := b.joinLast([]EditionPage{
		{Desk: DeskNational, Layout: key, Stories: []string{s1}},
		{Desk: DeskNational, Layout: DSPhotosKey, Stories: []string{s2}}, // (its boxes hold no text)
	})
	if len(out) != 1 || strings.Join(out[0].Stories, ",") != s1+","+s2 {
		t.Errorf("the roomless last page not joined: %+v", out)
	}
	pages := []EditionPage{
		{Desk: DeskNational, Layout: key, Stories: []string{"a"}},
		{Desk: DeskNational, Layout: key, Stories: []string{"x"}},
		{Desk: DeskNational, Layout: key, Stories: []string{"y", "z"}},
	}
	fits := []dsFit{{free: 9000, room: 12000}, {over: 2000, spares: []string{"x"}}, {over: 2000, free: 0, room: 3000, spares: []string{"z"}}}
	chars := map[string]int{"a": 2000, "x": 1000, "y": 2000, "z": 1000}
	b.topUp(pages, fits, chars)
	if len(pages[1].Stories) != 1 {
		t.Errorf("a page's one story taken: %v", pages[1].Stories)
	}
	if strings.Join(pages[2].Stories, ",") != "y" || !strings.Contains(strings.Join(pages[0].Stories, ","), "z") {
		t.Errorf("a story with no box not taken by the page with room: %v / %v", pages[0].Stories, pages[2].Stories)
	}
}

// A desk's page its stories of the day would fill little of (Business on a
// Saturday: Friday's two business stories, one taken by the front page) is
// filled with the desk's latest older stories, dated, whole; the day's story
// keeps the biggest box.
func TestDSThinDeskFilled(t *testing.T) {
	day := time.Date(2026, 12, 5, 0, 0, 0, 0, Dhaka)
	at := day.AddDate(0, 0, -1).Add(10 * time.Hour)
	var stories, older []DSStory
	ranks := map[string]DSRank{}
	for i := 0; i < 24; i++ {
		s := dsTestStory(i+1, DeskNational, at.Add(time.Duration(i)*time.Minute), 1800+(i*577)%3000, i%2 == 0)
		ranks[s.URL] = DSRank{URL: s.URL, Score: 1}
		stories = append(stories, s)
	}
	biz := dsTestStory(100, DeskBusiness, at.Add(9*time.Hour), 1500, false)
	stories = append(stories, biz)
	for i := 0; i < 12; i++ {
		older = append(older, dsTestStory(200+i, DeskBusiness, day.AddDate(0, 0, -2).Add(time.Duration(i)*time.Hour), 2600+(i*311)%1500, i%3 == 0))
	}
	pages := LayoutDSEdition(stories, older, ranks, day, DSPicks{})
	byID := map[string]Article{}
	for _, s := range append(append([]DSStory{}, stories...), older...) {
		byID[s.ID.String()] = s.Article(day)
	}
	var bizPage *EditionPage
	for i, p := range pages {
		for _, id := range p.Stories {
			if id == biz.ID.String() {
				bizPage = &pages[i]
			}
		}
	}
	if bizPage == nil || bizPage.Desk != DeskBusiness {
		t.Fatalf("the day's business story is on %+v", bizPage)
	}
	if len(bizPage.Stories)+len(bizPage.Under) < 3 {
		t.Fatalf("the business page holds %d stories: not filled", len(bizPage.Stories)+len(bizPage.Under))
	}
	f, _ := dsMeasure(day.Format("2006-01-02"), []EditionPage{*bizPage}, byID)
	if used := f[0].used(); used*2 < f[0].room {
		t.Errorf("the business page holds %d characters, room for %d", used, f[0].room)
	}
	if f[0].over > 0 {
		t.Errorf("%d characters of the business page go on: an older story is set whole", f[0].over)
	}
	drawn, _, _ := DrawPagesWith(day.Format("2006-01-02"), []EditionPage{*bizPage}, byID, DSPlanByKey, true)
	lead := -1
	for bi, b := range drawn[0].Boxes {
		if b.Has && b.Kind == "story" && (lead < 0 || b.W*b.H > drawn[0].Boxes[lead].W*drawn[0].Boxes[lead].H) {
			lead = bi
		}
	}
	if lead < 0 || drawn[0].Boxes[lead].Story.ID != biz.ID {
		t.Errorf("the business page's biggest box takes an older story, not the day's")
	}
}

// The Business supplement has its four pages every day it comes out, its
// back page last, each full: on a day of one business story, the desk's
// latest older stories, dated, fill them (5 December 2026: one page, mostly
// empty).
func TestDSBusinessFourPages(t *testing.T) {
	day := time.Date(2026, 12, 7, 0, 0, 0, 0, Dhaka)
	at := day.AddDate(0, 0, -1).Add(10 * time.Hour)
	var stories, older []DSStory
	for i := 0; i < 24; i++ {
		stories = append(stories, dsTestStory(i+1, DeskNational, at.Add(time.Duration(i)*time.Minute), 1800+(i*577)%3000, i%2 == 0))
	}
	stories = append(stories, dsTestStory(100, DeskBusiness, at.Add(9*time.Hour), 1500, false))
	for i := 0; i < 40; i++ {
		older = append(older, dsTestStory(200+i, DeskBusiness, day.AddDate(0, 0, -2).Add(time.Duration(i)*time.Hour), 1400+(i*733)%3600, i%3 == 0))
	}
	pages := LayoutDSEdition(stories, older, map[string]DSRank{}, day, DSPicks{})
	byID := map[string]Article{}
	for _, s := range append(append([]DSStory{}, stories...), older...) {
		byID[s.ID.String()] = s.Article(day)
	}
	var biz []EditionPage
	var names []string
	for _, p := range pages {
		if p.Group == "Business" && !p.Cont {
			biz = append(biz, p)
			names = append(names, p.Name)
		}
	}
	if len(biz) < dsBusinessPages || !dsBackPage(biz[len(biz)-1].Name) {
		t.Fatalf("Business pages %v: want %d, the back page last", names, dsBusinessPages)
	}
	fits, _ := dsMeasure(day.Format("2006-01-02"), biz, byID)
	for i, f := range fits {
		t.Logf("Business page %d (%s): %d stories, %d under, %d of %d characters, %d go on", i+1, biz[i].Name,
			len(biz[i].Stories), len(biz[i].Under), f.used(), f.room, f.over)
		if f.room == 0 || f.used()*10 < f.room*7 {
			t.Errorf("Business page %d (%s) holds %d characters, room for %d", i+1, biz[i].Name, f.used(), f.room)
		}
	}
}

// The day's paper is the Star's as epbeta has it: the Dhaka Edition's pages
// of the edition's own date, else of the plainest paper of its weekday; a
// page given an advertisement or a sponsor's supplement is the page of that
// number in another paper. A Wednesday prints LAW on page 10 and comes with
// Business; a Saturday prints its own pages, with no Business; a Tuesday's
// advertisement page is a news page.
func TestDSPaperOfTheDay(t *testing.T) {
	desks := func(slots []dsSlot) []string {
		var out []string
		for _, s := range slots {
			out = append(out, s.desk)
		}
		return out
	}
	wed := time.Date(2026, 12, 2, 0, 0, 0, 0, Dhaka)
	slots, eds := newDSPlans(wed).paper(wed)
	want := []string{"front", DeskNational, DeskCity, DeskDistrict, DeskWorld, DeskEditorial, DeskOpinion, DeskArts, DeskNational, DeskLaw, DeskSports, "back"}
	if !slices.Equal(desks(slots), want) || !eds["Business"] || eds["Lifestyle"] {
		t.Errorf("a Wednesday: %v with %v, want %v with Business", desks(slots), eds, want)
	}
	tue := time.Date(2026, 11, 17, 0, 0, 0, 0, Dhaka) // (its own paper: page 9 an advertisement)
	slots, eds = newDSPlans(tue).paper(tue)
	if len(slots) != 12 || slots[8].desk != DeskNational || dsSpecialTitle(slots[8].plan.page.Title) || !eds["Lifestyle"] || !eds["Business"] {
		t.Errorf("a Tuesday: %d pages %v with %v, want 12, page 9 news, with Lifestyle and Business", len(slots), desks(slots), eds)
	}
	sat := time.Date(2026, 12, 5, 0, 0, 0, 0, Dhaka)
	slots, eds = newDSPlans(sat).paper(sat)
	got := desks(slots)
	for _, d := range []string{DeskWeekend, DeskBusiness, DeskBooks, DeskSlowReads} {
		if !slices.Contains(got, d) {
			t.Errorf("a Saturday has no page of %s: %v", d, got)
		}
	}
	for _, s := range slots {
		if dsSpecialTitle(s.plan.page.Title) {
			t.Errorf("a Saturday prints a page of %s", s.plan.page.Title)
		}
	}
	if len(slots) < 16 || eds["Business"] {
		t.Errorf("a Saturday: %d pages with %v, want 16 or more with no Business", len(slots), eds)
	}
}

// The edition is the day's paper as epbeta has it, on a day of much long
// news: the Dhaka Edition the paper's own pages in the paper's order, no
// continuation page among them; Business its four pages; no supplement the
// paper has not that day. What they have no room for is in the sections
// after them (their pages numbered on: More News from 13, More Business
// from 5), the Dhaka Edition's continuation pages in More News holding what
// its pages send on. Every story of the day is printed once; the front page
// counts the paper's pages, not the sections'.
func TestDSEditionIsTheDaysPaper(t *testing.T) {
	for _, c := range []struct {
		day   time.Time
		desks []string
		biz   bool
	}{
		{time.Date(2026, 12, 2, 0, 0, 0, 0, Dhaka), []string{"front", DeskNational, DeskCity, DeskDistrict, DeskWorld, DeskEditorial, DeskOpinion, DeskArts, DeskNational, DeskLaw, DeskSports, "back"}, true},
		{time.Date(2026, 12, 5, 0, 0, 0, 0, Dhaka), nil, false},
	} {
		day := c.day
		at := day.AddDate(0, 0, -1).Add(8 * time.Hour)
		var stories []DSStory
		ranks := map[string]DSRank{}
		n := 0
		for _, d := range []struct {
			desk       string
			k, longest int
		}{{DeskNational, 45, 9000}, {DeskCity, 10, 5000}, {DeskDistrict, 30, 6000}, {DeskWorld, 25, 7000}, {DeskSports, 30, 6000},
			{DeskArts, 9, 4000}, {DeskOpinion, 6, 9000}, {DeskEditorial, 2, 3000}, {DeskSlowReads, 3, 12000}, {DeskLaw, 2, 5000},
			{DeskTech, 6, 4000}, {DeskBusiness, 30, 5000}, {DeskYouth, 3, 4000}, {DeskLifestyle, 3, 4000}} {
			for i := 0; i < d.k; i++ {
				n++
				s := dsTestStory(n, d.desk, at.Add(time.Duration(n)*time.Minute), 2000+(n*1931)%(d.longest-1500), n%2 == 0)
				ranks[s.URL] = DSRank{URL: s.URL, Score: float64(n%5) / 5}
				stories = append(stories, s)
			}
		}
		pages := LayoutDSEdition(stories, nil, ranks, day, DSPicks{})
		byID := map[string]Article{}
		for _, s := range stories {
			byID[s.ID.String()] = s.Article(day)
		}
		slots, _ := newDSPlans(day).paper(day)
		groups := map[string]int{}
		var desks []string
		var dhaka []EditionPage
		conts := map[string]int{}
		placed := map[string]int{}
		for _, p := range pages {
			groups[p.Group]++
			if p.Cont {
				conts[p.Group]++
			} else if p.Group == "" {
				desks = append(desks, p.Desk)
				dhaka = append(dhaka, p)
			}
			if p.Layout != DSPhotosKey {
				for _, id := range append(append([]string{}, p.Stories...), p.Under...) {
					placed[id]++
				}
			}
		}
		t.Logf("%s: Dhaka Edition %v; groups %v; continuation pages %v", day.Format("Mon 2 Jan"), desks, groups, conts)
		if groups[""] != len(slots) || conts[""] > 0 {
			t.Errorf("%s: the Dhaka Edition has %d pages, %d of them continuation pages: want the paper's %d", day.Format("Mon"), groups[""], conts[""], len(slots))
		}
		if c.desks != nil && !slices.Equal(desks, c.desks) {
			t.Errorf("%s: the Dhaka Edition's pages are the desks' %v, want %v", day.Format("Mon"), desks, c.desks)
		}
		if c.biz != (groups["Business"] == dsBusinessPages) || (!c.biz && groups["Business"] > 0) {
			t.Errorf("%s: Business has %d pages", day.Format("Mon"), groups["Business"])
		}
		if !c.biz && !slices.Contains(desks, DeskBusiness) {
			t.Errorf("%s: no BUSINESS page in the Dhaka Edition", day.Format("Mon"))
		}
		for _, g := range []string{"Rising Star", "Lifestyle", "Campus"} {
			if groups[g] > 0 {
				t.Errorf("%s: a %s supplement the day's paper has not", day.Format("Mon"), g)
			}
		}
		for _, g := range []string{dsMoreNews, dsMoreSport, dsMoreBusiness, dsFeatures} {
			if groups[g] == 0 {
				t.Errorf("%s: no %s section", day.Format("Mon"), g)
			}
		}
		for _, s := range stories {
			if placed[s.ID.String()] != 1 {
				t.Errorf("%s: %s (%s) is on %d pages", day.Format("Mon"), s.Title, s.Desk, placed[s.ID.String()])
			}
		}
		// What the Dhaka Edition's pages send on, More News' continuation
		// pages hold.
		fits, _ := dsMeasure(day.Format("2006-01-02"), dhaka, byID)
		sent := 0
		for _, f := range fits {
			sent += f.onward
		}
		if need := dsContCount(sent, dsContRoom(dsMoreNews)); need > conts[dsMoreNews] {
			t.Errorf("%s: the Dhaka Edition sends on %d characters, for %d continuation pages: More News has %d", day.Format("Mon"), sent, need, conts[dsMoreNews])
		}
		// No page of the paper's own of a desk with stories to spare leaves a
		// story box empty (the Star's boxes for a front-page story's rest
		// among them): a page with one takes another story.
		all, _ := dsMeasure(day.Format("2006-01-02"), pages, byID)
		for i, f := range all {
			plenty := slices.Contains([]string{DeskNational, DeskCity, DeskDistrict, DeskWorld, DeskSports, DeskBusiness}, pages[i].Desk)
			if f.empty > 0 && plenty && (pages[i].Group == "" || pages[i].Group == "Business") {
				t.Errorf("%s: page %d (%s %s) leaves %d story boxes empty", day.Format("Mon"), pages[i].No, pages[i].Group, pages[i].Name, f.empty)
			}
		}
		drawn, _, _ := DrawPagesWith(day.Format("2006-01-02"), pages, byID, DSPlanByKey, true)
		firstOf := map[string]int{}
		for _, d := range drawn {
			if _, ok := firstOf[d.Group]; !ok {
				firstOf[d.Group] = d.GNo
			}
		}
		if firstOf[dsMoreNews] != len(slots)+1 || (c.biz && firstOf[dsMoreBusiness] != dsBusinessPages+1) {
			t.Errorf("%s: More News starts at page %d, More Business at %d", day.Format("Mon"), firstOf[dsMoreNews], firstOf[dsMoreBusiness])
		}
		paper := groups[""] + groups["Business"]
		if line := PagesLine(drawn); line != fmt.Sprintf("%d PAGES: TK 15.00", paper) {
			t.Errorf("%s: the front page says %q: want the paper's %d pages", day.Format("Mon"), line, paper)
		}
	}
}

// The SPORT page's nameplate (top left) is clear of every box, the plan's
// set there on a day the Star's own was elsewhere (29 November 2026's
// story at 74 hid it on 13 December); beside it, no blank band: a box
// there starts at the page's top, else one of the page's spares takes it.
func TestSportPageKeepsOffItsNameplate(t *testing.T) {
	day := time.Date(2026, 12, 13, 0, 0, 0, 0, Dhaka)
	at := day.AddDate(0, 0, -1).Add(10 * time.Hour)
	byID := map[string]Article{}
	var ids []string
	for i := 0; i < 12; i++ {
		s := dsTestStory(i+1, DeskSports, at.Add(time.Duration(i)*time.Minute), 1500+(i*577)%4000, true)
		byID[s.ID.String()] = s.Article(day)
		ids = append(ids, s.ID.String())
	}
	plans := newDSPlans(day).titled("Dhaka Edition", "SPORT")
	if len(plans) == 0 {
		t.Fatal("no SPORT plan")
	}
	for _, pr := range plans {
		pages := []EditionPage{{No: 1, Name: "SPORT", Group: dsMoreSport, Layout: pr.key, Desk: DeskSports, Stories: ids}}
		drawn, _, _ := DrawPagesWith(day.Format("2006-01-02"), pages, byID, DSPlanByKey, true)
		beside := false
		for _, b := range drawn[0].Boxes {
			if !b.Has {
				continue
			}
			if b.X < sportMastRight && b.Y < sportMastBottom {
				t.Errorf("%s: a %s box at %d,%d over the nameplate", pr.key, b.Kind, b.X, b.Y)
			}
			if b.X+b.W > sportMastRight && b.Y <= sportPageTop+10 {
				beside = true
			}
		}
		if !beside {
			t.Errorf("%s: blank beside the nameplate", pr.key)
		}
	}
}
