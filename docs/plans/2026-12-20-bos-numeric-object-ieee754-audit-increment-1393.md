# Increment 1393 — BOS numeric object and IEEE-754 compatibility audit

Date: 2026-12-20
Branch: `main`
Scope: audit signed integer, fixed-point, IEEE-754 real, byte-order, and Native Endian decoding in BOS object records. Keep tests grouped in `lexer/lexer_test.go`.

## Audit observations
- BOS record integers are decoded as signed 32-bit values; integer records require zero length.
- BOS real records use length zero for IEEE-754 binary32 and lengths 1..31 for signed 32-bit fixed-point scaling.
- BOS record byte order is selected by token type 128/129; Native Endian real payloads are selected by 130/131 while record metadata remains in the corresponding stream byte order.
- Existing tests cover all four BOS token types and IEEE-754 patterns including signed zero, infinities, NaN, subnormals, and finite extremes.
- Existing homogeneous-array tests cover big/little and native real representations plus signed 16/32-bit fixed-point extrema.
- A focused gap check remains necessary for BOS record-level signed integer extrema, fixed-point extrema/scales, and ensuring native-real handling does not accidentally affect record metadata byte order.

## Incremental checklist
- [x] 1393.1 Trace BOS numeric record decoding and signed conversion in `lexer/binary.go`.
- [x] 1393.2 Cross-reference current IEEE-754 and four-encoding tests in `lexer/lexer_test.go`.
- [x] 1393.3 Cross-reference homogeneous-array signed/fixed-point boundary coverage.
- [x] 1393.4 Add missing BOS record-level signed integer extrema (0, 1, MaxInt32, MinInt32, -1) and fixed-point extrema at scales 1/31 across token types 128–131 in existing `lexer/lexer_test.go`.
- [x] 1393.5 Verify stream metadata endian selection and Native Endian real payload selection remain separate in implementation; the new signed integer/fixed-point cases exercise all four token types.
- [ ] 1393.6 Run targeted tests, full `go test ./...`, race, fuzz, vet, gofmt, and enforce Lexer/Parser 100% statement coverage.
- [x] 1393.7 Reconcile CI #3564: run `50600884656` was cancelled; replacement run `50601335093` is pending and its test job remains queued (not a pass).
- [ ] 1393.8 Update this plan's completion marks and development status/log after evidence-backed validation.

## Validation constraints
- CI #3564 (run 50600884656) was cancelled by a later source push. The new source commit 8b6fbc4d65bbb381686eff0340ff83de00477838 has replacement run 50601335093; its test job is queued with no steps. Runtime validation is not confirmed.
- Do not claim test, race, fuzz, vet, formatting, or coverage success without an executed result.
- Keep all related Lexer tests in `lexer/lexer_test.go`; do not create a new test file for this audit.
- Continue review and planning despite CI queue delays; avoid needless source pushes that cancel the pending run.
