# The e-paper

The day's newspaper, page by page (`/epaper`), as The Daily Star's own
e-paper shows it: the Dhaka Edition and its supplements set on the Star's
page plans, the story beside the page, search, PDF, InDesign pages, and the
readers' panel (sign-in, plans, profile, favourites).

It is a project of its own (https://github.com/jaberpatwary/epaper): its
own Go module (`epaper`, in `go.mod`), its own server, its own Docker
project (`dailystar-epaper`: the e-paper and its Postgres database, two
containers), its own port (**8083**). It uses no code, container or
database of the news portal's (https://github.com/jaberpatwary/agent); the
portal's `/epaper` link only sends readers here.

An edition is one of three kinds:

- the **Daily Star edition** (`DS_EPAPER=true`, this copy only): every story
  the Star's website published the day before, whole, made at midnight; an
  AI night editor chooses the front page and checks the edition;
- a **copy of the hosted site's** (`EN_MIRROR`);
- the copy's **own**, made from the English portal's stories (an
  `en_articles` table in its database), every 20 minutes.

## Running it

This folder (on this PC `E:\autonews\epaper`) is the whole e-paper. Its
settings and the AI keys are in `.env` here (copy `.env.example` to `.env`
and fill it in; never commit or share it).

```
cd E:\autonews\epaper
make start      # the e-paper and its database: http://localhost:8083/epaper
make stop       # stop both (the AI night editor too)
make status     # are they running?
make logs       # the e-paper's log (Ctrl+C to quit)
```

(`make start` is `docker compose up -d --build`, `make stop` is
`docker compose stop`.) Nothing starts by itself after a PC or Docker
restart: run `make start` again, before midnight, for the night's edition.

The database runs in its own container, reachable from this computer only:
`localhost:5434`, database `epaper`, user `postgres`. Its data lives in the
Docker volume `dailystar-epaper_pgdata`, the photos made smaller in
`dailystar-epaper_images`.

Without Docker (Go 1.25), on the database in `.env`'s `DATABASE_URL` (the
database container running):

```
go run ./backend/cmd/server        # http://localhost:8080/epaper (PORT to change)
go test ./...
```

Run one e-paper at a time: two would both read the Star's site and lay out
the same edition.

A reader's account (the sign-in panel's), made by hand:

```
docker compose exec epaper /app/epaperuser -login <name> -password <password> -days 3650
go run ./backend/cmd/epaperuser -login <name> -password <password>
```

## Settings

| Setting | What |
|---|---|
| `PORT` | the port it listens on without Docker (8080; the container's is published as 8083) |
| `DATABASE_URL` | its Postgres without Docker (`localhost:5434`, database `epaper`); in Docker it is the `db` container |
| `DS_EPAPER` | `true`: the Daily Star edition, from thedailystar.net |
| `DS_AI_EDITOR` | `false`: no AI night editor |
| `EN_MIRROR` | without `DS_EPAPER`: the hosted site whose e-paper it copies |
| `EPAPER_PAYWALL`, `EPAPER_PAYMENT` | readers must sign in with a plan; `test`: a plan taken with no money |
| `GOOGLE_*`, `FACEBOOK_*`, `SMTP_*` | "Login with Google/Facebook", the email for a forgotten password |
| `GEMINI_*`, `GROQ_*`, `N8N_GROQ_MODEL`, `N8N_CHECK_MODEL`, `COHERE_*`, `CLOUDFLARE_*` | the AI night editor's models |
| `IMAGE_STORAGE_DIR` | its photos, made smaller (under `epaper/` there), and the editions' PDFs (under `pdf/`) |
| `EPAPER_PRESET_TOKEN` | what the night's pre-setting on this computer carries (`tools/preset.ps1`); `tools/preset-install.ps1` makes one |
| `PORTAL_URL` | where `/en` links go (the portal, `http://localhost:8082`): a copy's own edition's "Home"; the Daily Star edition's "Home" is thedailystar.net |

`docker compose` and `go run` here both read `.env` (`.env.example` lists
every setting).

## Folders

| Folder | What |
|---|---|
| `backend/domain` | the rules: editions and pages, the Star's stories and desks, the English stories and sections, the layouts, the page plans, drawing the pages, readers and plans |
| `backend/repository` | the database: editions, plans, reads, the Star's stories, the AI editor's notes, the English stories, readers |
| `backend/gateway` | the world outside: the Star's website, epbeta's page plans, photos made smaller, email, Google and Facebook; `gateway/ai`, the AI models |
| `backend/usecase` | what the e-paper does: reading the site, the midnight edition, the AI editor, the English edition, the hosted copy, what the pages show, the readers |
| `backend/handler` | routes under `/epaper`, the pages, the readers' cookies and forms |
| `backend/cmd/server` | its server: settings (`config.go`), the pieces joined (`main.go`) |
| `backend/cmd/epaperuser` | a reader account made by hand |
| `frontend/templates` | the e-paper, the readers' panel, FAQs, 404 |
| `frontend/static` | `epaper.js`, `epaper.css`, `account.css`, the Denton fonts, logos (served at `/epaper/static`) |
| `indd-bridge/` | the InDesign bridge: a page as a `.indd` file, on Windows with InDesign |
| `tools/` | the night's pre-setting on this computer: `preset.ps1` (headless Chrome sets the latest editions' pages and prints their PDFs, for every reader), `preset.vbs` (runs it with no window), `preset-install.ps1` (the token in `.env` and the Scheduled Task "DailyStar e-paper preset", every half hour; `-Remove` takes it away) |
| `docs/DS_EPAPER.md` | how the Daily Star edition is made and checked |
| `backup/` | a copy of the e-paper's tables as they were in the portal's database, before they moved here (not in git: it holds the readers' data) |

## Tables

`en_editions`, `ds_editions`, `ep_laid` (the editions as set at night),
`en_print_plans`, `en_epaper_reads`, `ds_stories`, `ds_ranks`, `ds_editor_notes`, `en_readers`,
`en_reader_sessions`, `en_subscriptions`, `en_reset_tokens`,
`en_reader_favs`, and `en_articles` (the English stories, for its own
edition).
