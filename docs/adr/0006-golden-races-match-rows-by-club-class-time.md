# 0006. Golden races match rows by club, class and time

Status: accepted

## Context

The golden races compare the program with official printouts. The
repository must not contain real runner names. The printouts and the
result lists do not always agree on details.

## Decision

- The test never reads a runner's name. It matches a printed row to a
  result row by group, club, class and time, so the names can be generic.
- Each club has two names in `race.yml`: the name in the result list, and
  the name on the printout. The printout uses the federation's club names,
  and the result list names a club differently from race to race. The
  season test uses the printed name, which stays the same in every round.
- A printout gives a runner's points only in the matches of the runner's
  club. The test reads the printed numbers against those matches in order,
  and checks that the runner took no points in the other matches.
- A printout cuts a club name to 15 characters in a runner row
  (`printedClubWidth`).

## Consequences

Anonymised races are as strong as real ones. The printout layout is read
in `golden_test.go`, and a new printout layout needs a change there.
