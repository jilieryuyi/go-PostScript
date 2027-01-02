# Increment 6026 — Reject unsupported image color-space values

## Change

The vector backends now validate the ImageOperation color-space enum consistently. The zero-value ImageColorSpaceUnknown remains a supported compatibility default and resolves to RGB in PDF; Gray and RGB retain their existing behavior. Other enum values return ErrInvalidOptions instead of being silently treated as RGB by PDF or ignored by SVG.

## Regression coverage

- Invalid color-space values 3 and 255 are rejected by both PDF and SVG image serialization.
- The existing zero-value image-operation behavior remains compatible through explicit normalization to RGB.

## Validation

Pending local execution:

    go test ./render -run '^TestVectorBackendsRejectInvalidImageColorSpace$' -count=1

The repository-root debug.log currently contains only Increment 6005 test output and does not validate this increment.
