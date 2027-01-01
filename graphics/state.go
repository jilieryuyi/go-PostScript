// Package graphics implements the device-independent path and graphics state
// primitives used by PostScript rendering backends.
package graphics

import (
	"errors"
	"image"
	"image/color"
	"math"
	"sort"
	"unicode"

	"github.com/jilieryuyi/go-PostScript/raster"
)

var ErrNoCurrentPoint = errors.New("graphics: no current point")
var ErrInvalidNumber = errors.New("graphics: coordinates and widths must be finite")
var ErrInvalidDeviceColorSpace = errors.New("graphics: unsupported device color space")
var ErrInvalidColorComponentCount = errors.New("graphics: incorrect color component count")
var ErrInvalidLineWidth = errors.New("graphics: line width must be positive")
var ErrInvalidLineCap = errors.New("graphics: line cap must be 0, 1, or 2")
var ErrInvalidLineJoin = errors.New("graphics: line join must be 0, 1, or 2")
var ErrInvalidMiterLimit = errors.New("graphics: miter limit must be finite and greater than zero")
var ErrInvalidDashPattern = errors.New("graphics: dash lengths must be finite, non-negative, and have a positive finite total")
var ErrNilSurface = errors.New("graphics: nil raster surface")
var ErrInvalidImageDimensions = errors.New("graphics: image dimensions must be positive and bounded")
var ErrInvalidImageData = errors.New("graphics: image data is shorter than the required samples")
var ErrUnsupportedImageBits = errors.New("graphics: image bits per component must be 1, 2, 4, 8, or 12")
var ErrInvalidImageMatrix = errors.New("graphics: image matrix must be finite and invertible")
var ErrInvalidImageDecode = errors.New("graphics: image Decode array must contain finite low/high pairs for every component")
var ErrGraphicsStateStackUnderflow = errors.New("graphics: graphics state stack underflow")
var ErrUnsupportedGlyphOutline = errors.New("graphics: glyph has no supported outline representation")
// Point is a location in device space after the current transform is applied.
type Point struct { X, Y float64 }

// Matrix is a PostScript affine transform [a b c d tx ty].
type Matrix struct { A, B, C, D, TX, TY float64 }

// Identity returns the identity transform.
func Identity() Matrix { return Matrix{A: 1, D: 1} }

// Transform applies the affine transform to a point.
func (m Matrix) Transform(p Point) Point {
	return Point{X: m.A*p.X + m.C*p.Y + m.TX, Y: m.B*p.X + m.D*p.Y + m.TY}
}

// Multiply returns m followed by n in PostScript concat order (m*n).
func (m Matrix) Multiply(n Matrix) Matrix {
	return Matrix{
		A: m.A*n.A + m.C*n.B, B: m.B*n.A + m.D*n.B,
		C: m.A*n.C + m.C*n.D, D: m.B*n.C + m.D*n.D,
		TX: m.A*n.TX + m.C*n.TY + m.TX, TY: m.B*n.TX + m.D*n.TY + m.TY,
	}
}

// Inverse returns the inverse affine transform when its coefficients are
// finite and its linear component is nonsingular. Normalizing the linear
// coefficients before forming the determinant avoids unnecessary overflow
// for large, finite transforms.
func (m Matrix) Inverse() (Matrix, bool) {
	if !finite(m.A, m.B, m.C, m.D, m.TX, m.TY) {
		return Matrix{}, false
	}
	scale := math.Max(math.Max(math.Abs(m.A), math.Abs(m.B)),
		math.Max(math.Abs(m.C), math.Abs(m.D)))
	if scale == 0 {
		return Matrix{}, false
	}
	a, b := m.A/scale, m.B/scale
	c, d := m.C/scale, m.D/scale
	determinant := a*d - b*c
	if determinant == 0 || !finite(determinant) {
		return Matrix{}, false
	}
	inverseScale := 1 / scale
	inverse := Matrix{
		A: (d / determinant) * inverseScale,
		B: (-b / determinant) * inverseScale,
		C: (-c / determinant) * inverseScale,
		D: (a / determinant) * inverseScale,
	}
	if !finite(inverse.A, inverse.B, inverse.C, inverse.D) {
		return Matrix{}, false
	}
	inverse.TX = -(inverse.A*m.TX + inverse.C*m.TY)
	inverse.TY = -(inverse.B*m.TX + inverse.D*m.TY)
	if !finite(inverse.TX, inverse.TY) {
		return Matrix{}, false
	}
	return inverse, true
}

// Subpath is an immutable snapshot of one path contour.
const (
	PathSegmentLine byte = 'L'
	PathSegmentCubic byte = 'C'
)

// PathSegment stores one native vector path command.
type PathSegment struct {
	Command byte
	Control1 Point
	Control2 Point
	End Point
}

// Subpath is an immutable snapshot of one path contour. Points contains the
// flattened device-space geometry used by raster painting; Segments preserves
// the original vector commands for lossless vector-backend serialization.
type Subpath struct {
	Points []Point
	Segments []PathSegment
	Closed bool
}

// ClipRule selects the winding rule used to construct a clipping region.
type ClipRule byte

const (
	ClipNonZero ClipRule = iota
	ClipEvenOdd
)

// ClipRegion is an immutable clipping path and its winding rule.
type ClipRegion struct {
	Path          []Subpath
	Rule          ClipRule
	bounds        clipBounds
	subpathBounds []clipBounds
}

// clipBounds is a conservative device-space extent for a clipping path.
// It only rejects points that cannot be inside the path; exact edge and
// winding decisions remain in pointInPath.
type clipBounds struct {
	minX, minY float64
	maxX, maxY float64
	valid      bool
}

func newClipRegion(path []Subpath, rule ClipRule) ClipRegion {
	bounds, subpathBounds := boundsForClipPath(path)
	return ClipRegion{
		Path: path, Rule: rule, bounds: bounds, subpathBounds: subpathBounds,
	}
}

func boundsForClipPath(path []Subpath) (clipBounds, []clipBounds) {
	var bounds clipBounds
	subpathBounds := make([]clipBounds, len(path))
	for i, subpath := range path {
		var subpathBound clipBounds
		for _, point := range subpath.Points {
			if !finite(point.X, point.Y) {
				// A malformed path must retain the original exact predicate
				// rather than being rejected by an incomplete bound.
				return clipBounds{}, nil
			}
			if !subpathBound.valid {
				subpathBound = clipBounds{
					minX: point.X, minY: point.Y,
					maxX: point.X, maxY: point.Y, valid: true,
				}
			} else {
				subpathBound.minX = math.Min(subpathBound.minX, point.X)
				subpathBound.minY = math.Min(subpathBound.minY, point.Y)
				subpathBound.maxX = math.Max(subpathBound.maxX, point.X)
				subpathBound.maxY = math.Max(subpathBound.maxY, point.Y)
			}
			if !bounds.valid {
				bounds = subpathBound
			} else {
				bounds.minX = math.Min(bounds.minX, point.X)
				bounds.minY = math.Min(bounds.minY, point.Y)
				bounds.maxX = math.Max(bounds.maxX, point.X)
				bounds.maxY = math.Max(bounds.maxY, point.Y)
			}
		}
		subpathBounds[i] = subpathBound
	}
	return bounds, subpathBounds
}

// TextOperation is an immutable text-show snapshot in device coordinates.
// Matrix maps the selected font's glyph space into device space.
type TextOperation struct {
    Sequence uint64
    Text string
    Encoding [256]string
    EncodingSet bool
    FontName string
    Origin Point
    Matrix Matrix
    Color color.RGBA
    ClipPaths []ClipRegion
}

// ImageColorSpace identifies the source color space before image samples are
// normalized to the renderer's RGBA surface.
type ImageColorSpace uint8

const (
	ImageColorSpaceUnknown ImageColorSpace = iota
	ImageColorSpaceGray
	ImageColorSpaceRGB
)

// ImageOperation is an immutable snapshot of a painted image in device space.
// Pixels contains decoded RGBA samples; ColorSpace retains the source image
// color space so document backends can preserve DeviceGray where possible.
// Matrix maps image pixel coordinates to device coordinates, and ClipPaths
// preserves the clipping active at paint time.
type ImageOperation struct {
	Sequence uint64
	Pixels *image.RGBA
	ColorSpace ImageColorSpace
	Interpolate bool
	Matrix Matrix
	ClipPaths []ClipRegion
}

// PaintOperation is an immutable vector snapshot of a completed path paint.
type PaintOperation struct {
	Sequence uint64
	Path []Subpath
	ClipPaths []ClipRegion
	Stroke bool
	Fill bool
	FillRule ClipRule
	StrokeColor color.RGBA
	FillColor color.RGBA
	LineWidth float64
	// VectorLineWidth retains the original user-space width for affine vector backends.
	VectorLineWidth float64
	LineCap int
	LineJoin int
	MiterLimit float64
	DashArray []float64
	DashPhase float64
	StrokeCTM Matrix
}

type DeviceColorSpace uint8
const (
	DeviceGrayColorSpace DeviceColorSpace = iota + 1
	DeviceRGBColorSpace
	DeviceCMYKColorSpace
)

// savedGraphicsState contains only the PostScript graphics-state parameters.
// The current path is deliberately excluded: gsave/grestore do not save it.
type savedGraphicsState struct {
	ctm Matrix
	strokeColor color.RGBA
	fillColor color.RGBA
	lineWidth float64
	lineCap int
	lineJoin int
	miterLimit float64
	dashArray []float64
	dashPhase float64
	clipPaths []ClipRegion
	font Font
	deviceColorSpace DeviceColorSpace
	separationColorSpace *SeparationColorSpace
	deviceNColorSpace *DeviceNColorSpace
	separationNoOutput bool
}

// State owns the current path, transform, paint colors, and target surface.
// It is not safe for concurrent mutation.
type State struct {
	surface *raster.Surface
	ctm Matrix
	path []Subpath
	current int
	strokeColor color.RGBA
	fillColor color.RGBA
	lineWidth float64
	lineCap int
	lineJoin int
	miterLimit float64
	dashArray []float64
	dashPhase float64
	stack []savedGraphicsState
	clipPaths []ClipRegion
	operations []PaintOperation
	textOperations []TextOperation
    imageOperations []ImageOperation
	nextOperationSequence uint64
	textPosition Point
	hasTextPosition bool
	font Font
	deviceColorSpace DeviceColorSpace
	separationColorSpace *SeparationColorSpace
	deviceNColorSpace *DeviceNColorSpace
	separationNoOutput bool
}

// NewState creates a graphics state bound to a raster surface.
func NewState(surface *raster.Surface) (*State, error) {
	if surface == nil || surface.RGBA() == nil { return nil, ErrNilSurface }
	return &State{surface: surface, ctm: Identity(), current: -1, strokeColor: color.RGBA{A:255}, fillColor: color.RGBA{A:255}, lineWidth: 1, miterLimit: 10, deviceColorSpace: DeviceGrayColorSpace}, nil
}

// Surface returns the target surface.
func (s *State) Surface() *raster.Surface { if s == nil { return nil }; return s.surface }

// CTM returns the current transformation matrix.
func (s *State) CTM() Matrix { if s == nil { return Identity() }; return s.ctm }

// SetCTM replaces the current transformation matrix.
func (s *State) SetCTM(m Matrix) error {
	if s == nil { return ErrNilSurface }
	if !finite(m.A,m.B,m.C,m.D,m.TX,m.TY) { return ErrInvalidNumber }
	s.ctm=m
	return nil
}

// ConcatCTM concatenates a transform to the current matrix.
func (s *State) ConcatCTM(m Matrix) error {
	if s == nil { return ErrNilSurface }
	if !finite(m.A,m.B,m.C,m.D,m.TX,m.TY) { return ErrInvalidNumber }
	combined := s.ctm.Multiply(m)
	if !finite(combined.A, combined.B, combined.C, combined.D, combined.TX, combined.TY) {
		return ErrInvalidNumber
	}
	s.ctm = combined
	return nil
}

// SetFont selects the current text font. The value is copied so later caller-side
// changes cannot affect the graphics state.
func (s *State) SetFont(font Font) error {
	if s == nil { return ErrNilSurface }
	validated, err := NewFont(font.Name, font.Matrix)
	if err != nil { return err }
	if font.EncodingSet {
		validated.Encoding = font.Encoding
		validated.EncodingSet = true
	}
	s.font = validated
	return nil
}

// CurrentFont returns the selected font and whether one has been selected.
func (s *State) CurrentFont() (Font, bool) {
	if s == nil || s.font.Name == "" { return Font{}, false }
	return s.font, true
}


func cloneSeparationColorSpace(source *SeparationColorSpace) *SeparationColorSpace {
	if source == nil {
		return nil
	}
	clone := *source
	clone.TintProgram = append([]SeparationTintInstruction(nil), source.TintProgram...)
	return &clone
}

func (s *State) SetDeviceColorSpace(space DeviceColorSpace) error {
	if s == nil { return ErrNilSurface }
	switch space {
	case DeviceGrayColorSpace, DeviceRGBColorSpace, DeviceCMYKColorSpace:
		s.deviceColorSpace = space
		s.separationColorSpace = nil
		s.deviceNColorSpace = nil
		s.separationNoOutput = false
		return nil
	default: return ErrInvalidDeviceColorSpace
	}
}
func (s *State) CurrentDeviceColorSpace() DeviceColorSpace {
	if s == nil { return 0 }
	if s.deviceColorSpace == 0 { return DeviceGrayColorSpace }
	return s.deviceColorSpace
}
func (s *State) SetColor(components []float64) error {
	if s == nil { return ErrNilSurface }
	if s.deviceNColorSpace != nil {
		if len(components) != len(s.deviceNColorSpace.Colorants) { return ErrInvalidColorComponentCount }
		return s.SetDeviceNColor(s.deviceNColorSpace.Colorants, components, s.deviceNColorSpace.Alternate, s.deviceNColorSpace.TintTransform)
	}
	if s.separationNoOutput {
		if len(components) != 1 { return ErrInvalidColorComponentCount }
		if !finite(components[0]) || components[0] < 0 || components[0] > 1 { return ErrInvalidNumber }
		return nil
	}
	if s.separationColorSpace != nil {
		if len(components) != 1 {
			return ErrInvalidColorComponentCount
		}
		descriptor := *s.separationColorSpace
		return s.SetSeparationColor(descriptor.Colorant, components[0], descriptor.Alternate, descriptor.TintTransform)
	}
	switch s.CurrentDeviceColorSpace() {
	case DeviceGrayColorSpace:
		if len(components)!=1 { return ErrInvalidColorComponentCount }; return s.SetGray(components[0])
	case DeviceRGBColorSpace:
		if len(components)!=3 { return ErrInvalidColorComponentCount }; return s.SetRGB(components[0],components[1],components[2])
	case DeviceCMYKColorSpace:
		if len(components)!=4 { return ErrInvalidColorComponentCount }; return s.SetCMYK(components[0],components[1],components[2],components[3])
	default: return ErrInvalidDeviceColorSpace
	}
}

// SetRGB sets an opaque RGB paint color for subsequent stroke and fill operations.
func (s *State) SetRGB(r,g,b float64) error {
	if s == nil { return ErrNilSurface }
	if !finite(r,g,b) || r<0 || r>1 || g<0 || g>1 || b<0 || b>1 { return ErrInvalidNumber }
	c:=color.RGBA{R:uint8(math.Round(r*255)),G:uint8(math.Round(g*255)),B:uint8(math.Round(b*255)),A:255}
	s.strokeColor=c
	s.fillColor=c
	return nil
}

// SetGray sets an opaque neutral gray for subsequent stroke and fill operations.
func (s *State) SetGray(gray float64) error {
	return s.SetRGB(gray, gray, gray)
}

// SetCMYK converts a PostScript CMYK color to device RGB and applies it to
// subsequent stroke and fill operations. The conversion follows the standard
// subtractive-to-additive formula C' = C*(1-K)+K for each colorant.
func (s *State) SetCMYK(cyan, magenta, yellow, black float64) error {
	if s == nil {
		return ErrNilSurface
	}
	if !finite(cyan, magenta, yellow, black) ||
		cyan < 0 || cyan > 1 || magenta < 0 || magenta > 1 ||
		yellow < 0 || yellow > 1 || black < 0 || black > 1 {
		return ErrInvalidNumber
	}
	convert := func(component float64) float64 {
		return 1 - (component*(1-black) + black)
	}
	return s.SetRGB(convert(cyan), convert(magenta), convert(yellow))
}

// SetHSBColor converts PostScript hue, saturation, and brightness components
// to RGB and applies the resulting opaque color to subsequent paint operations.
func (s *State) SetHSBColor(hue, saturation, brightness float64) error {
	if s == nil {
		return ErrNilSurface
	}
	if !finite(hue, saturation, brightness) ||
		hue < 0 || hue > 1 || saturation < 0 || saturation > 1 ||
		brightness < 0 || brightness > 1 {
		return ErrInvalidNumber
	}
	if saturation == 0 {
		return s.SetGray(brightness)
	}
	sectorPosition := math.Mod(hue, 1) * 6
	sector := int(math.Floor(sectorPosition))
	fraction := sectorPosition - float64(sector)
	p := brightness * (1 - saturation)
	q := brightness * (1 - saturation*fraction)
	t := brightness * (1 - saturation*(1-fraction))
	var red, green, blue float64
	switch sector {
	case 0:
		red, green, blue = brightness, t, p
	case 1:
		red, green, blue = q, brightness, p
	case 2:
		red, green, blue = p, brightness, t
	case 3:
		red, green, blue = p, q, brightness
	case 4:
		red, green, blue = t, p, brightness
	default:
		red, green, blue = brightness, p, q
	}
	return s.SetRGB(red, green, blue)
}

// CurrentHSBColor returns the current fill color as normalized hue,
// saturation, and brightness components. Achromatic colors have zero hue.
func (s *State) CurrentHSBColor() (hue, saturation, brightness float64) {
	if s == nil {
		return 0, 0, 0
	}
	red := float64(s.fillColor.R) / 255
	green := float64(s.fillColor.G) / 255
	blue := float64(s.fillColor.B) / 255
	maximum := math.Max(red, math.Max(green, blue))
	minimum := math.Min(red, math.Min(green, blue))
	delta := maximum - minimum
	brightness = maximum
	if maximum == 0 {
		return 0, 0, 0
	}
	saturation = delta / maximum
	if delta == 0 {
		return 0, saturation, brightness
	}
	switch maximum {
	case red:
		hue = (green - blue) / delta
		if green < blue {
			hue += 6
		}
	case green:
		hue = (blue-red)/delta + 2
	default:
		hue = (red-green)/delta + 4
	}
	hue /= 6
	return hue, saturation, brightness
}

// CurrentRGBColor returns the current fill color as normalized RGB components.
func (s *State) CurrentRGBColor() (red, green, blue float64) {
	if s == nil {
		return 0, 0, 0
	}
	return float64(s.fillColor.R) / 255, float64(s.fillColor.G) / 255, float64(s.fillColor.B) / 255
}

// CurrentGray returns the PostScript weighted gray equivalent of the current
// fill color using the standard 0.3/0.59/0.11 RGB coefficients.
func (s *State) CurrentGray() float64 {
	red, green, blue := s.CurrentRGBColor()
	return 0.3*red + 0.59*green + 0.11*blue
}

// CurrentCMYKColor returns the current fill color converted from RGB to CMYK.
// The conversion is normalized and uses a zero-chroma black representation.
func (s *State) CurrentCMYKColor() (cyan, magenta, yellow, black float64) {
	red, green, blue := s.CurrentRGBColor()
	maximum := math.Max(red, math.Max(green, blue))
	black = 1 - maximum
	if maximum == 0 {
		return 0, 0, 0, 1
	}
	cyan = (maximum - red) / maximum
	magenta = (maximum - green) / maximum
	yellow = (maximum - blue) / maximum
	return cyan, magenta, yellow, black
}

// SetStrokeRGB sets the stroke color independently.
func (s *State) SetStrokeRGB(r,g,b float64) error {
	if s==nil { return ErrNilSurface }; c,err:=rgb(r,g,b); if err!=nil{return err}; s.strokeColor=c; return nil
}

// FillColor returns the current fill color as an opaque RGBA value.
func (s *State) FillColor() color.RGBA {
	if s == nil {
		return color.RGBA{}
	}
	return s.fillColor
}

// SetFillRGB sets the fill color independently.
func (s *State) SetFillRGB(r,g,b float64) error {
	if s==nil { return ErrNilSurface }; c,err:=rgb(r,g,b); if err!=nil{return err}; s.fillColor=c; return nil
}

func rgb(r,g,b float64)(color.RGBA,error){if !finite(r,g,b)||r<0||r>1||g<0||g>1||b<0||b>1{return color.RGBA{},ErrInvalidNumber};return color.RGBA{R:uint8(math.Round(r*255)),G:uint8(math.Round(g*255)),B:uint8(math.Round(b*255)),A:255},nil}

// SetLineWidth sets the stroke width in device pixels.
// SetLineCap selects the PostScript cap style: 0 butt, 1 round, 2 square.
func (s *State) SetLineCap(cap int) error {
	if s == nil { return ErrNilSurface }
	if cap < 0 || cap > 2 { return ErrInvalidLineCap }
	s.lineCap = cap
	return nil
}

// LineCap returns the current PostScript line cap style.
func (s *State) LineCap() int {
	if s == nil { return 0 }
	return s.lineCap
}

func (s *State) SetLineWidth(width float64) error {
	if s==nil{return ErrNilSurface}; if math.IsNaN(width)||math.IsInf(width,0){return ErrInvalidNumber}; if width<0{return ErrInvalidLineWidth}; s.lineWidth=width; return nil
}


// SetLineJoin selects the PostScript join style: 0 miter, 1 round, 2 bevel.
func (s *State) SetLineJoin(join int) error {
	if s == nil { return ErrNilSurface }
	if join < 0 || join > 2 { return ErrInvalidLineJoin }
	s.lineJoin = join
	return nil
}

// LineJoin returns the current PostScript line join style.
func (s *State) LineJoin() int {
	if s == nil { return 0 }
	return s.lineJoin
}

// SetMiterLimit sets the maximum miter length as a multiple of the stroke half-width.
func (s *State) SetMiterLimit(limit float64) error {
	if s == nil { return ErrNilSurface }
	if !finite(limit) || limit <= 0 { return ErrInvalidMiterLimit }
	s.miterLimit = limit
	return nil
}

// MiterLimit returns the active miter limit. A nil state reports the PostScript default.
func (s *State) MiterLimit() float64 {
	if s == nil { return 10 }
	if s.miterLimit == 0 { return 10 }
	return s.miterLimit
}

// SetDash selects a PostScript dash pattern. An empty pattern selects a solid stroke.
// The phase is measured from the beginning of the repeated pattern.
func (s *State) SetDash(pattern []float64, phase float64) error {
	if s == nil { return ErrNilSurface }
	if !finite(phase) { return ErrInvalidNumber }
	var total float64
	for _, length := range pattern {
		if !finite(length) || length < 0 { return ErrInvalidDashPattern }
		total += length
		if !finite(total) { return ErrInvalidDashPattern }
	}
	if len(pattern) > 0 && total == 0 { return ErrInvalidDashPattern }
	s.dashArray = append([]float64(nil), pattern...)
	s.dashPhase = phase
	return nil
}

// Dash returns a detached copy of the active dash pattern and its phase.
func (s *State) Dash() ([]float64, float64) {
	if s == nil { return nil, 0 }
	return append([]float64(nil), s.dashArray...), s.dashPhase
}

// Save pushes the current graphics-state parameters. The current path is not
// part of the graphics state and is therefore neither copied nor cleared.
func (s *State) Save() error {
	if s == nil || s.surface == nil || s.surface.RGBA() == nil {
		return ErrNilSurface
	}
	s.stack = append(s.stack, savedGraphicsState{
		ctm: s.ctm,
		strokeColor: s.strokeColor,
		fillColor: s.fillColor,
		lineWidth: s.lineWidth,
		lineCap: s.lineCap,
		lineJoin: s.lineJoin,
		miterLimit: s.miterLimit,
		dashArray: append([]float64(nil), s.dashArray...),
		dashPhase: s.dashPhase,
		clipPaths: cloneClipPaths(s.clipPaths),
		font: s.font,
		deviceColorSpace: s.deviceColorSpace,
		separationColorSpace: cloneSeparationColorSpace(s.separationColorSpace),
		deviceNColorSpace: cloneDeviceNColorSpace(s.deviceNColorSpace),
		separationNoOutput: s.separationNoOutput,
	})
	return nil
}

// Restore reinstates the most recently saved graphics-state parameters.
// The current path remains exactly as it was before Restore.
func (s *State) Restore() error {
	if s == nil || s.surface == nil || s.surface.RGBA() == nil {
		return ErrNilSurface
	}
	if len(s.stack) == 0 {
		return ErrGraphicsStateStackUnderflow
	}
	last := len(s.stack) - 1
	saved := s.stack[last]
	s.stack[last] = savedGraphicsState{}
	s.stack = s.stack[:last]
	s.ctm = saved.ctm
	s.strokeColor = saved.strokeColor
	s.fillColor = saved.fillColor
	s.lineWidth = saved.lineWidth
	s.lineCap = saved.lineCap
	s.lineJoin = saved.lineJoin
	s.miterLimit = saved.miterLimit
	s.dashArray = append([]float64(nil), saved.dashArray...)
	s.dashPhase = saved.dashPhase
	s.clipPaths = cloneClipPaths(saved.clipPaths)
	s.font = saved.font
	s.deviceColorSpace = saved.deviceColorSpace
	s.separationColorSpace = cloneSeparationColorSpace(saved.separationColorSpace)
	s.deviceNColorSpace = cloneDeviceNColorSpace(saved.deviceNColorSpace)
	s.separationNoOutput = saved.separationNoOutput
	return nil
}

// GraphicsStateDepth reports the number of outstanding gsave snapshots.
func (s *State) GraphicsStateDepth() int {
	if s == nil {
		return 0
	}
	return len(s.stack)
}

// NewPath discards the current path.
func (s *State) NewPath() { if s!=nil { s.path=nil; s.current=-1 } }

// MoveTo starts a new subpath after applying the current transform.
func (s *State) MoveTo(x,y float64) error {
	if s==nil{return ErrNilSurface}; if !finite(x,y){return ErrInvalidNumber}
	p:=s.ctm.Transform(Point{x,y}); if !finite(p.X,p.Y){return ErrInvalidNumber}
	s.path=append(s.path,Subpath{Points:[]Point{p}}); s.current=len(s.path)-1
	s.textPosition = p
	s.hasTextPosition = true
	return nil
}

// RMoveTo starts a new subpath at a displacement from the current point.
// Only the CTM's linear component transforms the relative displacement.
func (s *State) RMoveTo(dx, dy float64) error {
	if s == nil {
		return ErrNilSurface
	}
	if !finite(dx, dy) {
		return ErrInvalidNumber
	}
	if s.current < 0 || s.current >= len(s.path) || len(s.path[s.current].Points) == 0 {
		return ErrNoCurrentPoint
	}

	last := s.path[s.current].Points[len(s.path[s.current].Points)-1]
	deltaX := s.ctm.A*dx + s.ctm.C*dy
	deltaY := s.ctm.B*dx + s.ctm.D*dy
	point := Point{X: last.X + deltaX, Y: last.Y + deltaY}
	if !finite(deltaX, deltaY, point.X, point.Y) {
		return ErrInvalidNumber
	}

	s.path = append(s.path, Subpath{Points: []Point{point}})
	s.current = len(s.path) - 1
	s.textPosition = point
	s.hasTextPosition = true
	return nil
}

// LineTo appends a segment to the current subpath.
func (s *State) LineTo(x,y float64) error {
	if s==nil{return ErrNilSurface}; if !finite(x,y){return ErrInvalidNumber}; if s.current<0||s.current>=len(s.path){return ErrNoCurrentPoint}
	p:=s.ctm.Transform(Point{x,y}); if !finite(p.X,p.Y){return ErrInvalidNumber}
	s.path[s.current].Points=append(s.path[s.current].Points,p); s.path[s.current].Segments=append(s.path[s.current].Segments,PathSegment{Command:PathSegmentLine,End:p}); return nil
}

// RLineTo appends a line using a displacement relative to the current point.
// The displacement is transformed by the CTM's linear component only; the
// translation component does not apply to relative coordinates.
func (s *State) RLineTo(dx, dy float64) error {
	if s == nil {
		return ErrNilSurface
	}
	if !finite(dx, dy) {
		return ErrInvalidNumber
	}
	if s.current < 0 || s.current >= len(s.path) || len(s.path[s.current].Points) == 0 {
		return ErrNoCurrentPoint
	}

	last := s.path[s.current].Points[len(s.path[s.current].Points)-1]
	deltaX := s.ctm.A*dx + s.ctm.C*dy
	deltaY := s.ctm.B*dx + s.ctm.D*dy
	end := Point{X: last.X + deltaX, Y: last.Y + deltaY}
	if !finite(deltaX, deltaY, end.X, end.Y) {
		return ErrInvalidNumber
	}

	s.path[s.current].Points = append(s.path[s.current].Points, end)
	s.path[s.current].Segments = append(s.path[s.current].Segments, PathSegment{Command: PathSegmentLine, End: end})
	return nil
}

// CurveTo preserves the native cubic command and also adaptively flattens it
// in device space for raster painting.
func (s *State) CurveTo(x1, y1, x2, y2, x3, y3 float64) error {
	if s == nil { return ErrNilSurface }
	if !finite(x1, y1, x2, y2, x3, y3) { return ErrInvalidNumber }
	if s.current < 0 || s.current >= len(s.path) || len(s.path[s.current].Points) == 0 { return ErrNoCurrentPoint }
	start := s.path[s.current].Points[len(s.path[s.current].Points)-1]
	control1 := s.ctm.Transform(Point{x1, y1})
	control2 := s.ctm.Transform(Point{x2, y2})
	end := s.ctm.Transform(Point{x3, y3})
	if !finite(control1.X, control1.Y, control2.X, control2.Y, end.X, end.Y) { return ErrInvalidNumber }
	var points []Point
	if err := flattenCubic(start, control1, control2, end, 0, &points); err != nil {
		return err
	}
	s.path[s.current].Points = append(s.path[s.current].Points, points...)
	s.path[s.current].Segments = append(s.path[s.current].Segments, PathSegment{Command: PathSegmentCubic, Control1: control1, Control2: control2, End: end})
	return nil
}

// RCurveTo appends a cubic Bézier curve whose control points and endpoint
// are displacements from the current point. The CTM translation is excluded.
func (s *State) RCurveTo(dx1, dy1, dx2, dy2, dx3, dy3 float64) error {
	if s == nil {
		return ErrNilSurface
	}
	if !finite(dx1, dy1, dx2, dy2, dx3, dy3) {
		return ErrInvalidNumber
	}
	if s.current < 0 || s.current >= len(s.path) || len(s.path[s.current].Points) == 0 {
		return ErrNoCurrentPoint
	}

	start := s.path[s.current].Points[len(s.path[s.current].Points)-1]
	transformDelta := func(dx, dy float64) Point {
		return Point{X: s.ctm.A*dx + s.ctm.C*dy, Y: s.ctm.B*dx + s.ctm.D*dy}
	}
	delta1 := transformDelta(dx1, dy1)
	delta2 := transformDelta(dx2, dy2)
	delta3 := transformDelta(dx3, dy3)
	control1 := Point{X: start.X + delta1.X, Y: start.Y + delta1.Y}
	control2 := Point{X: start.X + delta2.X, Y: start.Y + delta2.Y}
	end := Point{X: start.X + delta3.X, Y: start.Y + delta3.Y}
	if !finite(delta1.X, delta1.Y, delta2.X, delta2.Y, delta3.X, delta3.Y,
		control1.X, control1.Y, control2.X, control2.Y, end.X, end.Y) {
		return ErrInvalidNumber
	}

	var points []Point
	if err := flattenCubic(start, control1, control2, end, 0, &points); err != nil {
		return err
	}
	s.path[s.current].Points = append(s.path[s.current].Points, points...)
	s.path[s.current].Segments = append(s.path[s.current].Segments, PathSegment{
		Command: PathSegmentCubic, Control1: control1, Control2: control2, End: end,
	})
	return nil
}



// flattenCubic adaptively subdivides a cubic Bézier until its control points
// are within a quarter device pixel of the endpoint chord. The depth bound
// limits pathological curves to at most 4096 emitted segments.
func flattenCubic(p0, p1, p2, p3 Point, depth int, output *[]Point) error {
	const tolerance = 0.25
	const maxDepth = 12
	if !finite(p0.X, p0.Y, p1.X, p1.Y, p2.X, p2.Y, p3.X, p3.Y) {
		return ErrInvalidNumber
	}
	dx, dy := p3.X-p0.X, p3.Y-p0.Y
	length := math.Hypot(dx, dy)
	if !finite(dx, dy, length) {
		return ErrInvalidNumber
	}
	distance := func(point Point) float64 {
		if length == 0 {
			return math.Hypot(point.X-p0.X, point.Y-p0.Y)
		}
		return math.Abs(dy*(point.X-p0.X)-dx*(point.Y-p0.Y)) / length
	}
	distance1, distance2 := distance(p1), distance(p2)
	if !finite(distance1, distance2) {
		return ErrInvalidNumber
	}
	if depth >= maxDepth || (distance1 <= tolerance && distance2 <= tolerance) {
		*output = append(*output, p3)
		return nil
	}
	mid := func(a, b Point) Point {
		return Point{X: a.X*0.5 + b.X*0.5, Y: a.Y*0.5 + b.Y*0.5}
	}
	p01, p12, p23 := mid(p0, p1), mid(p1, p2), mid(p2, p3)
	p012, p123 := mid(p01, p12), mid(p12, p23)
	p0123 := mid(p012, p123)
	if !finite(p01.X, p01.Y, p12.X, p12.Y, p23.X, p23.Y, p012.X, p012.Y, p123.X, p123.Y, p0123.X, p0123.Y) {
		return ErrInvalidNumber
	}
	if err := flattenCubic(p0, p01, p012, p0123, depth+1, output); err != nil {
		return err
	}
	return flattenCubic(p0123, p123, p23, p3, depth+1, output)
}

// ClosePath closes the current subpath.
func (s *State) ClosePath() error {
	if s==nil{return ErrNilSurface}; if s.current<0||s.current>=len(s.path){return ErrNoCurrentPoint}
	p:=&s.path[s.current]; if len(p.Points)>1 { p.Closed=true }; return nil
}


// DrawImage paints a grayscale PostScript image from a string data source.
// imageMatrix maps user-space coordinates to image sample space; samples are
// packed MSB-first and each row is padded to a byte boundary.
func (s *State) DrawImage(width, height, bitsPerComponent int, imageMatrix Matrix, data []byte) error {
	return s.drawImageChannels(width, height, bitsPerComponent, imageMatrix, data, 1, nil, false, nil)
}

// DrawImageWithDecode paints a grayscale image after applying its PostScript
// Decode pair to each normalized sample.
func (s *State) DrawImageWithDecode(width, height, bitsPerComponent int, imageMatrix Matrix, data []byte, decode []float64) error {
	return s.DrawImageWithDecodeAndInterpolation(width, height, bitsPerComponent, imageMatrix, data, decode, false)
}

// DrawImageWithDecodeAndInterpolation paints a grayscale image and preserves
// the PostScript ImageType 1 Interpolate rendering hint in the paint snapshot.
func (s *State) DrawImageWithDecodeAndInterpolation(width, height, bitsPerComponent int, imageMatrix Matrix, data []byte, decode []float64, interpolate bool) error {
	return s.drawImageChannels(width, height, bitsPerComponent, imageMatrix, data, 1, decode, interpolate, nil)
}

// DrawImageMask paints the current fill color through a one-bit image mask.
// When polarity is true, set bits paint and clear bits remain transparent; when
// false, the interpretation is inverted. Rows are byte-aligned and samples are
// read most-significant-bit first, as required by PostScript image data.
func (s *State) DrawImageMask(width, height int, polarity bool, imageMatrix Matrix, data []byte) error {
	if s == nil {
		return ErrNilSurface
	}
	return s.DrawImageMaskWithColor(width, height, polarity, imageMatrix, data, s.fillColor)
}

// DrawImageMaskWithColor paints a one-bit mask using an explicit paint color.
// The explicit color lets deferred image-source procedures retain the color
// that was active when imagemask was invoked.
func (s *State) DrawImageMaskWithColor(width, height int, polarity bool, imageMatrix Matrix, data []byte, paint color.RGBA) error {
	return s.drawImageMaskWithColorPartial(width, height, polarity, imageMatrix, data, paint, false)
}

// DrawImageMaskWithColorPartial paints complete rows from a prematurely
// terminated procedure-backed image-mask data source.
func (s *State) DrawImageMaskWithColorPartial(width, height int, polarity bool, imageMatrix Matrix, data []byte, paint color.RGBA) error {
	return s.drawImageMaskWithColorPartial(width, height, polarity, imageMatrix, data, paint, true)
}

func (s *State) drawImageMaskWithColorPartial(width, height int, polarity bool, imageMatrix Matrix, data []byte, paint color.RGBA, allowPartial bool) error {
	if s == nil || s.surface == nil || s.surface.RGBA() == nil {
		return ErrNilSurface
	}
	if width <= 0 || height <= 0 || int64(width) > raster.DefaultMaxPixels/int64(height) {
		return ErrInvalidImageDimensions
	}
	rowBytes := (int64(width) + 7) / 8
	if int64(height) > int64(^uint64(0)>>1)/rowBytes {
		return ErrInvalidImageData
	}
	requiredBytes := rowBytes * int64(height)
	if (!allowPartial && requiredBytes != int64(len(data))) || (allowPartial && int64(len(data)) > requiredBytes) {
		return ErrInvalidImageData
	}
	rowsToPaint := height
	if allowPartial {
		rowsToPaint = int(int64(len(data)) / rowBytes)
		if rowsToPaint > height { rowsToPaint = height }
		data = data[:int64(rowsToPaint)*rowBytes]
		// Preserve a transparent image operation when no complete mask row arrived.
	}
	if !finite(imageMatrix.A, imageMatrix.B, imageMatrix.C, imageMatrix.D, imageMatrix.TX, imageMatrix.TY) {
		return ErrInvalidImageMatrix
	}
	inverseCTM, ok := inverseAffine(s.ctm)
	if !ok { return ErrInvalidImageMatrix }
	deviceToImage := imageMatrix.Multiply(inverseCTM)
	imageToDevice, ok := inverseAffine(deviceToImage)
	if !ok { return ErrInvalidImageMatrix }
	if s.separationNoOutput { return nil }

	pixels := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < rowsToPaint; y++ {
		for x := 0; x < width; x++ {
			set := data[int64(y)*rowBytes+int64(x)/8]&byte(1<<uint(7-x%8)) != 0
			if set == polarity { pixels.SetRGBA(x, y, paint) }
		}
	}
	corners := [4]Point{
		imageToDevice.Transform(Point{}),
		imageToDevice.Transform(Point{X: float64(width)}),
		imageToDevice.Transform(Point{Y: float64(height)}),
		imageToDevice.Transform(Point{X: float64(width), Y: float64(height)}),
	}
	minX, maxX, minY, maxY := corners[0].X, corners[0].X, corners[0].Y, corners[0].Y
	for _, point := range corners {
		if !finite(point.X, point.Y) { return ErrInvalidImageMatrix }
		minX, maxX = math.Min(minX, point.X), math.Max(maxX, point.X)
		minY, maxY = math.Min(minY, point.Y), math.Max(maxY, point.Y)
	}
	bounds := s.surface.RGBA().Bounds()
	left, right := math.Max(float64(bounds.Min.X), math.Floor(minX)), math.Min(float64(bounds.Max.X-1), math.Ceil(maxX)-1)
	top, bottom := math.Max(float64(bounds.Min.Y), math.Floor(minY)), math.Min(float64(bounds.Max.Y-1), math.Ceil(maxY)-1)
	s.imageOperations = append(s.imageOperations, ImageOperation{
		Sequence: s.nextOperationSequence, Pixels: pixels, ColorSpace: ImageColorSpaceRGB, Matrix: imageToDevice,
		ClipPaths: cloneClipPaths(s.clipPaths),
	})
	s.nextOperationSequence++
	if left > right || top > bottom { return nil }
	for y := int(top); y <= int(bottom); y++ {
		for x := int(left); x <= int(right); x++ {
			devicePoint := Point{X: float64(x)+0.5, Y: float64(y)+0.5}
			point := deviceToImage.Transform(devicePoint)
			if !finite(point.X, point.Y) || point.X < 0 || point.X >= float64(width) || point.Y < 0 || point.Y >= float64(height) ||
				!s.clipContains(devicePoint.X, devicePoint.Y) { continue }
			sample := pixels.RGBAAt(int(math.Floor(point.X)), int(math.Floor(point.Y)))
			if sample.A != 0 { s.surface.RGBA().SetRGBA(x, y, sample) }
		}
	}
	return nil
}

// DrawColorImage paints an interleaved RGB image using 8-bit samples.
func (s *State) DrawColorImage(width, height int, imageMatrix Matrix, data []byte) error {
	return s.DrawColorImageBits(width, height, 8, imageMatrix, data)
}

// DrawColorImageBits paints an interleaved RGB image using packed 1-, 2-, 4-,
// 8-, or 12-bit samples. Each scanline is independently byte-aligned.
func (s *State) DrawColorImageBits(width, height, bitsPerComponent int, imageMatrix Matrix, data []byte) error {
	return s.drawImageChannels(width, height, bitsPerComponent, imageMatrix, data, 3, nil, false, nil)
}

// DrawColorImageBitsWithDecode paints interleaved RGB samples after applying
// the corresponding PostScript Decode pair to each color component.
func (s *State) DrawColorImageBitsWithDecode(width, height, bitsPerComponent int, imageMatrix Matrix, data []byte, decode []float64) error {
	return s.DrawColorImageBitsWithDecodeAndInterpolation(width, height, bitsPerComponent, imageMatrix, data, decode, false)
}

// DrawColorImageBitsWithDecodeAndInterpolation paints interleaved RGB samples
// and preserves the PostScript ImageType 1 Interpolate rendering hint.
func (s *State) DrawColorImageBitsWithDecodeAndInterpolation(width, height, bitsPerComponent int, imageMatrix Matrix, data []byte, decode []float64, interpolate bool) error {
	return s.drawImageChannels(width, height, bitsPerComponent, imageMatrix, data, 3, decode, interpolate, nil)
}

// DrawDeviceNImageBitsWithDecodeAndInterpolation paints packed samples using a DeviceN descriptor.
// DrawCMYKImageBitsWithDecodeAndInterpolation paints interleaved DeviceCMYK
// image samples after applying one Decode pair to each component. Pixels are
// converted to RGB for the shared raster and document image backends.
func (s *State) DrawCMYKImageBitsWithDecodeAndInterpolation(width, height, bitsPerComponent int, imageMatrix Matrix, data []byte, decode []float64, interpolate bool) error {
	return s.drawImageChannels(width, height, bitsPerComponent, imageMatrix, data, 4, decode, interpolate, nil)
}

func (s *State) DrawDeviceNImageBitsWithDecodeAndInterpolation(width, height, bitsPerComponent int, imageMatrix Matrix, data []byte, decode []float64, interpolate bool, descriptor DeviceNColorSpace) error {
	captured := cloneDeviceNColorSpace(&descriptor)
	if err := validateDeviceNColorSpaceDescriptor(*captured); err != nil {
		return err
	}
	// TintTransform is caller code and may close over and mutate the source
	// buffers. Snapshot them before the first callback, just as the partial
	// ImageType 1 entry point does.
	data = append([]byte(nil), data...)
	decode = append([]float64(nil), decode...)
	return s.drawImageChannels(width, height, bitsPerComponent, imageMatrix, data, len(captured.Colorants), decode, interpolate, captured)
}

// readPackedImageSample reads one high-bit-first sample from the continuous
// image bit stream. The caller supplies a row-relative bit offset so each
// scanline begins on its required byte boundary, including 12-bit samples.
func readPackedImageSample(data []byte, bitOffset int64, bitsPerComponent int) (uint16, bool) {
	if bitOffset < 0 || bitsPerComponent < 1 || bitsPerComponent > 12 {
		return 0, false
	}
	end := bitOffset + int64(bitsPerComponent)
	if end < bitOffset || (end+7)/8 > int64(len(data)) {
		return 0, false
	}
	var sample uint16
	for index := 0; index < bitsPerComponent; index++ {
		position := bitOffset + int64(index)
		byteIndex := position / 8
		bitIndex := uint(7 - position%8)
		sample = sample<<1 | uint16((data[byteIndex]>>bitIndex)&1)
	}
	return sample, true
}

// interpolateImageDecode evaluates a normalized sample as a convex
// combination of finite Decode endpoints. Besides avoiding overflow when
// opposite-sign endpoints have an unrepresentable difference, this preserves
// exact endpoint values and reduces cancellation near either endpoint. The
// caller clips the result to the image component range.
func interpolateImageDecode(low, high, sample float64) float64 {
	return low*(1-sample) + high*sample
}

func (s *State) drawImageChannels(width, height, bitsPerComponent int, imageMatrix Matrix, data []byte, channels int, decode []float64, interpolate bool, deviceN *DeviceNColorSpace) error {
	return s.drawImageChannelsWithPartialData(width, height, bitsPerComponent, imageMatrix, data, channels, decode, interpolate, deviceN, false)
}

// DrawImageDataPartialWithDecodeAndInterpolation paints only complete rows
// supplied before a procedure-backed image source reaches end-of-data.
func (s *State) DrawImageDataPartialWithDecodeAndInterpolation(width, height, bitsPerComponent int, imageMatrix Matrix, data []byte, channels int, decode []float64, interpolate bool, deviceN *DeviceNColorSpace) error {
	if deviceN != nil {
		if channels != len(deviceN.Colorants) {
			return ErrInvalidImageData
		}
	} else if channels != 1 && channels != 3 && channels != 4 {
		return ErrInvalidImageData
	}
	if deviceN != nil {
		deviceN = cloneDeviceNColorSpace(deviceN)
		if err := validateDeviceNColorSpaceDescriptor(*deviceN); err != nil {
			return err
		}
		// TintTransform is caller code and may close over and mutate any of the
		// input slices. Snapshot them only after descriptor validation and before
		// the first callback invocation.
		data = append([]byte(nil), data...)
		decode = append([]float64(nil), decode...)
	}
	return s.drawImageChannelsWithPartialData(width, height, bitsPerComponent, imageMatrix, data, channels, decode, interpolate, deviceN, true)
}

func (s *State) drawImageChannelsWithPartialData(width, height, bitsPerComponent int, imageMatrix Matrix, data []byte, channels int, decode []float64, interpolate bool, deviceN *DeviceNColorSpace, allowPartial bool) error {
	if s == nil || s.surface == nil || s.surface.RGBA() == nil {
		return ErrNilSurface
	}
	if width <= 0 || height <= 0 || int64(width) > raster.DefaultMaxPixels/int64(height) {
		return ErrInvalidImageDimensions
	}
	if bitsPerComponent != 1 && bitsPerComponent != 2 && bitsPerComponent != 4 && bitsPerComponent != 8 && bitsPerComponent != 12 {
		return ErrUnsupportedImageBits
	}
	if decode != nil {
		if len(decode) != channels*2 {
			return ErrInvalidImageDecode
		}
		for _, value := range decode {
			if math.IsNaN(value) || math.IsInf(value, 0) {
				return ErrInvalidImageDecode
			}
		}
	}
	rowBits := int64(width) * int64(bitsPerComponent) * int64(channels)
	if rowBits > int64(^uint64(0)>>1)-7 {
		return ErrInvalidImageDimensions
	}
	rowBytes := (rowBits + 7) / 8
	if int64(height) > int64(^uint64(0)>>1)/rowBytes {
		return ErrInvalidImageDimensions
	}
	requiredBytes := rowBytes * int64(height)
	if (!allowPartial && requiredBytes != int64(len(data))) || (allowPartial && int64(len(data)) > requiredBytes) {
		return ErrInvalidImageData
	}
	rowsToDecode := height
	if allowPartial {
		rowsToDecode = int(int64(len(data)) / rowBytes)
		if rowsToDecode > height { rowsToDecode = height }
		data = data[:int64(rowsToDecode)*rowBytes]
		// Keep an all-transparent image operation when the source ends before
		// its first complete row. The zero-value pixels snapshot is intentional.
	}
	if !finite(imageMatrix.A, imageMatrix.B, imageMatrix.C, imageMatrix.D, imageMatrix.TX, imageMatrix.TY) {
		return ErrInvalidImageMatrix
	}
	inverseCTM, ok := inverseAffine(s.ctm)
	if !ok {
		return ErrInvalidImageMatrix
	}
	deviceToImage := imageMatrix.Multiply(inverseCTM)
	imageToDevice, ok := inverseAffine(deviceToImage)
	if !ok {
		return ErrInvalidImageMatrix
	}
	// A procedure-backed ImageType 1 source may change the current color
	// space while it is being consumed. The image's DeviceN descriptor was
	// captured when the image operator was invoked, so determine suppression
	// from that descriptor rather than the mutable graphics-state flag.
	if deviceN == nil {
		if s.separationNoOutput {
			return nil
		}
	} else {
		allNone := true
		for _, colorant := range deviceN.Colorants {
			if colorant != "None" {
				allNone = false
				break
			}
		}
		if allNone {
			return nil
		}
	}

	// TintTransform is caller code and may mutate the graphics state. An
	// in-flight image must retain the clipping region selected when its image
	// operator began, just as it retains its matrix and DeviceN descriptor.
	imageClipPaths := cloneClipPaths(s.clipPaths)
	pixels := image.NewRGBA(image.Rect(0, 0, width, height))
	maxSample := (1 << uint(bitsPerComponent)) - 1
	for y := 0; y < rowsToDecode; y++ {
		for x := 0; x < width; x++ {
			bitOffset := int64(x) * int64(bitsPerComponent) * int64(channels)
			rowBitOffset := int64(y) * rowBytes * 8
			sampleAt := func(channel int) (uint8, error) {
				sampleValue, ok := readPackedImageSample(data, rowBitOffset+bitOffset+int64(channel*bitsPerComponent), bitsPerComponent)
				if !ok { return 0, ErrInvalidImageData }
				sample := int(sampleValue)
				if decode == nil {
					return uint8((sample*255 + maxSample/2) / maxSample), nil
				}
				low, high := decode[channel*2], decode[channel*2+1]
				decoded := interpolateImageDecode(low, high, float64(sample)/float64(maxSample))
				decoded = math.Max(0, math.Min(1, decoded))
				// A mathematically exact half-step can land one ULP below the tie
				// after evaluating fractional Decode endpoints in binary floating
				// point. Advance one representable value before half-away rounding
				// so equivalent Decode mappings quantize consistently.
				return uint8(math.Round(math.Nextafter(decoded*255, math.Inf(1)))), nil
			}
			if deviceN != nil {
				tints := make([]float64, channels)
				for channel := range tints {
					sampleValue, ok := readPackedImageSample(data, rowBitOffset+bitOffset+int64(channel*bitsPerComponent), bitsPerComponent)
					if !ok { return ErrInvalidImageData }
					sample := float64(sampleValue) / float64(maxSample)
					if decode != nil { sample = interpolateImageDecode(decode[channel*2], decode[channel*2+1], sample) }
					if !finite(sample) { return ErrInvalidDeviceNTintValues }
					// Decode maps packed samples into the tint domain. As with the
					// device gray/RGB/CMYK paths, values outside the component
					// range are clipped before the color transform is evaluated.
					tints[channel] = math.Max(0, math.Min(1, sample))
				}
				converted := State{}
				// Correct exact half-steps in the final DeviceN output channel space.
				// RGB and CMYK alternate quantizers apply their image-local
				// adjustments after conversion to additive RGB.
				if err := converted.setDeviceNColor(deviceN.Colorants, tints, deviceN.Alternate, deviceN.TintTransform, true); err != nil { return err }
				pixels.SetRGBA(x, y, converted.FillColor())
			} else if channels == 1 {
				value, err := sampleAt(0)
				if err != nil { return err }
				pixels.SetRGBA(x, y, color.RGBA{R: value, G: value, B: value, A: 255})
			} else if channels == 3 {
				red, err := sampleAt(0); if err != nil { return err }
				green, err := sampleAt(1); if err != nil { return err }
				blue, err := sampleAt(2); if err != nil { return err }
				pixels.SetRGBA(x, y, color.RGBA{R: red, G: green, B: blue, A: 255})
			} else if channels == 4 {
				cyan, err := sampleAt(0); if err != nil { return err }
				magenta, err := sampleAt(1); if err != nil { return err }
				yellow, err := sampleAt(2); if err != nil { return err }
				black, err := sampleAt(3); if err != nil { return err }
				convert := func(component uint8) uint8 {
					return uint8(math.Round(float64(255-component) * float64(255-black) / 255))
				}
				pixels.SetRGBA(x, y, color.RGBA{R: convert(cyan), G: convert(magenta), B: convert(yellow), A: 255})
			}
		}
	}

	corners := [4]Point{
		imageToDevice.Transform(Point{}),
		imageToDevice.Transform(Point{X: float64(width)}),
		imageToDevice.Transform(Point{Y: float64(height)}),
		imageToDevice.Transform(Point{X: float64(width), Y: float64(height)}),
	}
	minX, maxX, minY, maxY := corners[0].X, corners[0].X, corners[0].Y, corners[0].Y
	for _, point := range corners {
		if !finite(point.X, point.Y) {
			return ErrInvalidImageMatrix
		}
		minX, maxX = math.Min(minX, point.X), math.Max(maxX, point.X)
		minY, maxY = math.Min(minY, point.Y), math.Max(maxY, point.Y)
	}
	bounds := s.surface.RGBA().Bounds()
	left, right := math.Max(float64(bounds.Min.X), math.Floor(minX)), math.Min(float64(bounds.Max.X-1), math.Ceil(maxX)-1)
	top, bottom := math.Max(float64(bounds.Min.Y), math.Floor(minY)), math.Min(float64(bounds.Max.Y-1), math.Ceil(maxY)-1)

	colorSpace := ImageColorSpaceGray
	if channels == 3 || channels == 4 || deviceN != nil {
		// DeviceN samples have already passed through their alternate space
		// and are stored as converted RGB pixels in the image snapshot.
		colorSpace = ImageColorSpaceRGB
	}
	// Keep document backends from interpolating transparent allocation
	// padding into the last complete row of a procedure-backed partial image.
	// The original image-to-device matrix remains unchanged, so the cropped
	// source covers only the image rows that were actually supplied.
	operationPixels := pixels
	if allowPartial && rowsToDecode > 0 && rowsToDecode < height {
		operationPixels = image.NewRGBA(image.Rect(0, 0, width, rowsToDecode))
		for row := 0; row < rowsToDecode; row++ {
			sourceStart := row * pixels.Stride
			destinationStart := row * operationPixels.Stride
			copy(operationPixels.Pix[destinationStart:destinationStart+width*4],
				pixels.Pix[sourceStart:sourceStart+width*4])
		}
	}
	operation := ImageOperation{
		Sequence: s.nextOperationSequence,
		Pixels: operationPixels,
		ColorSpace: colorSpace,
		Interpolate: interpolate,
		Matrix: imageToDevice,
		ClipPaths: imageClipPaths,
	}
	s.imageOperations = append(s.imageOperations, operation)
	s.nextOperationSequence++

	if left > right || top > bottom {
		return nil
	}
	for y := int(top); y <= int(bottom); y++ {
		for x := int(left); x <= int(right); x++ {
			point := deviceToImage.Transform(Point{X: float64(x) + 0.5, Y: float64(y) + 0.5})
			if !finite(point.X, point.Y) || point.X < 0 || point.X >= float64(width) || point.Y < 0 || point.Y >= float64(height) {
				continue
			}
			// Partial ImageType 1 data paints only complete scanlines. The
			// transparent pixels allocated for the missing tail are snapshot
			// padding, not image samples that may erase existing destination pixels.
			if allowPartial && point.Y >= float64(rowsToDecode) {
				continue
			}
			if !clipContainsPaths(imageClipPaths, float64(x)+0.5, float64(y)+0.5) {
				continue
			}
			if interpolate {
				sampleY := point.Y
				if allowPartial && sampleY > float64(rowsToDecode)-0.5 {
					// Do not blend the last complete row with transparent
					// storage reserved for rows the procedure never supplied.
					sampleY = float64(rowsToDecode) - 0.5
				}
				s.surface.RGBA().SetRGBA(x, y, interpolateImageSample(pixels, point.X, sampleY))
			} else {
				sx, sy := int(math.Floor(point.X)), int(math.Floor(point.Y))
				s.surface.RGBA().SetRGBA(x, y, pixels.RGBAAt(sx, sy))
			}
		}
	}
	return nil
}

 // interpolateImageSample performs bilinear interpolation at image-space
// coordinates whose integer boundaries describe the image extent. Samples are
// located at pixel centers, and edge coordinates clamp to the nearest sample.
func interpolateImageSample(pixels *image.RGBA, x, y float64) color.RGBA {
	bounds := pixels.Bounds()
	fx, fy := x-0.5, y-0.5
	x0, y0 := int(math.Floor(fx)), int(math.Floor(fy))
	tx, ty := fx-float64(x0), fy-float64(y0)
	x1, y1 := x0+1, y0+1
	clamp := func(value, low, high int) int {
		if value < low { return low }
		if value > high { return high }
		return value
	}
	x0, x1 = clamp(x0, 0, bounds.Dx()-1), clamp(x1, 0, bounds.Dx()-1)
	y0, y1 = clamp(y0, 0, bounds.Dy()-1), clamp(y1, 0, bounds.Dy()-1)
	p00, p10 := pixels.RGBAAt(bounds.Min.X+x0, bounds.Min.Y+y0), pixels.RGBAAt(bounds.Min.X+x1, bounds.Min.Y+y0)
	p01, p11 := pixels.RGBAAt(bounds.Min.X+x0, bounds.Min.Y+y1), pixels.RGBAAt(bounds.Min.X+x1, bounds.Min.Y+y1)
	blend := func(a, b, cc, d uint8) uint8 {
		top := float64(a)*(1-tx) + float64(b)*tx
		bottom := float64(cc)*(1-tx) + float64(d)*tx
		return uint8(math.Round(top*(1-ty) + bottom*ty))
	}
	return color.RGBA{
		R: blend(p00.R,p10.R,p01.R,p11.R), G: blend(p00.G,p10.G,p01.G,p11.G),
		B: blend(p00.B,p10.B,p01.B,p11.B), A: blend(p00.A,p10.A,p01.A,p11.A),
	}
}

func inverseAffine(m Matrix)(Matrix,bool){
  det:=m.A*m.D-m.B*m.C;if !finite(det)||det==0{return Matrix{},false}
  inv:=Matrix{A:m.D/det,B:-m.B/det,C:-m.C/det,D:m.A/det,TX:(m.C*m.TY-m.D*m.TX)/det,TY:(m.B*m.TX-m.A*m.TY)/det}
  return inv,finite(inv.A,inv.B,inv.C,inv.D,inv.TX,inv.TY)
 }
 // HasImages reports whether this state has painted raster image content.
func (s *State) HasImages() bool { return s != nil && len(s.imageOperations) > 0 }

// ImageOperations returns detached snapshots in original PostScript paint order.
func (s *State) ImageOperations() []ImageOperation {
	if s == nil {
		return nil
	}
	operations := make([]ImageOperation, len(s.imageOperations))
	for index, operation := range s.imageOperations {
		var pixels *image.RGBA
		if operation.Pixels != nil {
			pixels = &image.RGBA{
				Pix: append([]byte(nil), operation.Pixels.Pix...),
				Stride: operation.Pixels.Stride,
				Rect: operation.Pixels.Rect,
			}
		}
		operations[index] = ImageOperation{
			Sequence: operation.Sequence,
			Pixels: pixels,
			ColorSpace: operation.ColorSpace,
			Interpolate: operation.Interpolate,
			Matrix: operation.Matrix,
			ClipPaths: cloneClipPaths(operation.ClipPaths),
		}
	}
	return operations
}

// ResetPaintOperations discards completed paint snapshots after a page has
// been delivered. It preserves the graphics state and global operation
// sequence so subsequent pages can be captured independently.
func (s *State) ResetPaintOperations() {
	if s == nil {
		return
	}
	s.operations = nil
	s.textOperations = nil
	s.imageOperations = nil
}

// CharPath appends the compact raster glyph shapes to the current vector path
// and advances the text position as show would. The built-in font repertoire
// is a 5x7 bitmap approximation, not native Type 1 outlines, so each lit cell
// is represented by a transformed rectangle. The stroke flag is accepted for
// PostScript compatibility; this compact-font backend has no Type 3 procedures.
type glyphGridPoint struct { x, y int }
type glyphGridEdge struct { from, to glyphGridPoint }

func glyphMaskBoundaryLoops(mask [7]byte, rowStart, rowEnd int) [][]glyphGridPoint {
	ink := func(row, column int) bool {
		return row >= rowStart && row < rowEnd && row >= 0 && row < 7 &&
			column >= 0 && column < 5 && mask[row]&(byte(1<<uint(4-column))) != 0
	}

	edges := make([]glyphGridEdge, 0, 4*35)
	add := func(from, to glyphGridPoint) {
		edges = append(edges, glyphGridEdge{from: from, to: to})
	}
	for row := rowStart; row < rowEnd; row++ {
		for column := 0; column < 5; column++ {
			if !ink(row, column) {
				continue
			}
			y := 6 - row
			if !ink(row+1, column) {
				add(glyphGridPoint{column, y}, glyphGridPoint{column + 1, y})
			}
			if !ink(row, column+1) {
				add(glyphGridPoint{column + 1, y}, glyphGridPoint{column + 1, y + 1})
			}
			if !ink(row-1, column) {
				add(glyphGridPoint{column + 1, y + 1}, glyphGridPoint{column, y + 1})
			}
			if !ink(row, column-1) {
				add(glyphGridPoint{column, y + 1}, glyphGridPoint{column, y})
			}
		}
	}

	outgoing := make(map[glyphGridPoint][]int, len(edges))
	for index, edge := range edges {
		outgoing[edge.from] = append(outgoing[edge.from], index)
	}
	used := make([]bool, len(edges))
	direction := func(edge glyphGridEdge) int {
		dx, dy := edge.to.x-edge.from.x, edge.to.y-edge.from.y
		switch {
		case dx > 0:
			return 0
		case dy > 0:
			return 1
		case dx < 0:
			return 2
		default:
			return 3
		}
	}

	loops := make([][]glyphGridPoint, 0, 4)
	for first := range edges {
		if used[first] {
			continue
		}
		edge := edges[first]
		loop := []glyphGridPoint{edge.from}
		current := first
		for steps := 0; steps <= len(edges); steps++ {
			if used[current] {
				break
			}
			used[current] = true
			edge = edges[current]
			loop = append(loop, edge.to)

			candidates := outgoing[edge.to]
			best, bestRank := -1, 5
			incoming := direction(edge)

			// At a diagonal-only contact, keep the occupied cell on the
			// same side of the contour by taking the left turn. This pairs
			// each cell's incoming and outgoing edges for either diagonal
			// orientation, rather than joining the two components.
			preferredTurn := 1

			for _, candidate := range candidates {
				// Distinct contours may share a diagonal vertex. Close only
				// when traversal selects the exact first directed edge, not
				// just its starting coordinate.
				if used[candidate] && candidate != first {
					continue
				}
				turn := (direction(edges[candidate]) - incoming + 4) % 4
				rank := 2
				switch turn {
				case preferredTurn:
					rank = 0
				case 0:
					rank = 1
				case 2:
					rank = 3
				}
				if rank < bestRank {
					best, bestRank = candidate, rank
				}
			}
			if best < 0 {
				break
			}
			if best == first {
				break
			}
			current = best
		}
		if len(loop) >= 4 && loop[len(loop)-1] == loop[0] {
			loops = append(loops, loop)
		}
	}
	return loops
}

func (s *State) CharPath(data []byte, stroke bool) error {
	if s == nil || s.surface == nil || s.surface.RGBA() == nil { return ErrNilSurface }
	if !s.hasTextPosition { return ErrNoCurrentPoint }
	if s.font.Name == "" { return ErrUnsupportedFontMetrics }
	fontName, supported := Core14BaseFont(s.font.Name)
	if !supported { return ErrUnsupportedFontMetrics }
	matrix := s.ctm.Multiply(s.font.Matrix)
	matrix.TX, matrix.TY = 0, 0
	if !finite(matrix.A,matrix.B,matrix.C,matrix.D) { return ErrInvalidNumber }
	determinant:=matrix.A*matrix.D-matrix.B*matrix.C
	if !finite(determinant)||determinant==0 { return ErrInvalidFontMatrix }
	bold:=fontName=="Courier-Bold"||fontName=="Courier-BoldOblique"||
		fontName=="Helvetica-Bold"||fontName=="Helvetica-BoldOblique"||
		fontName=="Times-Bold"||fontName=="Times-BoldItalic"
	italic:=fontName=="Courier-Oblique"||fontName=="Courier-BoldOblique"||
		fontName=="Helvetica-Oblique"||fontName=="Helvetica-BoldOblique"||
		fontName=="Times-Italic"||fontName=="Times-BoldItalic"

	position:=s.textPosition
	lastGlyphOrigin:=position
	lastGlyphAdvance:=0.0
	pending:=make([]Subpath,0,len(data)*8)

	appendMaskContours:=func(mask [7]byte, origin Point, advance float64, yBounds [8]float64, rowStart,rowEnd int) error {
		for _,loop:=range glyphMaskBoundaryLoops(mask,rowStart,rowEnd) {
			points:=make([]Point,len(loop))
			segments:=make([]PathSegment,len(loop)-1)
			for i,vertex:=range loop {
				x:=float64(vertex.x)*advance/5
				y:=yBounds[vertex.y]
				if italic { x+=y*0.18 }
				transformed:=matrix.Transform(Point{X:x,Y:y})
				points[i]=Point{X:origin.X+transformed.X,Y:origin.Y+transformed.Y}
				if !finite(points[i].X,points[i].Y) { return ErrInvalidNumber }
				if i>0 { segments[i-1]=PathSegment{Command:PathSegmentLine,End:points[i]} }
			}
			pending=append(pending,Subpath{Points:points,Segments:segments,Closed:true})
		}
		return nil
	}
	appendGlyphMask:=func(mask [7]byte, origin Point, advance float64) error {
		var bounds [8]float64
		for i:=range bounds { bounds[i]=float64(i)*1000/7 }
		return appendMaskContours(mask,origin,advance,bounds,0,7)
	}
	appendCombiningMark:=func(mask [7]byte, origin Point, advance float64) error {
		if mask==([7]byte{})||advance<=0 { return ErrUnsupportedGlyphOutline }
		const markHeight=300.0
		var upper,lower [8]float64
		for row:=0;row<5;row++ {
			upper[6-row]=1000+float64(6-row)*markHeight/7
			upper[7-row]=1000+float64(7-row)*markHeight/7
		}
		for row:=5;row<7;row++ {
			lower[6-row]=-markHeight+float64(6-row)*markHeight/7
			lower[7-row]=-markHeight+float64(7-row)*markHeight/7
		}
		if err:=appendMaskContours(mask,origin,advance,upper,0,5);err!=nil{return err}
		return appendMaskContours(mask,origin,advance,lower,5,7)
	}

	for glyphIndex,code:=range data {
		glyphName,ok:=s.font.GlyphName(code)
		if !ok||glyphName==".notdef" { continue }
		advance:=glyphNameAdvance(fontName,glyphName)
		origin:=Point{
			X:position.X+s.ctm.A*s.font.Matrix.TX+s.ctm.C*s.font.Matrix.TY,
			Y:position.Y+s.ctm.B*s.font.Matrix.TX+s.ctm.D*s.font.Matrix.TY,
		}
		if !finite(origin.X,origin.Y){return ErrInvalidNumber}
		if advance<=0 {
			sequence,hasSequence:=GlyphNameUnicodeSequenceForFont(fontName,glyphName)
			if !hasSequence||len(sequence)==0{return ErrUnsupportedGlyphOutline}
			var markMask [7]byte
			for _,scalar:=range sequence {
				if !unicode.Is(unicode.Categories["M"],scalar){return ErrUnsupportedGlyphOutline}
				mask,supported:=rasterCombiningMarkMask(scalar)
				if !supported{return ErrUnsupportedGlyphOutline}
				for row:=range markMask{markMask[row]|=mask[row]}
			}
			anchorOrigin,anchorAdvance:=lastGlyphOrigin,lastGlyphAdvance
			if anchorAdvance<=0 {
				for _,nextCode:=range data[glyphIndex+1:] {
					nextName,ok:=s.font.GlyphName(nextCode)
					if !ok||nextName==".notdef"{continue}
					nextAdvance:=glyphNameAdvance(fontName,nextName)
					if nextAdvance<=0{continue}
					anchorAdvance=nextAdvance
					anchorOrigin=origin
					break
				}
			}
			if err:=appendCombiningMark(markMask,anchorOrigin,anchorAdvance);err!=nil{return err}
			continue
		}
		glyphCode,accentMask,ok:=rasterGlyphPresentation(fontName,glyphName)
		if !ok||fontName=="ZapfDingbats"{return ErrUnsupportedGlyphOutline}
		glyph,ok:=rasterGlyph5x7[glyphCode]
		if !ok{return ErrUnsupportedGlyphOutline}
		if mask:=rasterLigatureMask(glyphName);mask!=([7]byte{}){glyph=mask}
		if mask:=rasterSpecialGlyphMask(glyphName);mask!=([7]byte{}){glyph=mask}
		for row:=0;row<7;row++ {
			for column:=0;column<5;column++ {
				mask:=byte(1<<uint(4-column))
				ink:=glyph[row]&mask!=0||accentMask[row]&mask!=0
				if row==1{ink=ink||accentMask[0]&mask!=0}
				if bold&&column>0{ink=ink||glyph[row]&(mask<<1)!=0}
				if !ink{glyph[row]&^=mask}else{glyph[row]|=mask}
			}
		}
		if err:=appendGlyphMask(glyph,origin,advance);err!=nil{return err}
		lastGlyphOrigin=origin
		lastGlyphAdvance=advance
		advanceVector:=Point{
			X:s.ctm.A*s.font.Matrix.A*advance+s.ctm.C*s.font.Matrix.B*advance,
			Y:s.ctm.B*s.font.Matrix.A*advance+s.ctm.D*s.font.Matrix.B*advance,
		}
		position.X+=advanceVector.X
		position.Y+=advanceVector.Y
		if !finite(position.X,position.Y){return ErrInvalidNumber}
	}
	if len(pending)>0{s.path=append(s.path,pending...);s.current=len(s.path)-1}
	s.textPosition=position
	s.hasTextPosition=true
	_ = stroke
	return nil
}

// GlyphShow paints the glyph selected by its PostScript glyph name,
// independent of the current font Encoding vector. A private one-byte
// encoding lets the normal glyph-aware display-list path preserve the exact
// glyph identity for raster and vector backends without changing the font.
func (s *State) GlyphShow(glyphName string) error {
	if s == nil || s.surface == nil || s.surface.RGBA() == nil {
		return ErrNilSurface
	}
	if glyphName == "" {
		return ErrUnsupportedFontMetrics
	}
	font := s.font
	var encoding [256]string
	encoding[0] = glyphName
	s.font = s.font.WithEncoding(encoding)
	defer func() { s.font = font }()
	return s.Show([]byte{0})
}

// Show records text in glyph-aware runs and advances the independent text
// position. Multi-scalar glyph names are kept as individual operations so
// vector backends can preserve the source glyph boundary and its exact advance.
// Ordinary single-scalar glyphs remain grouped to avoid needlessly fragmenting
// common text runs. The current path is not modified by text painting.
func (s *State) Show(data []byte) error {
	if s == nil || s.surface == nil || s.surface.RGBA() == nil {
		return ErrNilSurface
	}
	if !s.hasTextPosition {
		return ErrNoCurrentPoint
	}
	if s.font.Name == "" {
		return ErrUnsupportedFontMetrics
	}

	matrix := s.ctm.Multiply(s.font.Matrix)
	// FontMatrix translation offsets the glyph origin but does not contribute
	// to text advance. textPosition is already in device space.
	matrix.TX, matrix.TY = 0, 0
	if !finite(matrix.A, matrix.B, matrix.C, matrix.D) {
		return ErrInvalidNumber
	}
	fontName, supported := Core14BaseFont(s.font.Name)
	if !supported {
		return ErrUnsupportedFontMetrics
	}

	type textRun struct {
		data          []byte
		advance       Point
		paint         bool
		markMask      [7]byte
		anchorOrigin  Point
		anchorAdvance float64
	}
	runs := make([]textRun, 0, len(data))
	var ordinary textRun
	position := s.textPosition
	lastGlyphAdvance := 0.0
	lastGlyphOrigin := s.textPosition

	flushOrdinary := func() {
		if len(ordinary.data) == 0 {
			return
		}
		ordinary.paint = true
		runs = append(runs, ordinary)
		ordinary = textRun{}
	}

	// Validate the complete show operand and compute every glyph advance
	// before painting anything. This preserves Show's all-or-nothing behavior
	// for unsupported glyphs and invalid metrics.
	for glyphIndex, code := range data {
		glyphName, hasGlyph := s.font.GlyphName(code)
		if !hasGlyph || glyphName == ".notdef" {
			// Preserve undecodable source bytes as non-painting text events.
			// PDF can retain their font encoding; SVG validates Unicode
			// extraction later and reports an unsupported text operation.
			flushOrdinary()
			runs = append(runs, textRun{data: []byte{code}})
			continue
		}
		_, hasUnicodeSequence := GlyphNameUnicodeSequenceForFont(fontName, glyphName)
		glyphAdvance := glyphNameAdvance(fontName, glyphName)
		if glyphAdvance <= 0 && !hasUnicodeSequence {
			// An unmapped glyph with no AFM width is not decodable.
			// Preserve its original byte for PDF, but do not invent
			// either a Unicode value or a text advance.
			flushOrdinary()
			runs = append(runs, textRun{data: []byte{code}})
			continue
		}
		if glyphAdvance <= 0 {
			// Standalone Unicode combining marks have zero advance but
			// still need raster ink. Paint them over the preceding glyph
			// without moving the text position or changing vector output.
			flushOrdinary()
			if sequence, ok := GlyphNameUnicodeSequenceForFont(fontName, glyphName); ok && len(sequence) > 0 {
				combiningOnly := true
				var markMask [7]byte
				for _, scalar := range sequence {
					if !unicode.Is(unicode.Categories["M"], scalar) {
						combiningOnly = false
						break
					}
					mask, supported := rasterCombiningMarkMask(scalar)
					if !supported {
						combiningOnly = false
						break
					}
					for row := range markMask {
						markMask[row] |= mask[row]
					}
				}
				if combiningOnly && markMask != ([7]byte{}) {
					anchorOrigin, anchorAdvance := lastGlyphOrigin, lastGlyphAdvance
					// A leading combining mark has no preceding glyph to anchor
					// against. Attach it to the first following advancing glyph,
					// keeping the mark zero-advance and preserving source order.
					if anchorAdvance <= 0 {
						for _, nextCode := range data[glyphIndex+1:] {
							nextName, ok := s.font.GlyphName(nextCode)
							if !ok || nextName == ".notdef" {
								continue
							}
						nextAdvance := glyphNameAdvance(fontName, nextName)
							if nextAdvance <= 0 {
								continue
							}
							anchorAdvance = nextAdvance
							anchorOrigin = Point{
								X: position.X + s.ctm.A*s.font.Matrix.TX + s.ctm.C*s.font.Matrix.TY,
								Y: position.Y + s.ctm.B*s.font.Matrix.TX + s.ctm.D*s.font.Matrix.TY,
							}
							break
						}
					}
					runs = append(runs, textRun{data: []byte{code}, paint: true, markMask: markMask, anchorOrigin: anchorOrigin, anchorAdvance: anchorAdvance})
				} else {
					runs = append(runs, textRun{data: []byte{code}})
				}
			} else {
				runs = append(runs, textRun{data: []byte{code}})
			}
			continue
		}
		advance, err := s.font.StringWidth([]byte{code})
		if err != nil {
			return err
		}
		deviceAdvance := Point{
			X: s.ctm.A*advance.X + s.ctm.C*advance.Y,
			Y: s.ctm.B*advance.X + s.ctm.D*advance.Y,
		}
		if !finite(deviceAdvance.X, deviceAdvance.Y) {
			return ErrInvalidNumber
		}

		// A known AFM glyph may not have a bitmap in the compact raster
		// font. Keep its source byte, exact advance, and vector text event;
		// simply skip raster painting rather than rejecting PDF/SVG output.
		// ZapfDingbats glyph names such as a1 have authoritative AFM
		// advances and vector/PDF identities, but the compact raster font
		// has no faithful bitmap repertoire for this face. Never turn those
		// symbols into the generic '?' raster fallback.
		if fontName == "ZapfDingbats" {
			flushOrdinary()
			runs = append(runs, textRun{data: []byte{code}, advance: deviceAdvance})
		} else if _, rasterSupported := rasterGlyphCode(glyphName); !rasterSupported {
			flushOrdinary()
			runs = append(runs, textRun{data: []byte{code}, advance: deviceAdvance})
		} else {
			sequence, hasUnicodeSequence := GlyphNameUnicodeSequence(glyphName)
			if hasUnicodeSequence && len(sequence) > 1 {
				flushOrdinary()
				runs = append(runs, textRun{data: []byte{code}, advance: deviceAdvance, paint: true})
			} else {
				ordinary.data = append(ordinary.data, code)
				ordinary.advance.X += deviceAdvance.X
				ordinary.advance.Y += deviceAdvance.Y
				if !finite(ordinary.advance.X, ordinary.advance.Y) {
					return ErrInvalidNumber
				}
			}
		}
		lastGlyphAdvance = glyphAdvance
		lastGlyphOrigin = Point{
			X: position.X + s.ctm.A*s.font.Matrix.TX + s.ctm.C*s.font.Matrix.TY,
			Y: position.Y + s.ctm.B*s.font.Matrix.TX + s.ctm.D*s.font.Matrix.TY,
		}
		position.X += deviceAdvance.X
		position.Y += deviceAdvance.Y
		if !finite(position.X, position.Y) {
			return ErrInvalidNumber
		}
	}
	flushOrdinary()

	for _, run := range runs {
		glyphOrigin := Point{
			X: s.textPosition.X + s.ctm.A*s.font.Matrix.TX + s.ctm.C*s.font.Matrix.TY,
			Y: s.textPosition.Y + s.ctm.B*s.font.Matrix.TX + s.ctm.D*s.font.Matrix.TY,
		}
		if !finite(glyphOrigin.X, glyphOrigin.Y) {
			return ErrInvalidNumber
		}
		if !s.separationNoOutput && run.paint {
			if run.markMask != ([7]byte{}) {
				if err := s.drawStandaloneCombiningMark(run.markMask, matrix, run.anchorOrigin, run.anchorAdvance, s.fillColor); err != nil {
					return err
				}
			} else if err := s.drawTextRun(run.data, matrix, glyphOrigin, s.fillColor); err != nil {
				return err
			}
		}
		if !s.separationNoOutput {
			s.textOperations = append(s.textOperations, TextOperation{
			Sequence: s.nextOperationSequence,
			Text: string(append([]byte(nil), run.data...)),
			FontName: s.font.Name,
			Origin: glyphOrigin,
			Matrix: matrix,
			Color: s.fillColor,
			Encoding: s.font.Encoding,
			EncodingSet: s.font.EncodingSet,
			ClipPaths: cloneClipPaths(s.clipPaths),
		})
			s.nextOperationSequence++
		}
		s.textPosition.X += run.advance.X
		s.textPosition.Y += run.advance.Y
	}
	// Use the prevalidated endpoint to avoid accumulating a different result
	// through the grouped runs.
	s.textPosition = position
	s.hasTextPosition = true
	return nil
}

func (s *State) drawTextRun(data []byte, matrix Matrix, origin Point, paint color.RGBA) error {
	if len(data) == 0 {
		return nil
	}
	fontName, supported := Core14BaseFont(s.font.Name)
	if !supported {
		return ErrUnsupportedFontMetrics
	}
	width := 0.0
	advances := make([]float64, len(data))
	glyphCodes := make([]byte, len(data))
	accentMasks := make([][7]byte, len(data))
	ligatureMasks := make([][7]byte, len(data))
	specialMasks := make([][7]byte, len(data))
	for i, code := range data {
		glyphName, ok := s.font.GlyphName(code)
		if !ok { return ErrUnsupportedFontMetrics }
		glyphCode, accentMask, ok := rasterGlyphPresentation(fontName, glyphName)
		if !ok { return ErrUnsupportedFontMetrics }
		glyphCodes[i] = glyphCode
		accentMasks[i] = accentMask
		ligatureMasks[i] = rasterLigatureMask(glyphName)
		specialMasks[i] = rasterSpecialGlyphMask(glyphName)
		advance := glyphNameAdvance(fontName, glyphName)
		if advance <= 0 { return ErrUnsupportedFontMetrics }
		advances[i] = advance
		width += advance
		if !finite(width) { return ErrInvalidNumber }
	}
	if width == 0 { return nil }
	bold := fontName == "Courier-Bold" || fontName == "Courier-BoldOblique" || fontName == "Helvetica-Bold" || fontName == "Helvetica-BoldOblique" || fontName == "Times-Bold" || fontName == "Times-BoldItalic"
	italic := fontName == "Courier-Oblique" || fontName == "Courier-BoldOblique" || fontName == "Helvetica-Oblique" || fontName == "Helvetica-BoldOblique" || fontName == "Times-Italic" || fontName == "Times-BoldItalic"
	extraWidth := 0.0
	if bold { extraWidth += 120 }; if italic { extraWidth += 180 }
	determinant := matrix.A*matrix.D - matrix.B*matrix.C
	if !finite(determinant) || determinant == 0 { return ErrInvalidFontMatrix }
	corners := [4]Point{
		origin,
		{X:origin.X+matrix.A*(width+extraWidth), Y:origin.Y+matrix.B*(width+extraWidth)},
		{X:origin.X+matrix.C*1000, Y:origin.Y+matrix.D*1000},
		{X:origin.X+matrix.A*(width+extraWidth)+matrix.C*1000, Y:origin.Y+matrix.B*(width+extraWidth)+matrix.D*1000},
	}
	minX, maxX, minY, maxY := corners[0].X, corners[0].X, corners[0].Y, corners[0].Y
	for _, point := range corners[1:] {
		if !finite(point.X, point.Y) { return ErrInvalidNumber }
		minX, maxX = math.Min(minX, point.X), math.Max(maxX, point.X)
		minY, maxY = math.Min(minY, point.Y), math.Max(maxY, point.Y)
	}
	bounds := s.surface.RGBA().Bounds()
	left, right := math.Max(float64(bounds.Min.X), math.Floor(minX)), math.Min(float64(bounds.Max.X-1), math.Ceil(maxX)-1)
	top, bottom := math.Max(float64(bounds.Min.Y), math.Floor(minY)), math.Min(float64(bounds.Max.Y-1), math.Ceil(maxY)-1)
	if left > right || top > bottom { return nil }
	image := s.surface.RGBA()
	for y := int(top); y <= int(bottom); y++ {
		for x := int(left); x <= int(right); x++ {
			dx, dy := float64(x)+0.5-origin.X, float64(y)+0.5-origin.Y
			glyphX := (matrix.D*dx-matrix.C*dy)/determinant
			glyphY := (-matrix.B*dx+matrix.A*dy)/determinant
			if italic { glyphX -= glyphY * 0.18 }
			if glyphX < 0 || glyphX >= width || glyphY < 0 || glyphY >= 1000 { continue }
			character, localX := 0, glyphX
			for character < len(advances)-1 && localX >= advances[character] {
				localX -= advances[character]
				character++
			}
			column := int(localX/advances[character]*5)
			row := 6 - int(glyphY/1000*7)
			if accentMasks[character] != ([7]byte{}) {
				row = 6 - int(glyphY/1000*6)
			}
			if column < 0 || column >= 5 || row < 0 || row >= 7 { continue }
			glyph, ok := rasterGlyph5x7[glyphCodes[character]]
			if !ok { glyph = rasterGlyph5x7['?'] }
			if ligatureMasks[character] != ([7]byte{}) {
				glyph = ligatureMasks[character]
			}
			if specialMasks[character] != ([7]byte{}) {
				glyph = specialMasks[character]
			}
			mask := byte(1 << uint(4-column))
			accentMask := accentMasks[character][row]
			if row == 1 {
				accentMask |= accentMasks[character][0]
			}
			ink := glyph[row]&mask != 0 || accentMask&mask != 0
			if bold && column > 0 { ink = ink || glyph[row]&(mask<<1) != 0 }
			if !ink { continue }
			if s.clipContains(float64(x)+0.5, float64(y)+0.5) { image.SetRGBA(x, y, paint) }
		}
	}
	return nil
}

 
// drawStandaloneCombiningMark paints a zero-advance combining glyph over the
// preceding glyph cell. Its placement is raster-only: the original text event
// and the PostScript text position remain unchanged.
func (s *State) drawStandaloneCombiningMark(markMask [7]byte, matrix Matrix, origin Point, anchorAdvance float64, paint color.RGBA) error {
	if markMask == ([7]byte{}) || anchorAdvance <= 0 {
		return nil
	}
	determinant := matrix.A*matrix.D - matrix.B*matrix.C
	if !finite(determinant) || determinant == 0 {
		return ErrInvalidFontMatrix
	}

	// A combining mark must add ink outside the base glyph's nominal
	// 0..1000 em box. Otherwise accents can land directly on existing
	// cap-height strokes (for example the two dots over an uppercase A),
	// producing no visible difference at raster resolution.
	hasTop, hasBottom := false, false
	for row, bits := range markMask {
		if bits == 0 {
			continue
		}
		if row <= 4 {
			hasTop = true
		} else {
			hasBottom = true
		}
	}
	const markHeight = 300.0
	minGlyphY, maxGlyphY := 0.0, 0.0
	switch {
	case hasTop && hasBottom:
		minGlyphY, maxGlyphY = -markHeight, 1000+markHeight
	case hasBottom:
		minGlyphY, maxGlyphY = -markHeight, 0
	default:
		minGlyphY, maxGlyphY = 1000, 1000+markHeight
	}
	corners := [4]Point{
		{X: origin.X + matrix.C*minGlyphY, Y: origin.Y + matrix.D*minGlyphY},
		{X: origin.X + matrix.A*anchorAdvance + matrix.C*minGlyphY, Y: origin.Y + matrix.B*anchorAdvance + matrix.D*minGlyphY},
		{X: origin.X + matrix.C*maxGlyphY, Y: origin.Y + matrix.D*maxGlyphY},
		{X: origin.X + matrix.A*anchorAdvance + matrix.C*maxGlyphY, Y: origin.Y + matrix.B*anchorAdvance + matrix.D*maxGlyphY},
	}
	minX, maxX, minY, maxY := corners[0].X, corners[0].X, corners[0].Y, corners[0].Y
	for _, point := range corners[1:] {
		if !finite(point.X, point.Y) {
			return ErrInvalidNumber
		}
		minX, maxX = math.Min(minX, point.X), math.Max(maxX, point.X)
		minY, maxY = math.Min(minY, point.Y), math.Max(maxY, point.Y)
	}

	bounds := s.surface.RGBA().Bounds()
	left, right := math.Max(float64(bounds.Min.X), math.Floor(minX)), math.Min(float64(bounds.Max.X-1), math.Ceil(maxX)-1)
	top, bottom := math.Max(float64(bounds.Min.Y), math.Floor(minY)), math.Min(float64(bounds.Max.Y-1), math.Ceil(maxY)-1)
	if left > right || top > bottom {
		return nil
	}
	image := s.surface.RGBA()
	for y := int(top); y <= int(bottom); y++ {
		for x := int(left); x <= int(right); x++ {
			dx, dy := float64(x)+0.5-origin.X, float64(y)+0.5-origin.Y
			glyphX := (matrix.D*dx - matrix.C*dy) / determinant
			glyphY := (-matrix.B*dx + matrix.A*dy) / determinant
			if glyphX < 0 || glyphX >= anchorAdvance {
				continue
			}
			var normalizedY float64
			switch {
			case hasTop && glyphY >= 1000 && glyphY <= 1000+markHeight:
				normalizedY = (glyphY - 1000) / markHeight
			case hasBottom && glyphY >= -markHeight && glyphY <= 0:
				normalizedY = (glyphY + markHeight) / markHeight
			default:
				continue
			}
			column := int(glyphX / anchorAdvance * 5)
			row := 6 - int(normalizedY*7)
			if column < 0 || column >= 5 || row < 0 || row >= 7 {
				continue
			}
			if markMask[row]&(1<<uint(4-column)) == 0 {
				continue
			}
			if s.clipContains(float64(x)+0.5, float64(y)+0.5) {
				image.SetRGBA(x, y, paint)
			}
		}
	}
	// Also paint the center of each set bitmap cell. At small point sizes a
	// one-row mark can be thinner than one device pixel, so center sampling
	// alone may miss it entirely.
	for row, bits := range markMask {
		for column := 0; column < 5; column++ {
			if bits&(1<<uint(4-column)) == 0 {
				continue
			}
			glyphX := (float64(column) + 0.5) / 5 * anchorAdvance
			normalizedY := (6 - float64(row) + 0.5) / 7
			glyphY := -markHeight + normalizedY*markHeight
			if row <= 4 {
				glyphY += 1000 + markHeight
			}
			deviceX := origin.X + matrix.A*glyphX + matrix.C*glyphY
			deviceY := origin.Y + matrix.B*glyphX + matrix.D*glyphY
			if !finite(deviceX, deviceY) {
				return ErrInvalidNumber
			}
			pixelX, pixelY := int(math.Floor(deviceX)), int(math.Floor(deviceY))
			if pixelX >= image.Bounds().Min.X && pixelX < image.Bounds().Max.X && pixelY >= image.Bounds().Min.Y && pixelY < image.Bounds().Max.Y && s.clipContains(float64(pixelX)+0.5, float64(pixelY)+0.5) {
				image.SetRGBA(pixelX, pixelY, paint)
			}
		}
	}
	return nil
}

// AShow paints a text run with an additional user-space displacement between
// adjacent characters. Each glyph is recorded independently so every output
// backend can preserve the exact per-character placement without relying on
// backend-specific character-spacing support.
func (s *State) AShow(data []byte, ax, ay float64) error {
	if s == nil || s.surface == nil || s.surface.RGBA() == nil {
		return ErrNilSurface
	}
	if !s.hasTextPosition {
		return ErrNoCurrentPoint
	}
	if s.font.Name == "" {
		return ErrUnsupportedFontMetrics
	}
	_, supported := Core14BaseFont(s.font.Name)
	if !supported {
		return ErrUnsupportedFontMetrics
	}
	if !finite(ax, ay) {
		return ErrInvalidNumber
	}
	spacing := Point{
		X: s.ctm.A*ax + s.ctm.C*ay,
		Y: s.ctm.B*ax + s.ctm.D*ay,
	}
	if !finite(spacing.X, spacing.Y) {
		return ErrInvalidNumber
	}
	// Validate every byte and every intermediate position before painting the
	// first glyph, so malformed runs cannot leave a partially advanced cursor.
	position := s.textPosition
	for _, code := range data {
		_, hasGlyph := s.font.GlyphName(code)
		if !hasGlyph {
			return ErrUnsupportedFontMetrics
		}
		advance, err := s.font.StringWidth([]byte{code})
		if err != nil {
			return err
		}
		deviceAdvance := Point{
			X: s.ctm.A*advance.X + s.ctm.C*advance.Y,
			Y: s.ctm.B*advance.X + s.ctm.D*advance.Y,
		}
		position.X += deviceAdvance.X
		position.Y += deviceAdvance.Y
		position.X += spacing.X
		position.Y += spacing.Y
		if !finite(position.X, position.Y) || !finite(deviceAdvance.X, deviceAdvance.Y) {
			return ErrInvalidNumber
		}
	}
	for _, code := range data {
		if err := s.Show([]byte{code}); err != nil {
			return err
		}
		s.textPosition.X += spacing.X
		s.textPosition.Y += spacing.Y
	}
	return nil
}

// AWidthShow paints a text run with a uniform displacement after every
// character and an additional displacement after each occurrence of the
// selected single-byte character code. Glyphs are recorded independently so
// raster, SVG, and PDF backends share the same exact character origins.
func (s *State) AWidthShow(data []byte, wx, wy float64, character byte, ax, ay float64) error {
	if s == nil || s.surface == nil || s.surface.RGBA() == nil {
		return ErrNilSurface
	}
	if !s.hasTextPosition {
		return ErrNoCurrentPoint
	}
	if s.font.Name == "" {
		return ErrUnsupportedFontMetrics
	}
	if _, supported := Core14BaseFont(s.font.Name); !supported {
		return ErrUnsupportedFontMetrics
	}
	if !finite(wx, wy, ax, ay) {
		return ErrInvalidNumber
	}
	uniform := Point{
		X: s.ctm.A*ax + s.ctm.C*ay,
		Y: s.ctm.B*ax + s.ctm.D*ay,
	}
	selected := Point{
		X: s.ctm.A*wx + s.ctm.C*wy,
		Y: s.ctm.B*wx + s.ctm.D*wy,
	}
	if !finite(uniform.X, uniform.Y, selected.X, selected.Y) {
		return ErrInvalidNumber
	}
	// Validate all glyphs and cumulative positions before painting. This keeps
	// invalid encodings and numeric overflow from partially changing the page.
	position := s.textPosition
	for _, code := range data {
		if _, hasGlyph := s.font.GlyphName(code); !hasGlyph {
			return ErrUnsupportedFontMetrics
		}
		advance, err := s.font.StringWidth([]byte{code})
		if err != nil {
			return err
		}
		deviceAdvance := Point{
			X: s.ctm.A*advance.X + s.ctm.C*advance.Y,
			Y: s.ctm.B*advance.X + s.ctm.D*advance.Y,
		}
		position.X += deviceAdvance.X + uniform.X
		position.Y += deviceAdvance.Y + uniform.Y
		if code == character {
			position.X += selected.X
			position.Y += selected.Y
		}
		if !finite(deviceAdvance.X, deviceAdvance.Y, position.X, position.Y) {
			return ErrInvalidNumber
		}
	}
	for _, code := range data {
		if err := s.Show([]byte{code}); err != nil {
			return err
		}
		s.textPosition.X += uniform.X
		s.textPosition.Y += uniform.Y
		if code == character {
			s.textPosition.X += selected.X
			s.textPosition.Y += selected.Y
		}
	}
	return nil
}

// WidthShow paints a text run and adds the supplied user-space displacement
// after every occurrence of the selected single-byte character code.
func (s *State) WidthShow(data []byte, wx, wy float64, character byte) error {
	if s == nil || s.surface == nil || s.surface.RGBA() == nil {
		return ErrNilSurface
	}
	if !s.hasTextPosition {
		return ErrNoCurrentPoint
	}
	if s.font.Name == "" {
		return ErrUnsupportedFontMetrics
	}
	_, supported := Core14BaseFont(s.font.Name)
	if !supported {
		return ErrUnsupportedFontMetrics
	}
	if !finite(wx, wy) {
		return ErrInvalidNumber
	}
	spacing := Point{
		X: s.ctm.A*wx + s.ctm.C*wy,
		Y: s.ctm.B*wx + s.ctm.D*wy,
	}
	if !finite(spacing.X, spacing.Y) {
		return ErrInvalidNumber
	}
	position := s.textPosition
	for _, code := range data {
		_, hasGlyph := s.font.GlyphName(code)
		if !hasGlyph {
			return ErrUnsupportedFontMetrics
		}
		advance, err := s.font.StringWidth([]byte{code})
		if err != nil {
			return err
		}
		deviceAdvance := Point{
			X: s.ctm.A*advance.X + s.ctm.C*advance.Y,
			Y: s.ctm.B*advance.X + s.ctm.D*advance.Y,
		}
		position.X += deviceAdvance.X
		position.Y += deviceAdvance.Y
		if code == character {
			position.X += spacing.X
			position.Y += spacing.Y
		}
		if !finite(deviceAdvance.X, deviceAdvance.Y) || !finite(position.X, position.Y) {
			return ErrInvalidNumber
		}
	}
	for _, code := range data {
		if err := s.Show([]byte{code}); err != nil {
			return err
		}
		if code == character {
			s.textPosition.X += spacing.X
			s.textPosition.Y += spacing.Y
		}
	}
	return nil
}

// ShowWithDisplacements paints one glyph at a time, applying a user-space
// displacement after each glyph. The displacement slice must contain exactly
// one entry per input byte; this implements the Level 2 xshow, yshow and xyshow
// operators without delegating character placement to an output backend.
func (s *State) ShowWithDisplacements(data []byte, displacements []Point) error {
	if s == nil || s.surface == nil || s.surface.RGBA() == nil {
		return ErrNilSurface
	}
	if !s.hasTextPosition {
		return ErrNoCurrentPoint
	}
	if s.font.Name == "" {
		return ErrUnsupportedFontMetrics
	}
	if len(displacements) != len(data) {
		return ErrInvalidNumber
	}
	_, supported := Core14BaseFont(s.font.Name)
	if !supported {
		return ErrUnsupportedFontMetrics
	}
	spacing := make([]Point, len(displacements))
	position := s.textPosition
	for i, displacement := range displacements {
		if !finite(displacement.X, displacement.Y) {
			return ErrInvalidNumber
		}
		spacing[i] = Point{
			X: s.ctm.A*displacement.X + s.ctm.C*displacement.Y,
			Y: s.ctm.B*displacement.X + s.ctm.D*displacement.Y,
		}
		if !finite(spacing[i].X, spacing[i].Y) {
			return ErrInvalidNumber
		}
		advance, err := s.font.StringWidth([]byte{data[i]})
		if err != nil {
			return err
		}
		deviceAdvance := Point{
			X: s.ctm.A*advance.X + s.ctm.C*advance.Y,
			Y: s.ctm.B*advance.X + s.ctm.D*advance.Y,
		}
		// Show records unknown and .notdef bytes as nonpainting text events.
		position.X += deviceAdvance.X + spacing[i].X
		position.Y += deviceAdvance.Y + spacing[i].Y
		if !finite(deviceAdvance.X, deviceAdvance.Y, position.X, position.Y) {
			return ErrInvalidNumber
		}
	}
	for i, code := range data {
		if err := s.Show([]byte{code}); err != nil {
			return err
		}
		s.textPosition.X += spacing[i].X
		s.textPosition.Y += spacing[i].Y
	}
	return nil
}

// TextPosition returns the current text position in device coordinates.
func (s *State) TextPosition() (Point, error) {
    if s == nil || !s.hasTextPosition { return Point{}, ErrNoCurrentPoint }
    return s.textPosition, nil
}

// TextOperations returns detached text-paint snapshots in execution order.
func (s *State) TextOperations() []TextOperation {
    if s == nil { return nil }
    out := make([]TextOperation, len(s.textOperations))
    for i, operation := range s.textOperations {
        out[i] = operation
        out[i].ClipPaths = cloneClipPaths(operation.ClipPaths)
    }
    return out
}

// Path returns a deep copy of the current path for inspection.
// CurrentPoint returns the current subpath endpoint in device coordinates.
// The caller can map it back through the current CTM for PostScript currentpoint.
func (s *State) CurrentPoint() (Point, error) {
	if s == nil || s.current < 0 || s.current >= len(s.path) || len(s.path[s.current].Points) == 0 {
		return Point{}, ErrNoCurrentPoint
	}
	points := s.path[s.current].Points
	return points[len(points)-1], nil
}

// ReversePath reverses each subpath while preserving its native segment
// commands and closed status. Cubic control points swap order when traversed
// in the opposite direction.
func (s *State) ReversePath() error {
	if s == nil { return ErrNilSurface }
	for i := range s.path {
		subpath := &s.path[i]
		if len(subpath.Points) < 2 { continue }
		for left, right := 0, len(subpath.Points)-1; left < right; left, right = left+1, right-1 {
			subpath.Points[left], subpath.Points[right] = subpath.Points[right], subpath.Points[left]
		}
		segments := make([]PathSegment, 0, len(subpath.Segments))
		for n := len(subpath.Segments)-1; n >= 0; n-- {
			segment := subpath.Segments[n]
			if segment.Command == PathSegmentCubic {
				segment.Control1, segment.Control2 = segment.Control2, segment.Control1
			}
			if n > 0 { segment.End = subpath.Segments[n-1].End } else { segment.End = subpath.Points[len(subpath.Points)-1] }
			segments = append(segments, segment)
		}
		subpath.Segments = segments
	}
	return nil
}

// FlattenPath replaces native curves in every current subpath with line
// segments that follow the device-space polyline already generated for raster
// painting. It preserves each subpath's points and closed state.
func (s *State) FlattenPath() error {
	if s == nil {
		return ErrNilSurface
	}
	for i := range s.path {
		subpath := &s.path[i]
		if len(subpath.Points) < 2 {
			subpath.Segments = nil
			continue
		}
		segments := make([]PathSegment, 0, len(subpath.Points)-1)
		for n := 1; n < len(subpath.Points); n++ {
			end := subpath.Points[n]
			if !finite(end.X, end.Y) {
				return ErrInvalidNumber
			}
			segments = append(segments, PathSegment{Command: PathSegmentLine, End: end})
		}
		subpath.Segments = segments
	}
	return nil
}

func (s *State) Path() []Subpath {
	if s==nil{return nil}; out:=make([]Subpath,len(s.path)); for i,p:=range s.path { out[i]=Subpath{Points:append([]Point(nil),p.Points...),Segments:append([]PathSegment(nil),p.Segments...),Closed:p.Closed} }; return out
}

// Operations returns deep-copied vector paint operations in execution order.
func (s *State) Operations() []PaintOperation {
	if s == nil { return nil }
	out := make([]PaintOperation, len(s.operations))
	for i, operation := range s.operations {
		out[i] = operation
		out[i].Path = cloneSubpaths(operation.Path)
		out[i].ClipPaths = cloneClipPaths(operation.ClipPaths)
		out[i].DashArray = append([]float64(nil), operation.DashArray...)
	}
	return out
}

func cloneSubpaths(path []Subpath) []Subpath {
	out := make([]Subpath, len(path))
	for i, subpath := range path {
		out[i] = Subpath{Points: append([]Point(nil), subpath.Points...), Segments: append([]PathSegment(nil), subpath.Segments...), Closed: subpath.Closed}
	}
	return out
}

// TransformSubpaths returns a deep copy of path with every point and native
// segment control point transformed by matrix. It rejects non-finite input or
// output coordinates and never mutates the caller's path.
func TransformSubpaths(path []Subpath, matrix Matrix) ([]Subpath, bool) {
	if !finite(matrix.A, matrix.B, matrix.C, matrix.D, matrix.TX, matrix.TY) {
		return nil, false
	}
	transformed := cloneSubpaths(path)
	for i := range transformed {
		for j := range transformed[i].Points {
			transformed[i].Points[j] = matrix.Transform(transformed[i].Points[j])
			point := transformed[i].Points[j]
			if !finite(point.X, point.Y) {
				return nil, false
			}
		}
		for j := range transformed[i].Segments {
			segment := &transformed[i].Segments[j]
			if segment.Command != PathSegmentLine && segment.Command != PathSegmentCubic {
				return nil, false
			}
			if segment.Command == PathSegmentCubic {
				segment.Control1 = matrix.Transform(segment.Control1)
				segment.Control2 = matrix.Transform(segment.Control2)
				if !finite(segment.Control1.X, segment.Control1.Y, segment.Control2.X, segment.Control2.Y) {
					return nil, false
				}
			}
			segment.End = matrix.Transform(segment.End)
			if !finite(segment.End.X, segment.End.Y) {
				return nil, false
			}
		}
	}
	return transformed, true
}

func cloneClipPaths(paths []ClipRegion) []ClipRegion {
	out := make([]ClipRegion, len(paths))
	for i, region := range paths {
		out[i] = ClipRegion{
			Path: cloneSubpaths(region.Path), Rule: region.Rule,
			bounds: region.bounds,
			subpathBounds: append([]clipBounds(nil), region.subpathBounds...),
		}
	}
	return out
}

// Clip intersects the current clipping region using PostScript's nonzero rule.
func (s *State) Clip() error { return s.clip(ClipNonZero) }

// ClipEvenOdd intersects the current clipping region using the even-odd rule.
func (s *State) ClipEvenOdd() error { return s.clip(ClipEvenOdd) }

// InitClip restores the device's initial clipping region without changing the current path.
// The initial region is represented by an empty clip stack; the raster surface bounds
// continue to provide the physical device boundary.
func (s *State) InitClip() error {
	if s == nil || s.surface == nil || s.surface.RGBA() == nil {
		return ErrNilSurface
	}
	s.clipPaths = nil
	return nil
}

// RectClip intersects the clipping region with a rectangle in user space.
// It clears the current path after successfully updating the clip, as required
// by PostScript rectclip.
func (s *State) RectClip(x, y, width, height float64) error {
	return s.RectClipMany([][4]float64{{x, y, width, height}})
}

// RectClipMany intersects the clipping region with the union of rectangles.
// All rectangles are validated and transformed before the clipping state is
// changed, so invalid input cannot leave a partially applied clip. On success
// it clears the current path, matching the rectclip operator semantics.
func (s *State) RectClipMany(rectangles [][4]float64) error {
	if s == nil || s.surface == nil || s.surface.RGBA() == nil {
		return ErrNilSurface
	}
	path := make([]Subpath, 0, len(rectangles))
	for _, rectangle := range rectangles {
		x, y, width, height := rectangle[0], rectangle[1], rectangle[2], rectangle[3]
		if !finite(x, y, width, height) || !finite(x+width, y+height) {
			return ErrInvalidNumber
		}
		// Normalize negative dimensions so overlapping rectangles contribute
		// the same winding direction to the nonzero-winding union.
		left, right := math.Min(x, x+width), math.Max(x, x+width)
		bottom, top := math.Min(y, y+height), math.Max(y, y+height)
		points := []Point{
			s.ctm.Transform(Point{X: left, Y: bottom}),
			s.ctm.Transform(Point{X: right, Y: bottom}),
			s.ctm.Transform(Point{X: right, Y: top}),
			s.ctm.Transform(Point{X: left, Y: top}),
		}
		for _, point := range points {
			if !finite(point.X, point.Y) {
				return ErrInvalidNumber
			}
		}
		path = append(path, Subpath{Points: points, Closed: true})
	}
	// An empty rectangle array is an empty clipping region, not a no-op.
	s.clipPaths = append(s.clipPaths, newClipRegion(path, ClipNonZero))
	// PLRM rectclip has an implicit newpath after updating the clipping path.
	s.NewPath()
	return nil
}

func (s *State) clip(rule ClipRule) error {
	if s == nil || s.surface == nil || s.surface.RGBA() == nil { return ErrNilSurface }
	s.clipPaths = append(s.clipPaths, newClipRegion(cloneSubpaths(s.path), rule))
	return nil
}

func (s *State) clipContains(x, y float64) bool {
	return clipContainsPaths(s.clipPaths, x, y)
}

func clipContainsPaths(paths []ClipRegion, x, y float64) bool {
	for _, region := range paths {
		bounds := region.bounds
		if bounds.valid && (x < bounds.minX || x > bounds.maxX ||
			y < bounds.minY || y > bounds.maxY) {
			return false
		}
		if !pointInPathWithBounds(region.Path, region.subpathBounds, x, y, region.Rule) {
			return false
		}
	}
	return true
}

func pointInPath(path []Subpath, x, y float64, rule ClipRule) bool {
	return pointInPathWithBounds(path, nil, x, y, rule)
}

// pointInPathWithBounds applies exact winding tests while skipping contours
// whose cached extents cannot contribute a crossing to the right of (x, y).
// A missing or mismatched cache always falls back to the complete path.
func pointInPathWithBounds(path []Subpath, bounds []clipBounds, x, y float64, rule ClipRule) bool {
	useBounds := len(bounds) == len(path)
	winding, crossings := 0, 0
	for index, subpath := range path {
		if len(subpath.Points) < 3 { continue }
		if useBounds {
			extent := bounds[index]
			if extent.valid && (y < extent.minY || y > extent.maxY || x > extent.maxX) {
				continue
			}
		}
		for i, a := range subpath.Points {
			b := subpath.Points[(i+1)%len(subpath.Points)]
			if (a.Y <= y && b.Y > y) || (b.Y <= y && a.Y > y) {
				intersectionX := a.X + (y-a.Y)*(b.X-a.X)/(b.Y-a.Y)
				if intersectionX > x { crossings++ }
			}
			if a.Y <= y && b.Y > y {
				cross := (b.X-a.X)*(y-a.Y) - (x-a.X)*(b.Y-a.Y)
				if cross > 0 { winding++ }
			} else if b.Y <= y && a.Y > y {
				cross := (b.X-a.X)*(y-a.Y) - (x-a.X)*(b.Y-a.Y)
				if cross < 0 { winding-- }
			}
		}
	}
	if rule == ClipEvenOdd { return crossings%2 == 1 }
	return winding != 0
}

// Stroke paints each path segment, records its vector representation, and clears the path.
func (s *State) Stroke() error {
	if s == nil || s.surface == nil || s.surface.RGBA() == nil { return ErrNilSurface }
	if s.separationNoOutput { s.NewPath(); return nil }
	img := s.surface.RGBA()
	if len(s.path) > 0 {
		s.operations = append(s.operations, PaintOperation{Sequence:s.nextOperationSequence, Path: cloneSubpaths(s.path), ClipPaths: cloneClipPaths(s.clipPaths), Stroke: true, StrokeColor: s.strokeColor, FillColor: s.fillColor, LineWidth: s.lineWidth, VectorLineWidth: s.lineWidth, LineCap: s.lineCap, LineJoin: s.lineJoin, MiterLimit: s.MiterLimit(), DashArray: append([]float64(nil), s.dashArray...), DashPhase: s.dashPhase, StrokeCTM: s.ctm})
		s.nextOperationSequence++
	}
	for _, sub := range s.path {
		if len(s.dashArray) == 0 {
			s.strokeSubpath(img.Bounds(), sub)
			continue
		}
		for _, run := range s.dashedSubpaths(sub) { s.strokeSubpath(img.Bounds(), run) }
	}
	s.NewPath()
	return nil
}

// strokeSubpath rasterizes one continuous on-run, preserving joins between its segments.
func (s *State) strokeSubpath(bounds image.Rectangle, sub Subpath) {
	if len(sub.Points) == 1 { s.drawSegment(bounds, sub.Points[0], sub.Points[0]); return }
	if len(sub.Points) < 2 { return }
	for i := 1; i < len(sub.Points); i++ { s.drawSegment(bounds, sub.Points[i-1], sub.Points[i]) }
	if sub.Closed { s.drawSegment(bounds, sub.Points[len(sub.Points)-1], sub.Points[0]) }
	if len(sub.Points) > 2 {
		for i := 1; i < len(sub.Points)-1; i++ { s.drawJoin(bounds, sub.Points[i-1], sub.Points[i], sub.Points[i+1]) }
		if sub.Closed {
			s.drawJoin(bounds, sub.Points[len(sub.Points)-1], sub.Points[0], sub.Points[1])
			s.drawJoin(bounds, sub.Points[len(sub.Points)-2], sub.Points[len(sub.Points)-1], sub.Points[0])
		}
	}
}

// dashedSubpaths splits a flattened path into continuous painted runs. Pattern
// phase restarts at each subpath, and odd-length patterns are repeated twice.
func (s *State) dashedSubpaths(sub Subpath) []Subpath {
	return dashSubpath(sub, s.dashArray, s.dashPhase, s.ctm)
}

// DashPath splits device-space path geometry using a PostScript user-space
// dash pattern and the CTM active when the path is stroked. Each subpath
// starts at the supplied phase. Returned paths contain flattened line runs.
func DashPath(path []Subpath, pattern []float64, phase float64, ctm Matrix) []Subpath {
	if len(pattern) == 0 { return cloneSubpaths(path) }
	if !finite(phase) { return nil }
	var total float64
	for _, length := range pattern {
		if !finite(length) || length < 0 { return nil }
		total += length
		if !finite(total) { return nil }
	}
	if total == 0 { return nil }
	if ctm == (Matrix{}) { ctm = Identity() }
	var result []Subpath
	for _, subpath := range path {
		result = append(result, dashSubpath(subpath, pattern, phase, ctm)...)
	}
	return result
}

func dashSubpath(sub Subpath, dashArray []float64, dashPhase float64, ctm Matrix) []Subpath {
	if len(sub.Points) < 2 || len(dashArray) == 0 { return nil }
	if len(sub.Segments) > 0 {
		return dashNativeSubpath(sub, dashArray, dashPhase, ctm)
	}
	pattern := append([]float64(nil), dashArray...)
	if len(pattern)%2 == 1 { pattern = append(pattern, dashArray...) }
	var total float64
	for _, value := range pattern { total += value }
	if total <= 0 || !finite(total) { return nil }
	phase := math.Mod(dashPhase, total)
	if phase < 0 { phase += total }
	index, remaining := 0, pattern[0]
	for phase > 0 {
		if remaining <= 0 { index = (index+1)%len(pattern); remaining = pattern[index]; continue }
		step := math.Min(phase, remaining)
		phase -= step
		remaining -= step
		if remaining <= 0 { index = (index+1)%len(pattern); remaining = pattern[index] }
	}
	advanceZero := func() {
		for n:=0; n<len(pattern) && remaining<=0; n++ {
			index=(index+1)%len(pattern)
			remaining=pattern[index]
		}
	}
	advanceZero()
	var runs []Subpath
	var current []Point
	flush := func() { if len(current)>1 { runs=append(runs,Subpath{Points:current}) }; current=nil }
	points:=append([]Point(nil),sub.Points...)
	if sub.Closed { points=append(points,sub.Points[0]) }
	// Paths are stored in device space, while PostScript dash lengths are
	// measured in the user space active when the path is stroked. Use the same
	// compensated inverse metric as native vector paths so nearly singular,
	// but still invertible, CTMs do not silently fall back to device lengths.
	metric := newDashMetric(ctm)
	for segment:=1; segment<len(points); segment++ {
		a,b:=points[segment-1],points[segment]
		dx,dy:=b.X-a.X,b.Y-a.Y
		deviceLength:=math.Hypot(dx,dy)
		if deviceLength==0 { continue }
		if !finite(deviceLength) { flush(); continue }
		userLength := metric.lineLength(a, b)
		if !finite(userLength) { flush(); continue }
		if userLength==0 { continue }
		position:=0.0
		positionCompensation:=0.0
		lengthULP:=userLength-math.Nextafter(userLength,0)
		endpointTolerance:=2*lengthULP
		for position<userLength && userLength-position>endpointTolerance {
			advanceZero()
			step:=math.Min(remaining,userLength-position)
			if step<=0 { break }
			adjustedStep:=step-positionCompensation
			endPosition:=position+adjustedStep
			positionCompensation=(endPosition-position)-adjustedStep
			if endPosition>userLength { endPosition=userLength; positionCompensation=0 }
			if endPosition<=position { break }
			startRatio:=position/userLength
			start:=Point{X:a.X+dx*startRatio,Y:a.Y+dy*startRatio}
			endRatio:=endPosition/userLength
			end:=Point{X:a.X+dx*endRatio,Y:a.Y+dy*endRatio}
			if index%2==0 {
				if len(current)==0 { current=append(current,start) }
				if current[len(current)-1]!=end { current=append(current,end) }
			} else { flush() }
			position=endPosition
			remaining-=step
			if remaining<=0 {
				index=(index+1)%len(pattern); remaining=pattern[index]
				advanceZero()
				// Zero-length off entries do not create a visible gap; keep
				// the adjacent on-runs joined instead of adding false caps.
				if index%2==1 { flush() }
			}
		}
	}
	flush()
	// A dash crossing the close-path seam is one continuous run; join its
	// pieces so the seam does not acquire artificial end caps.
	if sub.Closed && len(runs)==1 && len(runs[0].Points)>2 &&
		runs[0].Points[0]==sub.Points[0] && runs[0].Points[len(runs[0].Points)-1]==sub.Points[0] {
		runs[0].Points=runs[0].Points[:len(runs[0].Points)-1]
		runs[0].Closed=true
	}
	if sub.Closed && len(runs)>1 && len(runs[0].Points)>0 && len(runs[len(runs)-1].Points)>0 &&
		runs[0].Points[0]==sub.Points[0] && runs[len(runs)-1].Points[len(runs[len(runs)-1].Points)-1]==sub.Points[0] {
		last:=runs[len(runs)-1].Points
		merged:=append(append([]Point(nil),last...),runs[0].Points[1:]...)
		runs[0].Points=merged
		runs=runs[:len(runs)-1]
	}
	return runs
}


// dashNativeSubpath preserves native line and cubic commands while splitting
// them at dash boundaries measured in user-space arc length.
func dashNativeSubpath(sub Subpath, dashArray []float64, dashPhase float64, ctm Matrix) []Subpath {
	pattern := append([]float64(nil), dashArray...)
	if len(pattern)%2 == 1 { pattern = append(pattern, dashArray...) }
	var total float64
	for _, length := range pattern { total += length }
	if total <= 0 || !finite(total) { return nil }
	phase := math.Mod(dashPhase, total)
	if phase < 0 { phase += total }
	index, remaining := 0, pattern[0]
	for phase > 0 {
		if remaining <= 0 { index=(index+1)%len(pattern); remaining=pattern[index]; continue }
		step:=math.Min(phase,remaining); phase-=step; remaining-=step
		if remaining<=0 { index=(index+1)%len(pattern); remaining=pattern[index] }
	}
	advanceZero:=func(){ for n:=0;n<len(pattern)&&remaining<=0;n++ { index=(index+1)%len(pattern); remaining=pattern[index] } }
	advanceZero()
	metric:=newDashMetric(ctm)
	var runs []Subpath
	var current Subpath
	flush:=func(){ if len(current.Points)>1 && len(current.Segments)>0 { runs=append(runs,current) }; current=Subpath{} }
	appendLine:=func(a,b Point){
		if len(current.Points)==0 { current.Points=append(current.Points,a) }
		if current.Points[len(current.Points)-1]!=a { current.Points=append(current.Points,a) }
		current.Points=append(current.Points,b)
		current.Segments=append(current.Segments,PathSegment{Command:PathSegmentLine,End:b})
	}
	appendCubic:=func(p0,p1,p2,p3 Point){
		if len(current.Points)==0 { current.Points=append(current.Points,p0) }
		if current.Points[len(current.Points)-1]!=p0 { current.Points=append(current.Points,p0) }
		current.Segments=append(current.Segments,PathSegment{Command:PathSegmentCubic,Control1:p1,Control2:p2,End:p3})
		var flattened []Point
		if err:=flattenCubic(p0,p1,p2,p3,0,&flattened);err==nil { current.Points=append(current.Points,flattened...) } else { current.Points=append(current.Points,p3) }
	}
	consume:=func(length float64, emit func(float64,float64)){
		position:=0.0
		positionCompensation:=0.0
		// A final remainder smaller than the representable spacing at the
		// segment's scale is endpoint rounding, not another drawable dash.
		// Keep this relative to the segment magnitude so genuinely tiny
		// segments and dash intervals remain supported.
		lengthULP:=length-math.Nextafter(length,0)
		endpointTolerance:=2*lengthULP
		for position<length && length-position>endpointTolerance {
			advanceZero()
			step:=math.Min(remaining,length-position)
			if step<=0 { return }
			adjustedStep:=step-positionCompensation
			nextPosition:=position+adjustedStep
			positionCompensation=(nextPosition-position)-adjustedStep
			if nextPosition>length { nextPosition=length; positionCompensation=0 }
			if nextPosition<=position { return }
			if index%2==0 { emit(position/length,nextPosition/length) } else { flush() }
			position=nextPosition; remaining-=step
			if remaining<=0 {
				index=(index+1)%len(pattern); remaining=pattern[index]; advanceZero()
				if index%2==1 { flush() }
			}
		}
	}
	start:=sub.Points[0]
	currentPoint:=start
	for _, segment:=range sub.Segments {
		switch segment.Command {
		case PathSegmentLine:
			end:=segment.End
			length:=metric.lineLength(currentPoint,end)
			if length>0 && finite(length) {
				consume(length,func(a,b float64){
					p0:=lerpPoint(currentPoint,end,a); p1:=lerpPoint(currentPoint,end,b); appendLine(p0,p1)
				})
			}
			currentPoint=end
		case PathSegmentCubic:
			p0,p1,p2,p3:=currentPoint,segment.Control1,segment.Control2,segment.End
			length:=metric.cubicLength(p0,p1,p2,p3,1)
			if length>0 && finite(length) {
				consume(length,func(a,b float64){
					d0:=a*length
					d1:=b*length
					t0:=cubicParameterAtLength(metric,p0,p1,p2,p3,d0,length)
					t1:=cubicParameterAtLength(metric,p0,p1,p2,p3,d1,length)
					q0,q1,q2,q3:=cubicSubsegment(p0,p1,p2,p3,t0,t1)
					appendCubic(q0,q1,q2,q3)
				})
			}
			currentPoint=p3
		default:
			flush()
		}
	}
	if sub.Closed {
		length:=metric.lineLength(currentPoint,start)
		if length>0 && finite(length) {
			consume(length,func(a,b float64){ appendLine(lerpPoint(currentPoint,start,a),lerpPoint(currentPoint,start,b)) })
		}
	}
	flush()
	// Join the two runs that meet across a closed path's seam.
	if sub.Closed && len(runs)==1 && len(runs[0].Points)>2 && runs[0].Points[0]==start && runs[0].Points[len(runs[0].Points)-1]==start {
		runs[0].Points=runs[0].Points[:len(runs[0].Points)-1]
		runs[0].Closed=true
	}
	if sub.Closed && len(runs)>1 && runs[0].Points[0]==start && runs[len(runs)-1].Points[len(runs[len(runs)-1].Points)-1]==start {
		last:=runs[len(runs)-1]; first:=runs[0]
		merged:=Subpath{Points:append(append([]Point(nil),last.Points...),first.Points[1:]...),Segments:append(append([]PathSegment(nil),last.Segments...),first.Segments...)}
		runs[0]=merged; runs=runs[:len(runs)-1]
	}
	return runs
}

type dashMetric struct { a,b,c,d,det,scale float64; valid bool }

func newDashMetric(m Matrix) dashMetric {
	scale:=math.Max(math.Max(math.Abs(m.A),math.Abs(m.B)),math.Max(math.Abs(m.C),math.Abs(m.D)))
	metric:=dashMetric{scale:scale}
	if !finite(scale)||scale==0 { return metric }
	metric.a,metric.b,metric.c,metric.d=m.A/scale,m.B/scale,m.C/scale,m.D/scale
	// Recover the low product bits lost when two nearly equal products
	// are subtracted. The FMA residuals retain a nonzero determinant even
	// when both rounded products are identical.
	bc := metric.b * metric.c
	metric.det = math.FMA(metric.a, metric.d, -bc) + math.FMA(-metric.b, metric.c, bc)
	metric.valid=finite(metric.det)&&metric.det!=0
	return metric
}

// positiveProductRatio evaluates a*b/(c*d) without overflowing or
// underflowing intermediate products when the final result is representable.
func positiveProductRatio(a,b,c,d float64) float64 {
	if a==0 || b==0 { return 0 }
	ma,ea:=math.Frexp(a)
	mb,eb:=math.Frexp(b)
	mc,ec:=math.Frexp(c)
	md,ed:=math.Frexp(d)
	return math.Ldexp((ma*mb)/(mc*md),ea+eb-ec-ed)
}

func (m dashMetric) vectorLength(dx,dy float64) float64 {
	if m.valid && finite(dx,dy) {
		inputScale:=math.Max(math.Abs(dx),math.Abs(dy))
		if inputScale==0 { return 0 }
		x,y:=dx/inputScale,dy/inputScale
		nx:=math.FMA(m.d,x,-m.c*y)
		ny:=math.FMA(-m.b,x,m.a*y)
		return positiveProductRatio(math.Hypot(nx,ny),inputScale,math.Abs(m.det),m.scale)
	}
	return math.Hypot(dx,dy)
}
func (m dashMetric) lineLength(a,b Point) float64 { return m.vectorLength(b.X-a.X,b.Y-a.Y) }
func (m dashMetric) cubicSpeed(p0,p1,p2,p3 Point,t float64) float64 {
	u:=1-t
	dx:=3*(u*u*(p1.X-p0.X)+2*u*t*(p2.X-p1.X)+t*t*(p3.X-p2.X))
	dy:=3*(u*u*(p1.Y-p0.Y)+2*u*t*(p2.Y-p1.Y)+t*t*(p3.Y-p2.Y))
	return m.vectorLength(dx,dy)
}
func cubicScalarAt(p0,p1,p2,p3,t float64) float64 {
	a := p0 + (p1-p0)*t
	b := p1 + (p2-p1)*t
	c := p2 + (p3-p2)*t
	d := a + (b-a)*t
	e := b + (c-b)*t
	return d + (e-d)*t
}

func (m dashMetric) cubicLength(p0,p1,p2,p3 Point,t float64) float64 {
	if t<=0 { return 0 }
	if t>1 { t=1 }
	// A monotone axis-aligned cubic is exactly a straight segment. Use its
	// endpoint distance instead of numerical integration, which can add a
	// spurious few-ULP tail and cross a final dash boundary.
	if p0.Y == p1.Y && p1.Y == p2.Y && p2.Y == p3.Y &&
		((p0.X <= p1.X && p1.X <= p2.X && p2.X <= p3.X) ||
			(p0.X >= p1.X && p1.X >= p2.X && p2.X >= p3.X)) {
		return math.Abs(cubicScalarAt(p0.X, p1.X, p2.X, p3.X, t)-p0.X)
	}
	if p0.X == p1.X && p1.X == p2.X && p2.X == p3.X &&
		((p0.Y <= p1.Y && p1.Y <= p2.Y && p2.Y <= p3.Y) ||
			(p0.Y >= p1.Y && p1.Y >= p2.Y && p2.Y >= p3.Y)) {
		return math.Abs(cubicScalarAt(p0.Y, p1.Y, p2.Y, p3.Y, t)-p0.Y)
	}
	f:=func(x float64)float64{return m.cubicSpeed(p0,p1,p2,p3,x)}
	a,b:=0.0,t; mid:=(a+b)/2
	fa,fm,fb:=f(a),f(mid),f(b)
	whole:=(b-a)*(fa+4*fm+fb)/6
	var adaptive func(float64,float64,float64,float64,float64,float64,int)float64
	adaptive=func(a,b,fa,fm,fb,whole float64,depth int)float64{
		mid:=(a+b)/2; lm:=(a+mid)/2; rm:=(mid+b)/2
		fl,fr:=f(lm),f(rm)
		left:=(mid-a)*(fa+4*fl+fm)/6; right:=(b-mid)*(fm+4*fr+fb)/6
		if depth<=0||math.Abs(left+right-whole)<1e-8*math.Max(math.Abs(left+right),math.SmallestNonzeroFloat64) { return left+right+(left+right-whole)/15 }
		return adaptive(a,mid,fa,fl,fm,left,depth-1)+adaptive(mid,b,fm,fr,fb,right,depth-1)
	}
	return adaptive(a,b,fa,fm,fb,whole,14)
}
func cubicParameterAtLength(metric dashMetric,p0,p1,p2,p3 Point,distance,total float64)float64{
	if distance<=0{return 0};if distance>=total{return 1}
	lo,hi:=0.0,1.0
	for i:=0;i<64;i++{mid:=lo+(hi-lo)/2;if mid<=lo||mid>=hi{break};if metric.cubicLength(p0,p1,p2,p3,mid)<distance{lo=mid}else{hi=mid}}
	return (lo+hi)/2
}
func lerpPoint(a,b Point,t float64)Point{return Point{X:a.X+(b.X-a.X)*t,Y:a.Y+(b.Y-a.Y)*t}}
func cubicSplit(p0,p1,p2,p3 Point,t float64)([4]Point,[4]Point){
	p01:=lerpPoint(p0,p1,t);p12:=lerpPoint(p1,p2,t);p23:=lerpPoint(p2,p3,t)
	p012:=lerpPoint(p01,p12,t);p123:=lerpPoint(p12,p23,t);p0123:=lerpPoint(p012,p123,t)
	return [4]Point{p0,p01,p012,p0123},[4]Point{p0123,p123,p23,p3}
}
func cubicSubsegment(p0,p1,p2,p3 Point,t0,t1 float64)(Point,Point,Point,Point){
	if t0<=0 { if t1>=1{return p0,p1,p2,p3};left,_:=cubicSplit(p0,p1,p2,p3,t1);return left[0],left[1],left[2],left[3] }
	_,right:=cubicSplit(p0,p1,p2,p3,t0)
	if t1>=1{return right[0],right[1],right[2],right[3]}
	local:=(t1-t0)/(1-t0)
	left,_:=cubicSplit(right[0],right[1],right[2],right[3],local)
	return left[0],left[1],left[2],left[3]
}

// drawSegment rasterizes a stroked segment using PostScript line-cap values:
// 0 is butt, 1 is round, and 2 is square.
func (s *State) drawSegment(bounds image.Rectangle, a, b Point) {
	if !finite(a.X, a.Y, b.X, b.Y) { return }
	matrix := s.ctm
	if matrix == (Matrix{}) { matrix = Identity() }
	if matrix != Identity() && s.lineWidth > 0 {
		if inverse, ok := matrix.Inverse(); ok {
			s.drawSegmentAffine(bounds, a, b, matrix, inverse)
			return
		}
	}
	dx, dy := b.X-a.X, b.Y-a.Y
	lengthSquared := dx*dx + dy*dy
	radius := s.lineWidth / 2
	if radius == 0 { radius = 0.5 }
	extension := 0.0
	if s.lineCap != 0 { extension = radius }
	margin := radius + extension
	if !clipLine(&a, &b, float64(bounds.Min.X)-margin, float64(bounds.Min.Y)-margin, float64(bounds.Max.X-1)+margin, float64(bounds.Max.Y-1)+margin) {
		return
	}
	dx, dy = b.X-a.X, b.Y-a.Y
	lengthSquared = dx*dx + dy*dy
	left := int(math.Floor(math.Min(a.X, b.X) - extension - radius))
	right := int(math.Ceil(math.Max(a.X, b.X) + extension + radius))
	top := int(math.Floor(math.Min(a.Y, b.Y) - extension - radius))
	bottom := int(math.Ceil(math.Max(a.Y, b.Y) + extension + radius))
	if left < bounds.Min.X { left = bounds.Min.X }
	if right >= bounds.Max.X { right = bounds.Max.X - 1 }
	if top < bounds.Min.Y { top = bounds.Min.Y }
	if bottom >= bounds.Max.Y { bottom = bounds.Max.Y - 1 }
	for y := top; y <= bottom; y++ {
		for x := left; x <= right; x++ {
			px, py := float64(x)+0.5, float64(y)+0.5
			var distanceSquared float64
			if lengthSquared == 0 {
				if s.lineCap == 0 { continue }
				ox, oy := px-a.X, py-a.Y
				if s.lineCap == 2 {
					if math.Abs(ox) > radius || math.Abs(oy) > radius { continue }
					distanceSquared = 0
				} else { distanceSquared = ox*ox + oy*oy }
			} else {
				projection := ((px-a.X)*dx + (py-a.Y)*dy) / lengthSquared
				switch s.lineCap {
				case 0:
					if projection < 0 || projection > 1 { continue }
				case 2:
					extensionRatio := radius / math.Sqrt(lengthSquared)
					if projection < -extensionRatio || projection > 1+extensionRatio { continue }
				case 1:
					if projection < 0 { projection = 0 }
					if projection > 1 { projection = 1 }
				}
				nx, ny := a.X+projection*dx, a.Y+projection*dy
				ox, oy := px-nx, py-ny
				distanceSquared = ox*ox + oy*oy
			}
			if distanceSquared <= radius*radius && image.Pt(x, y).In(bounds) && s.clipContains(px, py) {
				s.surface.RGBA().SetRGBA(x, y, s.strokeColor)
			}
		}
	}
}

// withinSquaredRadius includes only a small floating-point neighborhood of
// the mathematical circle boundary. Inverse affine transforms can perturb an
// exact boundary sample by a handful of ULPs; a fixed absolute epsilon would
// disproportionately enlarge very small strokes.
func withinSquaredRadius(dx, dy, radius float64) bool {
	if !finite(dx, dy, radius) || radius < 0 {
		return false
	}
	distanceSquared := dx*dx + dy*dy
	radiusSquared := radius * radius
	if !finite(distanceSquared, radiusSquared) {
		return false
	}
	// radiusSquared is non-negative and finite, so its IEEE-754 bit pattern
	// increases monotonically with each representable value. Advancing the
	// boundary by 32 ULPs in one operation avoids a per-pixel loop in the
	// rasterizer's hot path while preserving the same inclusive tolerance.
	const maxFiniteFloatBits = uint64(0x7fefffffffffffff)
	limitBits := math.Float64bits(radiusSquared)
	if limitBits > maxFiniteFloatBits-32 {
		limitBits = maxFiniteFloatBits
	} else {
		limitBits += 32
	}
	return distanceSquared <= math.Float64frombits(limitBits)
}

// drawSegmentAffine evaluates stroke coverage in user space and maps the
// conservative stroke bounds through the active CTM. This preserves the
// direction-dependent width produced by non-uniform scales and shears.
func (s *State) drawSegmentAffine(bounds image.Rectangle, deviceA, deviceB Point, matrix, inverse Matrix) {
	a, b := inverse.Transform(deviceA), inverse.Transform(deviceB)
	if !finite(a.X, a.Y, b.X, b.Y) {
		return
	}
	dx, dy := b.X-a.X, b.Y-a.Y
	lengthSquared := dx*dx + dy*dy
	capRadius := s.lineWidth / 2
	coverageRadius := capRadius

	// This backend samples one point per device pixel and has no coverage
	// antialiasing. Preserve very thin affine strokes with a half-pixel
	// minimum radius in the segment's device-space normal direction. Keep
	// this sampling adjustment separate from the geometric cap extension.
	if lengthSquared > 0 && coverageRadius > 0 {
		length := math.Sqrt(lengthSquared)
		normalX, normalY := -dy/length, dx/length
		normalScale := math.Hypot(matrix.A*normalX+matrix.C*normalY, matrix.B*normalX+matrix.D*normalY)
		if normalScale > 0 && finite(normalScale) && coverageRadius*normalScale < 0.5 {
			minimumRadius := 0.5000001 / normalScale
			if finite(minimumRadius) {
				coverageRadius = minimumRadius
			}
		}
	}
	extension := 0.0
	if s.lineCap != 0 {
		extension = capRadius
	}
	margin := coverageRadius + extension
	corners := [4]Point{
		matrix.Transform(Point{X: math.Min(a.X, b.X) - margin, Y: math.Min(a.Y, b.Y) - margin}),
		matrix.Transform(Point{X: math.Max(a.X, b.X) + margin, Y: math.Min(a.Y, b.Y) - margin}),
		matrix.Transform(Point{X: math.Max(a.X, b.X) + margin, Y: math.Max(a.Y, b.Y) + margin}),
		matrix.Transform(Point{X: math.Min(a.X, b.X) - margin, Y: math.Max(a.Y, b.Y) + margin}),
	}
	minX, maxX, minY, maxY := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
	for _, p := range corners {
		if !finite(p.X, p.Y) {
			return
		}
		minX, maxX = math.Min(minX, p.X), math.Max(maxX, p.X)
		minY, maxY = math.Min(minY, p.Y), math.Max(maxY, p.Y)
	}
	if maxX < float64(bounds.Min.X) || minX > float64(bounds.Max.X-1) ||
		maxY < float64(bounds.Min.Y) || minY > float64(bounds.Max.Y-1) {
		return
	}
	left := int(math.Max(float64(bounds.Min.X), math.Floor(minX)))
	right := int(math.Min(float64(bounds.Max.X-1), math.Ceil(maxX)))
	top := int(math.Max(float64(bounds.Min.Y), math.Floor(minY)))
	bottom := int(math.Min(float64(bounds.Max.Y-1), math.Ceil(maxY)))
	for y := top; y <= bottom; y++ {
		for x := left; x <= right; x++ {
			device := Point{X: float64(x) + 0.5, Y: float64(y) + 0.5}
			p := inverse.Transform(device)
			if !finite(p.X, p.Y) {
				continue
			}
			if lengthSquared == 0 {
				if s.lineCap == 0 {
					continue
				}
				ox, oy := p.X-a.X, p.Y-a.Y
				if s.lineCap == 2 {
					if math.Abs(ox) > capRadius || math.Abs(oy) > capRadius {
						continue
					}
					if s.clipContains(device.X, device.Y) {
						s.surface.RGBA().SetRGBA(x, y, s.strokeColor)
					}
				} else if ox*ox+oy*oy <= capRadius*capRadius {
					if s.clipContains(device.X, device.Y) {
						s.surface.RGBA().SetRGBA(x, y, s.strokeColor)
					}
				}
				continue
			}

			projection := ((p.X-a.X)*dx + (p.Y-a.Y)*dy) / lengthSquared
			switch s.lineCap {
			case 0: // Butt: no extension beyond either endpoint.
				// The endpoints are transformed to device space and inverted
				// again above. Ignore only the resulting floating-point noise
				// when a sample lies exactly on an endpoint.
				const endpointTolerance = 32 * 2.220446049250313e-16
				if projection < -endpointTolerance || projection > 1+endpointTolerance {
					continue
				}
				projection = math.Max(0, math.Min(1, projection))
			case 2: // Square: extend longitudinally, but measure width normal to the segment.
				extensionRatio := capRadius / math.Sqrt(lengthSquared)
				if projection < -extensionRatio || projection > 1+extensionRatio {
					continue
				}
				normalDistance := ((p.X-a.X)*dy - (p.Y-a.Y)*dx) / math.Sqrt(lengthSquared)
				if normalDistance*normalDistance <= coverageRadius*coverageRadius &&
					s.clipContains(device.X, device.Y) {
					s.surface.RGBA().SetRGBA(x, y, s.strokeColor)
				}
				continue
			case 1: // Round: preserve the true longitudinal cap radius while
				// allowing only the normal sampling radius to grow.
				if projection < 0 || projection > 1 {
					endpoint := a
					if projection > 1 {
						endpoint = b
					}
					ox, oy := p.X-endpoint.X, p.Y-endpoint.Y
					length := math.Sqrt(lengthSquared)
					tangent := (ox*dx + oy*dy) / length
					normal := (ox*dy - oy*dx) / length
					if capRadius <= 0 || coverageRadius <= 0 ||
						(tangent/capRadius)*(tangent/capRadius)+(normal/coverageRadius)*(normal/coverageRadius) > 1 {
						continue
					}
					if s.clipContains(device.X, device.Y) {
						s.surface.RGBA().SetRGBA(x, y, s.strokeColor)
					}
					continue
				}
			}
			if projection < 0 {
				projection = 0
			} else if projection > 1 {
				projection = 1
			}
			nx, ny := a.X+projection*dx, a.Y+projection*dy
			ox, oy := p.X-nx, p.Y-ny
			// Inverse-mapping a device pixel center can move an exact
			// user-space stroke boundary a few ULPs outside its radius.
			if withinSquaredRadius(ox, oy, coverageRadius) &&
				s.clipContains(device.X, device.Y) {
				s.surface.RGBA().SetRGBA(x, y, s.strokeColor)
			}
		}
	}
}

// drawJoinAffine constructs the join in user space, where line width and
// miter limits are defined, then transforms the resulting geometry to device
// space. Round joins are evaluated by inverse-mapping device pixel centers.
// affineMiterVector returns the outer miter offset in half-width units.
// Keeping the calculation shared makes the inclusive miter-limit comparison
// testable at the exact floating-point value used by the rasterizer.
func affineMiterVector(a, vertex, b Point) (mx, my, ratio float64, ok bool) {
	d1x, d1y := vertex.X-a.X, vertex.Y-a.Y
	d2x, d2y := b.X-vertex.X, b.Y-vertex.Y
	l1, l2 := math.Hypot(d1x, d1y), math.Hypot(d2x, d2y)
	if !finite(l1, l2) || l1 == 0 || l2 == 0 {
		return 0, 0, 0, false
	}
	d1x, d1y = d1x/l1, d1y/l1
	d2x, d2y = d2x/l2, d2y/l2
	cross := d1x*d2y - d1y*d2x
	if !finite(cross) || math.Abs(cross) < 1e-12 {
		return 0, 0, 0, false
	}
	sign := 1.0
	if cross > 0 {
		sign = -1
	}
	n1x, n1y := sign*-d1y, sign*d1x
	n2x, n2y := sign*-d2y, sign*d2x
	dot := n1x*n2x + n1y*n2y
	denom := 1 + dot
	if !finite(denom) || denom <= 1e-12 {
		return 0, 0, 0, false
	}
	mx, my = (n1x+n2x)/denom, (n1y+n2y)/denom
	ratio = math.Hypot(mx, my)
	if !finite(mx, my, ratio) {
		return 0, 0, 0, false
	}
	return mx, my, ratio, true
}

func (s *State) drawJoinAffine(bounds image.Rectangle, deviceA, deviceVertex, deviceB Point, matrix, inverse Matrix) {
	a, vertex, b := inverse.Transform(deviceA), inverse.Transform(deviceVertex), inverse.Transform(deviceB)
	if !finite(a.X,a.Y,vertex.X,vertex.Y,b.X,b.Y) { return }
	d1x,d1y:=vertex.X-a.X,vertex.Y-a.Y
	d2x,d2y:=b.X-vertex.X,b.Y-vertex.Y
	l1,l2:=math.Hypot(d1x,d1y),math.Hypot(d2x,d2y)
	if l1==0 || l2==0 { return }
	d1x,d1y=d1x/l1,d1y/l1
	d2x,d2y=d2x/l2,d2y/l2
	cross:=d1x*d2y-d1y*d2x
	if math.Abs(cross)<1e-12 { return }
	r:=s.lineWidth/2
	if r==0 { r=0.5 }
	if s.lineJoin==1 {
		s.drawJoinDiskAffine(bounds,vertex,r,inverse)
		return
	}
	sign:=1.0
	if cross>0 { sign=-1 }
	n1x,n1y:=sign*-d1y,sign*d1x
	n2x,n2y:=sign*-d2y,sign*d2x
	p1:=matrix.Transform(Point{vertex.X+n1x*r,vertex.Y+n1y*r})
	p2:=matrix.Transform(Point{vertex.X+n2x*r,vertex.Y+n2y*r})
	p3:=matrix.Transform(vertex)
	if s.lineJoin==0 {
		if mx, my, ratio, ok := affineMiterVector(a, vertex, b); ok && ratio <= s.MiterLimit() {
			p3 = matrix.Transform(Point{vertex.X + mx*r, vertex.Y + my*r})
		}
	}
	if finite(p1.X,p1.Y,p2.X,p2.Y,p3.X,p3.Y) { s.fillJoinTriangle(bounds,p1,p2,p3) }
}

func (s *State) drawJoinDiskAffine(bounds image.Rectangle, center Point, radius float64, inverse Matrix) {
	matrix:=s.ctm
	corners:=[4]Point{
		matrix.Transform(Point{center.X-radius,center.Y-radius}),
		matrix.Transform(Point{center.X+radius,center.Y-radius}),
		matrix.Transform(Point{center.X+radius,center.Y+radius}),
		matrix.Transform(Point{center.X-radius,center.Y+radius}),
	}
	minX,minY,maxX,maxY:=math.Inf(1),math.Inf(1),math.Inf(-1),math.Inf(-1)
	for _,p:=range corners {
		if !finite(p.X,p.Y) { return }
		minX,minY=math.Min(minX,p.X),math.Min(minY,p.Y)
		maxX,maxY=math.Max(maxX,p.X),math.Max(maxY,p.Y)
	}
	if maxX<float64(bounds.Min.X)||minX>float64(bounds.Max.X-1)||maxY<float64(bounds.Min.Y)||minY>float64(bounds.Max.Y-1){return}
	left:=int(math.Max(float64(bounds.Min.X),math.Floor(minX)))
	right:=int(math.Min(float64(bounds.Max.X-1),math.Ceil(maxX)))
	top:=int(math.Max(float64(bounds.Min.Y),math.Floor(minY)))
	bottom:=int(math.Min(float64(bounds.Max.Y-1),math.Ceil(maxY)))
	for y:=top;y<=bottom;y++ { for x:=left;x<=right;x++ {
		px,py:=float64(x)+0.5,float64(y)+0.5
		if !s.clipContains(px,py) { continue }
		p:=inverse.Transform(Point{px,py})
		dx,dy:=p.X-center.X,p.Y-center.Y
		// Keep the circular boundary inclusive without applying a fixed
		// absolute epsilon to small user-space radii.
		if withinSquaredRadius(dx, dy, radius) { s.surface.RGBA().SetRGBA(x,y,s.strokeColor) }
	} }
}

// drawJoin paints the outer join wedge at a connected pair of segments.
// The PostScript miter limit defaults to 10, with over-limit miters beveling.
func (s *State) drawJoin(bounds image.Rectangle, a, vertex, b Point) {
	if s.lineWidth < 0 || !finite(a.X,a.Y,vertex.X,vertex.Y,b.X,b.Y) { return }
	matrix := s.ctm
	if matrix == (Matrix{}) { matrix = Identity() }
	// A PostScript zero-width stroke is a device-space hairline. Its segment
	// rasterizer uses a half-pixel device radius, so keep its joins in device
	// coordinates too instead of inverse-mapping a zero user-space width.
	if s.lineWidth > 0 && matrix != Identity() {
		if inverse, ok := matrix.Inverse(); ok {
			s.drawJoinAffine(bounds, a, vertex, b, matrix, inverse)
			return
		}
	}
	d1x,d1y:=vertex.X-a.X,vertex.Y-a.Y
	d2x,d2y:=b.X-vertex.X,b.Y-vertex.Y
	l1,l2:=math.Hypot(d1x,d1y),math.Hypot(d2x,d2y)
	if l1==0 || l2==0 { return }
	d1x,d1y=d1x/l1,d1y/l1
	d2x,d2y=d2x/l2,d2y/l2
	cross:=d1x*d2y-d1y*d2x
	if math.Abs(cross)<1e-12 { return }
	r:=s.lineWidth/2
	if r==0 { r=0.5 }
	if s.lineJoin==1 { s.drawJoinDisk(bounds,vertex,r); return }
	sign:=1.0
	if cross>0 { sign=-1 }
	n1x,n1y:=sign*-d1y,sign*d1x
	n2x,n2y:=sign*-d2y,sign*d2x
	p1:=Point{vertex.X+n1x*r,vertex.Y+n1y*r}
	p2:=Point{vertex.X+n2x*r,vertex.Y+n2y*r}
	p3:=vertex
	if s.lineJoin==0 {
		dot:=n1x*n2x+n1y*n2y
		denom:=1+dot
		if denom>1e-12 {
			mx,my:=(n1x+n2x)/denom,(n1y+n2y)/denom
			if math.Hypot(mx,my)<=s.MiterLimit() {
				p3=Point{vertex.X+mx*r,vertex.Y+my*r}
			}
		}
	}
	s.fillJoinTriangle(bounds,p1,p2,p3)
}

func (s *State) drawJoinDisk(bounds image.Rectangle, center Point, radius float64) {
	minX,maxX:=center.X-radius,center.X+radius
	minY,maxY:=center.Y-radius,center.Y+radius
	if maxX<float64(bounds.Min.X)||minX>float64(bounds.Max.X-1)||maxY<float64(bounds.Min.Y)||minY>float64(bounds.Max.Y-1){return}
	left:=int(math.Max(float64(bounds.Min.X),math.Floor(minX)))
	right:=int(math.Min(float64(bounds.Max.X-1),math.Ceil(maxX)))
	top:=int(math.Max(float64(bounds.Min.Y),math.Floor(minY)))
	bottom:=int(math.Min(float64(bounds.Max.Y-1),math.Ceil(maxY)))
	for y:=top;y<=bottom;y++ { for x:=left;x<=right;x++ {
		px,py:=float64(x)+0.5,float64(y)+0.5
		dx,dy:=px-center.X,py-center.Y
		if dx*dx+dy*dy<=radius*radius && s.clipContains(px,py) { s.surface.RGBA().SetRGBA(x,y,s.strokeColor) }
	} }
}

func (s *State) fillJoinTriangle(bounds image.Rectangle,a,b,c Point) {
	minXF,maxXF:=math.Min(a.X,math.Min(b.X,c.X)),math.Max(a.X,math.Max(b.X,c.X))
	minYF,maxYF:=math.Min(a.Y,math.Min(b.Y,c.Y)),math.Max(a.Y,math.Max(b.Y,c.Y))
	if maxXF<float64(bounds.Min.X)||minXF>float64(bounds.Max.X-1)||maxYF<float64(bounds.Min.Y)||minYF>float64(bounds.Max.Y-1){return}
	minX:=int(math.Max(float64(bounds.Min.X),math.Floor(minXF)))
	maxX:=int(math.Min(float64(bounds.Max.X-1),math.Ceil(maxXF)))
	minY:=int(math.Max(float64(bounds.Min.Y),math.Floor(minYF)))
	maxY:=int(math.Min(float64(bounds.Max.Y-1),math.Ceil(maxYF)))
	orient:=func(p,q,r Point)float64{return (q.X-p.X)*(r.Y-p.Y)-(q.Y-p.Y)*(r.X-p.X)}
	area:=orient(a,b,c);if math.Abs(area)<1e-12{return}
	for y:=minY;y<=maxY;y++ {for x:=minX;x<=maxX;x++ {
		p:=Point{float64(x)+0.5,float64(y)+0.5}
		u,v,w:=orient(a,b,p),orient(b,c,p),orient(c,a,p)
		if (u>=-1e-9&&v>=-1e-9&&w>=-1e-9)||(u<=1e-9&&v<=1e-9&&w<=1e-9) {
			if s.clipContains(p.X,p.Y){s.surface.RGBA().SetRGBA(x,y,s.strokeColor)}
		}
	}}
}

func clipLine(a,b *Point,xmin,ymin,xmax,ymax float64)bool{
	dx,dy:=b.X-a.X,b.Y-a.Y;t0,t1:=0.0,1.0
	p:=[4]float64{-dx,dx,-dy,dy}; q:=[4]float64{a.X-xmin,xmax-a.X,a.Y-ymin,ymax-a.Y}
	for i:=0;i<4;i++{if p[i]==0{if q[i]<0{return false};continue};r:=q[i]/p[i];if p[i]<0{if r>t1{return false};if r>t0{t0=r}}else{if r<t0{return false};if r<t1{t1=r}}}
	orig:=*a;a.X=orig.X+t0*dx;a.Y=orig.Y+t0*dy;b.X=orig.X+t1*dx;b.Y=orig.Y+t1*dy;return true
}

// RectFill fills an axis-aligned rectangle in user space and consumes the current path.
func (s *State) RectFill(x, y, width, height float64) error {
	return s.RectFillMany([][4]float64{{x, y, width, height}})
}

// RectFillMany fills one or more rectangles as a single nonzero-winding path.
// All user-space rectangle coordinates are validated before the current path
// is replaced, so malformed input cannot partially construct a new path.
func (s *State) RectFillMany(rectangles [][4]float64) error {
	if s == nil || s.surface == nil || s.surface.RGBA() == nil {
		return ErrNilSurface
	}

	// Stage every contour in device space before replacing the current path.
	// A finite user-space rectangle can still overflow when transformed by
	// the current CTM; a late failure must not leave a partial rectangle path.
	path := make([]Subpath, 0, len(rectangles))
	for _, rectangle := range rectangles {
		x, y, width, height := rectangle[0], rectangle[1], rectangle[2], rectangle[3]
		if !finite(x, y, width, height) || !finite(x+width, y+height) {
			return ErrInvalidNumber
		}
		// Normalize negative dimensions so every contour has the same winding.
		left, right := math.Min(x, x+width), math.Max(x, x+width)
		bottom, top := math.Min(y, y+height), math.Max(y, y+height)
		corners := [4]Point{
			s.ctm.Transform(Point{X: left, Y: bottom}),
			s.ctm.Transform(Point{X: right, Y: bottom}),
			s.ctm.Transform(Point{X: right, Y: top}),
			s.ctm.Transform(Point{X: left, Y: top}),
		}
		for _, point := range corners {
			if !finite(point.X, point.Y) {
				return ErrInvalidNumber
			}
		}
		path = append(path, Subpath{
			Points: corners[:],
			Segments: []PathSegment{
				{Command: PathSegmentLine, End: corners[1]},
				{Command: PathSegmentLine, End: corners[2]},
				{Command: PathSegmentLine, End: corners[3]},
			},
			Closed: true,
		})
	}

	// Replace the path only after all rectangles have passed validation.
	s.path = path
	s.current = len(path) - 1
	return s.Fill()
}

// RectStroke replaces the current path with a rectangle and strokes its
// outline using the active line width, cap, join, dash, color, and clipping state.
func (s *State) RectStroke(x, y, width, height float64) error {
	return s.RectStrokeMany([][4]float64{{x, y, width, height}})
}

// RectStrokeMany replaces the current path with multiple closed rectangular
// contours and strokes them in one paint operation. All rectangle coordinates
// are validated before the current path is replaced.
func (s *State) RectStrokeMany(rectangles [][4]float64) error {
	if s == nil || s.surface == nil || s.surface.RGBA() == nil {
		return ErrNilSurface
	}

	// Stage the complete device-space path before replacing the current path.
	// Finite user coordinates and a finite CTM can still overflow on transform.
	path := make([]Subpath, 0, len(rectangles))
	for _, rectangle := range rectangles {
		x, y, width, height := rectangle[0], rectangle[1], rectangle[2], rectangle[3]
		if !finite(x, y, width, height) || !finite(x+width, y+height) {
			return ErrInvalidNumber
		}
		corners := [4]Point{
			s.ctm.Transform(Point{X: x, Y: y}),
			s.ctm.Transform(Point{X: x + width, Y: y}),
			s.ctm.Transform(Point{X: x + width, Y: y + height}),
			s.ctm.Transform(Point{X: x, Y: y + height}),
		}
		for _, point := range corners {
			if !finite(point.X, point.Y) {
				return ErrInvalidNumber
			}
		}
		path = append(path, Subpath{
			Points: corners[:],
			Segments: []PathSegment{
				{Command: PathSegmentLine, End: corners[1]},
				{Command: PathSegmentLine, End: corners[2]},
				{Command: PathSegmentLine, End: corners[3]},
			},
			Closed: true,
		})
	}

	// Replace the path only after every contour has been validated.
	s.path = path
	s.current = len(path) - 1
	return s.Stroke()
}

// RectStrokeManyWithMatrix strokes rectangles without modifying the current path.
// Rectangle geometry is transformed by the existing CTM; the optional matrix is
// concatenated only for the stroke, so it affects line parameters and dashing.
func (s *State) RectStrokeManyWithMatrix(rectangles [][4]float64, matrix Matrix) error {
	if s == nil || s.surface == nil || s.surface.RGBA() == nil {
		return ErrNilSurface
	}
	strokeCTM := s.ctm.Multiply(matrix)
	if !finite(strokeCTM.A, strokeCTM.B, strokeCTM.C, strokeCTM.D, strokeCTM.TX, strokeCTM.TY) {
		return ErrInvalidNumber
	}
	// The optional rectstroke matrix transforms the stroke pen as well as
	// the dash lengths. Raster strokes use a scalar device-space width, so
	// approximate the matrix's area scale by the geometric mean of its
	// principal scales. Normalize before taking the determinant: multiplying
	// large finite coefficients directly can overflow even when the final
	// geometric-mean scale and stroke width are representable.
	matrixScale := math.Max(math.Max(math.Abs(matrix.A), math.Abs(matrix.B)),
		math.Max(math.Abs(matrix.C), math.Abs(matrix.D)))
	strokeWidth := 0.0
	if matrixScale > 0 && s.lineWidth > 0 {
		a, b := matrix.A/matrixScale, matrix.B/matrixScale
		c, d := matrix.C/matrixScale, matrix.D/matrixScale
		normalizedDeterminant := a*d - b*c
		penScale := math.Sqrt(math.Abs(normalizedDeterminant))
		// Combine all three positive factors with binary mantissas and
		// exponents. The matrix scale itself may exceed MaxFloat64 even
		// though multiplying it by a very small line width is representable.
		lineMantissa, lineExponent := math.Frexp(s.lineWidth)
		matrixMantissa, matrixExponent := math.Frexp(matrixScale)
		penMantissa, penExponent := math.Frexp(penScale)
		strokeWidth = math.Ldexp(lineMantissa*matrixMantissa*penMantissa,
			lineExponent+matrixExponent+penExponent)
	}
	if !finite(strokeWidth) {
		return ErrInvalidNumber
	}

	// Build the temporary rectangle path in the caller's original user space.
	path := make([]Subpath, 0, len(rectangles))
	for _, rectangle := range rectangles {
		x, y, width, height := rectangle[0], rectangle[1], rectangle[2], rectangle[3]
		if !finite(x, y, width, height) || !finite(x+width, y+height) {
			return ErrInvalidNumber
		}
		corners := [4]Point{
			s.ctm.Transform(Point{X: x, Y: y}),
			s.ctm.Transform(Point{X: x + width, Y: y}),
			s.ctm.Transform(Point{X: x + width, Y: y + height}),
			s.ctm.Transform(Point{X: x, Y: y + height}),
		}
		for _, point := range corners {
			if !finite(point.X, point.Y) {
				return ErrInvalidNumber
			}
		}
		path = append(path, Subpath{
			Points: corners[:],
			Segments: []PathSegment{
				{Command: PathSegmentLine, End: corners[1]},
				{Command: PathSegmentLine, End: corners[2]},
				{Command: PathSegmentLine, End: corners[3]},
			},
			Closed: true,
		})
	}

	originalPath, originalCurrent, originalCTM, originalLineWidth := s.path, s.current, s.ctm, s.lineWidth
	operationCount := len(s.operations)
	s.path, s.current, s.ctm, s.lineWidth = path, len(path)-1, strokeCTM, strokeWidth
	err := s.Stroke()
	if err == nil && len(s.operations) > operationCount {
		s.operations[len(s.operations)-1].VectorLineWidth = originalLineWidth
	}
	s.path, s.current, s.ctm, s.lineWidth = originalPath, originalCurrent, originalCTM, originalLineWidth
	return err
}

// Fill paints closed contours using PostScript's nonzero winding rule.
func (s *State) Fill() error { return s.fill(ClipNonZero) }

// FillEvenOdd paints closed contours using PostScript's even-odd rule.
func (s *State) FillEvenOdd() error { return s.fill(ClipEvenOdd) }

func (s *State) fill(rule ClipRule) error {
	if s == nil || s.surface == nil || s.surface.RGBA() == nil {
		return ErrNilSurface
	}
	if s.separationNoOutput { s.NewPath(); return nil }
	if len(s.path) > 0 {
		s.operations = append(s.operations, PaintOperation{
			Sequence: s.nextOperationSequence,
			Path: cloneSubpaths(s.path), ClipPaths: cloneClipPaths(s.clipPaths), Fill: true,
			FillRule: rule, StrokeColor: s.strokeColor, FillColor: s.fillColor, LineWidth: s.lineWidth,
		})
		s.nextOperationSequence++
	}

	bounds := s.surface.RGBA().Bounds()
	type intersection struct {
		x       float64
		winding int
	}
	edges := make([][2]Point, 0)
	for _, subpath := range s.path {
		if len(subpath.Points) < 3 {
			continue
		}
		for i := 0; i < len(subpath.Points); i++ {
			a, b := subpath.Points[i], subpath.Points[(i+1)%len(subpath.Points)]
			if a.Y != b.Y {
				edges = append(edges, [2]Point{a, b})
			}
		}
	}

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		scan := float64(y) + 0.5
		crossings := make([]intersection, 0, len(edges))
		for _, edge := range edges {
			a, b := edge[0], edge[1]
			if a.Y <= scan && b.Y > scan {
				x := a.X + (scan-a.Y)*(b.X-a.X)/(b.Y-a.Y)
				crossings = append(crossings, intersection{x: x, winding: 1})
			} else if b.Y <= scan && a.Y > scan {
				x := a.X + (scan-a.Y)*(b.X-a.X)/(b.Y-a.Y)
				crossings = append(crossings, intersection{x: x, winding: -1})
			}
		}
		sort.Slice(crossings, func(i, j int) bool { return crossings[i].x < crossings[j].x })

		winding := 0
		inside := false
		for i := 0; i < len(crossings); {
			crossingX := crossings[i].x
			next := i
			crossingCount := 0
			for next < len(crossings) && crossings[next].x == crossingX {
				winding += crossings[next].winding
				crossingCount++
				next++
			}
			if rule == ClipEvenOdd {
				if crossingCount%2 != 0 {
					inside = !inside
				}
			} else {
				inside = winding != 0
			}
			if inside && next < len(crossings) {
				nextX := crossings[next].x
				left := int(math.Ceil(crossingX - 0.5))
				right := int(math.Ceil(nextX-0.5)) - 1
				if left < bounds.Min.X {
					left = bounds.Min.X
				}
				if right >= bounds.Max.X {
					right = bounds.Max.X - 1
				}
				for x := left; x <= right; x++ {
					if s.clipContains(float64(x)+0.5, scan) {
						s.surface.RGBA().SetRGBA(x, y, s.fillColor)
					}
				}
			}
			i = next
		}
	}
	s.NewPath()
	return nil
}

func finite(values ...float64)bool{for _,v:=range values{if math.IsNaN(v)||math.IsInf(v,0){return false}};return true}
func absInt(v int)int{if v<0{return -v};return v}
