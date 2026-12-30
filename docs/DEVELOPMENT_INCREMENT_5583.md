# Development Increment 5583

## Bound and validate explicit DeviceN image descriptors

- Added a 256-instruction TintTransform limit to explicit ImageType 1 DeviceN `/ColorSpace` descriptor validation, matching the bound used when selecting DeviceN color spaces.
- Added VM negative regressions for mismatched colorant order, alternate space, and TintTransform program; unsupported operators; and oversized procedures.
- Increment 5582's four-backend EPS integration regression passed again in the supplied root `debug.log` (`render` 3.382s, exit 0).
- **Increment 5583 validation:** the original five negative cases passed locally (1.577s, exit 0). Increment 5584 subsequently extends this test with four malformed descriptor cases; those additions are pending local execution.

Focused validation command:

```bash
go test ./vm -run '^TestImageDictionaryValidatesExplicitDeviceNColorSpaceDescriptor$' -count=1 -timeout=120s
```
