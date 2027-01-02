# Increment 5697 — DeviceN TintTransform output buffer reuse

## Change

Added `TestDrawImageDataPartialDeviceNReusedTransformOutputDoesNotAliasPixels`. The callback deliberately returns the same RGB output slice for successive pixels and overwrites it on each call.

The test verifies that both the rendered surface and the recorded image-operation snapshot preserve each pixel's own converted color after the callback reuses its backing array. This guards against retaining callback-owned mutable output in image storage.

## Validation

Pending local execution:

```sh
go test ./graphics -run '^TestDrawImageDataPartialDeviceNReusedTransformOutputDoesNotAliasPixels$' -count=1 -timeout=60s
```

The latest supplied `debug.log` confirms Increment 5696's Decode/tint-mapping test passed (`graphics 3.104s`, exit 0). No claim is made that this new output-buffer reuse test has run.

## Increment 5698 — DeviceN alternate-space image interpolation

Added `TestDrawImageDataPartialDeviceNInterpolatesConvertedAlternatePixels`. The test stretches two source DeviceN pixels across four device pixels and verifies that interpolation blends their converted RGB alternate colors, while the stored image-operation snapshot retains the two un-interpolated converted source pixels and the interpolation metadata.

Validation command:

```sh
go test ./graphics -run '^TestDrawImageDataPartialDeviceNInterpolatesConvertedAlternatePixels$' -count=1 -timeout=60s
```

The latest supplied `debug.log` confirms Increment 5697's output-buffer reuse test passed (`graphics 0.049s`, exit 0). Increment 5698 validation is pending.

## Increment 5699 — Two-dimensional DeviceN interpolation

Added `TestDrawImageDataPartialDeviceNBilinearAlternateInterpolation`. A 2×2 DeviceN source with four distinct RGB alternate colors is scaled to 4×4. The test checks a two-dimensional interior bilinear blend, confirms the tint transform runs once per source pixel, and verifies that the operation snapshot retains all four converted source colors.

Validation command:

```sh
go test ./graphics -run '^TestDrawImageDataPartialDeviceNBilinearAlternateInterpolation$' -count=1 -timeout=60s
```

The latest supplied `debug.log` confirms the Increment 5697 output-buffer reuse test passed, but does not contain execution of the Increment 5698 interpolation test. Both Increment 5698 and Increment 5699 validation remain pending.


## Increment 5700 — Gray and CMYK DeviceN interpolation

Added `TestDrawImageDataPartialDeviceNGrayAndCMYKAlternateInterpolation`. The table-driven test scales two source pixels across four device pixels for Gray and CMYK alternate spaces. It checks the interpolated RGB surface pixels, verifies the tint transform runs once per source pixel, and confirms the recorded image operation stores converted RGB source pixels with interpolation enabled.

Validation command:

```sh
go test ./graphics -run '^TestDrawImageDataPartialDeviceNGrayAndCMYKAlternateInterpolation$' -count=1 -timeout=60s
```

Validation is pending local execution; no test-pass claim is made.


## Increment 5700 — validation follow-up

The first local run exposed an incorrect expected sample order in the Gray case: the source data begins with a zero tint (black), followed by a full tint (white). The implementation's output followed that source order and interpolated between those converted pixels. Corrected the Gray expectations to black → gray → gray → white. The CMYK expectations already matched the source order.

The corrected test is pending another local run.


## Increment 5701 — single-pixel interpolation edge clamping

Added `TestDrawImageDataPartialDeviceNInterpolatesSinglePixelWithEdgeClamping`. It enlarges a one-pixel RGB-alternate DeviceN image to a 4×4 surface with interpolation enabled. All output samples must remain equal to the converted source pixel, including coordinates beyond the source pixel center. The test also verifies the tint transform runs once and the image-operation snapshot retains the converted source pixel and interpolation metadata.

Validation command:

```sh
go test ./graphics -run '^TestDrawImageDataPartialDeviceNInterpolatesSinglePixelWithEdgeClamping$' -count=1 -timeout=60s
```

Validation is pending local execution.


## Increment 5702 — non-square DeviceN interpolation

Added `TestDrawImageDataPartialDeviceNNonSquareBilinearInterpolation`. The test scales a 2×1 DeviceN source into a 4×2 destination using different horizontal and vertical scale factors. It checks horizontal blend values on both destination rows, confirms the single source row is edge-clamped vertically, verifies one tint-transform call per source pixel, and checks the converted RGB operation snapshot and interpolation metadata.

Validation command:

```sh
go test ./graphics -run '^TestDrawImageDataPartialDeviceNNonSquareBilinearInterpolation$' -count=1 -timeout=60s
```

Validation is pending local execution.


## Increment 5702 — validation follow-up

The first local run exposed incorrect test expectations. The second source pixel in the test data is blue (the third DeviceN component is set), not green. In addition, with the horizontal scale of 0.25, the second destination pixel still samples the first source pixel's edge-clamped region; subsequent destination pixels blend toward blue. Corrected the expected destination colors and source snapshot accordingly. The implementation and transform-call expectation are unchanged.

The corrected test is pending local execution:

```sh
go test ./graphics -run '^TestDrawImageDataPartialDeviceNNonSquareBilinearInterpolation$' -count=1 -timeout=60s
```


## Increment 5702 — snapshot expectation follow-up

A subsequent local run found one remaining stale expectation in the image-operation source snapshot: the second source pixel is blue, not green. Corrected that assertion to match the actual three-channel source bytes. The destination pixel expectations from the previous correction remain unchanged.

Validation is pending:

```sh
go test ./graphics -run '^TestDrawImageDataPartialDeviceNNonSquareBilinearInterpolation$' -count=1 -timeout=60s
```


## Increment 5703 — clipping during DeviceN interpolation

Added `TestDrawImageDataPartialDeviceNInterpolationRespectsRectClip`. The test clips a four-pixel destination to its middle two pixels, draws a two-pixel RGB-alternate DeviceN image with interpolation enabled, and checks that only the clipped destination pixels are painted. It also verifies per-source-pixel tint conversion, RGB/interpolation metadata, retained clip paths, and that the recorded source snapshot remains un-clipped.

Validation command:

```sh
go test ./graphics -run '^TestDrawImageDataPartialDeviceNInterpolationRespectsRectClip$' -count=1 -timeout=60s
```

Validation is pending local execution.


### Increment 5703 validation correction

The first local run confirmed that clipping is respected, but exposed two incorrect expected interpolated colors. The actual destination samples are red/blue blends of 191/64 and 64/191 respectively; the earlier expectations incorrectly assumed different sample positions. Updated only the expected pixel values. Transform-call count, clipping bounds, source snapshot, and operation metadata assertions remain unchanged.

Validation is pending:

```sh
go test ./graphics -run '^TestDrawImageDataPartialDeviceNInterpolationRespectsRectClip$' -count=1 -timeout=60s
```


## Increment 5704 — DeviceN image clip snapshot lifetime

Added `TestDrawImageDataPartialDeviceNClipSnapshotSurvivesInitClip`. It records a clipped interpolated DeviceN image, calls `InitClip`, and records another image. The test verifies that the first operation retains its original clip path, the second operation records no clip, an earlier returned snapshot remains unchanged, and the later draw can paint outside the former clip.

Validation is pending local execution:

```sh
go test ./graphics -run '^TestDrawImageDataPartialDeviceNClipSnapshotSurvivesInitClip$' -count=1 -timeout=60s
```


## Increment 5705 — immutable DeviceN image operation snapshots

Added `TestDrawImageDataPartialDeviceNImageOperationSnapshotsAreDeepCopies`. After recording a clipped DeviceN image, the test mutates both the returned source pixel buffer and a point in the returned clip geometry. A fresh `ImageOperations` read must still return the original pixel and clip point, proving the accessor does not expose mutable internal snapshot storage.

Validation is pending local execution:

```sh
go test ./graphics -run '^TestDrawImageDataPartialDeviceNImageOperationSnapshotsAreDeepCopies$' -count=1 -timeout=60s
```


## Increment 5706 — reset DeviceN paint snapshots without resetting clipping

Added `TestDrawImageDataPartialDeviceNResetPaintOperationsPreservesClip`. The test records a clipped DeviceN image, resets paint-operation snapshots, and draws again. It verifies the snapshot list is cleared, the live clip remains active, the next image operation retains that clip, and the global operation sequence continues increasing across the reset.

Validation is pending local execution:

```sh
go test ./graphics -run '^TestDrawImageDataPartialDeviceNResetPaintOperationsPreservesClip$' -count=1 -timeout=60s
```
