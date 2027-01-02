# Increment 5759: fix corpus test duplicate declarations

## Previous run result

The root `debug.log` shows the checkout pulled `825d2b5`. The focused test did not execute: Go compilation failed with exit code 1:
```
render/render_test.go:41972:18: no new variables on left side of :=
render/render_test.go:41976:19: no new variables on left side of :=
```

## Diagnosis and correction

The SVG viewport comparison introduced `sourceInfo` and `sourceBounds` in the test function scope. The subsequent PDF geometry assertion redeclared the same variables with `:=`, causing a compile-time error. The PDF assertion now reuses the already parsed EPS bounds instead of parsing and declaring them again. No comparison threshold or rendering behavior was changed.

## Validation status

The compile fix is committed but has not yet been run. Execute:
```sh
go test ./render -run '^TestRenderEPSRepositoryCorpusGridGoldenRatio$' -count=1 -v -timeout=120s
```

## Corpus policy

Continue validating actual checked-in `/eps` source files against same-name reference outputs, and ensure each reference is a valid oracle for the particular metric being compared. Reference artifacts remain immutable.
