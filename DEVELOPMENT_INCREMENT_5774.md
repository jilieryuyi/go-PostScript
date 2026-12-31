# Increment 5774: extend real filled-icon PNG visual comparisons to thirty EPS samples

## Changes

Expanded `TestRenderEPSRepositoryCorpusFilledIconPNGReferences` from two to thirty real EPS/PNG same-stem pairs under `eps/icons/filled`. Every fixture now runs the existing decoded-image comparison: rendered output at 144 DPI must match the reference PNG dimensions and achieve foreground intersection-over-union (IoU) of at least 0.70. The PNG references are decoded; no raw-file or encoded-byte equality is assumed.

The 30 source/reference pairs are:
- `eps/icons/filled/accessible.eps` → `eps/icons/filled/accessible.png`
- `eps/icons/filled/aerial-lift.eps` → `eps/icons/filled/aerial-lift.png`
- `eps/icons/filled/ad-circle.eps` → `eps/icons/filled/ad-circle.png`
- `eps/icons/filled/adjustments-horizontal.eps` → `eps/icons/filled/adjustments-horizontal.png`
- `eps/icons/filled/ad.eps` → `eps/icons/filled/ad.png`
- `eps/icons/filled/adjustments.eps` → `eps/icons/filled/adjustments.png`
- `eps/icons/filled/affiliate.eps` → `eps/icons/filled/affiliate.png`
- `eps/icons/filled/air-balloon.eps` → `eps/icons/filled/air-balloon.png`
- `eps/icons/filled/air-conditioning-disabled.eps` → `eps/icons/filled/air-conditioning-disabled.png`
- `eps/icons/filled/alarm-minus.eps` → `eps/icons/filled/alarm-minus.png`
- `eps/icons/filled/alarm-plus.eps` → `eps/icons/filled/alarm-plus.png`
- `eps/icons/filled/alarm-snooze.eps` → `eps/icons/filled/alarm-snooze.png`
- `eps/icons/filled/alarm.eps` → `eps/icons/filled/alarm.png`
- `eps/icons/filled/album.eps` → `eps/icons/filled/album.png`
- `eps/icons/filled/alert-circle.eps` → `eps/icons/filled/alert-circle.png`
- `eps/icons/filled/alert-hexagon.eps` → `eps/icons/filled/alert-hexagon.png`
- `eps/icons/filled/alert-octagon.eps` → `eps/icons/filled/alert-octagon.png`
- `eps/icons/filled/alert-square-rounded.eps` → `eps/icons/filled/alert-square-rounded.png`
- `eps/icons/filled/alert-square.eps` → `eps/icons/filled/alert-square.png`
- `eps/icons/filled/alert-triangle.eps` → `eps/icons/filled/alert-triangle.png`
- `eps/icons/filled/align-box-bottom-center.eps` → `eps/icons/filled/align-box-bottom-center.png`
- `eps/icons/filled/align-box-bottom-left.eps` → `eps/icons/filled/align-box-bottom-left.png`
- `eps/icons/filled/align-box-bottom-right.eps` → `eps/icons/filled/align-box-bottom-right.png`
- `eps/icons/filled/analyze.eps` → `eps/icons/filled/analyze.png`
- `eps/icons/filled/aperture.eps` → `eps/icons/filled/aperture.png`
- `eps/icons/filled/app-window.eps` → `eps/icons/filled/app-window.png`
- `eps/icons/filled/apple.eps` → `eps/icons/filled/apple.png`
- `eps/icons/filled/apps.eps` → `eps/icons/filled/apps.png`
- `eps/icons/filled/archive.eps` → `eps/icons/filled/archive.png`
- `eps/icons/filled/arrow-autofit-content.eps` → `eps/icons/filled/arrow-autofit-content.png`

The existing 30-sample PDF geometry test remains separate; it validates generated PDF structure/content presence and EPS-derived page dimensions, not PDF visual equivalence.

## Validation

**Pending local execution.** Run the focused PNG visual comparison and PDF geometry regression:

```sh
go test ./render -run '^(TestRenderEPSRepositoryCorpus(FilledIconPNGReferences|PDFPageGeometry))$' -count=1 -v -timeout=120s
```

PNG acceptance: identical decoded dimensions and foreground IoU ≥ 0.70. PDF acceptance remains the existing 0.01 pt page-geometry tolerance plus nonempty generated content stream. Do not claim this increment passes until the local test output is recorded.
