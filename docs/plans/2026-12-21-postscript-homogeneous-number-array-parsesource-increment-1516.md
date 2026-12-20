# Increment 1516 — Homogeneous Number Array ParseSource integration

## Goal
Verify the public ParseSource path for LanguageLevel 2/3 homogeneous-number-array binary tokens (type 149). Assert decoded element values/kinds, AST shape, source spans, and failure atomicity rather than relying only on Lexer tests, parser-token tests, or a generic fuzz seed.

## Existing coverage audit
- [x] Lexer tests cover representation classes, byte order, fixed-point scales, float32/native-real forms, count bounds, truncation, and empty payloads.
- [x] Parser unit tests cover homogeneous-array AST construction, integer/real element kinds, malformed payloads, empty arrays, and composite depth.
- [x] FuzzParseSourcePublicAPIParity contains one binary homogeneous-array seed, but it does not assert an explicit expected AST/value/source-span matrix.
- [ ] Add a compact ParseSource matrix for representative big-endian, little-endian, native-real, signed integer, fixed-point, and float32 representations.
- [ ] Exercise top-level, array, procedure, and dictionary-value contexts.
- [ ] Assert token kind/text/span, ArrayNode shape, child numeric kinds/values, and no partial Program for malformed/truncated/non-finite inputs.
- [ ] Cover zero-element homogeneous array through ParseSource.

## Constraints
- Reuse existing Lexer encoding coverage; do not reproduce every binary decoder case in Parser tests.
- Keep tests in parser/parser_test.go; no new test file.
- No production change unless the public integration matrix exposes a reproducible defect.

## Acceptance criteria
- [ ] Public ParseSource homogeneous-array matrix added without duplicate low-level tests.
- [ ] gofmt and go test ./... pass.
- [ ] Lexer and Parser statement coverage each remain 100%.
- [ ] go test -race ./..., all three configured fuzz targets, and go vet ./... pass.
- [ ] Hosted CI passes on the exact final source SHA.

## Baseline
- Increment 1515 lexical grammar audit completed with no additional source changes.
- Increment 1514 CI #3804 / run 50676199042 passed all gates on source SHA 24146d9b7e05fab3a9b685c6b9e67309886ca9ab.
- Main remains the development branch.

## Status
PLANNED — plan archived before implementation.
