package graphics

import (
	"errors"
	"fmt"
	"image/color"
	"math"
)

// DeviceNAlternateSpace identifies the alternate device color space used by a
// DeviceN tint transform. The transform output is converted to the renderer's
// shared opaque RGB paint representation.
type DeviceNAlternateSpace uint8

const (
	DeviceNAlternateGray DeviceNAlternateSpace = iota + 1
	DeviceNAlternateRGB
	DeviceNAlternateCMYK
)

var (
	ErrInvalidDeviceNColorants = errors.New("graphics: invalid DeviceN colorant list")
	ErrInvalidDeviceNTintValues = errors.New("graphics: invalid DeviceN tint values")
	ErrInvalidDeviceNAlternate = errors.New("graphics: unsupported DeviceN alternate color space")
	ErrInvalidDeviceNTintTransform = errors.New("graphics: invalid DeviceN tint transform")
)

// DeviceNTintTransform maps one tint value per declared colorant to the
// components of the DeviceN alternate color space. Input values are copied
// before the callback is invoked. A /None colorant remains an input position:
// it is not removed or compacted before evaluating the transform.
type DeviceNTintTransform func(tints []float64) ([]float64, error)

// SeparationTintTransform maps one tint value to the components of the
// declared alternate device color space.
type SeparationTintTransform func(tint float64) ([]float64, error)

// SeparationColorSpace is an immutable-by-copy description of a selected
// Separation color space. Its tint transform is invoked by SetColor.
// SeparationTintInstruction is one validated instruction in the restricted,
// serializable PostScript TintTransform subset. Exactly one of Operator or
// IsNumber is used for each instruction.
type SeparationTintInstruction struct {
	Operator string
	Number float64
	IsNumber bool
}

type SeparationColorSpace struct {
	Colorant string
	Alternate DeviceNAlternateSpace
	TintTransform SeparationTintTransform
	TintProgram []SeparationTintInstruction
	TintProgramAvailable bool
}

var ErrInvalidSeparationColorant = errors.New("graphics: invalid Separation colorant")

// SetSeparationColorSpace selects a Separation color space for subsequent
// SetColor calls. The descriptor is copied into the graphics state and is
// included in gsave/grestore snapshots.
func (s *State) SetSeparationColorSpace(colorant string, alternate DeviceNAlternateSpace, transform SeparationTintTransform) error {
	if s == nil {
		return ErrNilSurface
	}
	if colorant == "" || colorant == "All" {
		return ErrInvalidSeparationColorant
	}
	if transform == nil {
		return ErrInvalidDeviceNTintTransform
	}
	switch alternate {
	case DeviceNAlternateGray, DeviceNAlternateRGB, DeviceNAlternateCMYK:
	default:
		return ErrInvalidDeviceNAlternate
	}
	s.deviceNColorSpace = nil
	s.separationColorSpace = &SeparationColorSpace{
		Colorant: colorant,
		Alternate: alternate,
		TintTransform: transform,
	}
	s.separationNoOutput = colorant == "None"
	return nil
}

// CurrentSeparationColorSpace returns a copy of the selected Separation
// descriptor. The callback itself is shared and must not be mutated.
func (s *State) CurrentSeparationColorSpace() (SeparationColorSpace, bool) {
	if s == nil || s.separationColorSpace == nil {
		return SeparationColorSpace{}, false
	}
	descriptor := *s.separationColorSpace
	descriptor.TintProgram = append([]SeparationTintInstruction(nil), s.separationColorSpace.TintProgram...)
	return descriptor, true
}

// SetSeparationColorSpaceProgram selects a Separation descriptor and retains
// the validated restricted TintTransform instructions for currentcolorspace.
// The callback remains the execution implementation; the copied program is
// used only to reconstruct the PostScript color-space array.
func (s *State) SetSeparationColorSpaceProgram(colorant string, alternate DeviceNAlternateSpace, transform SeparationTintTransform, program []SeparationTintInstruction) error {
	if err := s.SetSeparationColorSpace(colorant, alternate, transform); err != nil {
		return err
	}
	s.separationColorSpace.TintProgram = append([]SeparationTintInstruction(nil), program...)
	s.separationColorSpace.TintProgramAvailable = true
	return nil
}

// SetSeparationColor evaluates a single-colorant Separation tint transform
// and applies its alternate device color to subsequent stroke and fill
// operations. The tint is validated by the same bounded DeviceN path, and the
// callback is invoked only after colorant, tint, alternate-space, and callback
// validation. The special /None colorant suppresses subsequent painting and
// never invokes the callback; /All is currently unsupported.
func (s *State) SetSeparationColor(colorant string, tint float64, alternate DeviceNAlternateSpace, transform SeparationTintTransform) error {
	if s == nil {
		return ErrNilSurface
	}
	if colorant == "" || colorant == "All" {
		return ErrInvalidSeparationColorant
	}
	if colorant == "None" {
		if math.IsNaN(tint) || math.IsInf(tint, 0) || tint < 0 || tint > 1 { return ErrInvalidDeviceNTintValues }
		s.deviceNColorSpace = nil
		s.separationColorSpace = nil
		s.separationNoOutput = true
		return nil
	}
	if transform == nil {
		return ErrInvalidDeviceNTintTransform
	}
	err := s.SetDeviceNColor([]string{colorant}, []float64{tint}, alternate, func(tints []float64) ([]float64, error) {
		if len(tints) != 1 {
			return nil, ErrInvalidDeviceNTintTransform
		}
		return transform(tints[0])
	})
	if err != nil {
		return err
	}
	s.separationNoOutput = false
	return nil
}

// SetDeviceNColor evaluates a DeviceN tint transform and applies its alternate
// device color to subsequent stroke and fill operations. Repeated "None"
// colorant names are permitted and retain their input positions when ordinary
// colorants are present. An all-"None" list suppresses output without invoking
// transform. Other duplicate names and "All" are rejected. The receiver's
// paint colors are changed only after the complete transform output validates.
func (s *State) SetDeviceNColor(colorants []string, tints []float64, alternate DeviceNAlternateSpace, transform DeviceNTintTransform) error {
	return s.setDeviceNColor(colorants, tints, alternate, transform, false)
}

// setDeviceNColor optionally corrects DeviceN image quantization in its final
// output channel space. RGB and CMYK alternates need different correction
// magnitudes, while ordinary paint operations retain standard quantization.
func (s *State) setDeviceNColor(colorants []string, tints []float64, alternate DeviceNAlternateSpace, transform DeviceNTintTransform, correctDeviceNImageRounding bool) error {
	if s == nil {
		return ErrNilSurface
	}
	if len(colorants) == 0 || len(colorants) > 16 || len(tints) != len(colorants) {
		return ErrInvalidDeviceNColorants
	}
	seen := make(map[string]struct{}, len(colorants))
	allNone := true
	for _, name := range colorants {
		if name == "" || name == "All" {
			return ErrInvalidDeviceNColorants
		}
		if name == "None" {
			continue
		}
		allNone = false
		if _, exists := seen[name]; exists {
			return ErrInvalidDeviceNColorants
		}
		seen[name] = struct{}{}
	}
	for _, tint := range tints {
		if math.IsNaN(tint) || math.IsInf(tint, 0) || tint < 0 || tint > 1 {
			return ErrInvalidDeviceNTintValues
		}
	}

	outputComponents := 0
	switch alternate {
	case DeviceNAlternateGray:
		outputComponents = 1
	case DeviceNAlternateRGB:
		outputComponents = 3
	case DeviceNAlternateCMYK:
		outputComponents = 4
	default:
		return ErrInvalidDeviceNAlternate
	}
	if transform == nil {
		return ErrInvalidDeviceNTintTransform
	}
	if allNone {
		s.separationNoOutput = true
		return nil
	}

	input := append([]float64(nil), tints...)
	output, err := transform(input)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidDeviceNTintTransform, err)
	}
	if len(output) != outputComponents {
		return ErrInvalidDeviceNTintTransform
	}
	for _, component := range output {
		if math.IsNaN(component) || math.IsInf(component, 0) || component < 0 || component > 1 {
			return ErrInvalidDeviceNTintTransform
		}
	}

	var paintErr error
	switch alternate {
	case DeviceNAlternateGray:
		if correctDeviceNImageRounding {
			// Match the shared image Decode path's half-step handling without
			// changing ordinary DeviceN gray paint quantization.
			value := uint8(math.Round(math.Nextafter(output[0]*255, math.Inf(1))))
			paint := color.RGBA{R: value, G: value, B: value, A: 255}
			s.strokeColor = paint
			s.fillColor = paint
		} else {
			paintErr = s.SetGray(output[0])
		}
	case DeviceNAlternateRGB:
		if correctDeviceNImageRounding {
			// Decode interpolation can place an exact RGB half-step one ULP
			// below the tie. Bias only the image-local DeviceN result, not
			// ordinary SetDeviceNColor/SetRGB paint operations.
			quantize := func(component float64) uint8 {
				scaled := component * 255
				scaled = math.Nextafter(scaled, math.Inf(1))
				return uint8(math.Round(scaled))
			}
			paint := color.RGBA{
				R: quantize(output[0]),
				G: quantize(output[1]),
				B: quantize(output[2]),
				A: 255,
			}
			s.strokeColor = paint
			s.fillColor = paint
		} else {
			paintErr = s.SetRGB(output[0], output[1], output[2])
		}
	case DeviceNAlternateCMYK:
		if correctDeviceNImageRounding {
			black := output[3]
			quantize := func(component float64) uint8 {
				value := 1 - (component*(1-black) + black)
				// The subtractive conversion can leave an exact half-step
				// several ULPs below its mathematical value. Correct after
				// scaling, in the same numeric domain used by SetRGB's
				// half-away-from-zero quantizer.
				scaled := value * 255
				// Decode interpolation and the subtractive CMYK conversion each
				// introduce rounding. A mathematically exact half-step can
				// therefore land several representable values below the tie.
				// Nudge only this image-local quantization path by three ULPs;
				// ordinary CMYK/DeviceN color setting keeps standard rounding.
				for range 3 {
					scaled = math.Nextafter(scaled, math.Inf(1))
				}
				return uint8(math.Round(scaled))
			}
			paint := color.RGBA{
				R: quantize(output[0]),
				G: quantize(output[1]),
				B: quantize(output[2]),
				A: 255,
			}
			s.strokeColor = paint
			s.fillColor = paint
		} else {
			paintErr = s.SetCMYK(output[0], output[1], output[2], output[3])
		}
	default:
		return ErrInvalidDeviceNAlternate
	}
	if paintErr != nil {
		return paintErr
	}
	s.separationNoOutput = false
	return nil
}

 
// DeviceNColorSpace is an immutable-by-copy description of a selected
// PostScript DeviceN color space. Colorant order is significant because it
// determines the corresponding setcolor tint operand positions.
type DeviceNColorSpace struct {
	Colorants []string
	Alternate DeviceNAlternateSpace
	TintTransform DeviceNTintTransform
	TintProgram []SeparationTintInstruction
	TintProgramAvailable bool
}

func cloneDeviceNColorSpace(descriptor *DeviceNColorSpace) *DeviceNColorSpace {
	if descriptor == nil { return nil }
	clone := *descriptor
	clone.Colorants = append([]string(nil), descriptor.Colorants...)
	clone.TintProgram = append([]SeparationTintInstruction(nil), descriptor.TintProgram...)
	return &clone
}

// SetDeviceNColorSpace selects a DeviceN color space for subsequent SetColor
// calls. It initializes the current color with a full tint (1.0) for every
// declared colorant, then retains the ordered descriptor in graphics-state
// snapshots and CurrentDeviceNColorSpace results. Repeated "None" entries are
// retained; a descriptor containing only "None" suppresses output. TintTransform
// must be pure.
func (s *State) SetDeviceNColorSpace(colorants []string, alternate DeviceNAlternateSpace, transform DeviceNTintTransform) error {
	return s.SetDeviceNColorSpaceProgram(colorants, alternate, transform, nil, false)
}

// SetDeviceNColorSpaceProgram selects DeviceN and optionally retains a
// serializable restricted TintTransform instruction sequence.
func (s *State) SetDeviceNColorSpaceProgram(colorants []string, alternate DeviceNAlternateSpace, transform DeviceNTintTransform, program []SeparationTintInstruction, programAvailable bool) error {
	if s == nil { return ErrNilSurface }
	// Snapshot caller-owned slices before invoking TintTransform: callbacks may
	// close over and mutate either input while the initial color is evaluated.
	descriptor := cloneDeviceNColorSpace(&DeviceNColorSpace{
		Colorants: colorants,
		Alternate: alternate,
		TintTransform: transform,
		TintProgram: program,
	})
	colorants = descriptor.Colorants
	program = descriptor.TintProgram
	if err := validateDeviceNColorSpaceDescriptor(*descriptor); err != nil {
		return err
	}
	allNone := true
	for _, name := range colorants {
		if name != "None" {
			allNone = false
			break
		}
	}
	if len(program) > 256 { return ErrInvalidDeviceNTintTransform }
	for _, instruction := range program {
		if instruction.IsNumber {
			if math.IsNaN(instruction.Number) || math.IsInf(instruction.Number, 0) { return ErrInvalidDeviceNTintTransform }
		} else {
			switch instruction.Operator {
			case "dup", "exch", "pop", "add", "sub", "mul", "div", "neg", "abs", "sqrt":
			default: return ErrInvalidDeviceNTintTransform
			}
		}
	}
	initialTints := make([]float64, len(colorants))
	for i := range initialTints { initialTints[i] = 1 }
	if err := s.SetDeviceNColor(colorants, initialTints, alternate, transform); err != nil { return err }
	s.deviceNColorSpace = &DeviceNColorSpace{
		Colorants: append([]string(nil), colorants...),
		Alternate: alternate,
		TintTransform: transform,
		TintProgram: append([]SeparationTintInstruction(nil), program...),
		TintProgramAvailable: programAvailable,
	}
	s.separationColorSpace = nil
	s.separationNoOutput = allNone
	return nil
}

// CurrentDeviceNColorSpace returns a defensive copy of the selected descriptor.
func (s *State) CurrentDeviceNColorSpace() (DeviceNColorSpace, bool) {
	if s == nil || s.deviceNColorSpace == nil { return DeviceNColorSpace{}, false }
	return *cloneDeviceNColorSpace(s.deviceNColorSpace), true
}
 
// validateDeviceNColorSpaceDescriptor validates the immutable image-local
// DeviceN metadata without executing its TintTransform. Image decoding must
// reject malformed descriptors even when a procedure-backed source reaches
// EOF before yielding a complete row.
func validateDeviceNColorSpaceDescriptor(descriptor DeviceNColorSpace) error {
	if len(descriptor.Colorants) == 0 || len(descriptor.Colorants) > 16 {
		return ErrInvalidDeviceNColorants
	}
	seen := make(map[string]struct{}, len(descriptor.Colorants))
	for _, name := range descriptor.Colorants {
		if name == "" || name == "All" {
			return ErrInvalidDeviceNColorants
		}
		if name == "None" {
			continue
		}
		if _, exists := seen[name]; exists {
			return ErrInvalidDeviceNColorants
		}
		seen[name] = struct{}{}
	}
	switch descriptor.Alternate {
	case DeviceNAlternateGray, DeviceNAlternateRGB, DeviceNAlternateCMYK:
	default:
		return ErrInvalidDeviceNAlternate
	}
	if descriptor.TintTransform == nil {
		return ErrInvalidDeviceNTintTransform
	}
	return nil
}
