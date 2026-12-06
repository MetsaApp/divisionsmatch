# 0005. Tests go through Compute with numbers worked by hand

Status: accepted

## Context

A test that takes its expected numbers from the code checks nothing. The
module allows only the Go standard library and `gopkg.in/yaml.v3` as
dependencies.

## Decision

- The tests read the calculation through `Compute`, the one public entry
  point. The config names the divisions and the groups, and the runners are
  a competition's rows. The output is each division's standing, matches
  and groups.
- The expected numbers are worked out by hand from the rulebook, never from
  the code.
- The tests use the standard library only, also in the tests. The few
  assertions they need are in `helpers_test.go`, not in a library such as
  testify.

## Consequences

An internal change does not break a test unless the result changes. A new
test needs its numbers worked out by hand.
