# 0002. bestCase fakes finish times of 1, 2, 3… seconds

## What the code does

`bestCase` in `bounds.go` makes a club's best case while runners are still
out (see [ADR 0002](../adr/0002-bounds-from-one-best-case-per-club.md)).
It sets each of that club's runners who are still out to `StatusOK`, with
the times 1, 2, 3 and so on, in seconds. These fake times sort ahead of
every real time.

A comment excused this, and it was deleted: "bestCase is the groups as they
end in club's best case: its runners still out finish first, on times ahead
of every real one, and the other clubs' runners still out fail."

## Why it is a risk

- The fake times work only if no real finish time is as small as the
  number of runners still out. Nothing checks this. If a caller gives times
  in another unit, or relative to a mass start, the best case is wrong, and
  so is `Decided`.
- The fake runners carry made-up times. Code that later reads `Time` from a
  best-case division gets these values.
- The counter `ahead` is shared by all groups, and map order is random, so
  the fake times differ from run to run. This is harmless today, but it
  makes a wrong case hard to reproduce.

## What a fix looks like

Make "ahead of everyone" explicit in the ranking, not in the data. For
example, give `indexed` and `ranked` a flag, or a section before
`sectionFinished` that `rank` sorts first, and keep the runners' own order.
The bounds tests and `TestBoundsHoldOnGoldenRaces` must still pass. Add a
test with real times under 10 seconds.

Files: `bounds.go` (`bestCase`, `withBounds`) and `rank.go` (`rank`,
`finishedRank`, `sectionOf`).
