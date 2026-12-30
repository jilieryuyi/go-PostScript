# Development Increment 5582

## Accept explicit ImageType 1 color-space arrays

- Fixed VM ImageType 1 dictionary parsing so `/ColorSpace` may be a device color-space name or a PostScript color-space array.
- One-name arrays are accepted for DeviceGray, DeviceRGB, and DeviceCMYK.
- Full DeviceN arrays are accepted when their ordered colorants, alternate space, and restricted TintTransform program exactly match the active DeviceN descriptor. Validation does not mutate graphics state.
- This addresses the explicit DeviceN array used by the four-backend EPS integration regression.
- **Validation:** pending local execution; no test pass is claimed.

Focused validation command:

```bash
go test ./render -run '^TestRenderEPSDeviceNExplicitColorSpace12BitStringAcrossBackends$' -count=1 -timeout=120s
```
