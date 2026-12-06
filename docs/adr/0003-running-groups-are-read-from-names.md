# 0003. Running groups are read from runner names

Status: accepted

## Context

In a running group, two or more runners run together and only the fastest
of them can score. The timing software (MeOS, O-service) and IOF XML have
no field for a running group.

## Decision

The organiser writes the name of the running group in square brackets in
each runner's name, for example `[g1] Anna Hansen`. The program reads the
mark with a regular expression (`runningGroup`). It counts only the first
runner of each mark to finish. Apart from this, the name only sorts the
rows that have no place.

## Consequences

A runner name with square brackets for another reason makes a running
group. The IOF reader keeps the name as the file gives it, so the mark
gets through.
