## Yerel geliştirme

### Gereksinimler

- Docker Compose (PostgreSQL 16, Redis 7 ve Meilisearch 1.11 için).
- Yerel API'yi Docker dışında çalıştıracaksanız Go 1.26.
- Google ile giriş deneyecekseniz Google OAuth istemci kimliği ve istemciden alınmış geçerli bir Google ID token.
- Sözlük aramasında sonuç görmek için JMdict XML dosyası. Kanji içeriği eklemek için isteğe bağlı KANJIDIC2 XML dosyası.

### Docker Compose ile başlatma

Repo kökünde:

```sh
cp .env.example .env
```

`.env` içindeki `PASETO_SECRET_KEY` değerini en az 32 karakterlik bir yerel anahtarla değiştirin. Google login için `GOOGLE_CLIENT_ID` değerini de ayarlayın. `.env` gizli bilgiler içerdiği için repoya eklemeyin. Sonra tüm servisleri derleyip başlatın:

```sh
docker compose up --build -d
docker compose ps
curl -i http://localhost:8080/health
```

Compose, PostgreSQL, Redis ve Meilisearch sağlıklı olduktan sonra API konteynerinde migration'ları çalıştırır ve API'yi `http://localhost:8080` adresinde açar. Sağlık cevabında `status`, `db` ve `redis` alanlarının `ok` olması beklenir. Logları izlemek için `docker compose logs -f api`; durdurmak için `docker compose down` kullanın. `docker compose down -v` veritabanı, Redis ve Meilisearch volume'larını da siler.

### Servisleri Docker'da, API'yi yerelde çalıştırma

`.env.example` dosyasını `.env` olarak kopyalayıp en az `PASETO_SECRET_KEY` değerini düzenleyin. Compose dosyası API'yi de başlattığından sadece bağımlılıkları açın:

```sh
docker compose up -d postgres redis meilisearch
go run ./cmd/api --migrate
go run ./cmd/api
```

API `APP_PORT` (varsayılan `8080`) üzerinde dinler. `Ctrl+C` ile yerel süreci kapatın; bağımlılıkları `docker compose down` ile durdurabilirsiniz. API başlarken PostgreSQL ve Redis'e bağlanır. Google istemci kimliği verilmezse servis açılır ancak Google login endpoint'i token'ları reddeder.

### Sözlük verisini yükleme

API veya importer için gereken PostgreSQL migration'ları önce uygulanmış olmalı. JMdict/KANJIDIC2 XML dosyaları projeye dahil değildir; güvenilir kaynaktan edinip dosya yolunu verin. Komutları proje kökünde çalıştırın:

```sh
go run ./cmd/importer --source jmdict --file /dosya/yolu/JMdict_e.xml
go run ./cmd/importer --source kanjidic --file /dosya/yolu/kanjidic2.xml
go run ./cmd/importer --source meilisearch
```

İlk iki komut XML içeriğini PostgreSQL'e aktarır. Son komut PostgreSQL'deki sözlük kayıtlarını Meilisearch indeksine eşitler; sözlük araması için bu adımı import sonrasında çalıştırın. Importer ayrı bir Compose servisi değildir ve `.env` dosyasını okur.

### API akışı ve örnek istekler

Uçtan uca HTTP istekleri [curl.http](curl.http) dosyasındadır. VS Code REST Client eklentisi veya JetBrains HTTP Client ile açıp istekleri sırayla çalıştırabilirsiniz. Dosyanın başındaki `@baseUrl` varsayılan olarak yerel API'yi gösterir. Önce sağlık kontrolü, sonra Google login; login cevabındaki `access_token` ve `refresh_token` değerlerini dosyanın `@accessToken` ve `@refreshToken` değişkenlerine, oluşturduğunuz deste `@deckId`'ye ve due kart `@cardId`'ye girin. Sözlük kaydı ID'sini arama cevabından `@entryId`'ye aktarın. Login için örnek/geliştirme token'ı yoktur; gerçek Google ID token gerekir.

Endpoint özeti:

| Yöntem | Yol | Giriş | Amaç |
| --- | --- | --- | --- |
| GET | `/health` | Hayır | PostgreSQL ve Redis durumunu kontrol eder |
| POST | `/v1/auth/google` | Hayır | Google ID token ile giriş/kayıt |
| POST | `/v1/auth/refresh` | Hayır | Refresh token'ı döndürür; eski token geçersiz olur |
| DELETE | `/v1/auth/logout` | Hayır | Refresh token'ı iptal eder |
| GET, PUT | `/v1/me` | Evet | Profil ve öğrenme tercihleri |
| GET | `/v1/dictionary/search?q=...` | Hayır | Sözlükte arama; isteğe bağlı `jlpt`, `common`, `limit` |
| GET | `/v1/dictionary/{entryID}` | Hayır | Sözlük kaydını ID ile getirir |
| POST | `/v1/analyze` | Evet | Japonca metni tokenize eder ve kullanıcı bilgisini ekler |
| GET, POST | `/v1/decks` | Evet | Desteleri listele/oluştur |
| GET, POST | `/v1/decks/{deckID}/cards` | Evet | Kartları listele/deste içine ekle |
| GET | `/v1/study/due` | Evet | Sırası gelen kartları getirir |
| POST | `/v1/study/review` | Evet | Kart puanını işler ve FSRS planını günceller |
| GET | `/v1/leaderboard/weekly` | Evet | Haftalık XP sıralaması |
| GET | `/v1/me/streak` | Evet | Kullanıcının mevcut/en uzun serisi |

Korunan endpoint'lerde `Authorization: Bearer <access_token>` kullanılır. Access token 15 dakika geçerlidir; refresh token 30 günlük oturum içindir. `PUT /v1/me` tüm alanları ister (`display_name`, IANA `timezone`, `target_jlpt` 1–5 veya `null`, `daily_new_cards` 1–200, `notify_enabled`, `notify_hour` 0–23). Review puanı `1` (Again) ile `4` (Easy) arasındadır. JSON gövdelerinde bilinmeyen alanlar reddedilir.

### Yapılandırma notları

`DATABASE_URL`, `REDIS_URL` ve en az 32 bayt `PASETO_SECRET_KEY` gereklidir. `MEILISEARCH_URL` ve `MEILISEARCH_MASTER_KEY` arama servisine, `GOOGLE_CLIENT_ID` kimlik doğrulamaya aittir. Bildirim gönderimi için ayrıca FCM proje/kimlik bilgileri gerekir; bunlar API istek akışını çalıştırmak için gerekli değildir.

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
