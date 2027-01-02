# Increment 5830: expose ASCII85Decode and FlateDecode through VM filter

## Input test evidence

The latest root `debug.log` confirms Increment 5829's focused filter tests pass. The combined command reports `filters` and `document` passing, while VM still has independent failures in procedure-backed image execution, DeviceN validation, and planar colorimage EOF handling.

## Implementation

- Registered the PostScript `filter` operator.
- Added streaming `ASCII85Decode` and zlib-wrapped `FlateDecode` filter construction over readable `object.File` inputs.
- Each filter returns a new read-only File. Closing a Flate filter closes its decoder only; neither it nor the ASCII85 wrapper closes the caller-owned source File.
- Added VM tests for ASCII85 boundary preservation, ASCII85→Flate composition, filter close ownership, unsupported filters, and literal-name validation.

## Validation

Local Go execution is unavailable in this repository-editing session. Run the focused command:

```sh
go test ./vm -run '^TestFilterOperator' -count=1 -timeout=60s
```

## Remaining

DecodeParms and raw-DEFLATE variants remain unsupported. Image DataSource still needs to accept readable File objects, and the actual `brand-parsinta.eps` conversion remains the end-to-end acceptance gate. Procedure-internal `currentfile` also remains unresolved.
