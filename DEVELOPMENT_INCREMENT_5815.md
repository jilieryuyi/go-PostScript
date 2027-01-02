# Increment 5815: validate dictionary-index performance and isolate the remaining EPS stream failure

## 2027-01-01 — Increment 5815

### Validation read from repository-root debug.log

The tester pulled commit `fb997e956ec9ffeff305a945550836a6ce80a35a`.

1. Focused dictionary-index regression:

   ```sh
   go test ./object -run '^TestDictionary(LookupIndexTracksScalarAliasesAndMutations|FloatingPointKeys|KeyNormalizationBoundaries)$' -count=1 -timeout=60s
   ```

   Result: `ok github.com/jilieryuyi/go-PostScript/object 2.856s`, exit 0.

2. Isolated outline SVG corpus:

   ```sh
   go test ./render -run '^TestRenderEPSRepositoryCorpusOutlineIconSVGGeometryReferences$' -count=1 -v -timeout=600s
   ```

   Result: 5,750 same-name EPS/SVG pairs visited in 126.96s; 5,749 subtests passed and one failed. The test process completed in 129.320s, exit 1. The previous 600-second timeout did not recur.

### Remaining failure

`eps/icons/outline/brand-parsinta.eps` contains a raw ASCII85 stream beginning after `currentfile /ASCII85Decode filter`, then passes the decoded stream through `/FlateDecode filter` as the image DataSource. A legal ASCII85 payload byte is interpreted by the eager lexer as the beginning of a hexadecimal string, producing:

```text
document: parse PostScript source: lexer: invalid byte in hexadecimal string at 102:60
```

The dictionary hash index materially reduces the observed SVG corpus execution time enough for the isolated run to finish. The single sample failure is independent and remains open.

### Architecture constraint and next implementation

`parser.ParseSourceWithMaxDepthAndSystemNameResolver` currently calls `lexer.New(source).All()` before parsing. The VM therefore cannot consume a `currentfile` payload after the parser has already scanned it. A correct implementation needs an execution-time source-stream handoff: the lexer/parser must suspend source tokenization at the runtime data boundary, the VM must expose the remaining source as a readable file/stream, and filter operators must compose ASCII85 and Flate decoding for the image consumer. Merely skipping bytes to `~>` is insufficient because it neither respects runtime execution order nor provides the filtered bytes to the DataSource.

Do not weaken ordinary hexadecimal-string validation, special-case/allowlist this sample, or treat it as malformed input.

### Status

- Dictionary index: implemented; focused regression passed.
- Outline SVG corpus: 5,749/5,750 subtests passed; isolated run completed in 126.96s.
- `brand-parsinta`: still blocked by missing runtime-aware `currentfile` ASCII85 stream handling.
- No new production-code changes in this increment; this increment records verified test evidence and defines the next implementation boundary.
