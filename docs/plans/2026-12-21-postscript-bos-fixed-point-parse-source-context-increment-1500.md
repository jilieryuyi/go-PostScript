# Increment 1500 — BOS fixed-point ParseSource composite-context matrix

## Goal
Exercise BOS Type 2 fixed-point real records through the public ParseSource API, closing the integration gap between existing record-decoding/Parser tests and end-to-end ASCII composite contexts.

## Audit
- Existing Parser tests exercise Type 2 fixed-point signed 32-bit extrema for scales 1 through 31, but construct pre-tokenized input and therefore do not validate the public ParseSource path.
- Existing ParseSource tests cover BOS IEEE-754 real records (Type 2 with zero scale) and endian/native-endian variants; those are distinct from nonzero-scale fixed-point records.
- Reuse the existing BOS fixture helpers and keep additions in `parser/parser_test.go`.
- Focus on representative scale boundaries (1 and 31), signed mantissa extrema, all four BOS stream variants (128–131), and the same four contexts used by recent primitive integration increments.

## Planned work
- [x] Archive this detailed plan before implementation.
- [ ] Build Type 2 fixed-point records with nonzero scales 1 and 31 and signed int32 boundary mantissas.
- [ ] Exercise token types 128, 129, 130, and 131 through public ParseSource.
- [ ] Cover top-level BOS, ASCII array, procedure, and dictionary-value contexts.
- [ ] Assert Real atom kind/value, literal execution attribute, BOS child order, and exact source byte spans.
- [ ] Keep tests consolidated in `parser/parser_test.go`; do not add a new test file.
- [ ] Run hosted CI on the final source SHA; require gofmt, full tests, both 100% statement-coverage gates, Race, all three Fuzz targets, and Vet.

## Acceptance criteria
For both selected fixed-point scales, signed int32 boundary mantissas decode to the expected real values through ParseSource for every BOS byte-order/native-real token type and each selected context. All AST metadata and source spans are correct, and the complete CI workflow succeeds.

## Constraints
- Branch: `main` only.
- No production changes unless a reproducible defect is found.
- No new test files.
- Preserve exact byte offsets; binary payload bytes may contain line breaks and affect line coordinates.

## Dependency / baseline
- Increment 1499 source SHA `94dc97a6d923baaba8c42874d8e44ffe63f3cb49` passed CI #3761 (run `50666861311`), including all workflow steps.


## CI #3762 diagnosis and correction
- Initial source SHA: `0193837f36336740e3deafb27eb88d2fb8a12bef`; workflow run `50667344360` failed in both `go test ./...` and `go test -race ./...`.
- Retrieved the completed job log. The failures were limited to token types 130/131 at scales 1 and 31. The fixture incorrectly wrote nonzero-scale fixed-point mantissas in host-native byte order.
- Token types 130/131 select native byte order only for IEEE-754 real payloads (BOS Type 2 with Length 0). For nonzero fixed-point scales, mantissas continue to use the BOS sequence byte order. This is confirmed by the decoder branch: the native-real flag is consulted only in the zero-scale IEEE-754 case.
- Corrected the test fixture to encode fixed-point mantissas using the sequence byte order for all token types 128–131. No production code change is indicated.
- CI #3762's formatting and 100% coverage gates passed; all three Fuzz targets and `go vet` passed. The ordinary and race test steps failed due to the same fixture expectation error.
- Correction committed on `main` as `a7188c74884ba42e5fa0cc39d1028bf07f57e504`; full CI for this corrected SHA is required before marking Increment 1500 complete.
\n- Follow-up CI #3763 on the first correction commit exposed an editing-scope regression: the bulk text replacement also removed the `native` fixture field from an existing IEEE-754 non-finite test, causing parser test compilation to fail. Restored that field without changing its native-real fixture behavior in commit `9a691f9635dbc80495acc473daceb13e0987b77f`. The corrected fixed-point test itself now encodes the mantissa by BOS sequence byte order. CI on this latest commit remains required.\n

## Completion
- [x] Added Type 2 fixed-point ParseSource integration for scales 1 and 31, signed int32 minimum/maximum, token types 128–131, and top-level/array/procedure/dictionary-value contexts in consolidated `parser/parser_test.go`.
- [x] CI #3762 and #3763 failures were diagnosed from job logs: wrong fixture byte order for nonzero scales, followed by a fixture-edit regression restoring the IEEE-754 `native` field.
- [x] Final source SHA `9a691f9635dbc80495acc473daceb13e0987b77f` passed CI #3764 (run `50667736383`); all 20 executed steps succeeded, including gofmt, tests, 100% Lexer/Parser coverage gates, Race, three Fuzz targets, and Vet.
- [x] Increment 1500 completed; tests remain consolidated with no new test file.
