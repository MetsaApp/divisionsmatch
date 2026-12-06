# 0007. No code comments, with a ratchet

Status: accepted

## Context

Comments in the code repeated the code, went stale when the code changed,
or excused a hack that the next change then copied. The reasons that
mattered were mixed in with them.

## Decision

Go code has no comments. Each kind of comment has its place:

| Kind | Where it goes |
|------|---------------|
| It repeats the code (tautology) | Nowhere. Delete it. |
| It no longer matches the code (stale) | Nowhere. Delete it. |
| It excuses a hack | A record in [docs/debt](../debt) of how to fix the hack. Delete the comment. |
| It records a non-obvious decision | An ADR in this folder. Delete the comment. |

These stay, because they are not code comments:

- The package doc and the doc comments of exported identifiers in non-test
  files. They are the API reference on pkg.go.dev.
- Directives: `//go:embed`, `//go:build`, `//nolint:x // reason` and the
  like.

`internal/commentlint` enforces the rule, and `scripts/check.sh` runs it.
It is a ratchet: `.comments-baseline` lists how many comment lines each
file still has. A file cannot go above its count. A file that goes below
its count fails until the baseline is lowered with
`go run ./internal/commentlint -update`, so a deleted comment cannot come
back. `-update` never raises a count. `-list` prints every comment that is
still there.

The `/delete-comment` skill in `.claude/skills` repeats the review.

## Consequences

When a test's expected number needs explaining, the arithmetic goes in
the code, for example `8 + 5`, and the reason goes in the assertion
message, which the test prints when it fails. The baseline is empty: no
Go file has a code comment, and none can gain one. CONTRIBUTING.md no longer asks for comments that explain why.
A reason goes in an ADR.
