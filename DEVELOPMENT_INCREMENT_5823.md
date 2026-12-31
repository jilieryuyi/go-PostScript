# Increment 5823: make parser streams terminal after errors

## Scope

Make incremental parser failure behavior explicit and regression-tested before wiring the stream into VM execution.

## Changes

- Added focused tests for a lexical error after a successfully returned top-level object, an unterminated composite object, and a nil stream receiver.
- Verify that lexical and structural failures make the stream terminal: subsequent calls return no object and no error, and a lexical failure does not consume the unread suffix on subsequent calls.
- The tests cover the terminal-state behavior in `parser.Stream.NextObject`; they do not claim VM `currentfile`, filter, or image-stream integration.

## Validation

Not run in the GitHub editing environment. Run:

```sh
go test ./parser -run '^(TestStreamBecomesTerminalAfterLexicalError|TestStreamBecomesTerminalAfterStructuralError|TestNilStreamNextObjectReturnsSyntaxError)$' -count=1 -timeout=60s
```

## Next dependency

After focused parser validation, continue with the execution handoff: execute each streamed top-level object before requesting the next, preserve executable procedure semantics, expose the same bounded source cursor through VM `currentfile`, and then add streaming ASCII85Decode/FlateDecode filters plus File-backed image DataSource. Validate against `eps/icons/outline/brand-parsinta.eps`; do not weaken hex-string lexing or special-case the sample.

**Status: REGRESSION TESTS COMMITTED / LOCAL VALIDATION PENDING / RUNTIME INTEGRATION NOT IMPLEMENTED.**
