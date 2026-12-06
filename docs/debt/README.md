# Known hacks

Each file in this folder is one shortcut in the code that should be fixed:
what the code does, why it is a risk, and what a fix looks like. A hack is
recorded here, not excused in a code comment (see
[ADR 0007](../adr/0007-no-code-comments.md)).

| File | Hack |
|------|------|
| [0001](0001-float-scores-and-score-epsilon.md) | Scores and the club limit use `float64` with `scoreEpsilon` |
| [0002](0002-best-case-fakes-finish-times.md) | `bestCase` fakes finish times of 1, 2, 3… seconds |

To add a hack, copy the layout of an existing file and give it the next
number. The change that fixes a hack deletes its file and its line in this
table.
