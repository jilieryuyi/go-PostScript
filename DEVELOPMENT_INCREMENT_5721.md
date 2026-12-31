# Development Increment 5721: Validate DeviceN Before Snapshot Allocation

## Scope

Keep malformed image-local DeviceN descriptors from triggering defensive copies of the image input byte slice and Decode array.

## Implementation

In `State.DrawImageDataPartialWithDecodeAndInterpolation`, clone the caller-owned DeviceN descriptor and validate its structure before copying the source data and Decode slices. For valid descriptors, both input slices are still snapshotted before the first TintTransform callback, preserving isolation from callback side effects. Invalid descriptors return before the potentially large image-input copies are allocated.

This is an allocation-order refinement; it does not change accepted image data, DeviceN color conversion, or partial-row behavior.

## Validation status

The repository-root `debug.log` currently verifies Increment 5719's descriptor-snapshot regression:

```text
go test ./graphics -run '^TestDrawImageDataPartialDeviceNSnapshotsDescriptorBeforeTintTransform$' -count=1 -timeout=60s
ok github.com/jilieryuyi/go-PostScript/graphics 3.209s
```

That log predates Increment 5720's input-slice isolation and this validation-before-copy refinement. Neither is claimed verified by that result.

**Status: IMPLEMENTED / LATEST LOCAL VALIDATION PENDING.**

**Next focused command:**

```bash
go test ./graphics -run '^(TestDrawImageDataPartialDeviceNSnapshotsInputSlicesBeforeTintTransform|TestDrawImageDataPartialDeviceNSnapshotsDescriptorBeforeTintTransform|TestDrawPartialDeviceNImageRejectsInvalidDescriptorBeforeEOF)$' -count=1 -timeout=120s
```
