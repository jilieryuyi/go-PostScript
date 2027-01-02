# Increment 6023 — validate PDF fill and clipping winding rules

## Problem
The PDF serializer selected the even-odd operator only for `ClipEvenOdd` and silently treated every other fill or clipping rule as nonzero. Invalid internal enum values therefore changed geometry semantics instead of returning an error. The SVG backend already rejects unsupported winding rules.

## Changes
- Reject unsupported `FillRule` values when the paint operation fills.
- Reject unsupported clipping rules for every active clip region used by fill or stroke.
- Add direct PDF serializer regressions for invalid fill rules and invalid clip rules in both fill and stroke paths; assert `ErrInvalidOptions` and no partial content.

## Validation
Local validation pending:

    go test ./render -run '^TestPDFRejectsInvalidFillAndClipRules$' -count=1

The repository-root `debug.log` available before this increment contains only Increment 6005 output and does not validate this change.
