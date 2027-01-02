# Increment 5883 — exact output-budget boundary for vector byte-slice backends

## Implementation

- Updated the table-driven real EPS PNG/SVG/PDF parity regression so its byte-slice renderer accepts render options.
- For each backend, the test first captures an unlimited output baseline, then invokes the byte-slice API with `MaxOutputBytes` exactly equal to that baseline's encoded length.
- Requires exact-budget byte-slice output to succeed and remain byte-identical to the unlimited baseline.
- Retains Reader exact-budget success, Reader/byte-slice parity, one-byte Reader output-budget rejection, strict input-size rejection, and caller-owned prefix preservation.

## Validation

Pending local execution:

```sh
go test ./render -run '^TestRenderEPSBrandParsintaInlineASCII85VectorReaderParity$' -count=1 -timeout=120s
```

The GitHub editing session cannot execute the local Go toolchain; no test pass is claimed.
