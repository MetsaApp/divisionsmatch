# 0001. Rulebooks are embedded, checked data

Status: accepted

## Context

DO-F changes values of the rules by vote: the groups, the scales, the match
points, the club limit. The steps of the calculation change rarely. Many
people who can check a value cannot read Go.

## Decision

- Each rulebook version is one YAML file in `rulebooks/`. The files are
  embedded with `go:embed`, so a program that imports the module needs no
  files on disk.
- `Parse` refuses a key it does not know (`KnownFields`) and checks every
  value. A person who breaks a rulebook file learns why from the error,
  not from a wrong standing.
- A test parses every embedded rulebook. A broken file cannot ship, so
  `Latest` can panic on one instead of returning an error.
- The groups are listed in the order the official printout shows them:
  the women's groups, then the men's, with the beginners first.
- `schema/rulebook.schema.json` is for editors. A test checks that it names
  the same keys as the Go reader, so the two cannot drift apart unseen.

## Consequences

A change to a value is a YAML change and a new release. A change to a step
is a Go change. A new key needs a Go field, a schema entry and a check.
