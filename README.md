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

Base URL: `http://localhost:8080`

Protected routes require:

```http
Authorization: Bearer <access_token>
```

Error responses use:

```json
{ "error": "message" }
```

### Health

- **`GET /health`** — Checks PostgreSQL and Redis connectivity.
  - `200 OK` (or `503 Service Unavailable` when degraded):
    ```json
    { "status": "ok", "db": "ok", "redis": "ok" }
    ```

### Auth

- **`POST /v1/auth/google`** — Verifies a Google `id_token` and creates or links the user.
  - Request:
    ```json
    { "id_token": "<google_id_token>" }
    ```
  - Response (`200 OK`):
    ```json
    {
      "user": {
        "id": "uuid",
        "email": "user@example.com",
        "display_name": "Doguhan",
        "avatar_url": "https://...",
        "timezone": "UTC",
        "target_jlpt": 5,
        "daily_new_cards": 20,
        "notify_enabled": false,
        "notify_hour": 20,
        "created_at": "2026-12-01T10:00:00Z",
        "updated_at": "2026-12-01T10:00:00Z"
      },
      "access_token": "v4.local....",
      "refresh_token": "hex...",
      "expires_in": 900
    }
    ```
  - Errors: `400` invalid JSON, `401` invalid Google token.

- **`POST /v1/auth/refresh`** — Rotates a refresh token and returns a new token pair.
  - Request:
    ```json
    { "refresh_token": "<refresh_token>" }
    ```
  - Response (`200 OK`): `{ "access_token", "refresh_token", "expires_in" }`
  - Errors: `400` invalid JSON, `401` invalid or expired token.

- **`DELETE /v1/auth/logout`** — Revokes a refresh token.
  - Request:
    ```json
    { "refresh_token": "<refresh_token>" }
    ```
  - Response: `204 No Content`

### User Profile, Stats & Leaderboard (Auth required)

- **`GET /v1/me`** — Returns the authenticated user's profile (`200 OK`).

- **`PUT /v1/me`** — Updates profile and learning/notification preferences (`200 OK`).
  - Request (all fields validated; `timezone` must be IANA, `target_jlpt` 1-5 or `null`, `daily_new_cards` 1-200, `notify_hour` 0-23):
    ```json
    {
      "display_name": "Doguhan",
      "timezone": "Europe/Istanbul",
      "target_jlpt": 4,
      "daily_new_cards": 20,
      "notify_enabled": true,
      "notify_hour": 20
    }
    ```

- **`PUT /v1/me/fcm-token`** — Registers or updates the device's Firebase Cloud Messaging token.
  - Request:
    ```json
    { "fcm_token": "<device_fcm_token>" }
    ```
  - Response: `204 No Content` (`400` if empty).

- **`GET /v1/me/stats`** — Returns XP, streak, and card progress counts (`200 OK`).
  - Response:
    ```json
    {
      "total_xp": 420,
      "current_streak": 7,
      "longest_streak": 14,
      "last_review_at": "2026-12-01T18:00:00Z",
      "total_cards": 50,
      "due_cards": 12,
      "learned_cards": 30
    }
    ```

- **`GET /v1/me/streak`** — Returns current and longest streak (`200 OK`).
  - Response:
    ```json
    { "current": 7, "longest": 14, "last_review_at": "2026-12-01T18:00:00Z" }
    ```

- **`GET /v1/leaderboard/weekly`** — Returns the current ISO week's top 100 users, caller rank, and nearby users (`200 OK`).
  - Response:
    ```json
    {
      "week": "2026-W49",
      "top100": [{ "user_id": "uuid", "display_name": "Doguhan", "xp": 420, "rank": 1 }],
      "my_rank": { "rank": 1, "xp": 420 },
      "neighbors": [{ "user_id": "uuid", "display_name": "Doguhan", "xp": 420, "rank": 1 }]
    }
    ```

### Decks & Cards (Auth required)

- **`POST /v1/decks`** — Creates a deck (`201 Created`).
  - Request: `{ "name": "JLPT N5", "description": "Core vocab", "is_public": false }` (`description` optional).

- **`GET /v1/decks`** — Lists the authenticated user's decks (`200 OK`).

- **`PUT /v1/decks/{deckID}`** — Updates a deck owned by the user (`200 OK`, `403` if not owner, `404` if missing).
  - Request: `{ "name": "JLPT N5", "description": "Updated", "is_public": true }`

- **`DELETE /v1/decks/{deckID}`** — Deletes a deck and removes its cards from the Redis due queue (`204 No Content`).

- **`POST /v1/decks/{deckID}/cards`** — Adds a card to a deck (`201 Created`).
  - Request: `{ "front": "食べる", "back": "to eat (たべる)", "media_url": null }` (`media_url` optional).

- **`GET /v1/decks/{deckID}/cards`** — Lists cards in a deck if owned by the user or `is_public` (`200 OK`).

- **`PUT /v1/decks/{deckID}/cards/{cardID}`** — Updates a card in a deck owned by the user (`200 OK`).
  - Request: `{ "front": "食べる", "back": "to eat", "media_url": null }`

- **`DELETE /v1/decks/{deckID}/cards/{cardID}`** — Deletes a card and removes it from the Redis due queue (`204 No Content`).

- **`POST /v1/decks/{deckID}/cards/{cardID}/reset`** — Resets a card's FSRS state back to New (`state=0`, `reps=0`, `lapses=0`) and re-enqueues it (`200 OK`).

### Study & FSRS Review (Auth required)

- **`GET /v1/study/due`** — Returns due review cards plus new cards capped by the user's `daily_new_cards` setting (`200 OK`).
  - Query params: `limit` (optional, default `50`, max `200`).
  - Response: array of `{ id, deck_id, front, back, media_url, created_at, updated_at, card_state: { id, user_id, card_id, stability, difficulty, state, due_at, reps, lapses, last_review, updated_at } }`.

- **`POST /v1/study/review`** — Submits a card review, updates FSRS scheduling, enqueues an outbox event, and updates streak/XP (`200 OK`).
  - Request (`rating`: `1=Again`, `2=Hard`, `3=Good`, `4=Easy`; `reviewed_at` optional RFC3339):
    ```json
    {
      "card_id": "uuid",
      "rating": 3,
      "duration_ms": 2400,
      "reviewed_at": "2026-12-01T18:00:00Z"
    }
    ```
  - Response (`200 OK`): `{ "card_state": { ... }, "next_due": "2026-12-05T18:00:00Z" }`

### Dictionary, Kanji & Text Analysis

- **`GET /v1/dictionary/search`** (No auth) — Searches JMdict entries in Meilisearch (with Latin romaji-to-kana normalization).
  - Query params: `q` (required), `jlpt` (`1`-`5`, optional), `common` (`true`/`false`, optional), `limit` (optional, default `20`, max `100`).
  - Response (`200 OK`): `{ "hits": [...], "query": "taberu", "total_hits": 12, "limit": 20 }`

- **`GET /v1/dictionary/{entryID}`** (No auth) — Returns a single dictionary entry by UUID (`200 OK`, `404` if missing).

- **`GET /v1/kanji/{character}`** (No auth) — Returns KANJIDIC2 details for a single kanji character (`200 OK`, `400` if not 1 character, `404` if missing).
  - Response (`200 OK`): `{ "id": "uuid", "character": "食", "meanings": ["eat", "food"], "on_readings": ["ショク", "ジキ"], "kun_readings": ["く.う", "た.べる"], "jlpt_level": 5, "stroke_count": 9, "grade": 2 }`

- **`POST /v1/analyze`** (Auth required) — Tokenizes Japanese text with `kagome`, attaches furigana, romaji, dictionary IDs, JLPT breakdown, and whether the user already knows each word.
  - Request:
    ```json
    { "text": "今日は学校に行きました。" }
    ```
  - Response (`200 OK`):
    ```json
    {
      "tokens": [
        {
          "surface": "今日",
          "reading": "きょう",
          "romaji": "kyou",
          "base_form": "今日",
          "pos": "名詞",
          "jlpt": 5,
          "dict_entry_id": "uuid",
          "known": true,
          "furigana": "今日[きょう]"
        }
      ],
      "unknown_count": 2,
      "jlpt_breakdown": { "N5": 3, "unknown": 4 }
    }
    ```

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
