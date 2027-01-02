# Development Increment 5581

## Verify explicit DeviceN 12-bit string decoding across output backends

- Added an EPS integration regression that declares DeviceN both as the active color space and explicitly in the ImageType 1 dictionary, then decodes a direct packed 12-bit string DataSource.
- Asserted the quantized green value (191) in PNG and embedded SVG PNG output, a lossy-tolerant green pixel in JPEG, and the exact RGB image stream in PDF.
- This closes the integration-test gap between the VM-level explicit DeviceN 12-bit sample case and the four public output backends. It is test-only; no production behavior was changed.
- **Validation:** pending the focused local render test. Increment 5589 VM validation now passes, including DataSource access-control negative cases; this does not replace the cross-backend render test.

Validation command:

```bash
go test ./render -run '^TestRenderEPSDeviceNExplicitColorSpace12BitStringAcrossBackends$' -count=1 -timeout=120s
```
