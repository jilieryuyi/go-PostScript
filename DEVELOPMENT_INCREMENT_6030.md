# Increment 6030 — Verify real EPS SVG embedded image pixels

## Change

- Extended the real `brand-parsinta.eps` SVG integration regression beyond viewport and drawable-element checks.
- Decode the generated SVG's embedded PNG data URI and the same-name reference SVG's embedded PNG data URI.
- Compare the decoded grayscale pixel planes after area-weighted resolution normalization and white compositing, with the existing 24/255 mean-absolute-error tolerance.
- Reject missing, malformed, non-PNG, or ambiguous multiple embedded-image payloads.

## Validation

Local execution is pending:

```sh
go test ./render -run '^TestRenderBrandParsintaEPSSVGMatchesReference$' -count=1
```

The root `debug.log` currently records Increment 6005 only and does not validate this increment.
