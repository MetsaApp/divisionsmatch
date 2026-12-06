# Architecture decision records

Each file in this folder records one decision about the code: the context,
the decision, and its consequences. The code has no comments (see
[0007](0007-no-code-comments.md)), so the reason for a non-obvious choice
goes here. Hacks that should be fixed are in [docs/debt](../debt).

| ADR | Decision |
|-----|----------|
| [0001](0001-rulebooks-are-embedded-checked-data.md) | Rulebooks are embedded, checked data |
| [0002](0002-bounds-from-one-best-case-per-club.md) | Bounds come from one best-case run per club |
| [0003](0003-running-groups-are-read-from-names.md) | Running groups are read from runner names |
| [0004](0004-iof-input-times-and-statuses.md) | IOF input: whole seconds, and Finished is not final |
| [0005](0005-tests-go-through-compute.md) | Tests go through Compute with numbers worked by hand |
| [0006](0006-golden-races-match-rows-by-club-class-time.md) | Golden races match rows by club, class and time |
| [0007](0007-no-code-comments.md) | No code comments, with a ratchet |

To add a decision, copy the layout of an existing file and give it the
next number.
