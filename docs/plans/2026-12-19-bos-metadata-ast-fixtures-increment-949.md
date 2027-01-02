# BOS metadata and AST fixture contract alignment — Increment 949

## Evidence

CI #2503 reports four deterministic BOS test-fixture/expectation defects:
- `FuzzParserBinarySequenceEnvelopeMetadata` generates a two-record sequence with declared TotalSize as low as 8 (minimum valid envelope is 4-byte header + two 8-byte records) and gives the BOS token a zero-width span despite nonzero TotalSize.
- `FuzzParserBinaryOverlappingArrayReferences` expects two top-level Program nodes, but the Parser's documented/current BOS representation is one ArrayNode wrapper containing the declared top-level roots.
- `FuzzParserLateMalformedBOSRollsBackProgramAndIsolatesState` omits the array reference's Length metadata, so the parser correctly reports metadata mismatch before the intended out-of-range check.
- `FuzzParseSourceConsecutiveBOSAndASCIIMixedRoots` expects the ASCII composite node token span to include the closing delimiter; Parser composite nodes retain the opening token as their source token.

## Scope

- Correct the generated BOS TotalSize and token source span, placing EOF at the sequence end.
- Assert the BOS wrapper and its two child arrays in the overlapping-reference fuzz test.
- Set matching object Length metadata in the out-of-range negative case.
- Align the ASCII composite source-span expectation with its opening-token source token.
- Keep all changes in existing `parser/parser_test.go`; no production changes.

## Checklist

- [x] Inspect CI #2503 logs and confirm exact expected-vs-actual contracts.
- [x] Archive plan before implementation.
- [x] Corrected overlapping-reference wrapper expectations, valid TotalSize/source span, array-reference Length metadata, and ASCII opener-token span expectation.
- [x] Updated development plan/status/log; CI #2891 is pending for the latest code commit.

## Acceptance

The tests assert the Parser's current BOS wrapper and composite token contracts while exercising valid metadata and intended error precedence; production validation remains unchanged.
