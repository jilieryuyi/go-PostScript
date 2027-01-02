# Development Increment 5644

## Enforce TintTransform execute access

After Increment 5643's direct-string and procedure-backed Separation interpolation regressions passed across PNG, JPEG, SVG, and PDF, a follow-up review found that ImageType 1 color-space parsing did not enforce execute access on its TintTransform procedure.

The VM now rejects non-executable TintTransform procedures for both explicit Separation and DeviceN image color-space arrays with PostScript `invalidaccess`. A focused Separation regression checks the error category, preserves the original image dictionary operand, and ensures no image operation is recorded.

Focused local validation is pending.

```bash
go test ./vm -run '^TestImageDictionaryRejectsInaccessibleSeparationTintTransform$' -count=1 -timeout=120s
```
