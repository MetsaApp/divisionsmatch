# 0004. IOF input: whole seconds, and Finished is not final

Status: accepted

## Context

The official result list prints times in whole seconds, and the rules
compare times as the list prints them. IOF XML 3.0 can give a time with
decimals. IOF XML also has the status `Finished`: the runner has a time,
but it is not confirmed yet.

## Decision

The module reads no files of results: the caller gives it `[]Runner`. The
IOF reader of the tests (`iof_test.go`) shows how a caller maps IOF XML.

- A time with decimals is rounded down (`math.Floor`) to whole seconds.
  Two runners a tenth of a second apart have the same time and share
  points. `Runner.Time` is in whole seconds. A caller removes the tenths
  before it calls `Compute`.
- `Finished` maps to `StatusRunning`. A time that is not confirmed is not a
  final result, so it counts for nothing and still moves the bounds of
  [0002](0002-bounds-from-one-best-case-per-club.md).

## Consequences

A caller that maps the same way gets a calculation that agrees with the printed result list. A provisional time
never decides a match.
