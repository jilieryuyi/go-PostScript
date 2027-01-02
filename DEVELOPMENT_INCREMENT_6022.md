# Increment 6022 — validate PDF stroke cap/join operators

## Problem
The SVG serializer rejects line-cap and line-join values outside the PostScript enum range (0–2), but the PDF serializer previously interpolated those values directly into the PDF J and j operators. A malformed internal paint operation could therefore produce invalid PDF content instead of failing consistently.

## Changes
- Validate stroked paint operations' line-cap and line-join values in the PDF content serializer before emitting any stroke operators.
- Keep the accepted values aligned with PostScript and the SVG backend: butt/round/square caps and miter/round/bevel joins (0–2).
- Add direct PDF serializer regressions for negative and above-range cap/join values; assert ErrInvalidOptions and no partial content.

## Validation
Local validation pending:

    go test ./render -run '^TestPDFRejectsInvalidLineCapAndJoin$' -count=1

The root debug.log available before this increment contains only Increment 6005 output and does not validate this change.
