<p align="center">
  <img src="web/public/favicon.svg" width="72" alt="">
</p>
<h1 align="center">Pocket Bookshelf</h1>
<p align="center">
  A small self-hosted reading log: what you read, what you thought of it, the lines worth keeping, and what to read next.<br>
  <b>One binary · one SQLite file · one volume.</b> Book details and covers from Open Library and Google Books.
</p>
<p align="center">
  <a href="https://github.com/abjelosevic88/pocket-homelab-bookshelf/actions"><img src="https://github.com/abjelosevic88/pocket-homelab-bookshelf/actions/workflows/ci.yml/badge.svg?branch=main" alt="CI"></a>
  <a href="https://github.com/abjelosevic88/pocket-homelab-bookshelf/pkgs/container/pocket-homelab-bookshelf"><img src="https://img.shields.io/badge/ghcr.io-amd64%20%7C%20arm64%20%7C%20armv7-blue" alt="image"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-green" alt="MIT"></a>
</p>

---

Goodreads is a social network, and StoryGraph is too. This is just your notebook, built around four things:

- **Add a book in seconds.** Type a title, author or ISBN. The details and cover come from Open Library (no key) and Google Books (free key), and the cover is saved with your data. Pick *Want to read*, *Reading* or *Read*, and you're done.
- **Say what you thought.** Half-star ratings from ½ to 5, your thoughts in your own words, favourites, tags. When you finish a book, the app asks for a rating and a few words while it's still fresh.
- **Keep the good lines.** Save quotes with a page number and a note, or import every Kindle highlight in one go. A random one comes back to you on the home page.
- **Get to know the authors.** Every author gets a page with a short biography and photo, filled in automatically: how many of their books you read, your average rating, and the rest of their bibliography to plan from.
- **Plan what's next.** Want-to-read books form a queue you can reorder, pencil in for a month and start with one tap. A yearly goal tells you whether you're ahead or behind.

<p align="center"><img src="docs/screenshots/now.png" width="900" alt="Reading now: yearly goal, books in progress with page tracking, up next, recently finished, a random quote"></p>

<table>
  <tr>
    <td width="50%"><img src="docs/screenshots/library.png" alt="Library as a cover grid with status and ratings"></td>
    <td width="50%"><img src="docs/screenshots/book.png" alt="A book's page: rating, thoughts, quotes and reading history"></td>
  </tr>
  <tr>
    <td align="center"><sub>The library: covers, ratings, status, filters and search.</sub></td>
    <td align="center"><sub>A book: half-star rating, your thoughts, quotes, every time you read it.</sub></td>
  </tr>
  <tr>
    <td width="50%"><img src="docs/screenshots/add-search.png" alt="Adding a book: search results from Open Library and Google Books"></td>
    <td width="50%"><img src="docs/screenshots/add-pick.png" alt="Picking a result: details, description, status, subjects as tag suggestions"></td>
  </tr>
  <tr>
    <td align="center"><sub>Search by title, author or ISBN…</sub></td>
    <td align="center"><sub>…pick it and say where it stands. Subjects become one-tap tags.</sub></td>
  </tr>
  <tr>
    <td width="50%"><img src="docs/screenshots/authors.png" alt="Authors with photos, years and how many of their books you read"></td>
    <td width="50%"><img src="docs/screenshots/author.png" alt="An author page: biography, your stats, your books and their other books"></td>
  </tr>
  <tr>
    <td align="center"><sub>Authors, filled in from Open Library and Wikipedia.</sub></td>
    <td align="center"><sub>An author: bio, what you read, everything else they wrote.</sub></td>
  </tr>
  <tr>
    <td width="50%"><img src="docs/screenshots/planner.png" alt="Reading plan: up next queue and books planned per month"></td>
    <td width="50%"><img src="docs/screenshots/stats.png" alt="Stats: books per month, ratings, authors, tags"></td>
  </tr>
  <tr>
    <td align="center"><sub>The plan: a queue you can reorder, plus months.</sub></td>
    <td align="center"><sub>Stats per year: pace, ratings, authors, tags, formats.</sub></td>
  </tr>
</table>

<p align="center">
  <img src="docs/screenshots/mobile-now.png" width="260" alt="Reading now on a phone">&nbsp;&nbsp;
  <img src="docs/screenshots/quotes-dark.png" width="520" alt="Quotes in dark mode"><br>
  <sub>Installable PWA: a drawer and an add button on phones, light and dark themes that follow the system.</sub>
</p>

## Features

| Area | What you get |
|---|---|
| **Books** | Title, subtitle, authors, pages, year, publisher, language, ISBN-10/13, description, format (paper / e-book / audio), tags, cover. Statuses: want to read, reading, read, abandoned. |
| **Your verdict** | Half-star rating (0.5–5), free-text thoughts (start from your own templates, e.g. fiction / non-fiction sections; editable under Settings → Templates), favourite flag. A *Finished* dialog asks for the date, rating and a few words in one go. |
| **Reading history** | Every time through a book, with start and finish dates. Re-reads count again in that year, and abandoned reads are kept separately. Past reads can be added later. |
| **Progress** | Current page with a percentage for books in progress, updated inline from the home page. |
| **Quotes** | Text, page or location, your note. Searchable, with a random one on the home page and the Quotes page. |
| **Plan** | Want-to-read queue: reorder, plan for a month (overdue months are flagged), note why you want to read it or who recommended it, start reading with one tap. Yearly goal with pace (“3 behind schedule”). |
| **Authors** | Created from your books automatically, then filled in from Open Library in the background: short biography (Wikipedia summary when linked), birth/death, photo. Per author: books read, reading, planned, average rating, pages; your books; their full bibliography (English titles where an English edition exists) with one-tap *Want* / *Read it*. Find and follow new authors, edit name (renames it on every book, merges duplicates), bio, dates and photo, re-link to the right Open Library author. |
| **Ask about a book** | Every book gets its own Pocket AI chats (with Pocket Core): tap a ready question that suits where the book stands — *Recap so far*, *Who's who*, *Discuss the ending*, *Read next*… (yours to edit under Settings → Templates) — or ask your own. Pocket AI gets the book, your page (so it keeps what comes after it to itself), your thoughts and quotes. The book's chats are listed on its page and open beside it. See [Ask about a book](#ask-about-a-book-pocket-ai). |
| **Characters** | Every novel's characters with a short, spoiler-free note on each, in each of your preferred languages (switch on the book page). Written in the background with Pocket AI (on your API key there — Anthropic, OpenAI or Google) or your OpenAI key (Settings → AI); one book by hand with `scripts/characters.py`. See [Characters](#characters). |
| **Stats** | Per year: books, pages, average rating, books per month, rating distribution, top authors and tags, formats, longest book, the finished list. All-time totals. |
| **Metadata** | Open Library and Google Books, searched in parallel, deduplicated by ISBN. ISBN queries pin the exact edition. Covers are downloaded and stored locally, and any book can re-fetch details and cover later. See [docs/metadata.md](docs/metadata.md). |
| **Import** | Goodreads and StoryGraph CSV exports (ratings, reviews, dates, shelves); missing covers are fetched afterwards by ISBN. **Kindle highlights** from `My Clippings.txt`: matched to your books (also across translations, via Open Library), notes attached, re-imports only add what is new. |
| **People** | Multi-user, and every account has its own private shelf. Admins manage users. Login modes: local accounts, proxy header (Authelia / Authentik / Tinyauth) or none. |
| **Automation** | REST API with personal tokens: `GET /api/v1/dashboard` for Homepage/Glance widgets, `POST /api/v1/books/{id}/progress` from an iOS Shortcut, `GET /api/v1/quotes?random=1` for a quote anywhere. Prometheus `/metrics`, `/healthz`, `/readyz`. With **Pocket Core** on the box: registers itself, publishes `bookshelf.started` / `bookshelf.finished` / `bookshelf.abandoned` / `bookshelf.rated`, accepts paired-phone tokens, and offers **Sign in with Pocket Core** on the login page with no configuration (the app receives its OpenID Connect client when it registers). |
| **Ops-friendly** | Single static binary with an embedded web app, SQLite with WAL, `VACUUM INTO` backups, JSON and CSV export, multi-arch image (~15 MB), runs as non-root, no outbound calls except catalogue lookups (and OpenAI, if you give it a key). |

## Quick start

```bash
mkdir pocket-bookshelf && cd pocket-bookshelf
curl -O https://raw.githubusercontent.com/abjelosevic88/pocket-homelab-bookshelf/main/docker-compose.yml
docker compose up -d
# open http://localhost:8080 and create your account
```

Or with plain Docker:

```bash
docker run -d --name pocket-bookshelf -p 8080:8080 -v ./data:/data -e TZ=Europe/Berlin \
  ghcr.io/abjelosevic88/pocket-homelab-bookshelf:latest
```

Want to look around first? Add `-e DEMO_DATA=true -e AUTH_MODE=none` to get a sample shelf with no login.

Binaries for Linux, macOS and Windows are attached to every [release](https://github.com/abjelosevic88/pocket-homelab-bookshelf/releases), and a systemd unit is in [deploy/systemd](deploy/systemd).

## Configuration

Everything is an environment variable with a sensible default. The important ones:

| Variable | Default | Notes |
|---|---|---|
| `TZ` | `UTC` | Decides what “today” is for finish dates and the current year. Set it. |
| `BASE_URL` | – | Public URL (informational). |
| `DATA_DIR` | `/data` | Database, covers and backups live here. |
| `AUTH_MODE` | `local` | `local` (built-in login, multi-user), `proxy` (trust `Remote-User` from your SSO proxy; users auto-created), `none` (single implicit user with no login, for a trusted LAN only). |
| `ADMIN_EMAIL` / `ADMIN_PASSWORD` | – | Create the first admin without the setup screen. |
| `SECURE_COOKIES` | `false` | Set `true` behind HTTPS. |
| `GOOGLE_BOOKS_API_KEY` | – | Enables Google Books for the owner (everyone can also set their own in Settings → Book search). |
| `DEMO_DATA` | `false` | Seed a sample shelf into an empty database. |

The full list is in [docs/configuration.md](docs/configuration.md), and reverse-proxy snippets are in [docs/reverse-proxy.md](docs/reverse-proxy.md).

## Automation

Create a token under **Settings → API tokens**, then:

```bash
# where am I in the book? (iOS Shortcut, n8n, …)
curl -X POST https://bookshelf.example.com/api/v1/books/12/progress \
  -H "Authorization: Bearer pb_…" -H "Content-Type: application/json" -d '{"page": 142}'

# finished it
curl -X POST https://bookshelf.example.com/api/v1/books/12/status \
  -H "Authorization: Bearer pb_…" -H "Content-Type: application/json" \
  -d '{"status": "read", "rating": 4.5, "review": "Slow start, then it takes over."}'

# compact status for a Homepage / Glance widget
curl -H "Authorization: Bearer pb_…" https://bookshelf.example.com/api/v1/dashboard
# → {"reading":2,"read_this_year":14,"yearly_goal":24,"goal_percent":58,"want":9,…}
```

Everything else, including a Homepage `customapi` widget, is in [docs/api.md](docs/api.md).

**App links (Pocket Core):** another Pocket app the person allowed in Core can act for them here with a five-minute `pcx_` token. Bookshelf offers `books:read` ("See your books": `GET /books`, `GET /books/{id}`, which book is linked to a Pocket Library book) and `books:write` ("Update your books": set a book's status and rating, add it, link and unlink it — Pocket Library uses it so its status and stars land here); `GET /auth/me` answers any linked app. The token acts as that person and sees only their shelf; every other route answers 403. Pocket Day uses it for the day's reading. The link can be switched off in Core → **Links** (box-wide) or under **Settings → Apps acting for me** (per person).

**Search, Day and Hub (Pocket Core):** Bookshelf tells Core what the apps that bring everything together can ask it, so they find it on their own. Pocket Search finds your books by title, author, series and tag (`!books`, `!book`). Pocket Day can read the day's reading: each book you read or listened to with its pages and minutes, and the books you started or finished. Pocket Hub shows what you are reading now with how far you are and how many books you have read this year, and its quick line can put a title on **Want to read**. Each has its own link (`pocket:search`, `pocket:day`, `pocket:widget`, `pocket:capture`) that opens one route and nothing else; in Core → Links they sit under the asking app's "every app" switch. Routes and shapes: [docs/api.md](docs/api.md#what-pocket-search-pocket-day-and-pocket-hub-ask).

## Audiobooks (Pocket Audiobooks)

With Pocket Core, Bookshelf uses Pocket Audiobooks' `listening:read` link (as you) every ten minutes: an audiobook you finish there — in its web player or any Audiobookshelf app — becomes a read on the day you finished it, matched to a book on your shelves by title and author, or added as an *audio* book with its cover; one you have started (half a minute of listening is enough) goes on **Reading**, and its progress follows where you are in it (time listened, time left). Every listening session goes in the book's **Reading log** (next to e-reader sittings, Pocket Library reading and pages you log by hand) and counts in Stats and the day's reading. Each finish is taken in once, and a book you remove is not added again. **Settings → Audiobooks** switches it off for you and has "Look now". The link starts off: turn on “Pocket Bookshelf → Pocket Audiobooks” in Core → Links.


## Ebooks (Pocket Library)

With Pocket Core, Bookshelf uses Pocket Library's `reading:read` link (as you) every ten minutes (or as often as you choose): an ebook you finish there — in its web reader, in KOReader or on a CrossPoint e-reader — becomes a read on the day you finished it; one you are reading goes on **Reading** and its page follows your place; your highlights and notes there become quotes. Books are matched by ISBN, else by title and author, or added as an *ebook* with its cover and a link back. Each finish, start and highlight is taken in once, and a book you remove is not added again. **Settings → Library** switches it off for you and has "Look now". The link starts off: turn on “Pocket Bookshelf → Pocket Library” in Core → Links.

A book's page shows its twin in Pocket Library: **Open** it there, **Unlink** it (the sync then never matches or adds that Library book again), or, when the sync didn't find it, **Link…** and pick it from a search of your Library (`library:read`). Pocket Library can link books too, and set their status and rating here, through `books:write`.

## Get it (Pocket Requests)

With Pocket Core, a book's page has a **Get it** box: for the ebook and the audiobook it says whether the book is already on the server (with a link to open it in Pocket Library or Pocket Audiobooks), how far along your request is (waiting, downloading, arriving — with a link to the request), or offers **Get ebook** / **Get audiobook**, which asks Pocket Requests for it as you. Rows in the **Reading plan** have the same as a small menu. Bookshelf talks to Requests through the `requests:read` + `requests:write` link; your browser never sees the token. Without the link the buttons stay, greyed out, with the reason. The link starts off: turn on “Pocket Bookshelf → Pocket Requests” in Core → Links.

- **Languages**: the ebook can be asked for in any language you read or in one of them (Serbian, English…); each language is its own request, and the box lists them per language.
- **Authors**: an author's page marks each of their books — on your shelf and in “Other books” — as *Ebook here* / *Audiobook here* (opens it) or with the request's state, and has a Get menu on each. Books Pocket Requests knows by them that aren't in either list come in a “More by … in Pocket Requests” card.
- **+ Want**: adding a book to Want to read offers “Also get it? Ebook · Audiobook”. Or choose in Settings → Requests to ask for the ebook, the audiobook or both every time — done by the server, so it also works for books added through the API. Nothing is ever asked while the link is off; “already asked” or “already here” counts as done.

## Ask about a book (Pocket AI)

With Pocket Core and Pocket AI, a book's page has **Ask about this book**: ready questions for where the book stands (reading: recap so far, who's who; finished: the ending, themes, what to read next; want to read: is it for me?) and a box for your own. Each starts a Pocket AI Ask chat about the book — Claude with your Pocket tools — that knows the book, where you are in it, your thoughts and your quotes, and won't spoil what comes after your page. The book's chats stay listed on its page and open in a panel beside it.

Turn on the link once in Pocket Core: Links → *Pocket Bookshelf → Pocket AI* (“Start chats about your items”), and Ask must be connected in Pocket AI. Edit the questions and pick the model under Settings → Templates. API: `GET`/`POST /api/v1/books/{id}/chats` ([docs/api.md](docs/api.md)).

## Reader sync (KOReader, CrossPoint)

Bookshelf is a KOSync server, the protocol behind KOReader's "Progress sync" (sync.koreader.rocks).
Pick a sync username and password under **Settings → Reader sync**, then point a device at
`BASE_URL/kosync` (or at a dedicated port, `KOSYNC_PORT`, that serves nothing else and can be
published on its own):

- **KOReader**: Tools → Progress sync → Custom sync server, then *Login* (registration is closed).
- **CrossPoint**: KOReader Sync settings; with "send metadata" on, books match by title.
- **CrossPoint Sync**: Connections → *Another KOSync server* mirrors progress here.

Devices know a book by its file hash. A file is matched to a book on the shelf by the title and
authors the device sends (else its file name). A book that is not on the shelf is looked up in the
catalogues and added as *Reading* (switch off under Settings → Reader sync); ambiguous ones are
linked by hand. Progress on a linked book moves its current page and starts it when it was on the
want-to-read list.

CrossPoint Sync's mirror forwards only the hash. Connect your CrossPoint Sync account in the same
place and Bookshelf reads titles, authors, covers, page counts and finished / did-not-finish
statuses from it (right after an unknown book shows up, and every 15 minutes). Every update is kept
raw in `kosync_events`, viewable per book under *History*.

**Reading log.** Each book page lists every sitting on the e-reader: when, how many pages and how
long. A session runs from the device asking for the position (it does when it opens the book or
wakes) to the update it sends on sleep, close or every few pages; updates less than 45 minutes
apart continue it, and breaks under 15 minutes keep it one session. When the start was not seen
(CrossPoint Sync's mirror forwards updates, not opens) the minutes are estimated from your own pace
and shown with a `~`. Pages are the share of the book times its page count. Pocket Day reads the
sessions from `GET /api/v1/reading/sessions`.

## Characters

The book page lists each novel's characters with a one- or two-sentence note on each — only what you learn
in the first chapters, so nothing is spoiled — in every preferred language (Settings → Book search). Non-fiction
gets none.

**With an OpenAI key** (Settings → AI — each person their own; `OPENAI_API_KEY` counts for the owner) the app writes the characters of that person's books itself, in the background:
right after a book is added, whenever the refresh button on a book page asks for a rewrite, and every 30 minutes for anything
still missing. Pick the model there (the list comes from your account; default `gpt-5-mini`) and whether it
may search the web — more accurate for translations and lesser-known books. Answers come back as strict,
schema-checked JSON. A bad key or an empty quota pauses writing until the settings change; a book that fails
otherwise is retried after two hours. `OPENAI_BASE_URL` points it at another server that speaks the
Responses API.

**With Pocket AI** (through Pocket Core) the same background writing — characters, the short summary and series
facts for new books, covers found after an import — is marked as automatic work. A Claude subscription is for a
person's own use, so Pocket AI runs it only on their API key (Anthropic, OpenAI or Google; Pocket AI → Settings →
App defaults → "API key for apps"). Without one the app waits, nothing counts as failed, and Settings → AI and the book page say
where to add it. What you press yourself (the AI cover picker, *Find missing covers*) still uses the subscription.

`scripts/characters.py` writes one book's characters by hand with a command-line model you're signed in to —
Claude Code (`claude -p`) or the Codex CLI (`codex exec`). Don't run it from cron or a timer: a subscription is
for personal use. A run over everything missing needs `ENGINE` and `ANTHROPIC_API_KEY`:

```bash
BOOKSHELF_URL=http://localhost:8171 BOOKSHELF_TOKEN=pb_… python3 scripts/characters.py --book 42
```

A token covers the books of the person it belongs to (admins too); each person runs it with their own token. The API is in [docs/api.md](docs/api.md#characters).

## Backups

The database is a single file, and covers sit next to it in `covers/`.

- **UI:** Settings → Backup & data → *Download database* (a consistent `VACUUM INTO` copy).
- **CLI:** `docker exec pocket-bookshelf pocket-bookshelf backup` writes to `/data/backups/`.
- **API:** `GET /api/v1/backup`.
- **Export:** JSON (complete and re-importable) or CSV (one row per book).

Restic / Borg / Backrest users: back up `DATA_DIR`, but snapshot the live `pocket-bookshelf.db` through one of the methods above rather than copying the WAL files raw. See [docs/backup.md](docs/backup.md).

## Development

```bash
make dev      # Go API on :8080 (demo data, no login) + Vite on :5173
make test     # go vet + go test + tsc
make all      # production build: web UI embedded into ./pocket-bookshelf
```

Requires Go 1.22+ and Node 20+. Stack: Go + chi + modernc SQLite (no CGO), and React 19 + Vite + TypeScript with no UI framework. Planned next steps are in [docs/roadmap.md](docs/roadmap.md).

## Credits

Book data and covers come from [Open Library](https://openlibrary.org/) (Internet Archive) and [Google Books](https://books.google.com/). Sibling projects built the same way are [Pocket Habits](https://github.com/abjelosevic88/pocket-homelab-habit-tracker), [Pocket Inventory](https://github.com/abjelosevic88/pocket-homelab-inventory), [Pocket Invoicing](https://github.com/abjelosevic88/pocket-homelab-invoicing), [Pocket Split](https://github.com/abjelosevic88/pocket-homelab-cost-split) and [Pocket Subtitles](https://github.com/abjelosevic88/pocket-homelab-subtitles).

## License

MIT

## Choosing the AI provider

In Settings, text generation defaults to **Automatic — prefer Pocket AI**.
If Pocket Core reports an enabled link from this app to Pocket AI, generation
uses Pocket AI's Claude account and model for the signed-in person. Otherwise,
automatic mode uses that person's saved OpenAI-compatible configuration. You
can explicitly select **Pocket AI** or **OpenAI**. Standalone installs need no
Pocket Core or Pocket AI and continue to use their own API keys.

Upgrade Pocket AI and this app together. On existing Core installations, approve
the new **Generate text** (`inference:write`) link under **Core → Links**; new
permissions are not automatically granted by an app update. The person's
**Apps acting for me** switch must also be enabled. Existing opt-outs are
preserved. Every generation request obtains a fresh, person-scoped token.

Core outages and Pocket AI generation failures are reported without silently
retrying against OpenAI. Pocket AI runs a text-only, temporary Claude session
without tools, filesystem access, MCP servers or saved conversation history.
The model and Claude account come from the person's Pocket AI settings.

The background character writer uses the same provider choice. Web search and
the OpenAI model selector apply only to OpenAI; Pocket AI uses its existing
knowledge and can report unknown books.

Pocket AI model selection: AI settings offer the models discovered from your connected Claude account. “Use Pocket AI default” follows your current model in Pocket AI (Sonnet when no model is set). An explicit choice is saved per person in this app and never changes the Pocket AI default or your OpenAI model. Loading models does not create a chat or send a generation prompt. If a saved model is no longer offered, choose another model or return to the default; generation does not silently substitute a different model.
