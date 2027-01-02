# Increment 5882 — exact output-budget boundary for real EPS JPEG

## Implementation

- Extended `TestRenderEPSBrandParsintaInlineASCII85JPEGHonorsOutputBudget` using the repository's real `eps/icons/outline/brand-parsinta.eps` fixture.
- Captured the unlimited byte-slice JPEG output as the reference length and required a byte-slice render with an exactly matching `MaxOutputBytes` to succeed with identical bytes.
- Required `RenderJPEGReader` to succeed at that same exact budget, preserve an existing destination prefix, and append byte-identical JPEG output.
- Kept the one-byte output-budget rejection checks for both APIs, including the Reader's prefix-preservation and bounded-write assertions.

## Validation

Pending local execution:

```sh
go test ./render -run '^TestRenderEPSBrandParsintaInlineASCII85JPEGHonorsOutputBudget$' -count=1 -timeout=120s
```

The GitHub editing session cannot execute the local Go toolchain; no test pass is claimed.
