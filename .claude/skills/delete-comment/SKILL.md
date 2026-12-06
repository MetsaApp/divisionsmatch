---
name: delete-comment
description: Review the code comments of this repository (or of the files or folder given as the argument), sort each into tautology, stale, excuse or decision record, delete them, move decisions into ADRs, record excused hacks in docs/debt, and lower the comment ratchet. Use when asked to delete, audit or clean up code comments, or to lower .comments-baseline.
---

# /delete-comment

The rule and its reasons are in `docs/adr/0007-no-code-comments.md`. Read it first.

Scope: the files or folder in the argument, or else every Go file the ratchet counts.

## 1. List the comments

```
go run ./internal/commentlint -list
```

It prints every banned comment as `path:line: first line`. Package docs, doc comments of exported names in non-test files, and directives (`//go:embed`, `//nolint:x // reason`) are not listed and stay. Do not touch a directive.

Read each comment with the code around it. Read the README too: a comment that repeats the README is a tautology.

## 2. Sort each comment

| Category | Test | Action |
|----------|------|--------|
| Tautology | It says what the code, a name, or the README already says. | Delete it. |
| Stale | It names code, a place or a behaviour that is no longer true. Check it: grep for what it names. | Delete it. |
| Excuse | It explains away a shortcut: a magic value, a float epsilon, a fake value, a "for now", a known gap. | Delete it, and record the hack (step 4). |
| Decision record | It gives a non-obvious reason the code could not show: a rule interpretation, a data-format fact, a design choice with a rejected option. | Move it into an ADR (step 3), then delete it. |

When unsure between tautology and decision record, ask: would a careful reader of the code make the wrong change without it? If yes, it is a decision record.

A test comment that works out an expected number by hand (for example "8+5 against 7+6") is none of these. Move the arithmetic into the code (`near(t, 8+5, got, "B2 wins: B2 8, B1 5")`) and the reason into the assertion message, then delete the comment. Check that every expression gives the number the test had before.

Write the table of every comment, its category and action into the pull request description.

## 3. Decision records

Add to an existing ADR in `docs/adr` when the decision belongs to its topic; otherwise create `docs/adr/NNNN-short-title.md` with the next number, in the layout of the others (Status, Context, Decision, Consequences), and add it to `docs/adr/README.md`. Write in the plain English of the README: short sentences, one word for one thing. State only what the code really does: check each claim against the code.

## 4. Records for excuses

Everything stays in the repository: do not file issues in an outside tracker, and do not link to one.

Record each hack in `docs/debt/NNNN-short-title.md`, with the next number, in the layout of the others (What the code does, Why it is a risk, What a fix looks like), and add it to `docs/debt/README.md`. First check that no record there covers it already. One record per hack, not per comment. Quote the deleted comment, name the files and functions, and check each claim against the code. A change that fixes a hack deletes its record.

## 5. Delete and lower the ratchet

Delete the comments. Fix a doc comment of an exported name that pointed at a deleted comment. Run `gofmt -w` on the changed files. Then:

```
go run ./internal/commentlint -update
scripts/check.sh
```

`-update` only lowers `.comments-baseline`; it refuses to raise it. Commit the lowered baseline with the deletions, with a Conventional Commit message such as `refactor: delete code comments in rank.go`.

## 6. Report

Say how many comment lines were deleted, how many remain in `.comments-baseline` (the sum of its counts), the ADRs added or changed, and the hacks recorded in `docs/debt`.
