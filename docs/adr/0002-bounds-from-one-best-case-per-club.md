# 0002. Bounds come from one best-case run per club

Status: accepted

## Context

During a race, each match needs the best and the worst score each club can
still get, and whether the match points can still change. Trying every
finish order of the runners who are still out grows too fast.

## Decision

A club does best in every one of its matches at once when all of its
runners who are still out finish ahead of everyone, and the runners of
every other club who are still out fail. This holds because a runner who
finishes can only push the other club's runners down the scale. They never
take points from their own club: the points they take were given to a
slower runner before.

So `withBounds` runs the division once per club, in that club's best case
(`bestCase`). That run gives the club's best score and its opponents' worst
score in every match, and the real rules do the counting. Ties between
finishers only share points out, so they move no bound.

A match is decided when its best and worst cases give the same match
points.

## Consequences

The cost is one extra calculation of the division per club. The bounds use
the same code as the real score, so they cannot disagree with it.
`TestBoundsHoldOnGoldenRaces` checks the claim on every golden race with
results removed at random.
