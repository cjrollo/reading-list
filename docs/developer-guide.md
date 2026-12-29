# Developer guide

Docker is all you need. Go and Node.js are optional, for a quicker loop while you work.

## How it fits together

```
browser ── web (nginx, Angular) ── /api ── api (Go) ── db (PostgreSQL)
                                            └── Open Library, Google Books, ISBNdb
```

Only `web` can be reached from outside Docker. The web app gets all its data through the API, and only the API talks to the database and the book sources.

| Folder | Holds |
| --- | --- |
| `api/openapi.yaml` | The contract between the web app and the API |
| `api/internal/library` | The rules: lists, ranking, dates, duplicates. No HTTP and no SQL. |
| `api/internal/store` | PostgreSQL, and the migrations that create its tables |
| `api/internal/catalog` | Looking up books, and choosing genres |
| `api/internal/importer` | Finding books in CSV files and pasted text |
| `api/internal/httpapi` | HTTP and JSON |
| `web/src/app/shared/library.ts` | The web app's copy of the lists, which every page reads |
| `web/src/app/lists`, `add`, `import`, `labels`, `missing` | One folder for each page |
| `e2e` | Tests that use the whole app in a browser |
| `scripts` | Starting, testing, and backups. `automatic-backups.sh` runs in its own container. |

## Test

```
./scripts/test.sh          # everything
./scripts/test.sh api      # or web, or e2e
```

The tests run in their own containers with their own empty database. They never touch your books, and need no keys. Building the images needs the internet; the tests themselves don't.

| Tests | Prove |
| --- | --- |
| `library`, `importer`, `catalog` | The rules, the import patterns, the genre choices and the use of each source |
| `httpapi` | Requests against a real PostgreSQL. Every answer is checked against `openapi.yaml`, and one user can't reach another's lists. |
| `web/src/**/*.spec.ts` | The web app's own logic |
| `e2e` | Adding, ranking, finishing and importing, at desktop, tablet and phone sizes, plus accessibility |

The stand-in for Open Library, in `api/internal/catalog/catalogtest`, gives answers recorded from the real one. Screenshots of failed browser tests are in `e2e/results`.

## Work on one part

Run the parts you aren't changing in Docker, and the one you are changing directly.

**Web app,** with Node.js 26. Start the app with `./scripts/start.sh`, then:

```
cd web && npm ci && npm start
```

Open <http://localhost:4200>. It uses the running app's API, so it changes your real lists.

**API,** with Go 1.27 or later:

```
docker run --rm -d --name test-db -e POSTGRES_PASSWORD=test -p 127.0.0.1:55432:5432 postgres:18-alpine
cd api
export TEST_DATABASE_URL='postgres://postgres:test@127.0.0.1:55432/postgres?sslmode=disable'
go test ./...
docker stop test-db
```

## Change the API

1. Change `api/openapi.yaml`.
2. Run `./scripts/generate.sh`. It rewrites the web app's types and the [API reference](api-reference.md).
3. Change the Go code and its tests. GitHub fails the change if the generated files are out of date.

## Change the database

Add a file to `api/internal/store/migrations` with the next number, such as `00002_add_series.sql`, following the first one. Migrations run when the API starts. Never edit one that has been released. Make a backup before trying one on your own lists.

## Add a book source

1. Implement `Source` in `api/internal/catalog`, following `googlebooks.go`. If the source can list editions, implement `EditionLister` too.
2. Add it to `sources()` in `api/cmd/server/main.go`, switched on by its key.
3. Add the key to `compose.yaml` and `.env.example`, and the name to `/sources` in `openapi.yaml`.
4. Add a test with a recorded answer, and the source to `live_test.go`.

Sources are asked in order. A later one is asked only when the earlier ones found fewer than three books, or left out a publisher, ISBN, cover or subjects. It fills gaps only in the same edition, matched by ISBN.

## GitHub checks

| Workflow | Runs | Does |
| --- | --- | --- |
| Checks | On every push | API and web tests, script checks, generated files |
| Checks | On pull requests and `main` | Also whole-app tests, known vulnerabilities, committed keys |
| Release | On a version tag | All checks, then builds the images |
| Live book sources | Weekly | Asks the real sources, to notice when one changes |

To let the weekly check cover Google Books, add the key as a [repository secret](https://github.com/cjrollo/reading-list/settings/secrets/actions) named `GOOGLE_BOOKS_API_KEY`.

## Release

```
git tag v1.0.0
git push origin v1.0.0
```

This builds images for Intel and ARM processors and keeps them as private packages on GitHub. The free plan has limited storage, so delete old versions there from time to time. Nothing is deployed.

## Troubleshooting

| What you see | What to do |
| --- | --- |
| `bad CPU type in executable: gh` | That `gh` was built for another kind of processor. Install [Homebrew](https://brew.sh), then run `brew install gh` and `hash -r`. If the error stays, `which -a gh` shows where the old copy is. The setup check gives the exact commands. |
| GitHub refuses a push | Run `gh auth login`, then `gh auth setup-git` |
| API tests are skipped | `TEST_DATABASE_URL` isn't set. See [Work on one part](#work-on-one-part), or run `./scripts/test.sh api`. |
| A browser test fails | Look at the screenshot in `e2e/results`. It also holds a `trace.zip` that you can open at [trace.playwright.dev](https://trace.playwright.dev). |
| Tests stop halfway without an error | Don't run `./scripts/test.sh` twice at once. When one run ends, it removes the containers of the other. |
| "Checks" fails on GitHub at the generated files | Run `./scripts/generate.sh` and commit the result |
| The web app fails its check for code style | Run `npm run format` in `web` |

**Logs:** run `docker compose logs api`, or `web`, `db` or `backup`. Add `--follow` to watch them. A book source that fails is logged as `book source failed`, with the source and the reason but never the key. For GitHub, open the failed run under [Actions](https://github.com/cjrollo/reading-list/actions).

**A clean start:** `docker compose down --volumes` also deletes every book on your lists. Run `./scripts/backup.sh` first.

## Before the app moves to a server

- Add a sign-in. Replace the `User` function in `api/cmd/server/main.go`, which today always answers with the one local user.
- Add the app's host name to `server_name` in `web/nginx.conf`, which refuses names it doesn't know.
- Serve it over HTTPS.
- Replace the daily backups to a local folder with the provider's, or with storage elsewhere.
- Set `POSTGRES_PASSWORD`, or use the provider's own database through `DATABASE_URL`.
