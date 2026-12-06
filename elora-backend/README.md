# Elora Business Directory API

Go REST API for a business-profile directory. Users register with a phone number and password, then manage one business profile with categories, a brand image, and an unbounded portfolio of images and videos. Visitors can browse categories, search profiles, and page through a deterministic seeded random discovery order.

Persian endpoint guide with copyable examples: [`README.fa.md`](README.fa.md).

## Stack

- Go 1.26
- Fiber v3 (`github.com/gofiber/fiber/v3 v3.7.0`)
- GORM (`gorm.io/gorm v1.31.1`) with SQLite (`gorm.io/driver/sqlite v1.6.0`, mattn/go-sqlite3)
- JWT HS256 (`github.com/golang-jwt/jwt/v5 v5.3.0`)
- bcrypt (`golang.org/x/crypto`)
- Swagger UI + generated OpenAPI (`swag v1.16.6`, embedded `swaggo/files v1.0.1`)

## Prerequisites

- Go 1.26 or newer.
- A C compiler and CGO enabled. The SQLite driver is `mattn/go-sqlite3`, so `CGO_ENABLED=1` is required (the default when a compiler is installed). On Debian/Ubuntu: `sudo apt-get install build-essential`.
- No external services are required.

## Setup

```bash
go mod download
go run .
```

No `.env` file is read. With no configuration at all, the app starts with safe
defaults and creates everything it needs under `./data`.

The server listens on `127.0.0.1:8080` by default. On startup it:

1. Validates configuration and creates the database/storage directories.
2. Creates the SQLite database file if missing.
3. Runs GORM auto-migrations, creating every table and index if missing.
4. Idempotently seeds the editable category list from `internal/database/seed.go`.
5. Generates and persists a JWT signing secret at `./data/jwt_secret` (mode `0600`) when `JWT_SECRET` is unset.
6. Removes generated media files that have no matching database asset row, recovering from a crash between file commit and DB commit.

There is no admin UI and no separate migration binary.

### Deploy a single binary

```bash
CGO_ENABLED=1 go build -trimpath -ldflags="-s -w" -o elora .
# upload elora to the server, then:
./elora
```

Run the binary from the directory where it should keep its data. It creates
`./data/elora.db` and `./data/uploads` on first start. No environment file is
needed. Set `JWT_SECRET` explicitly only when running more than one instance, so
all instances sign with the same secret.

## Configuration

All values come from optional environment variables. No `.env` file is read.

| Variable | Default | Notes |
| --- | --- | --- |
| `APP_ENV` | `development` | `production` switches the default log format to JSON |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn`, or `error` |
| `LOG_FORMAT` | empty | `text` for readable console logs, `json` for structured logs. Empty means text unless `APP_ENV=production` |
| `HTTP_ADDR` | `127.0.0.1:8080` | Listen address |
| `HTTP_READ_TIMEOUT` | `60s` | Full request read budget, including uploads |
| `HTTP_WRITE_TIMEOUT` | `60s` | |
| `HTTP_IDLE_TIMEOUT` | `60s` | |
| `HTTP_SHUTDOWN_TIMEOUT` | `10s` | Graceful shutdown budget |
| `HTTP_CONCURRENCY` | `1024` | Max concurrent connections |
| `DATABASE_PATH` | `./data/elora.db` | File-backed SQLite database |
| `STORAGE_DIR` | `./data/uploads` | Local media root |
| `MEDIA_BASE_PATH` | `/media` | Public URL prefix for stored media |
| `JWT_SECRET` | auto-generated | At least 32 bytes. If unset, generated once at `<database dir>/jwt_secret` |
| `JWT_ISSUER` | `elora-api` | Validated on every token |
| `JWT_AUDIENCE` | `elora-clients` | Validated on every token |
| `ACCESS_TOKEN_TTL` | `1h` | 1s to 24h |
| `BCRYPT_COST` | `12` | 10 to 16 |
| `DEFAULT_PHONE_REGION` | `IR` | Used for local phone parsing |
| `CORS_ORIGINS` | empty | Comma-separated; empty disables CORS |
| `TRUSTED_PROXIES` | empty | Comma-separated CIDRs/IPs; empty disables forwarded-header trust |
| `MAX_IMAGE_BYTES` | `5242880` (5 MiB) | Brand images and portfolio images |
| `MAX_VIDEO_BYTES` | `52428800` (50 MiB) | Portfolio videos |
| `MAX_REQUEST_BYTES` | `57671680` (55 MiB) | Overall request body limit |
| `RATE_LIMIT_LOGIN_PER_MINUTE` | `10` | Per client IP |
| `RATE_LIMIT_REGISTER_PER_MINUTE` | `5` | Per client IP |

Startup fails if a configured `JWT_SECRET` is shorter than 32 bytes, if the region is unsupported, or if limits are inconsistent.

## Commands

Run from the repository root:

```bash
go run .                 # run the API
go build .               # build ./elora binary
go test ./... -count=1   # unit + HTTP integration tests
gofmt -l .               # list unformatted files
go vet ./...
go run github.com/swaggo/swag/cmd/swag@v1.16.6 init -g main.go -o docs --parseDependency --parseInternal --outputTypes json,yaml
```

## Logging

Development uses readable text logs with a short `HH:MM:SS` timestamp. Production defaults to JSON. Set `LOG_FORMAT` to override either way.

Each request logs `method`, `path`, `status`, `duration`, `request_id`, and `ip`. Successful requests log at `info`, client errors at `warn`, server errors at `error`. Health checks, Swagger assets, and media downloads log at `debug`, so normal API traffic stays easy to scan. Set `LOG_LEVEL=debug` to see them.

## Performance

Measured on the test suite with 1,000 profiles, `-cpu=1`, and `-benchmem`:

```text
BenchmarkSearchProfiles    ~1.6-2.1 ms/op
BenchmarkRandomProfiles    ~1.3-3.0 ms/op
BenchmarkPublicProfile     ~0.65-1.1 ms/op
BenchmarkCategories        ~0.33-0.46 ms/op
BenchmarkPublicPortfolio   ~1.2-1.8 ms/op
```

Run the same benchmarks:

```bash
go test ./internal/app -run '^$' -bench . -benchmem -cpu=1
```

SQLite uses WAL, a 5-second busy timeout, prepared statements, and a small connection pool. Search uses indexed normalized names and grouped portfolio counts to avoid N+1 queries. Seeded random discovery scans eligible IDs by design; it is intended for MVP-scale datasets and documented as such.

## Swagger

- UI: `http://localhost:8080/swagger/`
- Generated spec: `http://localhost:8080/swagger/doc.json`
- Source of truth: handler annotations plus generated files in `docs/`.

The spec documents every endpoint, bearer authentication, request/response schemas, pagination, seed semantics, multipart uploads, and error responses. Regenerate it after changing annotations with the `swag init` command above.

## Authentication

- `POST /api/v1/auth/register` returns `201` with a bearer token and account DTO.
- `POST /api/v1/auth/login` returns `200` with the same shape.
- Tokens are stateless HS256 JWTs. Expiration, subject, issuer, audience, and temporal claims are validated. The algorithm is pinned to HS256.
- Send `Authorization: Bearer <token>`.
- Access tokens last one hour by default. There are no refresh tokens, and no logout endpoint is provided because a stateless JWT cannot be revoked without server-side state.
- Login errors are generic: an unknown phone and a wrong password both return `401` with `Invalid phone or password.`
- Passwords are bcrypt-hashed. Input is rejected above 72 bytes rather than silently truncated.
- Login and registration are rate-limited in memory per client IP. Limits are per process; multi-instance deployments need shared rate limiting.
- Account phones are normalized to E.164 and stored canonically. Local Iranian and international forms of the same number resolve to one identity.

## Security Notes

- All responses set `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy: no-referrer`, and a restrictive `Permissions-Policy`.
- Auth and account responses use `Cache-Control: no-store`.
- SQLite database, WAL, and shared-memory files are restricted to `0600`; storage directories use `0750` and media files `0640`.
- CORS is disabled unless configured. Proxy headers are trusted only for configured `TRUSTED_PROXIES`.
- Uploads are content-sniffed and decoded; client filenames and MIME headers are ignored.
- Error responses are generic for internal failures; passwords, hashes, tokens, storage paths, and SQL details are not returned.

## Validation Rules

- Account phone: required, parsed with `nyaruka/phonenumbers`, valid, stored as E.164.
- Business phone: optional; empty clears it; otherwise valid and stored as E.164.
- Password: at least 10 Unicode characters and at most 72 bytes.
- Account and business phone inputs: at most 64 characters before parsing.
- Display name: trimmed, at most 100 Unicode characters. Empty is allowed and makes the profile undiscoverable.
- Biography: trimmed, at most 2,000 Unicode characters. Empty is allowed.
- Category IDs: positive, unique integers that must all exist; at most 50 per profile.
- Pagination: `page` 1..1,000,000 (default 1), `limit` 1..100 (default 20). Malformed, zero, negative, or out-of-range values return `400`.
- Random seed: positive 63-bit integer in decimal, or omitted to generate one.

`PATCH /api/v1/me/profile` semantics:

- Omitted field: unchanged.
- `category_ids: []`: clears all categories.
- Non-empty `category_ids`: replaces the full set.
- Unknown category IDs: `400` and the entire update rolls back.
- Empty `display_name`, `bio`, or `business_phone`: clears that value.
- Unknown fields, `null`, and wrong JSON types: `400`.

## Public Discoverability

A profile is public only when its trimmed `display_name` is non-empty. The same rule applies to search, random discovery, profile detail, and public portfolio access. Incomplete profiles are excluded and their detail/portfolio endpoints return `404`.

Public DTOs never include the account login phone, password hash, user ID, storage paths, or SQL details. The business contact phone is a separate field and is public.

## Search

`GET /api/v1/profiles?q=...&page=1&limit=20`

- Literal substring search on the display brand name.
- Query length: at most 200 characters.
- A normalized searchable column is maintained on write: NFKC, Persian/Arabic character folding (`ي`→`ی`, `ك`→`ک`, alef variants, `ة`→`ه`), diacritic and tatweel removal, zero-width character removal, whitespace collapse, and Unicode case folding.
- SQLite `LIKE` is used with a normalized column, parameterized queries, and `ESCAPE '\'`. User `%` and `_` are treated literally.
- Deterministic order: normalized name, then unique profile ID.
- Count and result queries share the same eligibility and search filters.
- Categories, brand images, and portfolio counts are loaded in batches, not per row.

## Pagination and Random Discovery

Standard metadata:

```json
{
  "page": 1,
  "limit": 20,
  "total": 42,
  "total_pages": 3,
  "has_next": true,
  "has_previous": false
}
```

Zero results produce `total_pages: 0`, `has_next: false`, `has_previous: false`, and `data: []`. Pages beyond the last page return an empty array with accurate metadata.

`GET /api/v1/profiles/random` uses a deterministic seeded shuffle:

1. Load eligible profile IDs in ascending order.
2. Shuffle with a request-local splitmix64 PRNG.
3. Slice the requested page.
4. Fetch only those profiles and their associations.
5. Restore the shuffled order.

The response includes `meta.seed`. Reuse it for later pages. A new seed starts a new order. If omitted, a cryptographically random positive 63-bit seed is generated and returned.

This MVP approach scans eligible IDs per request. Stable pagination assumes unchanged eligibility/membership and is not snapshot isolation across separate requests. Larger deployments would need a different discovery strategy.

## Media

Uploads use `multipart/form-data` with a `file` field.

- Brand image: JPEG, PNG, or WebP only.
- Portfolio: JPEG, PNG, WebP, MP4, or WebM.
- Default limits: 5 MiB per image, 50 MiB per video, 55 MiB per HTTP request.
- Content is streamed to a temporary file, then checked by signature/decoder. Client filenames and `Content-Type` headers are not trusted.
- SVG, HTML, executables, GIF, and unsupported formats are rejected with `415`.
- Images are validated with Go image decoders; dimensions above 20,000 px are rejected.
- Server-generated UUID filenames are used. Storage keys are relative (`brand/<uuid>.png`, `portfolio/<uuid>.mp4`).
- Files are served through `/media/<key>` with `X-Content-Type-Options: nosniff`, immutable caching, and no directory listing.
- Media responses support HTTP `Range` requests (`206`/`416`) so video seeking works.
- `MEDIA_BASE_PATH` changes the public prefix and the serving route. The Swagger spec documents the default `/media` prefix.
- Stale temporary upload files are removed when storage initializes; storage directories are restricted to `0750` and files to `0640`.
- Brand-image replacement writes and commits the new file first, updates the database transactionally, then deletes the old file. If the database step fails, the new file is removed.
- Portfolio uploads add one item per request with no lifetime item cap. Portfolio lists are paginated; profiles expose only `portfolio_count`.

Filesystem/database atomicity limitation: the local filesystem and SQLite cannot commit atomically together. A process crash between file commit and database commit can leave an orphan file; a crash between database commit and old-file deletion can leave an orphan file. Normal request failures are cleaned up and logged. Startup reconciliation removes generated media files that have no matching asset row. This assumes one process owns the storage directory; a production multi-instance deployment should use object storage with a transactional outbox.

## API Surface

All API routes use `/api/v1`.

| Method | Path | Access |
| --- | --- | --- |
| POST | `/auth/register` | Public |
| POST | `/auth/login` | Public |
| GET | `/me` | Bearer |
| PATCH | `/me/profile` | Bearer |
| PUT | `/me/brand-image` | Bearer |
| DELETE | `/me/brand-image` | Bearer |
| GET | `/me/portfolio` | Bearer |
| POST | `/me/portfolio` | Bearer |
| DELETE | `/me/portfolio/:media_id` | Bearer |
| GET | `/categories` | Public |
| GET | `/profiles` | Public |
| GET | `/profiles/random` | Public |
| GET | `/profiles/:profile_id` | Public |
| GET | `/profiles/:profile_id/portfolio` | Public |

Operational: `GET /healthz`, Swagger under `/swagger/`, media under `/media/*`.

## Curl Examples

```bash
BASE=http://localhost:8080
PHONE=09121234567
PASSWORD='a-strong-example-password'
```

Register:

```bash
curl -s -X POST "$BASE/api/v1/auth/register" \
  -H 'Content-Type: application/json' \
  -d "{\"phone\":\"$PHONE\",\"password\":\"$PASSWORD\"}"
```

Login and capture the token (requires `jq`):

```bash
TOKEN=$(curl -s -X POST "$BASE/api/v1/auth/login" \
  -H 'Content-Type: application/json' \
  -d "{\"phone\":\"$PHONE\",\"password\":\"$PASSWORD\"}" \
  | jq -r '.data.access_token')
```

Update profile and select categories:

```bash
curl -s -X PATCH "$BASE/api/v1/me/profile" \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"display_name":"Example Studio","business_phone":"02112345678","bio":"A short introduction.","category_ids":[1,3]}'
```

Clear categories:

```bash
curl -s -X PATCH "$BASE/api/v1/me/profile" \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"category_ids":[]}'
```

Upload a brand image:

```bash
curl -s -X PUT "$BASE/api/v1/me/brand-image" \
  -H "Authorization: Bearer $TOKEN" \
  -F 'file=@logo.png;type=image/png'
```

Upload portfolio media:

```bash
curl -s -X POST "$BASE/api/v1/me/portfolio" \
  -H "Authorization: Bearer $TOKEN" \
  -F 'file=@clip.mp4;type=video/mp4'

curl -s "$BASE/api/v1/me/portfolio?page=1&limit=20" \
  -H "Authorization: Bearer $TOKEN"
```

For deletion use **`portfolio_media_id`** from the owner's `GET /me/portfolio` or `POST /me/portfolio` response in `DELETE /me/portfolio/:media_id`. `id` is the file asset ID and must not be used as the delete key. Public portfolio responses do not include `portfolio_media_id`. No schema migration is needed.

Search and page:

```bash
curl -s "$BASE/api/v1/profiles?q=studio&page=1&limit=20"
```

Random discovery with a stable seed across two pages:

```bash
SEED=$(curl -s "$BASE/api/v1/profiles/random?page=1&limit=5" | jq -r '.meta.seed')
curl -s "$BASE/api/v1/profiles/random?seed=$SEED&page=1&limit=5"
curl -s "$BASE/api/v1/profiles/random?seed=$SEED&page=2&limit=5"
```

Public profile and portfolio:

```bash
curl -s "$BASE/api/v1/profiles/1"
curl -s "$BASE/api/v1/profiles/1/portfolio?page=1&limit=20"
```

## Architecture

```text
main.go                 entrypoint, logger, signals, graceful shutdown
internal/app            Fiber app, routes, middleware wiring
internal/config         env loading and startup validation
internal/database       SQLite open, migrations, category seed
internal/models         GORM models and relationships
internal/dto            public/private JSON DTOs
internal/handlers       HTTP handlers by domain, plus Swagger annotations
internal/services       auth, profile, media, public search, random discovery
internal/middleware     request ID, auth, rate limit, logging, recovery
internal/httpx          JSON responses, errors, pagination metadata
internal/storage        local files, key safety, image/video detection
internal/normalize      E.164 phone and Unicode search normalization
internal/token          HS256 JWT issue/verify
docs                    generated Swagger artifacts
```

## Tests

`go test ./... -count=1` runs unit tests and HTTP integration tests against isolated temporary SQLite databases and upload directories. Coverage includes:

- Registration, canonical duplicate phones, login, generic credential errors.
- Local/international phone equivalence.
- Missing, malformed, expired, future-issued, wrongly signed, wrong-algorithm, `alg=none`, wrong-issuer, wrong-audience, and invalid-subject JWTs.
- Profile ownership, PATCH omitted-field behavior, category clearing, invalid-category rollback.
- Public DTO leak checks and incomplete-profile exclusion.
- English/Persian search, case folding, ZWNJ/Arabic variants, literal `%`/`_`.
- Pagination metadata, invalid values, out-of-range pages.
- Seeded random stability and no duplicates across pages.
- Valid/spoofed/oversized/unsupported uploads (including WebP), brand replacement cleanup, DB-failure cleanup.
- Storage traversal and symlink-escape rejection, DB uniqueness constraints, foreign keys, WAL, busy timeout, DB file permissions, idempotent/editable seeding.
- Security headers, `no-store` auth responses, configured CORS, query/category/phone caps.
- Fresh-directory bootstrap: database file, tables, indexes, seed rows, upload directories, and JWT secret.
- Error statuses: `400`, `401`, `404`, `405`, `409`, `413`, `415`, `429`, and `503`.
- Swagger spec, UI, static assets, and required paths.

### Fuzzing

Fuzz targets cover pagination, patch JSON, phone/text normalization, LIKE escaping, seeds, JWTs, and random HTTP requests.

```bash
go test ./internal/httpx -run '^$' -fuzz=FuzzParsePagination -fuzztime=10s
go test ./internal/dto -run '^$' -fuzz=FuzzProfilePatchRequestUnmarshal -fuzztime=10s
go test ./internal/normalize -run '^$' -fuzz=FuzzPhone -fuzztime=10s
go test ./internal/services -run '^$' -fuzz=FuzzParseSeed -fuzztime=10s
go test ./internal/token -run '^$' -fuzz=FuzzParse -fuzztime=10s
go test ./internal/app -run '^$' -fuzz=FuzzHTTPRequests -fuzztime=10s
```

The HTTP fuzz target sends sanitized random methods, paths, and bodies through the real Fiber app, middleware, and SQLite handlers. It checks for panics and invalid status codes.

## Known Limitations

- SQLite and local disk are single-node choices. Multi-instance deployments need shared storage/database and shared rate limiting.
- Random discovery scans eligible IDs and is intended for MVP-scale datasets.
- Search uses normalized `LIKE '%...%'` and scans eligible rows; it is not an FTS index.
- No refresh tokens, token revocation, password reset, OTP/SMS verification, or admin system.
- Media orphan reconciliation runs at startup only, not continuously, and assumes exclusive ownership of the storage directory.
- In-memory rate limiting resets on restart and is per process.
- CORS is disabled unless `CORS_ORIGINS` is configured.
