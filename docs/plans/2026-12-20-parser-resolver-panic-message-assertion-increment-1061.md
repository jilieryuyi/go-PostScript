# Increment 1061 — Align ResolverPanicError diagnostic assertion

## Objective
Repair the existing Parser regression assertion exposed by Go CI #3155. The test currently expects the obsolete substring `resolver panicked:`, while the implementation's stable diagnostic is `system-name resolver panicked (value type ...)`.

## Scope
- Update the assertion in the existing `parser/parser_test.go` ResolverPanicError caching test.
- Assert the stable semantic phrase `resolver panicked` without constraining punctuation or payload type.
- No new test file and no production change.

## Acceptance criteria
- [ ] Sequential and concurrent Resolver panic subtests accept the current diagnostic.
- [ ] Existing nil-receiver coverage remains intact.
- [ ] gofmt, Parser tests, full tests, race, fuzz, vet and coverage are rechecked when CI runs.
- [ ] CI failures are triaged incrementally and recorded.
