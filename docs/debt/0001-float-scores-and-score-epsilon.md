# 0001. Scores and the club limit use float64 with scoreEpsilon

## What the code does

Scores are `float64`. The code compares them within a margin,
`scoreEpsilon = 1e-6` (`compareScore` in `rulebook.go`). The club limit is a
float share, and `perClub` floors it with the same margin added.

Two comments excused this, and they were deleted:

- `scoreEpsilon` in `divisionsmatch.go`: "the margin two scores are equal
  within: shares of a scale are averages, which land a third away from a
  whole number."
- `perClub` in `rulebook.go`: "The small margin keeps a share like 0.5 of 8
  at 4 when the multiplication lands a hair under it."

## Why it is a risk

- Every score is a sum of whole points, divided by the size of a tie, times
  the walkover share. So every score is a rational number. A float can only
  approximate it.
- An equality margin is not transitive. Over a season of many rounds, the
  error can build up close to the margin. Then two clubs can be level, or
  not level, by accident. That changes a draw or a tie-break.
- `perClub` adds the margin before the floor. A rulebook share just below a
  whole number of runners can then give one runner too many.

## What a fix looks like

- Keep scores exact inside the calculation. One option is integer units of
  a common denominator: the LCM of the possible tie sizes, times the
  denominator of the walkover share. Another option is `big.Rat`. Convert to
  `float64` only for the public output, so the API stays the same.
- Compute the club limit as an exact fraction. For example, read
  `club_limit` as a rational, or round the share and check it.
- Delete `scoreEpsilon` and `compareScore`.
- Every golden race must still agree. `TestDrawOnThirds` must still be a
  draw: its scores are 12 each, but their float64 sums differ, so today only
  `scoreEpsilon` makes it a draw.

Files: `divisionsmatch.go` (`scoreEpsilon`, `scoreMatch`, `shareTies`,
`matchPoints`, `byMutualScore`) and `rulebook.go` (`perClub`,
`compareScore`).
