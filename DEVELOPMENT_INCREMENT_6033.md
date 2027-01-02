# Increment 6033 — Strict SVG transform argument parsing

## Change

- Tightened the SVG transform-list parser used by the real EPS embedded-image geometry regression.
- Validate SVG numeric tokens, finite values, legal comma/whitespace separators, and transform arity.
- Reject malformed double/leading/trailing commas and trailing junk instead of silently accepting them.
- Added focused parser cases for matrix, nested translate/scale composition, signed adjacent values, scientific notation, malformed separators, wrong arity, and unsupported transforms.

## Validation

Local execution is pending:

```sh
go test ./render -run '^(TestParseSVGReferenceTransform|TestRenderBrandParsintaEPSSVGMatchesReference)$' -count=1
```

The root `debug.log` is an Increment 6005 log and does not validate this increment.
