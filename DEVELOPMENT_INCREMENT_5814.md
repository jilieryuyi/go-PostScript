# Increment 5814: accelerate scalar dictionary lookup

## 2027-01-01 — Increment 5814: index scalar dictionary keys for interpreter lookup

The latest root debug.log still contains the combined outline PNG/SVG corpus command with a 600-second process timeout. It records 5,749 passing outline PNG subtests and the single brand-parsinta lexer failure. The SVG run progressed through the ordered corpus to subtest id, then timed out. Its active goroutine is in object.equalDictionaryKey called by object.Dictionary.Get, reached from vm.DictionaryStack.Lookup during Interpreter.ExecuteWithOptions. This supersedes the previous log's earlier clipping-hotspot observation as the latest measured bottleneck.

Added a lazy hash index for scalar dictionary keys. The insertion-ordered entry slice remains authoritative; the index only accelerates lookup, replacement, and deletion position discovery. Index keys preserve string/name/encoded-name equivalence, integer/integral-real equivalence (including int64 boundary behavior), non-integral real keys, and booleans. Put updates the index, Delete invalidates it after shifting entries, and CopyFrom invalidates it after replacing the entry slice. Added a focused regression covering alias lookup, numeric replacement, deletion/reinsertion, encoded system-name canonicalization, and CopyFrom.

This increment has NOT been run locally in the current environment. The code and regression are committed for user-side validation; no performance gain or test pass is claimed. The brand-parsinta currentfile ASCII85 parser gap remains open.

Focused validation:

```sh
go test ./object -run '^TestDictionary(LookupIndexTracksScalarAliasesAndMutations|FloatingPointKeys|KeyNormalizationBoundaries)$' -count=1
```

After the focused object tests pass, rerun the isolated SVG corpus test to measure whether dictionary name lookup is no longer the timeout bottleneck:

```sh
go test ./render -run '^TestRenderEPSRepositoryCorpusOutlineIconSVGGeometryReferences$' -count=1 -v -timeout=600s
```

Status: dictionary lookup optimization implemented / focused tests pending / corpus performance effect unknown / currentfile ASCII85 parsing still unresolved.
