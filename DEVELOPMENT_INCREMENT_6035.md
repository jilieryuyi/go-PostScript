# Increment 6035 — Validate Parsinta PDF reference page content

## Scope

Strengthen the real `brand-parsinta.eps` PDF reference check so that a matching PDF must contain usable page content, not merely a PDF signature and a MediaBox.

## Changes

- Resolve the same-name PDF reference's page `/Contents` indirect object.
- Decode the referenced content stream with the existing PDF selection-test helper.
- Reject missing content references, malformed object references, and empty decoded page streams.
- Keep the existing EPS-bound containment and generated-PDF MediaBox checks unchanged.

## Validation

Pending user-local execution:

```sh
go test ./render -run '^TestRenderBrandParsintaEPSPDFContainsDecodedImageSamples$' -count=1
```

No local test pass is claimed; the GitHub editing connection cannot execute Go tests. The root `debug.log` is stale at Increment 6005 and is not evidence for this change.

## Commit status

Implementation, test, and development records are committed directly to `main`.
