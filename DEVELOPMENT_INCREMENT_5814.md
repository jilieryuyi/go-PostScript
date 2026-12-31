# Increment 5814: accelerate scalar dictionary lookup

## 2027-01-01 — Increment 5814: index scalar dictionary keys for interpreter lookup

The latest root debug.log still contains the combined outline PNG/SVG corpus command with a 600-second process timeout. It records 5,749 passing outline PNG subtests and the single brand-parsinta lexer failure. The SVG run progressed through the ordered corpus to subtest id, then timed out. Its active goroutine is in object.equalDictionaryKey called by object.Dictionary.Get, reached from vm.DictionaryStack.Lookup during Interpreter.ExecuteWithOptions. This supersedes the previous log's earlier clipping-hotspot observation as the latest measured bottleneck.

Added a lazy hash index for scalar dictionary keys. The insertion-ordered entry slice remains authoritative; the index only accelerates lookup, replacement, and deletion position discovery. Index keys preserve string/name/encoded-name equivalence, integer/integral-real equivalence (including int64 boundary behavior), non-integral real keys, and booleans. Put updates the index, Delete invalidates it after shifting entries, and CopyFrom invalidates it after replacing the entry slice. Added a focused regression covering alias lookup, numeric replacement, deletion/reinsertion, encoded system-name canonicalization, and CopyFrom.

The subsequent root debug.log validates the focused object regression (package passed in 2.856s) and the isolated SVG corpus run. The latter completed 5,750 pairs in 126.96s with 5,749 passing subtests and only brand-parsinta failing. This confirms the prior 600-second timeout bottleneck was materially reduced; it does not mean the full corpus passed. The brand-parsinta currentfile ASCII85 parser gap remains open.

Focused validation:

```sh
go test ./object -run '^TestDictionary(LookupIndexTracksScalarAliasesAndMutations|FloatingPointKeys|KeyNormalizationBoundaries)$' -count=1
```

After the focused object tests pass, rerun the isolated SVG corpus test to measure whether dictionary name lookup is no longer the timeout bottleneck:

```sh
go test ./render -run '^TestRenderEPSRepositoryCorpusOutlineIconSVGGeometryReferences$' -count=1 -v -timeout=600s
```

Status: dictionary lookup optimization implemented / focused object tests passed / isolated SVG corpus completed in 126.96s (5,749/5,750 subtests pass) / currentfile ASCII85 parsing still unresolved.


## Follow-up validation (2027-01-01)

The latest root `debug.log` records:

- Focused dictionary-index tests: PASS, `object` package 2.856s.
- Isolated outline SVG corpus: 5,750 pairs visited, 5,749 PASS, one FAIL (`brand-parsinta`), test duration 126.96s.
- The previous 600-second timeout did not recur. The remaining sample fails at lexer position 102:60 because raw ASCII85 payload bytes are eagerly interpreted as a PostScript hexadecimal string.
