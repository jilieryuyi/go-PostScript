# Increment 5825: bind VM currentfile to the shared source cursor

## Validation evidence reviewed

The latest root `debug.log` at commit `b5ad28afabfab053fc40c47752098cdbcc10b972` records Increment 5824's focused Document tests passing (`document 3.148s`, exit 0). It does not include results for this increment's new tests.

## Implementation

- Added `ProgramStream.CurrentFile()`, which lazily creates and caches a read-only `object.File` backed by the exact `lexer.Source` used by `parser.Stream`.
- Added `ExecutionContext.CurrentFile`.
- Registered the standard VM `currentfile` operator. It pushes the active readable file object and rejects missing/unreadable input context.
- Added tests for `currentfile read`, absent current-file rejection, stable file identity, raw reads, and parser resumption after the read.

## Current boundary

There is not yet a high-level VM driver that loops over `ProgramStream.NextProgram()`, executes each returned program, and preserves the same Interpreter automatically. The caller must currently perform that sequence and set `ExecutionContext.CurrentFile` from `ProgramStream.CurrentFile()`. Procedures remain eagerly parsed composites. ASCII85Decode/FlateDecode filters and file-backed image DataSource remain unimplemented. The real `brand-parsinta.eps` conversion is still unresolved.

## Validation

Pending local execution:

```sh
go test ./vm -run '^TestCurrentFileOperator' -count=1 -timeout=60s
go test ./document -run '^TestProgramStreamCurrentFileSharesParserCursor$' -count=1 -timeout=60s
```

## Next

Implement the stream execution driver, then incremental ASCII85Decode → FlateDecode composition and image DataSource reads against the real `eps/icons/outline/brand-parsinta.eps` fixture. Preserve strict hexadecimal string validation.
