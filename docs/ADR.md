# Architecture decision records

## No code comments

Status: accepted

### Context

Comments in this repository had drifted into four kinds: ones that repeat the
code, ones that excuse a shortcut instead of fixing it, ones that describe code
that has since changed, and a few that record real decisions. Only the last
kind is worth keeping, and a comment is a poor home for it: it sits next to one
line, nobody reviews it when the decision changes, and it is invisible to
someone reading the design as a whole.

### Decision

- Go and YAML files carry no comments. Names, small functions and tests say
  what the code does.
- A decision that is not obvious from the code gets a section in this file.
- A shortcut gets a GitHub issue, not a comment explaining it.
- `go run ./tools/commentratchet` runs in CI. It fails when any file has more
  comment lines than `.comment-baseline` allows. Files not listed there allow
  none. When a change removes comments, lower the baseline with
  `go run ./tools/commentratchet -update`; the baseline can only go down.
- The `/delete-comment` skill (`.claude/skills/delete-comment/SKILL.md`)
  repeats the clean-up.

### Consequences

- Exported Go identifiers have no doc comments, so `go doc` shows signatures
  only. Accepted for a small single-binary repository.
- Text that users need, such as flag help and action input descriptions, stays
  in strings, which the check does not count.

## Keep the unofficial cult.fit API in one package

Status: accepted

### Context

cult.fit has no public API. The booker calls the same undocumented endpoints
as the www.cult.fit website (next.cult.fit now redirects there), and they can change without notice.

### Decision

- Everything that breaks when cult.fit changes its API lives in
  `internal/cult/client.go`: base URL, paths, headers and JSON shapes.
- The client authenticates with the full `Cookie` header copied from a
  logged-in browser (`CULT_COOKIE`), plus the optional `apikey` header that
  browser requests sometimes carry (`CULT_API_KEY`).
- The client converts responses into `cult.Class` with `Date` as
  `YYYY-MM-DD` and `StartTime` as `HH:MM`, the same format as
  `preferences.json`. The API's own start time is `HH:MM:SS`.
- `-debug` prints raw responses so a changed shape can be fixed in that one
  file.

### Consequences

- An API change means editing one file, found with `-dry-run -debug`.
- The cookie expires; HTTP 401 and 403 are reported as "refresh CULT_COOKIE".

## Retry reads, never bookings

Status: accepted

### Context

cult.fit and its Cloudflare front end return occasional 5xx errors.

### Decision

- GETs that fail with a 5xx are retried up to 4 times with exponential
  backoff from 2 seconds (`getWithRetry`). 4xx errors are not retried.
- Non-2xx responses are returned as `statusError` so the retry logic can tell
  5xx from 4xx.
- The booking POST is never retried: a POST that failed on our side may have
  succeeded on theirs, and a retry could book twice.

### Consequences

A booking that fails with a transient error is reported as failed (see
[Report failures by exit code](#report-failures-by-exit-code)), and the next run picks it up.

## Match only AVAILABLE or BOOKED classes

Status: accepted

### Context

The class listing reports a state for each class: `AVAILABLE`, `BOOKED` and
waitlist states such as `WAITLIST_AVAILABLE` and `WAITLIST_FULL`.

### Decision

- `cult.Match` accepts only `AVAILABLE` and `BOOKED` classes. Waitlist states
  are deliberately not bookable by this tool.
- A class you already booked counts as a match and is logged as
  `ALREADY BOOKED`, not as a failure.

### Consequences

- Running the booker more than once is safe. The workflow relies on this for
  its backup run (see [Book at exactly 10:00 PM IST](#book-at-exactly-1000-pm-ist)).
- A class that only has a waitlist left is reported as `NO MATCH`.

## Report failures by exit code

Status: accepted

### Context

The booker runs unattended on GitHub Actions. There is no other notification
channel.

### Decision

If any wanted class was not booked (`NO MATCH` or `FAILED`), the booker
finishes the rest and then exits non-zero. GitHub emails the repository owner
about the failed run.

### Consequences

No email means every wanted class was booked or already booked.

## Book at exactly 10:00 PM IST

Status: accepted

### Context

Classes open for booking at 10:00 PM IST and fill up within minutes.
GitHub's scheduler starts runs late, sometimes by hours, and most of all at
:00 and :30 when most schedules fire. A run scheduled for 16:30 UTC
(10:00 PM IST) started around 4 AM IST. The booker itself must not change for
this.

### Decision

- `book.yml` is scheduled twice at odd minutes, 16:07 UTC (9:37 PM IST) and
  16:19 UTC (9:49 PM IST, a backup if the first is held up).
- The composite action `.github/actions/book` builds the binary first, so
  nothing is compiled at 10 PM. It then sleeps until 22:00:00 IST and runs it.
- It only sleeps when 10 PM is at most 3 hours away. A run that starts after
  10 PM books right away.
- `concurrency: book` keeps one run at a time. The backup run waits for the
  first, then finds the classes `ALREADY BOOKED`
  (see [Match only AVAILABLE or BOOKED classes](#match-only-available-or-booked-classes)).
- Manual runs take an `at` input, `22:00` by default; empty books right away.
- The booking jobs stay lean: `ubuntu-latest` already ships Go, so there is no
  `setup-go`, and tests run in `test.yml` instead of before every booking.

### Consequences

- Each run spends about 10 to 25 minutes per account waiting. That is free on
  a public repository and uses roughly 1,000 to 1,500 of the 2,000 free
  minutes a month on a private one.
- If GitHub holds up both runs past 10 PM, the booking is late. Starting the
  workflow from an external scheduler through `workflow_dispatch` would remove
  that risk.
- A run that starts after midnight books a class one day later than intended,
  because the booker counts `daysAhead` from the current date.
