# Increment 1502 — BOS fixed-point signed mantissa integration matrix

## Goal
Broaden public ParseSource coverage beyond int32 extrema to representative negative, zero, positive, and fractional fixed-point mantissas for every legal nonzero scale.

## Audit
- Increment 1501 now covers every nonzero scale 1–31 through ParseSource, but only int32 minimum and maximum mantissas.
- The existing consolidated test `TestParseSourceBOSFixedPointRealAtomsAcrossCompositeContexts` already verifies exact float64 bits, literal Real metadata, AST order, and BOS source spans.
- This can be strengthened by extending its mantissa table in place, avoiding another test function or file.

## Planned work
- [x] Archive this plan before implementation.
- [x] Added representative signed mantissas: int32 minimum, -65536, -1, 0, 1, 65536, and int32 maximum.
- [x] Exercise every scale 1–31, BOS types 128–131, and top-level/array/procedure/dictionary-value contexts.
- [x] Preserve exact float64 bit-pattern assertions and existing AST/source-span checks.
- [x] Keep all cases in `parser/parser_test.go`; do not create additional test files.
- [x] Run focused tests and full hosted CI, including 100% Lexer/Parser coverage, Race, all Fuzz targets, and Vet.

## Acceptance criteria
All representative mantissas at every scale decode through ParseSource to the exact `math.Ldexp(float64(mantissa), -scale)` float64 bit pattern for each BOS type and context. The full hosted CI run succeeds.

## Constraints
- Branch: `main` only.
- Test-only change unless a reproducible production defect is discovered.
- No new test file or redundant test function.

## Baseline
- Increment 1501 source SHA: `b960c52f260cd37bee307910ee546ce8c4d45307`.
- CI #3765 (run `50668137682`) passed all 20 workflow steps, including gofmt, full tests, both 100% statement-coverage gates, Race, three Fuzz targets, Vet, artifact upload, and cleanup.


## Implementation update — COMPLETED
- [x] Expanded the existing consolidated ParseSource matrix in `parser/parser_test.go`; no new test file or test function.
- [x] Source commit: `73ef1075b8173209a180b68a44d5ffe8b166a1b5`.
- [x] Focused tests and full hosted CI completed successfully; all required gates passed.

- [x] CI #3766: Go formatting passed.
- [x] CI #3766: `go test ./...` passed.
- [x] CI #3766: Lexer and Parser coverage collection passed; both 100% coverage gates passed.
- [x] CI #3766: Race detector, all three Fuzz targets, `go vet`, diagnostics upload, and cleanup passed.
- [x] CI #3766 completed successfully (run `50668374662`) on exact source SHA `73ef1075b8173209a180b68a44d5ffe8b166a1b5`.
