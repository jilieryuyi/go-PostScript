# Increment 5768: expand EPS-to-PDF page geometry corpus

## Changes

Expanded `TestRenderEPSRepositoryCorpusPDFPageGeometry` in `render/eps_pdf_reference_test.go` to cover six real same-name EPS/PDF pairs from `eps/icons/filled`:

- `accessible`
- `aerial-lift`
- `ad-circle`
- `adjustments-horizontal`
- `ad`
- `adjustments`

The test validates reference PDF signatures and positive MediaBox dimensions, renders each EPS source to PDF, checks the generated PDF signature and page content reference, and compares generated MediaBox dimensions with the EPS page bounds using a 0.01 pt tolerance.

The reference PDF's full-page MediaBox is deliberately not required to match the EPS artwork bounds; the prior increment established that the references may be A4 pages containing artwork with smaller EPS bounds.

## Validation

**Verified.** The root `debug.log` checked out `9879931` and ran the six-fixture test. All six subtests (`accessible`, `aerial-lift`, `ad-circle`, `adjustments-horizontal`, `ad`, `adjustments`) passed; package result `ok github.com/jilieryuyi/go-PostScript/render 2.493s` (exit 0).

```sh
go test ./render -run '^TestRenderEPSRepositoryCorpusPDFPageGeometry$' -count=1 -v -timeout=120s
```

This validates page geometry and basic PDF structure, not full visual or semantic PDF equivalence.
