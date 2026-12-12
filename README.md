# auto-book-group-class

A small Go program that books your cult.fit classes. GitHub Actions runs it every day at 10 PM IST, which is free.

## Layout
- `cmd/booker/main.go`: entry point. It reads flags and env, then loops over wanted classes.
- `internal/prefs`: loads `preferences.json` (JSON decoding, validation, `time`).
- `internal/cult/client.go`: the HTTP client (`net/http`, contexts, JSON). **The only file that breaks if cult changes its API.**
- `internal/cult/match.go` + `match_test.go`: pure logic with a table-driven test.
- `tools/commentratchet`: the CI check that bans code comments (see below).
- `.comment-baseline`: how many comment lines each file may still have.
- `docs/ADR.md`: the design decisions, which used to be code comments.

## Run locally
```
export CULT_COOKIE='<Cookie header value>'
go run ./cmd/booker -dry-run -debug   # see raw API responses, books nothing
go run ./cmd/booker                   # really book
go test ./...
```

## No code comments
Go and YAML files carry no comments: names and tests say what the code does, and non-obvious decisions go in `docs/ADR.md`. CI enforces this with a ratchet, so existing comments can only go down.

```
go run ./tools/commentratchet           # the CI check: fails if any file has more comment lines than allowed
go run ./tools/commentratchet -report   # list comment lines per file
go run ./tools/commentratchet -update   # after removing comments, lower .comment-baseline to match
```

`.comment-baseline` has one `<count> <path>` line per file that is still allowed comments. A file not listed there may have none. An empty baseline means no comments anywhere. `-update` only lowers the counts and fails if a file is over its limit, so commit `.comment-baseline` together with the change that removed the comments. To clean up comments, run the `/delete-comment` skill in Claude Code.

## Getting CULT_COOKIE
1. Log in at cult.fit in Chrome and open DevTools, then the Network tab.
2. Click any request to `cult.fit/janus-next-api/...`. Copy the whole `Cookie` request header value. If there is an `apikey` header, copy it too (`CULT_API_KEY`).
3. Treat it like a password. It expires, so refresh it when the job starts failing with "session expired".

## Deploy (free)
1. Push this folder to a GitHub repo. Private is fine. Free minutes are plenty.
2. Repo, Settings, Secrets and variables, Actions: add `CULT_COOKIE` (and `CULT_API_KEY` if needed).
3. Edit `preferences.json` for weekday, time and workout.
4. Actions tab, "Book cult classes", Run workflow to test it. After that it runs nightly.

## Endpoint settings
cult.fit moves its endpoints without notice. Override them with environment variables locally, or with repo variables (Settings, Secrets and variables, Actions, Variables) for the workflow. Leave one unset to use its default.

| Variable | Default |
| --- | --- |
| `CULT_BASE_URL` | `https://www.cult.fit` |
| `CULT_CLASSES_PATH` | `/janus-next-api/fitness/classes` |
| `CULT_BOOK_PATH` | `/janus-next-api/fitness/class-book` (the class id goes in the request body; a `{id}` in the path is replaced by it too) |

## Caveats
- cult.fit has no official API. Endpoints and JSON shapes in `client.go` come from community write-ups and are **unverified**. If `-dry-run -debug` shows a different shape, fix `classesResponse` or the headers in `client.go`, or point the endpoint settings above at the new paths.
- GitHub cron can start 5 to 30 minutes late, and it pauses scheduled workflows after 60 days of repo inactivity. Push a commit occasionally.
- A failed run exits non-zero, so GitHub emails you.
- Automating against a private API may violate cult.fit's ToS. Use at your own risk.
