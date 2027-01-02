# Increment 6025 — Validate PDF image clipping winding rules

## Change

The PDF image serializer previously emitted W* only for ClipEvenOdd and treated every other clip rule as W. Invalid enum values were therefore silently converted to nonzero winding, unlike SVG image serialization and the PDF vector/text paths after recent fixes.

The PDF image event now validates every clip rule immediately after validating its image buffer and transform, before image digesting, sample allocation, or content serialization. Only graphics.ClipNonZero and graphics.ClipEvenOdd are accepted; other values return ErrInvalidOptions.

## Regression coverage

- Invalid rule values 2 and 255 are rejected for PDF image paint events.
- Rejected operations produce no partial PDF content.

## Validation

Pending local execution:

    go test ./render -run '^TestPDFImageRejectsInvalidClipRules$' -count=1

The available repository-root debug.log still contains only Increment 6005 test output and does not validate this increment.
