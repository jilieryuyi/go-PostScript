# Increment 5808: reject overflowing SVG device geometry

## Evidence reviewed

The latest repository-root `debug.log` records:

```sh
go test ./render -run '^TestSVGPage(Transform|Viewport)' -count=1 -timeout=60s
```

The command passed on the pre-change revision: `render 0.221s`, shell exit code 0.

## Implementation

- `svgPageTransform` already checked that each bounding-box endpoint was finite, but did not check whether the derived width and height remained finite.
- Subtracting opposite-sign finite extreme coordinates can overflow to infinity. The transform helper now rejects non-finite derived device/page extents as `ErrInvalidOptions`.
- Added focused regression subtests for device width and height overflow in `render/svg_viewport_test.go`.

## Validation

The supplied successful log predates this increment's source and test changes. No local pass is claimed.

Run:

```sh
go test ./render -run '^TestSVGPage(Transform|Viewport)' -count=1 -timeout=60s
```
