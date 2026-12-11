---
name: delete-comment
description: Find the code comments in this repository (or a given path), sort each into tautology, excuse, stale or decision record, then delete it, file an issue for it or move it into docs/ADR.md, and lower the comment ratchet. Use when asked to clean up, remove or audit comments, or when `go run ./tools/commentratchet` fails.
---

# Delete comments

Comments are banned in this repository: see "No code comments" in [docs/ADR.md](../../../docs/ADR.md).
`tools/commentratchet` enforces it in CI against `.comment-baseline`.

The scope is the path given as an argument, or the whole repository if none is given.

## 1. List the comments

```
go run ./tools/commentratchet -report
```

This lists every Go and YAML file with comments. Read each file in scope and
note every `//`, `/* */` and YAML `#` comment with its file and line. Text in
strings, such as flag help, action input `description:` fields and log
messages, is not a comment. Leave it alone.

## 2. Sort each comment into one category

| Category | Test | Action |
|---|---|---|
| Boilerplate | The code next to it already says it: names, types, validation or tests. Includes doc comments like "Foo does foo" and template boilerplate. | Delete |
| Stale | It describes code, behaviour or setup that is no longer true. Check it against the code; do not trust it. | Delete |
| Excuse | It explains away a shortcut: a magic value, copied payload, spoofed header, string slicing instead of parsing, a "for now" or a TODO. | Delete it and file an issue to fix the code |
| Decision record | It records a non-obvious choice that a reader could not work out from the code and that would be costly to undo by accident, such as why something is never retried. | Move it into `docs/ADR.md`, then delete it |

If a comment fits two categories, pick the one with the stronger action: decision record, then excuse, then stale, then tautology.

## 3. Act

- **ADR:** all decision records live in one file, `docs/ADR.md`. First look
  there for a section on the same decision and add to it rather than writing
  a near-duplicate. A new record is a `## Title` section, with no number or
  date, containing `Status: accepted` and `### Context`, `### Decision` and
  `### Consequences`. Link to other records by section anchor. Check every
  fact in it against the code.
- **Issue:** if `gh` is available, ask the user before filing, then run
  `gh issue create --title ... --body ...`. The body quotes the deleted
  comment, gives its file and line and says what to fix. Without `gh`, give the
  user ready-to-paste issue text instead.
- **Delete:** a comment on its own line removes the whole line. An end-of-line
  comment removes only the comment. Then run `gofmt -w` on the Go files you
  touched.

## 4. Verify and ratchet

```
go build ./... && go vet ./... && go test ./...
go run ./tools/commentratchet -update
go run ./tools/commentratchet
```

`-update` only lowers the baseline. It fails if any file has more comments
than allowed. Commit `.comment-baseline` with the change.

## 5. Report

Give the user a table of every comment: file:line, category, action and where
it went (ADR section title or issue). Also give the number of lines removed and the
number of comments still under the baseline.
