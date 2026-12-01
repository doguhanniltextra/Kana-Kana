# Kana-Kana Backend

Go backend for a Japanese spaced-repetition (SRS) flashcard and dictionary mobile app, backed by PostgreSQL, Redis, and Meilisearch.

## What it does

- **Auth & User Profile:** Verifies Google OpenID Connect ID tokens, issues PASETO v4.local access tokens with rotating refresh tokens, and stores user preferences (`timezone`, `target_jlpt`, `daily_new_cards`, `notify_hour`, `fcm_token`).
- **Decks, Cards & FSRS:** Deck and card CRUD, deterministic FSRS scheduling (`go-fsrs/v3`), a Redis sorted-set due queue (`due_queue:<userID>`) with PostgreSQL fallback and warm-up, daily new-card capping, and card progress reset.
- **Dictionary & Text Analysis:** Streaming XML importer for JMdict and KANJIDIC2, Meilisearch indexing and search with romaji-to-kana normalization, single-kanji lookup, and morphological text analysis (`kagome/v2`) with furigana, JLPT breakdown, and user-known word matching.
- **Streaks, Leaderboard & Reminders:** Timezone-aware daily streaks, review XP, weekly ISO-week Redis leaderboards, a PostgreSQL outbox worker (`FOR UPDATE SKIP LOCKED`), and a Redis-locked FCM reminder scheduler.

## Project layout

```text
cmd/
  api/          HTTP server and Goose migration runner (--migrate)
  worker/       Outbox event poller (review.completed)
  scheduler/    Periodic FCM review reminder dispatcher
  importer/     CLI to import JMdict/KANJIDIC2 XML into Postgres and sync Meilisearch
internal/
  config/       Env config loader (viper + godotenv)
  user/         Google OAuth, PASETO tokens, profile, streaks, XP, leaderboard
  srs/          Decks, cards, Redis due-queue, FSRS review processing
  content/      JMdict and KANJIDIC2 streaming XML parsers
  search/       Meilisearch client/indexer/searcher, kanji lookup, text analyzer
  analytics/    Transactional outbox worker
  notify/       Redis-locked reminder scheduler and FCM HTTP v1 sender
pkg/
  fsrs/         go-fsrs/v3 wrapper
  japaneseutil/ kagome tokenizer, script detection, Hepburn romaji/kana, furigana
  clock/        Timezone-aware day and streak calculations
migrations/     Embedded Goose SQL migrations (00001-00013)
```

## Running locally

1. Copy the example environment file and set `PASETO_SECRET_KEY` (32+ bytes) and `GOOGLE_CLIENT_ID`:

```bash
cp .env.example .env
```

2. Start PostgreSQL, Redis, and Meilisearch:

```bash
docker compose up -d postgres redis meilisearch
```

3. Run database migrations and start the API server:

```bash
go run ./cmd/api --migrate
go run ./cmd/api
```

4. Optional background processes:

```bash
go run ./cmd/worker
go run ./cmd/scheduler
```

5. Optional dictionary import (place `JMdict.xml` and `kanjidic2.xml` under `data/`):

```bash
go run ./cmd/importer --source jmdict --file data/JMdict.xml
go run ./cmd/importer --source kanjidic --file data/kanjidic2.xml
go run ./cmd/importer --source meilisearch
```

## API endpoints

| Method | Path | Auth | Description |
|---|---|---|---|
| `GET` | `/health` | No | Checks PostgreSQL and Redis connectivity |
| `POST` | `/v1/auth/google` | No | Exchanges a Google `id_token` for access/refresh tokens |
| `POST` | `/v1/auth/refresh` | No | Rotates refresh token and returns a new token pair |
| `DELETE` | `/v1/auth/logout` | No | Revokes a refresh token |
| `GET` | `/v1/me` | Yes | Returns the authenticated user profile |
| `PUT` | `/v1/me` | Yes | Updates display name, timezone, JLPT target, and notification settings |
| `PUT` | `/v1/me/fcm-token` | Yes | Registers or updates the user's FCM device token |
| `GET` | `/v1/me/stats` | Yes | Returns XP, streak, total/due/learned card counts |
| `GET` | `/v1/me/streak` | Yes | Returns current and longest streak |
| `GET` | `/v1/leaderboard/weekly` | Yes | Returns weekly top 100, user rank, and neighbors |
| `POST` | `/v1/decks` | Yes | Creates a deck |
| `GET` | `/v1/decks` | Yes | Lists the user's decks |
| `PUT` | `/v1/decks/{deckID}` | Yes | Updates a deck |
| `DELETE` | `/v1/decks/{deckID}` | Yes | Deletes a deck and removes its cards from the due queue |
| `POST` | `/v1/decks/{deckID}/cards` | Yes | Adds a card to a deck |
| `GET` | `/v1/decks/{deckID}/cards` | Yes | Lists cards in a deck |
| `PUT` | `/v1/decks/{deckID}/cards/{cardID}` | Yes | Updates a card |
| `DELETE` | `/v1/decks/{deckID}/cards/{cardID}` | Yes | Deletes a card and removes it from the due queue |
| `POST` | `/v1/decks/{deckID}/cards/{cardID}/reset` | Yes | Resets a card's FSRS state to New |
| `GET` | `/v1/study/due` | Yes | Returns due review cards and capped new cards |
| `POST` | `/v1/study/review` | Yes | Submits a review (`rating` 1-4), updates FSRS state, streak, and XP |
| `GET` | `/v1/dictionary/search` | No | Searches dictionary entries (`q`, `jlpt`, `common`, `limit`) |
| `GET` | `/v1/dictionary/{entryID}` | No | Fetches a dictionary entry by UUID |
| `GET` | `/v1/kanji/{character}` | No | Fetches KANJIDIC2 details for a single kanji character |
| `POST` | `/v1/analyze` | Yes | Tokenizes Japanese text with furigana, JLPT breakdown, and known status |

## Tests

```bash
go test -race ./...
```

## Dictionary data license

Dictionary and kanji data imported via `cmd/importer` use [JMdict and KANJIDIC2](https://www.edrdg.org/) by the Electronic Dictionary Research and Development Group, licensed under **CC BY-SA 4.0**.

## Dependency licenses

Versions below are taken from `go.mod`. License identifiers were checked against the license files or project metadata for the declared modules. `Indirect` indicates a module declared as an indirect dependency in `go.mod`.

### Direct dependencies

| Package | Version | License | Usage |
| --- | --- | --- | --- |
| [aidanwoods.dev/go-paseto](https://github.com/aidantwoods/go-paseto) | v1.6.0 | MIT | PASETO token creation and validation |
| [github.com/coreos/go-oidc/v3](https://github.com/coreos/go-oidc) | v3.21.0 | Apache-2.0 | Google OpenID Connect token verification |
| [github.com/go-chi/chi/v5](https://github.com/go-chi/chi) | v5.5.0 | MIT | HTTP routing and middleware |
| [github.com/google/uuid](https://github.com/google/uuid) | v1.6.0 | BSD-3-Clause | UUID identifiers |
| [github.com/jackc/pgx/v5](https://github.com/jackc/pgx) | v5.13.0 | MIT | PostgreSQL driver and connection pool |
| [github.com/joho/godotenv](https://github.com/joho/godotenv) | v1.5.1 | MIT | Optional `.env` loading |
| [github.com/pressly/goose/v3](https://github.com/pressly/goose) | v3.30.2 | MIT | Database migrations |
| [github.com/redis/go-redis/v9](https://github.com/redis/go-redis) | v9.24.1 | BSD-2-Clause | Redis client |
| [github.com/spf13/viper](https://github.com/spf13/viper) | v1.21.0 | MIT | Configuration loading |
| [github.com/stretchr/testify](https://github.com/stretchr/testify) | v1.12.1 | MIT | Test assertions |

### Indirect dependencies

| Package | Version | License |
| --- | --- | --- |
| [aidanwoods.dev/go-result](https://github.com/aidantwoods/go-result) | v0.3.1 | MIT |
| [github.com/andybalholm/brotli](https://github.com/andybalholm/brotli) | v1.3.0 | MIT |
| [github.com/cespare/xxhash/v2](https://github.com/cespare/xxhash) | v2.3.0 | MIT |
| [github.com/fsnotify/fsnotify](https://github.com/fsnotify/fsnotify) | v1.9.0 | BSD-3-Clause |
| [github.com/go-jose/go-jose/v4](https://github.com/go-jose/go-jose) | v4.1.4 | Apache-2.0 |
| [github.com/go-viper/mapstructure/v2](https://github.com/go-viper/mapstructure) | v2.4.0 | MIT |
| [github.com/golang-jwt/jwt/v5](https://github.com/golang-jwt/jwt) | v5.3.1 | MIT |
| [github.com/ikawaha/kagome-dict](https://github.com/ikawaha/kagome-dict) | v1.1.8 | MIT |
| [github.com/ikawaha/kagome-dict/ipa](https://github.com/ikawaha/kagome-dict) | v1.2.7 | MIT |
| [github.com/ikawaha/kagome-dict/uni](https://github.com/ikawaha/kagome-dict) | v1.2.6 | MIT |
| [github.com/ikawaha/kagome/v2](https://github.com/ikawaha/kagome) | v2.11.1 | MIT |
| [github.com/jackc/pgpassfile](https://github.com/jackc/pgpassfile) | v1.0.0 | MIT |
| [github.com/jackc/pgservicefile](https://github.com/jackc/pgservicefile) | v0.0.0-20240606120523-5a60cdf6a761 | MIT |
| [github.com/jackc/puddle/v2](https://github.com/jackc/puddle) | v2.2.3 | MIT |
| [github.com/meilisearch/meilisearch-go](https://github.com/meilisearch/meilisearch-go) | v0.37.0 | MIT |
| [github.com/mfridman/interpolate](https://github.com/mfridman/interpolate) | v0.2.0 | MIT |
| [github.com/open-spaced-repetition/go-fsrs/v3](https://github.com/open-spaced-repetition/go-fsrs) | v3.3.1 | MIT |
| [github.com/pelletier/go-toml/v2](https://github.com/pelletier/go-toml) | v2.2.4 | MIT |
| [github.com/sagikazarmark/locafero](https://github.com/sagikazarmark/locafero) | v0.11.0 | MIT |
| [github.com/sourcegraph/conc](https://github.com/sourcegraph/conc) | v0.3.1-0.20240121214520-5f936abd7ae8 | MIT |
| [github.com/spf13/afero](https://github.com/spf13/afero) | v1.15.0 | Apache-2.0 |
| [github.com/spf13/cast](https://github.com/spf13/cast) | v1.10.0 | MIT |
| [github.com/spf13/pflag](https://github.com/spf13/pflag) | v1.0.10 | BSD-3-Clause |
| [github.com/subosito/gotenv](https://github.com/subosito/gotenv) | v1.6.0 | MIT |
| [go.uber.org/atomic](https://github.com/uber-go/atomic) | v1.12.0 | MIT |
| [go.uber.org/multierr](https://github.com/uber-go/multierr) | v1.11.0 | MIT |
| [go.yaml.in/yaml/v3](https://github.com/yaml/go-yaml) | v3.0.6 | MIT / Apache-2.0 |
| [golang.org/x/crypto](https://go.googlesource.com/crypto) | v0.58.0 | BSD-3-Clause |
| [golang.org/x/oauth2](https://go.googlesource.com/oauth2) | v0.36.0 | BSD-3-Clause |
| [golang.org/x/sync](https://go.googlesource.com/sync) | v0.25.0 | BSD-3-Clause |
| [golang.org/x/sys](https://go.googlesource.com/sys) | v0.50.0 | BSD-3-Clause |
| [golang.org/x/text](https://go.googlesource.com/text) | v0.44.0 | BSD-3-Clause |

Kagome dictionary packages include dictionary data. Review their bundled notices and upstream license terms when redistributing those assets.
