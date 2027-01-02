# Increment 1392 — BOS object-record and character-data boundary audit

Date: 2026-12-20
Branch: `main`
Scope: audit the BOS decoder's object-record region, string/name payload references, and array-reference boundaries after the header-width consistency work.

## Findings
- The decoder treats the earliest non-empty String/Name offset as the character-data boundary and parses complete eight-byte records before that boundary.
- String/Name offsets are byte offsets and may be unaligned; their ranges are checked with `binaryPayloadRangeFits`, which widens arithmetic before subtraction.
- Array references are record-index ranges; alignment, range end, and overlap with character data are checked before returning the flat object graph.
- Empty String/Name/Array values have distinct rules: empty String ignores its value field, zero-length Name is rejected, and empty Array ignores its value field.
- Existing regression and fuzz families already cover mixed records/data, unaligned offsets, non-monotonic offsets, partial record boundaries, out-of-range references, overlapping regions, and array graph boundaries. Tests are grouped in `lexer/lexer_test.go`; no duplicate test file is warranted.

## Incremental checklist
- [x] 1392.1 Trace the object-record/character-data boundary calculation and record-count derivation.
- [x] 1392.2 Audit String/Name byte-range arithmetic, including unaligned and extreme offsets.
- [x] 1392.3 Audit Array reference alignment, bounds, overlap checks, and empty-reference semantics.
- [x] 1392.4 Cross-reference existing table-driven and fuzz regression families; identify no demonstrated coverage gap.
- [ ] 1392.5 Run targeted Lexer tests, full `go test ./...`, race, fuzz, vet, gofmt, and enforce Lexer/Parser 100% statement coverage on the current source.
- [ ] 1392.6 Reconcile CI #3564 for source SHA `8f25d3cb33057804f2cb1e70fbf0b08ea5e7f4dc`; run #3564 remains pending with its test job queued and no steps.
- [ ] 1392.7 If validation exposes a defect, fix it and add the regression to existing `lexer/lexer_test.go`; otherwise record the verified audit outcome and move to the next grammar area.

## Validation constraints
- A documentation-only commit at current `main` does not trigger Go CI because the workflow path filter excludes Markdown.
- The current execution environment cannot resolve github.com, so local clone/test execution is unavailable here.
- Do not claim any test, race, fuzz, vet, formatting, or coverage pass until a real run reports it.
- CI queue delays do not block continued code review and planning; avoid unnecessary source pushes that would cancel the queued run.
