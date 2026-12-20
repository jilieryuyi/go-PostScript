# Increment 1234 — Separate source preflight from runtime payload validation

Date: 2026-12-20
Branch: `main`

## CI evidence
Go CI #3335 parser logs show:
- `TestParseFailureAfterValidRootsDistinguishesPreflightAndRuntimeCursor/malformed_atomic_payload_is_runtime_failure` expects earlier valid roots to be consumed before the malformed atom is reported. `validateTokenStreamSourceOrder` currently validates all atom and homogeneous-array payloads before parsing, incorrectly turning runtime payload failures into preflight failures and leaving the cursor at zero.
- `TestParseSourceMetadataErrorsPrecedeAtomPayloadErrors` requires source-span metadata validation to remain global and precede atom payload decoding.
- `TestParserValidationHelperContracts/token_stream_preflight/negative_source_span` expects the diagnostic position to clamp a negative offset to zero rather than expose an invalid negative source offset.

## Tasks
- [x] Kept token kind, source span, coordinate, structural-payload, and source-order checks in preflight.
- [x] Removed atom and homogeneous-number-array payload validation from the global metadata preflight; existing parse branches now report malformed payloads at the correct runtime cursor.
- [x] Resolver-enabled parsing still performs a full side-effect-free parse preflight before resolver callbacks.
- [x] Clamp negative offsets in preflight diagnostic positions to zero without changing the SyntaxError message.
- [ ] Add/retain focused tests in existing `parser/parser_test.go`; no new test file.
- [ ] Verify parser tests, exact Parser 100.0% statement coverage, full tests, race, fuzz, and vet.

## Status
Implementation committed as `bcc0ce6406362bda9504b14e3c0b765f5777eef6`. CI validation pending.
