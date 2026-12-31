# Increment 5816: audit runtime currentfile/filter boundary

## 2027-01-01 — Increment 5816

### Latest local validation from root debug.log

The tester pulled commit `80066ba822df79ae341f83a495fc7d46af8301ca`.

- Focused dictionary index test passed: `go test ./object -run '^TestDictionary(LookupIndexTracksScalarAliasesAndMutations|FloatingPointKeys|KeyNormalizationBoundaries)$' -count=1 -timeout=60s`; package result `ok` in 0.076s.
- Isolated outline SVG corpus command completed in 133.50s: 5,750 same-name EPS/SVG pairs visited, 5,749 passed, only `brand-parsinta` failed. Process exit code 1; no 600-second timeout.

### Runtime boundary audit

- `parser.ParseSourceWithMaxDepthAndSystemNameResolver` calls `lexer.New(source).All()`, eagerly tokenizing the complete input before VM execution.
- Standard VM operator registration contains `token` and `read`, but no `currentfile` or `filter`.
- Existing `object.File` already wraps capability-limited `io.Reader` endpoints; VM file-reading operators consume this abstraction.
- `operatorImageDictionary` accepts a string or procedure for `DataSource`, not a readable file object.
- The remaining failure is still `lexer: invalid byte in hexadecimal string at 102:60` in `brand-parsinta.eps`.

### Implementation boundary

The correct path requires an execution-owned source/cursor and a deferred source-data boundary, followed by `currentfile`, streaming ASCII85Decode and FlateDecode filters, and file-backed image DataSource support. This must preserve input bounds, filter EOF/error behavior, image byte limits, and ordinary hexadecimal-string validation.

Skipping bytes until `~>`, loosening the hex lexer, or allowlisting the sample is not an acceptable fix.

### Status

- Dictionary index focused regression: passed.
- Outline SVG corpus: 5,749/5,750 subtests passed; one known source-stream failure.
- Production implementation: unchanged in this increment; architecture audit only.
