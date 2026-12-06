# The Daily Star e-paper from the website (local only)

The e-paper at `http://localhost:8083/epaper` can be made from The Daily
Star's own website instead of the copy's sources. Every story the site
published the day before is printed whole, on its desk's pages, set like the
Star's printed pages (the page plans read from epbeta), ready at midnight.

It runs only on this computer. Nothing of it is pushed to Render.

## Turning it on

`docker-compose.yml` sets `DS_EPAPER: "${DS_EPAPER:-true}"` for the
e-paper's own container. Rebuild and start it:

```
docker compose up -d --build epaper
```

With `DS_EPAPER=false` the e-paper is the copy's own (or the hosted site's,
with `EN_MIRROR`), as before.

## What happens when

| When (Dhaka time) | What |
|---|---|
| every 20 minutes | the site's Google News sitemap (`googlenews.xml`) is read for new stories; the home page's order is noted (it ranks the stories; the site shows no read counts); a desk with few stories of the last week has its section pages read |
| 23:30 | the day's stories are read again, as the site has them last |
| 00:00 | the last new stories are read and the edition is laid out |
| when epbeta has the day's paper (small hours) | the edition is laid out again on the day's own page plans |
| the e-paper started, after new layout rules | each edition of the days before laid out by older rules is laid out again by the new ones, the latest first, one a minute |

A computer that was off at midnight makes the edition as soon as it is on.

An edition is kept as its rules laid it out, but drawn by the e-paper's
present code: one laid out by older rules can lose what today's
continuation pages do not hold (the 2 December edition, laid out by the
rules of 28 November, lost 114 paragraphs so). So, the rules changed
(`DSEditionLayout` raised), the editions of the days before are laid out
again too: each from its own day's stories, on its own day's page plans
(fetched from epbeta first when they were missed), with the AI editor's
choices it had (it is not asked again; a day it had none, it is), its
photos made smaller (`relayOld` in usecase/dsedition.go). The editions of
28 November to 2 December 2026 were laid out again so on 4 December.

## How an edition is laid out

- **Each story once.** The site puts some stories up twice: one story under
  two addresses (the same number at the end of both), and at night the print
  edition's version of a story it ran in the day (its own headline, much the
  same text). The edition prints each story once: the version put up last
  (the print one), which takes the day's version's place on the home page
  (and the AI editor's choice). A story the edition before printed is not
  printed again as the day's news (only dated, in room no story of the day
  fills: below). (`backend/domain/dstwins.go`: half the shorter one's text in
  the other, or three tenths of it under much the same headline.)
- **Desks.** Each story goes to the desk whose pages print it (national,
  city, district, world, editorial, opinion, arts, sport, business, health,
  slow reads, law, books, Star features, youth, lifestyle, weekend, photo,
  tech). Every desk has its page every day; a desk with nothing new prints
  its latest stories, dated, however old (a weekly desk's may be a week
  old or more), those its boxes hold whole (an older story goes on in no
  continuation page). An older story is printed only on its own desk's
  pages (the back page also the Bangladesh desks', the editorial page the
  op-eds'), never on the front page. A story from a
  district that names the country's leaders or national bodies (the prime
  minister at a parade in Jashore, BGB sent to ten districts) is national
  news by the rules' guess, and the AI editor decides; the Bangladesh
  Business Awards' pages are Business.
- **Pages.** Front, its continuation page, the news pages, city, district,
  international, editorial, opinion, art & entertainment, the weekly desks,
  the continuation pages, sport, back; then Business, Rising Star and
  Lifestyle, each with its continuation pages. Business has its four pages
  every day (BIZFRONT, two inside pages, BIZBACK): a day its stories fill
  fewer (a Saturday's, of a Friday's two or three), the rest print the
  desk's latest older stories, dated (`fourPages`). Business ends on its
  BIZBACK: its inside pages, its continuation pages, then the back page. A
  supplement with less to go on than six tenths of a page has none of its
  own: it goes on in the Dhaka Edition's ("FROM RISING STAR PAGE 1").
- **Whole stories.** What a box cannot hold goes on in the continuation
  pages ("SEE PAGE 23 COL 4" → "FROM PAGE 5"). Nothing is cut. A story no
  page of its desk had room for is set whole there, under its desk's name
  ("INTERNATIONAL", "LIFESTYLE") when it is another desk's.
- **No gaps, no repeats.** A page is measured as the e-paper draws it (its
  boxes grown over the room the Star's page gave its advertisements: a news
  page holds some five times its plan's text). A desk takes as many pages
  as its stories fill, each page its stories until it is full; a last page
  they would fill less than half of is joined to the page before, and so is
  one whose boxes have no room for their text at all (a page the Star kept
  for other pages' rest, its one story taken by its photo box). A page
  gives a story it has no box for to a page with room, but keeps one at
  least: no desk's page prints nothing (`joinLast`, `topUp`). No page is
  left with room: a page its stories of the day do not fill (Business on a
  Saturday: the site puts up two or three business stories on a Friday,
  the weekly holiday) takes its desks' latest older stories, dated (its own
  desk's; the back page the Bangladesh desks'; the editorial page the
  editorials' and op-eds'): in the boxes the day's stories leave, those
  they hold whole, the shortest first; then more are set under the stories,
  short ones in the IN BRIEF column (date under the headline); every page
  gets some, a fourth of its room at least, as the browser may find room
  the server's measure does not. epaper.js sets an older story only when
  it fits whole, else tries a shorter one (IN BRIEF drops one it has no
  room for), and lists none it did not print; the day's stories keep the
  biggest boxes and are set under others first (`fillRoom`; `fillBoxes`;
  `nextSpare`). A box's photo takes whole columns of its text (one that
  runs a little into a column gives it up; one that takes most of it takes
  it all: `snapPic`); a photo at a box's top with a column beside it but
  no room there for the headline goes under the headline, its text beside
  it (`headOverPic`); a pull quote's box takes whole columns of the story's
  text and the height its quote needs, the story's text running above and
  below it (`fitQuote`). A photo box shows a story of the day's: an older
  story's text, set apart, might not be printed, so with none the box gives
  its room to the boxes beside it (`fillBoxes`). The
  city's page, on a day Dhaka has too little for it, takes national stories
  of the day (those naming Dhaka's own places first). A box with room first
  gives its own story a larger photo and slightly larger type, then takes
  under its own another story of the day of its desk (the Bangladesh desks,
  national, city and district, each other's; the back page any news desk's;
  the editorial page op-eds); a box still a sixth empty takes a pull quote
  of its own story (a sentence of it set large between rules; two in a box
  a third empty); a box with room still (no story short enough to set
  under its own whole) sets its type larger, up to 1.4 times, the most
  that fits (`growType`); the IN BRIEF column takes the page's older
  stories it holds whole (`fillBrief`). The last continuation page ends on its desks' latest
  older stories that fit whole (`endFillers`), then slightly larger type.
  No page's room is filled with another desk's story: the world's news,
  features, sport and business keep to their own pages (`deskPages`,
  `dsShares`, `lend`, `fitOlder`, `roomDesks` in dsedition.go; `mayTake`,
  `pullQuotes` in epaper.js).
- **No ads.** The site's ads, "Read more" cards and banners are left out;
  so are the site's code written out in a story's text (an editor's
  `<a href=…>` pasted into a paragraph, "&nbsp;") and the opinion pages'
  "Follow The Daily Star Opinion on Facebook … guidelines for submission"
  (`backend/domain/dsclean.go`; the stories kept before are cleaned so when
  the e-paper starts, reading rules 3).
- **News photos.** The site's stock pictures get no place on the pages: one
  it calls representational, and, with no caption crediting someone, a
  logo, icon or map, a picture it gives stories days apart again ("What to
  watch"), or one put up months before the story (the Election
  Commission's emblem). The box takes the day's news photos instead
  (`backend/domain/dsphoto.go`; marked when the e-paper starts and before
  each edition).
- **Each story read on its own.** Where one box holds several stories (a
  continuation page's run, a story set under another's, IN BRIEF), each
  line is marked with its story (`data-sid`, epaper.js `markStories`): the
  pointer lights that story's parts only, and a click opens that story.

## Reading the pages

- **Teasers.** Under the front page's masthead four teasers point inside,
  as the paper's do: the Business front's lead (B1), then the leads of the
  City, International and Sport pages ("P4 | ENSURE PUNISHMENT FOR
  EXTORTIONISTS"). A click opens that page with the story chosen. The front
  page's stories start under the strip, also on a day the Star's plan has
  its boxes higher up (`FrontTeasers` in print.go, `underTeasers` in
  draw.go).
- **Larger and smaller.** − and + at the foot of the page's column (or the
  keys −, + and 0) set the page larger in steps of its fitted size (150%,
  200%, 300% …), to the paper's text at some 24 pixels; the middle button
  shows the size and fits the page again. A page larger than its column is
  moved by dragging it (a drag opens no story), by scrolling, or on a phone
  with a finger: there a swipe turns no page while the page is larger.
- **SEE PAGE.** A click on "SEE PAGE 23 COL 4" turns to the page the story
  goes on in and lights its rest for a moment; "FROM PAGE 5" over the rest
  turns back to where the story began (epaper.js `jump`).
- **On a phone** (to 860 wide) the tool bar keeps to the screen: the menu,
  the date, the list of pages, the magnifier and the reader. The edition
  (Dhaka Edition, Business …), PDF and full screen are in the menu (☰). To
  1000 wide, search is the magnifier: a tap opens it under the tool bar. A
  story opened over the page has the screen's width, its text ragged right
  (justified in so narrow a column, its words stood far apart).

## Links and buttons

- **Home** (the menu) and "Read today's news" go to thedailystar.net.
- **Sharing.** A story is shared by its address on thedailystar.net, which
  anyone opens (Facebook, Twitter, WhatsApp, Copy link; on a phone, the
  phone's own sharing). A story opened over the page has its share button
  by the ×. A page is shared by this e-paper's address: opened on this
  computer (or its own network), that link opens only here, and the share
  box says so.
- **Most Popular Article** lists a story once, on the page that prints it:
  the IN PICTURES page shows the photos of stories other pages print, and
  was taken for theirs (the same story listed twice, opening on IN
  PICTURES). Favourites and search take a story's page the same way
  (`StoryPage`, `StoriesOnce` in reader.go; `storyTemplates` in
  handler/funcs.go). The list counts the opening of stories in browsers on
  this computer: no one else reads this e-paper.
- **Dload Image** saves the story's photo as the site has it, in any
  format, named by the day and the story
  (`DailyStar_2026-12-04_hats-off-to-business-champions.jpg`): it comes
  through this server (`/epaper/photo`; the copy made here when the site
  does not give it), so the browser saves it and opens no tab. A story
  with no photo has the button greyed.
- **An edition not there.** `/epaper` opens the latest edition; when today's
  is not there yet (its midnight's laying out not done, the computer off at
  midnight), a line under the breaking news says so. An edition asked for
  by its date that is not there opens the one before it (the first, for a
  day before it), which says so; once the edition asked for is out, the
  line links to it.

## The AI night editor

When the edition is laid out, an AI editor (the e-paper's AI gateway,
`backend/gateway/ai`, with the portal's keys: Gemini, then Groq, Cohere,
Cloudflare, whichever answers) does three things
an editor does:

1. **Desks.** A story whose desk the rules only guessed (city, district,
   national or world, from its words) is put on its desk. (National: the
   leaders' events anywhere in the country, Bangladesh's diplomacy and
   Bangladeshis abroad; world: other countries' own news.)
2. **Front and back pages.** From the day's 36 most counted stories it
   chooses the front page, the lead first, and the back page.
3. **A last read.** It reads the laid-out pages and notes what an editor
   would fix: the same news twice, a story on the wrong page, what is not
   news. The notes do not change the edition.

Its work is kept (`ds_editor_notes`), so laying the edition out again asks
it nothing. An answer with no JSON in it is refused and the next model asked.
With no answer from the AI the edition is laid out by the rules alone. It is
a few calls a night. `DS_AI_EDITOR=false` turns it off.

## Opening fast

- The page is sent gzipped (some 2.3 MB of markup, about 0.7 MB so), and an
  edition drawn is kept by the server for five minutes (its 300-odd stories
  are not read again for every reader).
- The browser sets the text of every page (`epaper.js`): the page in view
  first (about a second), then the others (some eight seconds for 36 pages
  here, three quarters of a minute on a slow phone); the page list shows each
  page as soon as it is set. The pages as set are kept in the browser, so the
  same edition opens again at once. A column's text goes in at once and
  where it runs over is read off it, then checked (the same words in the
  same places as setting it line by line).
- **Set at night, once for every reader.** Every half hour a Scheduled Task
  on this computer ("DailyStar e-paper preset": `tools/preset.ps1`, set up
  by `tools/preset-install.ps1`) asks the e-paper which of its 14 latest
  editions are not set as they are laid out now (`/epaper/preset/due`): the
  new one after midnight, one laid out again on the day's own plans in the
  small hours, all after new rules. Headless Chrome opens each, lets
  `epaper.js` set its pages, which it gives the e-paper (`ep_laid`), with
  each column's height as set; then prints the edition and gives the
  e-paper the PDF. A reader's browser, with none kept of its own, is given
  the pages as set (`/epaper/laid`): an edition opens in about a second
  (2 December: 0.9 s; a phone four times slower: some five seconds, not
  forty-five). It uses them only when every column of theirs is no taller
  in it than it was at night (a browser that sets type a little otherwise
  would cut a line short): else it sets them itself, as before. The
  pre-setting keeps no pages set before the paper's faces have loaded, and
  makes no PDF with a tenth of the photos missing (the network slow at
  night): the edition stays due, and is set again at a later run. The
  pre-setting carries the e-paper's token (`EPAPER_PRESET_TOKEN` in .env):
  only it may give the e-paper pages or PDFs, and it reads past the
  paywall; its log is `%LOCALAPPDATA%\DailyStarEpaper\preset.log`. It runs
  while this Windows user is signed in, as Docker Desktop does.
- **PDF.** The PDF button saves the edition's PDF made at night of its
  pages as they are laid out (`DailyStar_2026-12-04.pdf`, A3, some 10 to 18
  MB); an edition with none (older than the 14 latest, or not set yet) goes
  through the browser's print dialog ("Save as PDF"), as before.
- A photo the server cannot make smaller (WebP, AVIF) is sent from the site
  at once for six hours, not fetched whole again for every page.
- The photos of an edition's stories, those set in their text too (the Text
  View shows them), are made smaller as soon as it is laid out: a reader
  opening a story does not wait for a photo of many megabytes.

Its notes are at `http://localhost:8083/epaper/editor` (this computer only;
also in the e-paper's menu).

## Checking an edition

Each layout rule change bumps `DSEditionLayout` (epaper/backend/domain/dsedition.go),
so the day's edition is laid out again by itself on the next start, and
then those of the days before.

`go test ./... -run 'DS|DeskOf|HomeOrder'` (in `epaper/`) checks the rules: every
story of the day once, every desk with a page, continuation pages present,
one story put up twice printed once (`TestDSTwins`), BIZBACK last.

The e-paper itself can be checked in a browser: `window.EPerrors` stays
empty when every story is set whole.

## Sign-in panel

The e-paper opens with The Daily Star's sign-in panel (`/epaper/login`):
the readers' notice, the four plans (150, 350, 600 and 800 taka), sign in,
create an account, forgotten password. With `EPAPER_PAYWALL=true` (the
default here) the e-paper is shown only to a reader signed in with a
subscription; `EPAPER_PAYWALL=false` in `.env` opens it to all.

| Setting (`.env`) | What |
|---|---|
| `EPAPER_PAYMENT=test` | this copy has no payment gateway: a plan is taken by a test payment, no money taken |
| `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` | "Login with Google" (address back: `http://localhost:8083/epaper/auth/google/callback`) |
| `FACEBOOK_APP_ID`, `FACEBOOK_APP_SECRET` | "Login with Facebook" (address back: `.../epaper/auth/facebook/callback`) |
| `SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, `SMTP_PASS`, `SMTP_FROM` | the email that sends a forgotten password's link; without it the link is written in the e-paper's log (`docker compose logs epaper`) |

An account can also be made by hand (staff, a reader who paid otherwise),
with a username or an email and days of access:

```
docker compose exec epaper /app/epaperuser -login jaber -password <password> -days 3650
```

(or, without Docker, `go run ./backend/cmd/epaperuser ...` in `epaper/`).

Passwords are kept as bcrypt hashes; "Remember Me" keeps a reader signed in
for 30 days, else for the day. Every form carries a token against forged
requests; after eight wrong passwords an email waits 15 minutes.

### The reader's own panel

Signed in, the reader's name and a blue person icon end the e-paper's tool
bar. A click opens their panel from the right, as on The Daily Star's
e-paper: the round picture with the initial, the name, the email, **Change
Password**; then **MY PROFILE**, **MY FAVOURITE ARTICLES** and **LOGOUT**.

| Page | What |
|---|---|
| `/epaper/profile` | name, email, mobile, member since, how they sign in, every subscription (the one running in green); name and mobile can be changed |
| `/epaper/password` | the present password, then the new one twice; every other browser signed in to the account is signed out |
| `/epaper/favourites` | the stories saved with **Save as favourite** (♡, the Text View's last tool), the last first; each opens on its page of its edition, Remove takes it off |

Favourites are kept in `en_reader_favs` (a reader keeps 1,000 at most), with
the title, photo and page as they were saved.

## Code

The e-paper is built in layers (clean architecture): each layer only uses the
ones below it.

| Folder | What |
|---|---|
| `epaper/backend/domain` | the rules, with no database or web: editions and pages, The Daily Star's stories and their desks (`dsstory.go`), the English stories and their sections (`story.go`, `sections.go`), laying out the Daily Star edition (`dsedition.go`) and the English one (`english_edition.go`), the Star's page plans (`print.go`, `printplan.go`), drawing the pages (`draw.go`: `dsContinue`, `dsPhotos`), readers and plans (`reader.go`) |
| `epaper/backend/repository` | the database: editions, plans, reads (`edition_repo.go`), the Star's stories and the AI editor's notes (`dsstory_repo.go`), the English stories (`article_repo.go`), readers, sessions, subscriptions, favourites (`reader_repo.go`) |
| `epaper/backend/gateway` | the world outside: the Star's website (`dsweb.go`), epbeta's page plans (`epbeta.go`), photos made smaller (`images.go`), email (`mail.go`), Google and Facebook (`oauth.go`), the AI models (`ai/`) |
| `epaper/backend/usecase` | what the e-paper does: reading the site (`dsfetch.go`), the midnight edition (`dsedition.go`), the AI night editor (`editor.go`), the English edition (`editions.go`), the copy of the hosted site (`mirror.go`), what the pages show (`viewer.go`), the readers (`accounts.go`) |
| `epaper/backend/handler` | the web side: routes, pages, cookies and forms (`site.go`, `accounts.go`, `readerpages.go`) |
| `epaper/frontend/templates` | the pages: the e-paper (`en_epaper.html`), the readers' panel (`en_epaper_account.html`), FAQs, 404 |
| `epaper/frontend/static` | `epaper.js` (setting the text, the continuation pages), `epaper.css`, `account.css`, fonts, logos |
| `epaper/indd-bridge` | the InDesign bridge: pages as `.indd` |
| `epaper/backend/cmd/server` | the e-paper's own server: its settings and the pieces joined |
| `epaper/backend/cmd/epaperuser` | a reader account made by hand |

