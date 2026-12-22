# Increment 2362 — Fix partial publication expectations and output-error precedence regression

## Reported failures
- Partial shared Flush test expected the readable buffer to equal only the latest byte, although the fixture accumulates published bytes. The second attempt correctly yields `ne`.
- Deferred-read-error test expected the second Flush to reach input handling while the fixture's configured output Flush error remained active.

## Changes
- Assert cumulative published prefixes `n` then `ne`, while staged suffixes remain `ew` then `w`.
- Explicitly cover persistent output Flush error precedence: a second failing output Flush must still leave input read count, pushback, and deferred read error untouched.
- Clear the fixture error after that assertion; the next Flush must then return the deferred read error.
- Update expected Flush invocation counts. No production code changes and no new test files.

## Validation
- Static source/diff review: complete.
- Go test execution: pending; not run in this GitHub-only workflow.
- CI results intentionally ignored.

## Progress
- Regression expectation corrections: complete.
- Runtime validation: pending.
- Overall: 80%.
