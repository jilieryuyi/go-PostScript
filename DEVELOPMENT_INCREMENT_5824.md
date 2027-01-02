# Increment 5824: document-layer incremental program handoff

## Evidence reviewed

The latest root `debug.log` at commit `ac65360de253667d9d71246dce2ab4943e940651` pulls `main` through `7368f4b` and reports the three Increment 5823 parser stream terminal-state tests passing (`parser 2.400s`, exit 0). The log does not contain a result for the new document package tests.

## Implementation

- Added `document.ProgramStream`, which converts one `parser.Stream` top-level node at a time into a one-object `object.Program`.
- Exposed the exact shared `lexer.Source` cursor through `ProgramStream.Source()`. A caller can execute the returned object, read raw bytes through the shared cursor, then request the next object.
- Added tests for object/raw-read/object handoff, terminal parser errors, and nil receiver behavior.

## Boundary

This is a document-layer adapter, not end-to-end runtime support. The current renderer still calls eager `document.LoadProgram`; VM execution is not yet interleaved with ProgramStream. No `currentfile`, ASCII85Decode/FlateDecode filter chain, or file-backed image DataSource is implemented here. The `brand-parsinta.eps` conversion remains unresolved. Strict hexadecimal-string validation remains unchanged.

## Validation

Pending local execution:

```sh
go test ./document -run '^(TestProgramStreamAllowsRuntimeRawReadBetweenObjects|TestProgramStreamStopsAfterParseError|TestNilProgramStreamNextProgramReturnsError)$' -count=1 -timeout=60s
```

## Next

Add a VM execution entry point that consumes ProgramStream one object at a time while preserving interpreter state, and bind `currentfile` to the same source cursor through a bounded read-only file capability. Then implement streaming ASCII85Decode/FlateDecode and file-backed image DataSource consumption. Procedure bodies containing currentfile need deferred parsing/execution.
