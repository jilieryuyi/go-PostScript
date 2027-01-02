# Increment 5571 — latest test-log triage and EPS image-source priority

Date: 2026-12-30

## Evidence

The current repository-root `debug.log` records a passing focused test:
`go test ./render -run '^TestRenderPDFMapsLiberationAliasesToCore14BaseFonts$' -count=1 -timeout=60s`.

The subsequent full command, `go test ./... -timeout=300s`, exits 1. Failures are recorded in parser, render, and VM. Notable render failures cover PDF content-stream structural validation and procedure-backed EPS images whose complete rows are expected to render but appear transparent; JPEG output also differs from the transparent PNG reference where the JPEG background should be composited.

## Triage

- Parser: corpus fixture sizes and Git blob IDs differ from the committed manifest. Confirm fixture provenance before updating the manifest.
- PDF: valid content-stream/resource fixtures fail with `render: invalid rendering options`; invalid Type 4 calculator cases are also inconsistently accepted/rejected. Keep these separate from PDF font mapping work.
- EPS images: packed ImageType 1 and 12-bit procedure-source regressions indicate that expected complete-row samples are not reaching raster/document output. Inspect VM continuation scheduling, source chunk accumulation, and the partial-image graphics path together.
- VM: procedure-source budget, planar early-EOF, and DeviceN setup/error-order tests fail. Do not relax execution limits or error assertions without proving the intended semantics.

## Outcome

This increment records evidence and reprioritizes the next implementation task; it makes no claim that the failing tests are fixed. No local Go execution was available during this GitHub-only pass.

**Next focused test command:**
`go test ./render -run '^(TestPDFToUnicodeCMapSequencesHandlesEmptyMappings|TestPDFToUnicodeCMapSerializesTheFullByteDomain)$' -count=1 -timeout=60s`

After that pending PDF regression batch, prioritize reproducing the ImageType 1 procedure-source row-loss failure and fix the VM/render boundary with cross-backend assertions.
