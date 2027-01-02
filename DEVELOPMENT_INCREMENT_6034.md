# Increment 6034 — Parsinta EPS/PDF reference geometry

## Scope

Use the repository-owned eps/icons/outline/brand-parsinta.eps fixture and its same-name PDF/PNG references to tighten PDF page geometry validation.

## Changes

- The focused real-EPS PDF regression now loads and validates brand-parsinta.pdf as a PDF reference.
- It parses the EPS page bounds, verifies the larger reference PDF MediaBox can contain those bounds, and checks that the generated PDF MediaBox matches the EPS page dimensions within 0.01 pt.
- Existing generated-PDF image decoding and pixel-level comparison against brand-parsinta.png remain in place.

## Validation

Pending user-local execution:

go test ./render -run '^TestRenderBrandParsintaEPSPDFContainsDecodedImageSamples$' -count=1

The currently available root debug.log is an old Increment 6005 result and does not validate this change.

## Commit status

Implementation and documentation committed directly to main; local Go test execution remains pending.
