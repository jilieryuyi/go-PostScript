# Parser fuzz EOF fixture normalization — Increment 947

## Evidence

CI #2886 shows several fuzz seeds fail before reaching their intended parser errors because local token factories construct EOF with a non-zero-width span:
- `FuzzParserNestedFailureStateConsistency`
- `FuzzParserBOSExpansionInsideASCIIComposite`
- `FuzzParserBOSFailureRollbackAcrossASCIIComposites`
- `FuzzParserManyRootFailureAtomicity`

Their shared local token helpers assign an end offset one or two bytes after the start for every token kind, including EOF. This masks the expected malformed-token, delimiter, and BOS errors.

## Scope

- Make EOF tokens zero-width in those four local Parser fuzz token factories.
- Preserve non-EOF token spans and keep the dedicated invalid-EOF validation tests unchanged.
- Edit only existing `parser/parser_test.go`.

## Checklist

- [x] Identify exact CI diagnostics and affected fuzz token factories.
- [x] Archive plan before implementation.
- [x] Normalized EOF spans in all four targeted fuzz token factories; EOF now uses a zero-width span.
- [x] Updated development plan/status/log; CI #2889 is queued for the latest code commit.

## Acceptance

The targeted fuzz fixtures reach their intended parser branches without weakening production EOF validation; follow-up CI verifies behavior.
