package vm

import (
	"errors"
	"fmt"
	"image/color"
	"io"
	"math"

	"github.com/jilieryuyi/go-PostScript/graphics"
	"github.com/jilieryuyi/go-PostScript/raster"
	psobject "github.com/jilieryuyi/go-PostScript/object"
)

func registerGraphicsOperators(registry *OperatorRegistry) error {
	operators := []struct {
		name string
		fn OperatorFunc
	}{
		{"gsave", operatorGSave},
		{"findfont", operatorFindFont},
		{"scalefont", operatorScaleFont},
		{"makefont", operatorMakeFont},
		{"setfont", operatorSetFont},
		{"selectfont", operatorSelectFont},
		{"currentfont", operatorCurrentFont},
		{"stringwidth", operatorStringWidth},
		{"show", operatorShow},
		{"glyphshow", operatorGlyphShow},
		{"charpath", operatorCharPath},
		{"ashow", operatorAShow},
		{"widthshow", operatorWidthShow},
		{"awidthshow", operatorAWidthShow},
		{"xshow", operatorXShow},
		{"yshow", operatorYShow},
		{"xyshow", operatorXYShow},
		{"image", operatorImage},
		{"imagemask", operatorImageMask},
		{"colorimage", operatorColorImage},
		{"scale", operatorScale},
		{"translate", operatorTranslate},
		{"rotate", operatorRotate},
		{"concat", operatorConcat},
		{"currentmatrix", operatorCurrentMatrix},
		{"setmatrix", operatorSetMatrix},
		{"matrix", operatorMatrix},
		{"identmatrix", operatorIdentMatrix},
		{"defaultmatrix", operatorDefaultMatrix},
		{"initmatrix", operatorInitMatrix},
		{"transform", operatorTransform},
		{"itransform", operatorInverseTransform},
		{"dtransform", operatorDTransform},
		{"idtransform", operatorInverseDTransform},
		{"grestore", operatorGRestore},
		{"showpage", operatorShowPage},
		{"newpath", operatorNewPath},
		{"currentpoint", operatorCurrentPoint},
		{"pathbbox", operatorPathBBox},
		{"reversepath", operatorReversePath},
		{"moveto", operatorMoveTo},
		{"rmoveto", operatorRMoveTo},
		{"lineto", operatorLineTo},
		{"rlineto", operatorRLineTo},
		{"curveto", operatorCurveTo},
		{"rcurveto", operatorRCurveTo},
		{"arc", operatorArc},
		{"arcn", operatorArcNegative},
		{"arcto", operatorArcTo},
		{"flattenpath", operatorFlattenPath},
		{"closepath", operatorClosePath},
		{"stroke", operatorStroke},
		{"fill", operatorFill},
		{"eofill", operatorEOFill},
		{"clip", operatorClip},
		{"eoclip", operatorEOClip},
		{"initclip", operatorInitClip},
		{"setcolorspace", operatorSetColorSpace},
		{"currentcolorspace", operatorCurrentColorSpace},
		{"setcolor", operatorSetColor},
		{"setrgbcolor", operatorSetRGBColor},
		{"setcmykcolor", operatorSetCMYKColor},
		{"sethsbcolor", operatorSetHSBColor},
		{"currenthsbcolor", operatorCurrentHSBColor},
		{"currentrgbcolor", operatorCurrentRGBColor},
		{"currentgray", operatorCurrentGray},
		{"currentcmykcolor", operatorCurrentCMYKColor},
		{"setgray", operatorSetGray},
		{"rectfill", operatorRectFill},
		{"rectclip", operatorRectClip},
		{"rectstroke", operatorRectStroke},
		{"setlinewidth", operatorSetLineWidth},
		{"setlinecap", operatorSetLineCap},
		{"setlinejoin", operatorSetLineJoin},
		{"setmiterlimit", operatorSetMiterLimit},
		{"setdash", operatorSetDash},
	}
	for _, entry := range operators {
		if err := registry.Register(entry.name, entry.fn); err != nil {
			return fmt.Errorf("vm: register graphics operator: %w", err)
		}
	}
	return nil
}

func graphicsState(context *ExecutionContext, operator string) (*graphics.State, error) {
	if context == nil || context.GraphicsState == nil {
		return nil, fmt.Errorf("vm: %s requires an attached graphics state", operator)
	}
	return context.GraphicsState, nil
}


var standardFontNames = map[string]struct{}{
	"Courier": {}, "Courier-Bold": {}, "Courier-Oblique": {}, "Courier-BoldOblique": {},
	"Helvetica": {}, "Helvetica-Bold": {}, "Helvetica-Oblique": {}, "Helvetica-BoldOblique": {},
	"Times-Roman": {}, "Times-Bold": {}, "Times-Italic": {}, "Times-BoldItalic": {},
	"Symbol": {}, "ZapfDingbats": {},
	"NimbusSans-Regular": {}, "NimbusSans-Bold": {}, "NimbusSans-Italic": {}, "NimbusSans-BoldItalic": {},
	"NimbusRoman-Regular": {}, "NimbusRoman-Bold": {}, "NimbusRoman-Italic": {}, "NimbusRoman-BoldItalic": {},
	"NimbusMonoPS-Regular": {}, "NimbusMonoPS-Bold": {}, "NimbusMonoPS-Italic": {}, "NimbusMonoPS-BoldItalic": {},
	"Arial": {}, "ArialMT": {}, "Arial-Bold": {}, "Arial-BoldMT": {},
	"Arial-Italic": {}, "Arial-ItalicMT": {}, "Arial-BoldItalic": {}, "Arial-BoldItalicMT": {},
	"TimesNewRoman": {}, "TimesNewRomanPSMT": {}, "TimesNewRomanPS-BoldMT": {},
	"TimesNewRomanPS-ItalicMT": {}, "TimesNewRomanPS-BoldItalicMT": {},
	"CourierNew": {}, "CourierNewPSMT": {}, "CourierNewPS-BoldMT": {},
	"CourierNewPS-ItalicMT": {}, "CourierNewPS-BoldItalicMT": {},
	"LiberationSans": {}, "LiberationSans-Regular": {}, "LiberationSans-Bold": {},
	"LiberationSans-Italic": {}, "LiberationSans-BoldItalic": {},
	"LiberationSerif": {}, "LiberationSerif-Regular": {}, "LiberationSerif-Bold": {},
	"LiberationSerif-Italic": {}, "LiberationSerif-BoldItalic": {},
	"LiberationMono": {}, "LiberationMono-Regular": {}, "LiberationMono-Bold": {},
	"LiberationMono-Italic": {}, "LiberationMono-BoldItalic": {},
}

func fontMatrixObject(matrix graphics.Matrix) psobject.Object {
	array := psobject.ArrayFrom([]psobject.Object{
		{Kind: psobject.RealKind, Value: matrix.A},
		{Kind: psobject.RealKind, Value: matrix.B},
		{Kind: psobject.RealKind, Value: matrix.C},
		{Kind: psobject.RealKind, Value: matrix.D},
		{Kind: psobject.RealKind, Value: matrix.TX},
		{Kind: psobject.RealKind, Value: matrix.TY},
	})
	return psobject.Object{Kind: psobject.ArrayKind, Value: array}
}

func fontDictionary(font graphics.Font) (*psobject.Dictionary, error) {
	// A PostScript font dictionary is an extensible dictionary, not a fixed
	// three-entry record. Leave room for document-defined font properties.
	dictionary, err := psobject.NewDictionary(64)
	if err != nil { return nil, err }
	nameKey := psobject.Object{Kind: psobject.LiteralNameKind, Value: "FontName"}
	matrixKey := psobject.Object{Kind: psobject.LiteralNameKind, Value: "FontMatrix"}
	typeKey := psobject.Object{Kind: psobject.LiteralNameKind, Value: "FontType"}
	name := psobject.Object{Kind: psobject.NameKind, Value: font.Name}
	if err := dictionary.Put(nameKey, name); err != nil { return nil, err }
	if err := dictionary.Put(matrixKey, fontMatrixObject(font.Matrix)); err != nil { return nil, err }
	if err := dictionary.Put(typeKey, psobject.Object{Kind: psobject.IntegerKind, Value: int64(1)}); err != nil { return nil, err }
	encoding := make([]psobject.Object, 256)
	for i, glyphName := range font.Encoding {
		if glyphName == "" {
			encoding[i] = psobject.Object{Kind: psobject.NullKind}
		} else {
			encoding[i] = psobject.Object{Kind: psobject.LiteralNameKind, Value: glyphName}
		}
	}
	if err := dictionary.Put(psobject.Object{Kind: psobject.LiteralNameKind, Value: "Encoding"}, psobject.Object{Kind: psobject.ArrayKind, Value: psobject.ArrayFrom(encoding)}); err != nil { return nil, err }
	return dictionary, nil
}

// fontDictionaryWithMatrix preserves font-specific dictionary entries while
// replacing only FontMatrix for scalefont and makefont.
func fontDictionaryWithMatrix(source *psobject.Dictionary, matrix graphics.Matrix) (*psobject.Dictionary, error) {
	if source == nil { return nil, postScriptLanguageError(ErrTypeCheck, "font transformation requires a font dictionary") }
	// Preserve spare capacity as well as entries so the result remains extensible.
	dictionary, err := psobject.NewDictionary(source.Capacity())
	if err != nil { return nil, err }
	if err := dictionary.CopyFrom(source); err != nil { return nil, err }
	if err := dictionary.Put(psobject.Object{Kind: psobject.LiteralNameKind, Value: "FontMatrix"}, fontMatrixObject(matrix)); err != nil {
		return nil, err
	}
	return dictionary, nil
}

func fontFromDictionary(value psobject.Object) (graphics.Font, error) {
	if value.Kind != psobject.DictionaryKind { return graphics.Font{}, postScriptLanguageError(ErrTypeCheck, "font operand must be a dictionary") }
	dictionary, ok := value.Value.(*psobject.Dictionary)
	if !ok || dictionary == nil { return graphics.Font{}, postScriptLanguageError(ErrTypeCheck, "font dictionary has malformed payload") }
	nameValue, found, err := dictionary.Get(psobject.Object{Kind: psobject.LiteralNameKind, Value: "FontName"})
	if err != nil { return graphics.Font{}, err }
	if !found || (nameValue.Kind != psobject.NameKind && nameValue.Kind != psobject.LiteralNameKind) { return graphics.Font{}, postScriptLanguageError(ErrTypeCheck, "font dictionary has no valid FontName") }
	name, ok := nameValue.Value.(string)
	if !ok { return graphics.Font{}, postScriptLanguageError(ErrTypeCheck, "font dictionary FontName is malformed") }
	matrixValue, found, err := dictionary.Get(psobject.Object{Kind: psobject.LiteralNameKind, Value: "FontMatrix"})
	if err != nil { return graphics.Font{}, err }
	if !found || matrixValue.Kind != psobject.ArrayKind { return graphics.Font{}, postScriptLanguageError(ErrTypeCheck, "font dictionary has no FontMatrix array") }
	array, ok := matrixValue.Value.(*psobject.Array)
	if !ok || array == nil || array.Len() != 6 { return graphics.Font{}, postScriptLanguageError(ErrTypeCheck, "font dictionary FontMatrix must contain six numbers") }
	components := make([]float64, 6)
	for i := range components {
		item, err := array.Get(i); if err != nil { return graphics.Font{}, err }
		components[i], ok = numeric(item)
		if !ok { return graphics.Font{}, postScriptLanguageError(ErrTypeCheck, "font dictionary FontMatrix must contain finite numbers") }
	}
	font, err := graphics.NewFont(name, graphics.Matrix{A:components[0], B:components[1], C:components[2], D:components[3], TX:components[4], TY:components[5]})
	if err != nil { return graphics.Font{}, postScriptLanguageError(ErrRangeCheck, err.Error()) }
	encodingValue, hasEncoding, err := dictionary.Get(psobject.Object{Kind: psobject.LiteralNameKind, Value: "Encoding"})
	if err != nil { return graphics.Font{}, err }
	if hasEncoding {
		if encodingValue.Kind != psobject.ArrayKind { return graphics.Font{}, postScriptLanguageError(ErrTypeCheck, "font Encoding must be an array") }
		encoding, ok := encodingValue.Value.(*psobject.Array)
		if !ok || encoding == nil || encoding.Len() != 256 { return graphics.Font{}, postScriptLanguageError(ErrRangeCheck, "font Encoding must contain 256 entries") }
		var names [256]string
		for i := 0; i < 256; i++ {
			item, err := encoding.Get(i)
			if err != nil { return graphics.Font{}, err }
			switch item.Kind {
			case psobject.NullKind:
			case psobject.NameKind, psobject.LiteralNameKind:
				glyphName, ok := item.Value.(string)
				if !ok || glyphName == "" { return graphics.Font{}, postScriptLanguageError(ErrTypeCheck, "font Encoding contains a malformed glyph name") }
				names[i] = glyphName
			default:
				return graphics.Font{}, postScriptLanguageError(ErrTypeCheck, "font Encoding entries must be names or null")
			}
		}
		font = font.WithEncoding(names)
	}
	return font, nil
}

func operatorFindFont(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil { return fmt.Errorf("vm: findfont requires an operand stack") }
	value, err := context.OperandStack.Peek(0); if err != nil { return err }
	if value.Kind != psobject.NameKind && value.Kind != psobject.LiteralNameKind { return postScriptLanguageError(ErrTypeCheck, "findfont requires a font name") }
	name, ok := value.Value.(string); if !ok { return postScriptLanguageError(ErrTypeCheck, "findfont font name is malformed") }
	if _, supported := standardFontNames[name]; !supported { return fmt.Errorf("%w: font %q", ErrUndefinedName, name) }
	font, err := graphics.NewFont(name, graphics.Matrix{A:0.001, D:0.001}); if err != nil { return err }
	dictionary, err := fontDictionary(font); if err != nil { return err }
	_, _ = context.OperandStack.Pop()
	return context.OperandStack.Push(psobject.Object{Kind:psobject.DictionaryKind, Value:dictionary})
}

func operatorScaleFont(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil { return fmt.Errorf("vm: scalefont requires an operand stack") }
	if context.OperandStack.Len() < 2 { return ErrStackUnderflow }
	dictionaryValue, _ := context.OperandStack.Peek(1)
	scaleValue, _ := context.OperandStack.Peek(0)
	scale, ok := numeric(scaleValue); if !ok { return postScriptLanguageError(ErrTypeCheck, "scalefont requires a numeric scale") }
	font, err := fontFromDictionary(dictionaryValue); if err != nil { return err }
	scaled, err := font.Scale(scale); if err != nil { return postScriptLanguageError(ErrRangeCheck, err.Error()) }
	sourceDictionary, ok := dictionaryValue.Value.(*psobject.Dictionary)
	if !ok || sourceDictionary == nil { return postScriptLanguageError(ErrTypeCheck, "scalefont requires a valid font dictionary") }
	dictionary, err := fontDictionaryWithMatrix(sourceDictionary, scaled.Matrix); if err != nil { return err }
	_, _ = context.OperandStack.Pop(); _, _ = context.OperandStack.Pop()
	return context.OperandStack.Push(psobject.Object{Kind:psobject.DictionaryKind, Value:dictionary})
}

// operatorMakeFont applies an arbitrary affine transform to a font's
// FontMatrix. The source dictionary is copied so custom entries and Encoding
// remain available while the original font stays unchanged.
func operatorMakeFont(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil {
		return fmt.Errorf("vm: makefont requires an operand stack")
	}
	if context.OperandStack.Len() < 2 {
		return ErrStackUnderflow
	}
	dictionaryValue, _ := context.OperandStack.Peek(1)
	matrixValue, _ := context.OperandStack.Peek(0)
	font, err := fontFromDictionary(dictionaryValue)
	if err != nil {
		return err
	}
	matrix, _, err := matrixFromArray(matrixValue)
	if err != nil {
		return err
	}
	// The makefont matrix is concatenated with the existing FontMatrix
	// on the left: matrix × FontMatrix. This applies the same transform
	// to glyphs as transforming user space by the supplied matrix.
	combined := matrix.Multiply(font.Matrix)
	transformed, err := graphics.NewFont(font.Name, combined)
	if err != nil {
		return postScriptLanguageError(ErrRangeCheck, err.Error())
	}
	if font.EncodingSet {
		transformed.Encoding = font.Encoding
		transformed.EncodingSet = true
	}
	sourceDictionary, ok := dictionaryValue.Value.(*psobject.Dictionary)
	if !ok || sourceDictionary == nil {
		return postScriptLanguageError(ErrTypeCheck, "makefont requires a valid font dictionary")
	}
	dictionary, err := fontDictionaryWithMatrix(sourceDictionary, transformed.Matrix)
	if err != nil {
		return err
	}
	_, _ = context.OperandStack.Pop()
	_, _ = context.OperandStack.Pop()
	return context.OperandStack.Push(psobject.Object{Kind: psobject.DictionaryKind, Value: dictionary})
}


// operatorStringWidth implements PostScript stringwidth for fonts with
// available metrics. It leaves the operand stack untouched on every error.
func operatorStringWidth(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil {
		return fmt.Errorf("vm: stringwidth requires an operand stack")
	}
	value, err := context.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	if value.Kind != psobject.StringKind {
		return postScriptLanguageError(ErrTypeCheck, "stringwidth requires a string")
	}
	text, ok := value.Value.(*psobject.String)
	if !ok || text == nil {
		return postScriptLanguageError(ErrTypeCheck, "stringwidth received a malformed string")
	}
	data, err := text.Bytes()
	if err != nil {
		return postScriptLanguageError(ErrInvalidAccess, err.Error())
	}
	state, err := graphicsState(context, "stringwidth")
	if err != nil {
		return err
	}
	font, selected := state.CurrentFont()
	if !selected {
		return postScriptLanguageError(ErrInvalidFont, "stringwidth requires a selected font")
	}
	width, err := font.StringWidth(data)
	if err != nil {
		if errors.Is(err, graphics.ErrUnsupportedFontMetrics) {
			return fmt.Errorf("%w: %w", postScriptLanguageError(ErrInvalidFont, err.Error()), err)
		}
		return postScriptLanguageError(ErrRangeCheck, err.Error())
	}
	if context.OperandStack.Len() >= context.OperandStack.Limit() {
		return ErrStackOverflow
	}
	_, _ = context.OperandStack.Pop()
	if err := context.OperandStack.Push(psobject.Object{Kind: psobject.RealKind, Value: width.X}); err != nil {
		return err
	}
	return context.OperandStack.Push(psobject.Object{Kind: psobject.RealKind, Value: width.Y})
}

// operatorSelectFont implements the common PostScript name-size selectfont
// form without exposing intermediate findfont/scalefont stack values.
func operatorSelectFont(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil {
		return fmt.Errorf("vm: selectfont requires an operand stack")
	}
	if context.OperandStack.Len() < 2 {
		return ErrStackUnderflow
	}
	sizeObject, _ := context.OperandStack.Peek(0)
	nameObject, _ := context.OperandStack.Peek(1)
	if nameObject.Kind != psobject.NameKind && nameObject.Kind != psobject.LiteralNameKind {
		return postScriptLanguageError(ErrTypeCheck, "selectfont requires a font name")
	}
	name, ok := nameObject.Value.(string)
	if !ok {
		return postScriptLanguageError(ErrTypeCheck, "selectfont font name is malformed")
	}
	size, ok := numeric(sizeObject)
	if !ok {
		return postScriptLanguageError(ErrTypeCheck, "selectfont requires a finite numeric size")
	}
	if _, supported := standardFontNames[name]; !supported {
		return fmt.Errorf("%w: font %q", ErrUndefinedName, name)
	}
	font, err := graphics.NewFont(name, graphics.Matrix{A: 0.001, D: 0.001})
	if err != nil {
		return postScriptLanguageError(ErrRangeCheck, err.Error())
	}
	font, err = font.Scale(size)
	if err != nil {
		return postScriptLanguageError(ErrRangeCheck, err.Error())
	}
	state, err := graphicsState(context, "selectfont")
	if err != nil {
		return err
	}
	if err := state.SetFont(font); err != nil {
		return postScriptLanguageError(ErrRangeCheck, err.Error())
	}
	_, _ = context.OperandStack.Pop()
	_, _ = context.OperandStack.Pop()
	return nil
}

// operatorCurrentFont pushes a dictionary snapshot for the currently selected font.
func operatorCurrentFont(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil {
		return fmt.Errorf("vm: currentfont requires an operand stack")
	}
	if context.OperandStack.Len() >= context.OperandStack.Limit() {
		return ErrStackOverflow
	}
	state, err := graphicsState(context, "currentfont")
	if err != nil {
		return err
	}
	font, selected := state.CurrentFont()
	if !selected {
		return postScriptLanguageError(ErrInvalidFont, "currentfont requires a selected font")
	}
	dictionary, err := fontDictionary(font)
	if err != nil {
		return err
	}
	return context.OperandStack.Push(psobject.Object{Kind: psobject.DictionaryKind, Value: dictionary})
}

func operatorSetFont(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil { return fmt.Errorf("vm: setfont requires an operand stack") }
	value, err := context.OperandStack.Peek(0); if err != nil { return err }
	font, err := fontFromDictionary(value); if err != nil { return err }
	state, err := graphicsState(context, "setfont"); if err != nil { return err }
	if err := state.SetFont(font); err != nil { return postScriptLanguageError(ErrRangeCheck, err.Error()) }
	_, _ = context.OperandStack.Pop()
	return nil
}

// operatorScale concatenates a PostScript scaling transform onto the current CTM.
func operatorScale(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil {
		return fmt.Errorf("vm: scale requires an operand stack")
	}
	stack := context.OperandStack
	if stack.Len() < 2 {
		return ErrStackUnderflow
	}
	xObject, _ := stack.Peek(1)
	yObject, _ := stack.Peek(0)
	x, xOK := numeric(xObject)
	y, yOK := numeric(yObject)
	if !xOK || !yOK {
		return postScriptLanguageError(ErrTypeCheck, "vm: scale requires two finite numeric operands")
	}
	state, err := graphicsState(context, "scale")
	if err != nil {
		return err
	}
	current := state.CTM()
	scaling := graphics.Matrix{A: x, D: y}
	if err := state.SetCTM(current.Multiply(scaling)); err != nil {
		return postScriptLanguageError(ErrRangeCheck, fmt.Sprintf("vm: scale: %v", err))
	}
	stack.values = stack.values[:stack.Len()-2]
	return nil
}

// operatorTranslate concatenates a translation onto the current transformation matrix.
func operatorTranslate(context *ExecutionContext) error {
	return graphicsMatrixOperator(context, "translate", func(x, y float64) graphics.Matrix {
		return graphics.Matrix{A: 1, D: 1, TX: x, TY: y}
	})
}

// operatorRotate concatenates a counterclockwise rotation (in degrees) onto the CTM.
func operatorRotate(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil {
		return fmt.Errorf("vm: rotate requires an operand stack")
	}
	stack := context.OperandStack
	if stack.Len() < 1 {
		return ErrStackUnderflow
	}
	value, _ := stack.Peek(0)
	degrees, ok := numeric(value)
	if !ok {
		return postScriptLanguageError(ErrTypeCheck, "vm: rotate requires a finite numeric angle")
	}
	radians := degrees * math.Pi / 180
	if math.IsNaN(radians) || math.IsInf(radians, 0) {
		return postScriptLanguageError(ErrRangeCheck, "vm: rotate angle is outside the supported range")
	}
	sine, cosine := math.Sincos(radians)
	state, err := graphicsState(context, "rotate")
	if err != nil {
		return err
	}
	if err := state.ConcatCTM(graphics.Matrix{A: cosine, B: sine, C: -sine, D: cosine}); err != nil {
		return postScriptLanguageError(ErrRangeCheck, fmt.Sprintf("vm: rotate: %v", err))
	}
	stack.values = stack.values[:stack.Len()-1]
	return nil
}

func graphicsMatrixOperator(context *ExecutionContext, name string, matrix func(float64, float64) graphics.Matrix) error {
	if context == nil || context.OperandStack == nil {
		return fmt.Errorf("vm: %s requires an operand stack", name)
	}
	stack := context.OperandStack
	if stack.Len() < 2 {
		return ErrStackUnderflow
	}
	xObject, _ := stack.Peek(1)
	yObject, _ := stack.Peek(0)
	x, xOK := numeric(xObject)
	y, yOK := numeric(yObject)
	if !xOK || !yOK {
		return postScriptLanguageError(ErrTypeCheck, fmt.Sprintf("vm: %s requires two finite numeric operands", name))
	}
	state, err := graphicsState(context, name)
	if err != nil {
		return err
	}
	if err := state.ConcatCTM(matrix(x, y)); err != nil {
		return postScriptLanguageError(ErrRangeCheck, fmt.Sprintf("vm: %s: %v", name, err))
	}
	stack.values = stack.values[:stack.Len()-2]
	return nil
}



// operatorFlattenPath converts all native curves in the current path into
// line segments without consuming operands or changing the current point.
func operatorFlattenPath(context *ExecutionContext) error {
	state, err := graphicsState(context, "flattenpath")
	if err != nil {
		return err
	}
	if err := state.FlattenPath(); err != nil {
		return postScriptLanguageError(ErrRangeCheck, fmt.Sprintf("vm: flattenpath: %v", err))
	}
	return nil
}

func operatorReversePath(context *ExecutionContext) error {
	state, err := graphicsState(context, "reversepath")
	if err != nil { return err }
	return state.ReversePath()
}

func operatorPathBBox(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil {
		return fmt.Errorf("vm: pathbbox requires an operand stack")
	}
	state, err := graphicsState(context, "pathbbox")
	if err != nil { return err }
	path := state.Path()
	if len(path) == 0 {
		return postScriptLanguageError(ErrUndefinedResult, "vm: pathbbox requires a non-empty current path")
	}
	inverse, err := inverseGraphicsMatrix(state.CTM())
	if err != nil { return err }
	bounds, ok := pathBoundsInUserSpace(path, inverse)
	if !ok {
		return postScriptLanguageError(ErrUndefinedResult, "vm: pathbbox could not determine finite path bounds")
	}
	values := []float64{bounds[0], bounds[1], bounds[2], bounds[3]}
	for _, value := range values {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return postScriptLanguageError(ErrRangeCheck, "vm: pathbbox produced non-finite bounds")
		}
	}
	for _, value := range values {
		if err := context.OperandStack.Push(psobject.Object{Kind:psobject.RealKind, Value:value}); err != nil {
			return err
		}
	}
	return nil
}

// pathBoundsInUserSpace computes tight axis-aligned bounds from the native
// line and cubic commands after mapping their device-space coordinates back
// through the current CTM.
func pathBoundsInUserSpace(path []graphics.Subpath, inverse graphics.Matrix) ([4]float64, bool) {
	bounds := [4]float64{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}
	hasPoint := false
	include := func(p graphics.Point) {
		if p.X < bounds[0] { bounds[0] = p.X }
		if p.Y < bounds[1] { bounds[1] = p.Y }
		if p.X > bounds[2] { bounds[2] = p.X }
		if p.Y > bounds[3] { bounds[3] = p.Y }
		hasPoint = true
	}
	mapPoint := func(p graphics.Point) graphics.Point { return inverse.Transform(p) }
	for _, subpath := range path {
		if len(subpath.Points) == 0 { continue }
		start := mapPoint(subpath.Points[0])
		if !finiteGraphicsValues(start.X, start.Y) { return [4]float64{}, false }
		include(start)
		current := start
		for _, segment := range subpath.Segments {
			end := mapPoint(segment.End)
			if !finiteGraphicsValues(end.X, end.Y) { return [4]float64{}, false }
			if segment.Command == graphics.PathSegmentCubic {
				c1, c2 := mapPoint(segment.Control1), mapPoint(segment.Control2)
				if !finiteGraphicsValues(c1.X,c1.Y,c2.X,c2.Y) { return [4]float64{}, false }
				includeCubicBounds(current,c1,c2,end,include)
			} else {
				include(end)
			}
			current = end
		}
	}
	return bounds, hasPoint
}

func includeCubicBounds(p0,p1,p2,p3 graphics.Point, include func(graphics.Point)) {
	include(p3)
	for _, axis := range []bool{true,false} {
		v0,v1,v2,v3:=p0.Y,p1.Y,p2.Y,p3.Y
		if axis { v0,v1,v2,v3=p0.X,p1.X,p2.X,p3.X }
		a:=-v0+3*v1-3*v2+v3
		b:=2*(v0-2*v1+v2)
		c:=v1-v0
		roots:=make([]float64,0,2)
		if math.Abs(a)<1e-15 {
			if math.Abs(b)>=1e-15 { roots=append(roots,-c/b) }
		} else {
			discriminant:=b*b-4*a*c
			if discriminant>=0 {
				sqrt:=math.Sqrt(discriminant)
				roots=append(roots,(-b+sqrt)/(2*a),(-b-sqrt)/(2*a))
			}
		}
		for _,t:=range roots {
			if t<=0||t>=1 { continue }
			u:=1-t
			p:=graphics.Point{
				X:u*u*u*p0.X+3*u*u*t*p1.X+3*u*t*t*p2.X+t*t*t*p3.X,
				Y:u*u*u*p0.Y+3*u*u*t*p1.Y+3*u*t*t*p2.Y+t*t*t*p3.Y,
			}
			include(p)
		}
	}
}

func operatorCurrentPoint(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil {
		return fmt.Errorf("vm: currentpoint requires an operand stack")
	}
	state, err := graphicsState(context, "currentpoint")
	if err != nil { return err }
	point, err := state.CurrentPoint()
	if err != nil {
		if errors.Is(err, graphics.ErrNoCurrentPoint) {
			return postScriptLanguageError(ErrNoCurrentPoint, "vm: currentpoint: no current point")
		}
		return err
	}
	inverse, err := inverseGraphicsMatrix(state.CTM())
	if err != nil { return err }
	x, y, err := transformPoint(inverse, point.X, point.Y, false)
	if err != nil { return err }
	if err := context.OperandStack.Push(psobject.Object{Kind:psobject.RealKind,Value:x}); err != nil { return err }
	if err := context.OperandStack.Push(psobject.Object{Kind:psobject.RealKind,Value:y}); err != nil {
		_, _ = context.OperandStack.Pop()
		return err
	}
	return nil
}

func operatorNewPath(context *ExecutionContext) error {
	state, err := graphicsState(context, "newpath")
	if err != nil { return err }
	state.NewPath()
	return nil
}

func operatorMoveTo(context *ExecutionContext) error {
	return graphicsPointOperator(context, "moveto", (*graphics.State).MoveTo)
}

func operatorRMoveTo(context *ExecutionContext) error {
	return graphicsPointOperator(context, "rmoveto", (*graphics.State).RMoveTo)
}

func operatorLineTo(context *ExecutionContext) error {
	return graphicsPointOperator(context, "lineto", (*graphics.State).LineTo)
}

func graphicsPointOperator(context *ExecutionContext, name string, apply func(*graphics.State, float64, float64) error) error {
	if context == nil || context.OperandStack == nil { return fmt.Errorf("vm: %s requires an operand stack", name) }
	stack := context.OperandStack
	if stack.Len() < 2 { return ErrStackUnderflow }
	xObject, _ := stack.Peek(1)
	yObject, _ := stack.Peek(0)
	x, xOK := numeric(xObject)
	y, yOK := numeric(yObject)
	if !xOK || !yOK { return postScriptLanguageError(ErrTypeCheck, fmt.Sprintf("vm: %s requires two finite numeric operands", name)) }
	state, err := graphicsState(context, name)
	if err != nil { return err }
	if err := apply(state, x, y); err != nil {
		if errors.Is(err, graphics.ErrNoCurrentPoint) { return postScriptLanguageError(ErrNoCurrentPoint, fmt.Sprintf("vm: %s: %v", name, err)) }
		return err
	}
	stack.values = stack.values[:stack.Len()-2]
	return nil
}

func operatorRLineTo(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil {
		return fmt.Errorf("vm: rlineto requires an operand stack")
	}
	stack := context.OperandStack
	if stack.Len() < 2 {
		return ErrStackUnderflow
	}
	dxObject, _ := stack.Peek(1)
	dyObject, _ := stack.Peek(0)
	dx, dxOK := numeric(dxObject)
	dy, dyOK := numeric(dyObject)
	if !dxOK || !dyOK {
		return postScriptLanguageError(ErrTypeCheck, "vm: rlineto requires two finite numeric operands")
	}
	state, err := graphicsState(context, "rlineto")
	if err != nil {
		return err
	}
	if err := state.RLineTo(dx, dy); err != nil {
		if errors.Is(err, graphics.ErrNoCurrentPoint) {
			return postScriptLanguageError(ErrNoCurrentPoint, "vm: rlineto: no current point")
		}
		if errors.Is(err, graphics.ErrInvalidNumber) {
			return postScriptLanguageError(ErrRangeCheck, fmt.Sprintf("vm: rlineto: %v", err))
		}
		return err
	}
	stack.values = stack.values[:stack.Len()-2]
	return nil
}

func operatorCurveTo(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil { return fmt.Errorf("vm: curveto requires an operand stack") }
	stack := context.OperandStack
	if stack.Len() < 6 { return ErrStackUnderflow }
	values := make([]float64, 6)
	for i := 0; i < 6; i++ {
		value, _ := stack.Peek(5-i)
		number, ok := numeric(value)
		if !ok { return postScriptLanguageError(ErrTypeCheck, "vm: curveto requires six finite numeric operands") }
		values[i] = number
	}
	state, err := graphicsState(context, "curveto")
	if err != nil { return err }
	if err := state.CurveTo(values[0], values[1], values[2], values[3], values[4], values[5]); err != nil {
		if errors.Is(err, graphics.ErrNoCurrentPoint) { return postScriptLanguageError(ErrNoCurrentPoint, "vm: curveto: no current point") }
		return postScriptLanguageError(ErrRangeCheck, fmt.Sprintf("vm: curveto: %v", err))
	}
	stack.values = stack.values[:stack.Len()-6]
	return nil
}

func operatorRCurveTo(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil {
		return fmt.Errorf("vm: rcurveto requires an operand stack")
	}
	stack := context.OperandStack
	if stack.Len() < 6 {
		return ErrStackUnderflow
	}
	values := make([]float64, 6)
	for i := range values {
		value, _ := stack.Peek(5-i)
		number, ok := numeric(value)
		if !ok {
			return postScriptLanguageError(ErrTypeCheck, "vm: rcurveto requires six finite numeric operands")
		}
		values[i] = number
	}
	state, err := graphicsState(context, "rcurveto")
	if err != nil {
		return err
	}
	if err := state.RCurveTo(values[0], values[1], values[2], values[3], values[4], values[5]); err != nil {
		if errors.Is(err, graphics.ErrNoCurrentPoint) {
			return postScriptLanguageError(ErrNoCurrentPoint, "vm: rcurveto: no current point")
		}
		return postScriptLanguageError(ErrRangeCheck, fmt.Sprintf("vm: rcurveto: %v", err))
	}
	stack.values = stack.values[:stack.Len()-6]
	return nil
}


// operatorArc and operatorArcNegative append a circular arc using native
// cubic Bézier segments. Angles are expressed in degrees, as required by
// PostScript; each segment spans at most 90 degrees.
func operatorArc(context *ExecutionContext) error {
	return operatorCircularArc(context, "arc", false)
}

func operatorArcNegative(context *ExecutionContext) error {
	return operatorCircularArc(context, "arcn", true)
}

func operatorCircularArc(context *ExecutionContext, name string, clockwise bool) error {
	if context == nil || context.OperandStack == nil {
		return fmt.Errorf("vm: %s requires an operand stack", name)
	}
	stack := context.OperandStack
	if stack.Len() < 5 {
		return ErrStackUnderflow
	}
	values := make([]float64, 5)
	for i := range values {
		value, _ := stack.Peek(4-i)
		number, ok := numeric(value)
		if !ok {
			return postScriptLanguageError(ErrTypeCheck, fmt.Sprintf("vm: %s requires five finite numeric operands", name))
		}
		values[i] = number
	}
	cx, cy, radius, startAngle, endAngle := values[0], values[1], values[2], values[3], values[4]
	if radius < 0 {
		return postScriptLanguageError(ErrRangeCheck, fmt.Sprintf("vm: %s radius must not be negative", name))
	}
	state, err := graphicsState(context, name)
	if err != nil {
		return err
	}
	start := math.Mod(startAngle, 360) * (math.Pi / 180)
	end := math.Mod(endAngle, 360) * (math.Pi / 180)
	rawSweep := endAngle - startAngle
	delta := end - start
	if clockwise {
		if rawSweep <= -360 {
			delta = -2 * math.Pi
		} else if delta > 0 {
			delta -= 2 * math.Pi
		}
	} else if rawSweep >= 360 {
		delta = 2 * math.Pi
	} else if delta < 0 {
		delta += 2 * math.Pi
	}
	segments := int(math.Ceil(math.Abs(delta) / (math.Pi / 2)))
	points := make([][6]float64, segments)
	for i := 0; i < segments; i++ {
		a0 := start + delta*float64(i)/float64(segments)
		a1 := start + delta*float64(i+1)/float64(segments)
		step := a1 - a0
		k := (4.0 / 3.0) * math.Tan(step/4)
		p0x, p0y := cx+radius*math.Cos(a0), cy+radius*math.Sin(a0)
		p3x, p3y := cx+radius*math.Cos(a1), cy+radius*math.Sin(a1)
		c1x, c1y := p0x-k*radius*math.Sin(a0), p0y+k*radius*math.Cos(a0)
		c2x, c2y := p3x+k*radius*math.Sin(a1), p3y-k*radius*math.Cos(a1)
		points[i] = [6]float64{c1x, c1y, c2x, c2y, p3x, p3y}
	}
	startX, startY := cx+radius*math.Cos(start), cy+radius*math.Sin(start)
	if !finiteGraphicsArcValues(cx, cy, radius, startX, startY) {
		return postScriptLanguageError(ErrRangeCheck, fmt.Sprintf("vm: %s coordinates exceed the supported range", name))
	}
	ctm := state.CTM()
	deviceStart := ctm.Transform(graphics.Point{X: startX, Y: startY})
	if !finiteGraphicsArcValues(deviceStart.X, deviceStart.Y) {
		return postScriptLanguageError(ErrRangeCheck, fmt.Sprintf("vm: %s transformed coordinates exceed the supported range", name))
	}
	for _, segment := range points {
		for i := 0; i < len(segment); i += 2 {
			if !finiteGraphicsArcValues(segment[i], segment[i+1]) {
				return postScriptLanguageError(ErrRangeCheck, fmt.Sprintf("vm: %s curve coordinates exceed the supported range", name))
			}
			device := ctm.Transform(graphics.Point{X: segment[i], Y: segment[i+1]})
			if !finiteGraphicsArcValues(device.X, device.Y) {
				return postScriptLanguageError(ErrRangeCheck, fmt.Sprintf("vm: %s transformed curve coordinates exceed the supported range", name))
			}
		}
	}
	current, currentErr := state.CurrentPoint()
	if currentErr != nil && !errors.Is(currentErr, graphics.ErrNoCurrentPoint) {
		return currentErr
	}
	if errors.Is(currentErr, graphics.ErrNoCurrentPoint) {
		if err := state.MoveTo(startX, startY); err != nil {
			return postScriptLanguageError(ErrRangeCheck, fmt.Sprintf("vm: %s: %v", name, err))
		}
	} else if math.Hypot(current.X-deviceStart.X, current.Y-deviceStart.Y) > 1e-9 {
		if err := state.LineTo(startX, startY); err != nil {
			return postScriptLanguageError(ErrRangeCheck, fmt.Sprintf("vm: %s: %v", name, err))
		}
	}
	for _, segment := range points {
		if err := state.CurveTo(segment[0], segment[1], segment[2], segment[3], segment[4], segment[5]); err != nil {
			if errors.Is(err, graphics.ErrNoCurrentPoint) {
				return postScriptLanguageError(ErrNoCurrentPoint, fmt.Sprintf("vm: %s: no current point", name))
			}
			return postScriptLanguageError(ErrRangeCheck, fmt.Sprintf("vm: %s: %v", name, err))
		}
	}
	stack.values = stack.values[:stack.Len()-5]
	return nil
}

// operatorArcTo implements PostScript arcto. It replaces the five input
// operands with the two tangent points and appends the connecting line and
// circular arc to the current path.
func operatorArcTo(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil {
		return fmt.Errorf("vm: arcto requires an operand stack")
	}
	stack := context.OperandStack
	if stack.Len() < 5 {
		return ErrStackUnderflow
	}
	values := make([]float64, 5)
	for i := range values {
		value, _ := stack.Peek(4-i)
		number, ok := numeric(value)
		if !ok {
			return postScriptLanguageError(ErrTypeCheck, "vm: arcto requires five finite numeric operands")
		}
		values[i] = number
	}
	x1, y1, x2, y2, radius := values[0], values[1], values[2], values[3], values[4]
	if radius < 0 {
		return postScriptLanguageError(ErrRangeCheck, "vm: arcto radius must not be negative")
	}
	state, err := graphicsState(context, "arcto")
	if err != nil {
		return err
	}
	currentDevice, err := state.CurrentPoint()
	if err != nil {
		if errors.Is(err, graphics.ErrNoCurrentPoint) {
			return postScriptLanguageError(ErrNoCurrentPoint, "vm: arcto: no current point")
		}
		return err
	}
	inverse, err := inverseGraphicsMatrix(state.CTM())
	if err != nil {
		return err
	}
	currentX, currentY, err := transformPoint(inverse, currentDevice.X, currentDevice.Y, false)
	if err != nil {
		return err
	}
	if !finiteGraphicsArcValues(currentX, currentY, x1, y1, x2, y2, radius) {
		return postScriptLanguageError(ErrRangeCheck, "vm: arcto coordinates exceed the supported range")
	}

	// Unit vectors point from the corner toward the current point and the
	// second line endpoint respectively.
	ax, ay := currentX-x1, currentY-y1
	bx, by := x2-x1, y2-y1
	aLength, bLength := math.Hypot(ax, ay), math.Hypot(bx, by)
	if !finiteGraphicsArcValues(aLength, bLength) {
		return postScriptLanguageError(ErrRangeCheck, "vm: arcto vector length exceeds the supported range")
	}
	if aLength == 0 || bLength == 0 {
		return postScriptLanguageError(ErrUndefinedResult, "vm: arcto cannot construct a tangent from a zero-length line")
	}
	ux, uy := ax/aLength, ay/aLength
	vx, vy := bx/bLength, by/bLength
	dot := ux*vx + uy*vy
	dot = math.Max(-1, math.Min(1, dot))
	cross := ux*vy - uy*vx
	angle := math.Acos(dot)

	// A zero radius or collinear lines reduce to a corner join without a
	// circular segment. The two returned tangent points are the corner.
	tangent1X, tangent1Y := x1, y1
	tangent2X, tangent2Y := x1, y1
	var curves [][6]float64
	if radius > 0 && math.Abs(cross) > 1e-12 && angle > 1e-12 && math.Abs(math.Pi-angle) > 1e-12 {
		distance := radius / math.Tan(angle/2)
		tangent1X, tangent1Y = x1+ux*distance, y1+uy*distance
		tangent2X, tangent2Y = x1+vx*distance, y1+vy*distance
		// The center is on the side selected by the cross product of
		// the two corner rays. Derive the signed sweep from the tangent
		// radius vectors so the intended minor arc is selected directly.
		direction := 1.0
		if cross < 0 {
			direction = -1
		}
		normalX, normalY := -uy*direction, ux*direction
		centerX, centerY := tangent1X+normalX*radius, tangent1Y+normalY*radius
		startRadiusX, startRadiusY := tangent1X-centerX, tangent1Y-centerY
		endRadiusX, endRadiusY := tangent2X-centerX, tangent2Y-centerY
		startAngle := math.Atan2(startRadiusY, startRadiusX)
		delta := math.Atan2(
			startRadiusX*endRadiusY-startRadiusY*endRadiusX,
			startRadiusX*endRadiusX+startRadiusY*endRadiusY,
		)
		segments := int(math.Ceil(math.Abs(delta)/(math.Pi/2)))
		if segments > 4 {
			return postScriptLanguageError(ErrRangeCheck, "vm: arcto generated an invalid circular sweep")
		}
		curves = make([][6]float64, segments)
		for i := 0; i < segments; i++ {
			a0 := startAngle+delta*float64(i)/float64(segments)
			a1 := startAngle+delta*float64(i+1)/float64(segments)
			step := a1-a0
			k := (4.0/3.0)*math.Tan(step/4)
			p0x, p0y := centerX+radius*math.Cos(a0), centerY+radius*math.Sin(a0)
			p3x, p3y := centerX+radius*math.Cos(a1), centerY+radius*math.Sin(a1)
			curves[i] = [6]float64{
				p0x-k*radius*math.Sin(a0), p0y+k*radius*math.Cos(a0),
				p3x+k*radius*math.Sin(a1), p3y-k*radius*math.Cos(a1),
				p3x, p3y,
			}
		}
	}
	if !finiteGraphicsArcValues(tangent1X, tangent1Y, tangent2X, tangent2Y) {
		return postScriptLanguageError(ErrRangeCheck, "vm: arcto tangent coordinates exceed the supported range")
	}
	ctm := state.CTM()
	for _, point := range [][2]float64{{tangent1X,tangent1Y},{tangent2X,tangent2Y}} {
		device := ctm.Transform(graphics.Point{X:point[0],Y:point[1]})
		if !finiteGraphicsArcValues(device.X,device.Y) {
			return postScriptLanguageError(ErrRangeCheck, "vm: arcto transformed tangent coordinates exceed the supported range")
		}
	}
	for _, curve := range curves {
		for i:=0;i<6;i+=2 {
			if !finiteGraphicsArcValues(curve[i],curve[i+1]) {
				return postScriptLanguageError(ErrRangeCheck, "vm: arcto curve coordinates exceed the supported range")
			}
			device:=ctm.Transform(graphics.Point{X:curve[i],Y:curve[i+1]})
			if !finiteGraphicsArcValues(device.X,device.Y) {
				return postScriptLanguageError(ErrRangeCheck, "vm: arcto transformed curve coordinates exceed the supported range")
			}
		}
	}

	if err := state.LineTo(tangent1X,tangent1Y); err != nil {
		if errors.Is(err,graphics.ErrNoCurrentPoint) {
			return postScriptLanguageError(ErrNoCurrentPoint,"vm: arcto: no current point")
		}
		return postScriptLanguageError(ErrRangeCheck,fmt.Sprintf("vm: arcto: %v",err))
	}
	for _, curve := range curves {
		if err := state.CurveTo(curve[0],curve[1],curve[2],curve[3],curve[4],curve[5]); err != nil {
			return postScriptLanguageError(ErrRangeCheck,fmt.Sprintf("vm: arcto: %v",err))
		}
	}
	stack.values = stack.values[:stack.Len()-5]
	stack.values = append(stack.values,
		psobject.Object{Kind:psobject.RealKind,Value:tangent1X},
		psobject.Object{Kind:psobject.RealKind,Value:tangent1Y},
		psobject.Object{Kind:psobject.RealKind,Value:tangent2X},
		psobject.Object{Kind:psobject.RealKind,Value:tangent2Y},
	)
	return nil
}

func finiteGraphicsArcValues(values ...float64) bool {
	for _, value := range values {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return false
		}
	}
	return true
}

func operatorClosePath(context *ExecutionContext) error {
	state, err := graphicsState(context, "closepath")
	if err != nil { return err }
	if err := state.ClosePath(); err != nil {
		if errors.Is(err, graphics.ErrNoCurrentPoint) { return postScriptLanguageError(ErrNoCurrentPoint, "vm: closepath: no current point") }
		return err
	}
	return nil
}

func operatorStroke(context *ExecutionContext) error {
	state, err := graphicsState(context, "stroke")
	if err != nil { return err }
	return state.Stroke()
}

func operatorFill(context *ExecutionContext) error {
	state, err := graphicsState(context, "fill")
	if err != nil { return err }
	return state.Fill()
}

func operatorEOFill(context *ExecutionContext) error {
	state, err := graphicsState(context, "eofill")
	if err != nil {
		return err
	}
	return state.FillEvenOdd()
}

func operatorClip(context *ExecutionContext) error {
	state, err := graphicsState(context, "clip")
	if err != nil { return err }
	return state.Clip()
}

func operatorEOClip(context *ExecutionContext) error {
	state, err := graphicsState(context, "eoclip")
	if err != nil { return err }
	return state.ClipEvenOdd()
}

func operatorInitClip(context *ExecutionContext) error {
	state, err := graphicsState(context, "initclip")
	if err != nil {
		return err
	}
	return state.InitClip()
}

func operatorSetRGBColor(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil { return fmt.Errorf("vm: setrgbcolor requires an operand stack") }
	stack := context.OperandStack
	if stack.Len() < 3 { return ErrStackUnderflow }
	redObject, _ := stack.Peek(2)
	greenObject, _ := stack.Peek(1)
	blueObject, _ := stack.Peek(0)
	red, redOK := numeric(redObject); green, greenOK := numeric(greenObject); blue, blueOK := numeric(blueObject)
	if !redOK || !greenOK || !blueOK { return postScriptLanguageError(ErrTypeCheck, "vm: setrgbcolor requires three finite numeric operands") }
	state, err := graphicsState(context, "setrgbcolor")
	if err != nil { return err }
	if err := state.SetRGB(red, green, blue); err != nil { return postScriptLanguageError(ErrRangeCheck, fmt.Sprintf("vm: setrgbcolor: %v", err)) }
	if err := state.SetDeviceColorSpace(graphics.DeviceRGBColorSpace); err != nil { return err }
	stack.values = stack.values[:stack.Len()-3]
	return nil
}

// operatorSetCMYKColor converts four PostScript CMYK operands through the
// graphics state so all existing raster and vector backends share the result.
func operatorSetCMYKColor(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil {
		return fmt.Errorf("vm: setcmykcolor requires an operand stack")
	}
	stack := context.OperandStack
	if stack.Len() < 4 {
		return ErrStackUnderflow
	}
	objects := make([]psobject.Object, 4)
	values := make([]float64, 4)
	for i := range objects {
		objects[i], _ = stack.Peek(3 - i)
		var ok bool
		values[i], ok = numeric(objects[i])
		if !ok {
			return postScriptLanguageError(ErrTypeCheck, "vm: setcmykcolor requires four finite numeric operands")
		}
	}
	// Validate the colorant domain before consulting graphics state. This
	// preserves PostScript rangecheck precedence even in partially configured
	// execution contexts and guarantees no state or stack mutation on failure.
	for _, value := range values {
		if value < 0 || value > 1 {
			return postScriptLanguageError(ErrRangeCheck, "vm: setcmykcolor colorants must be within [0,1]")
		}
	}
	state, err := graphicsState(context, "setcmykcolor")
	if err != nil {
		return err
	}
	if err := state.SetCMYK(values[0], values[1], values[2], values[3]); err != nil {
		return postScriptLanguageError(ErrRangeCheck, fmt.Sprintf("vm: setcmykcolor: %v", err))
	}
	if err := state.SetDeviceColorSpace(graphics.DeviceCMYKColorSpace); err != nil { return err }
	stack.values = stack.values[:stack.Len()-4]
	return nil
}




func operatorCurrentRGBColor(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil {
		return fmt.Errorf("vm: currentrgbcolor requires an operand stack")
	}
	state, err := graphicsState(context, "currentrgbcolor")
	if err != nil {
		return err
	}
	red, green, blue := state.CurrentRGBColor()
	for _, component := range []float64{red, green, blue} {
		if err := context.OperandStack.Push(psobject.Object{Kind: psobject.RealKind, Value: component}); err != nil {
			return err
		}
	}
	return nil
}


func operatorCurrentCMYKColor(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil {
		return fmt.Errorf("vm: currentcmykcolor requires an operand stack")
	}
	state, err := graphicsState(context, "currentcmykcolor")
	if err != nil {
		return err
	}
	cyan, magenta, yellow, black := state.CurrentCMYKColor()
	for _, component := range []float64{cyan, magenta, yellow, black} {
		if err := context.OperandStack.Push(psobject.Object{Kind: psobject.RealKind, Value: component}); err != nil {
			return err
		}
	}
	return nil
}

func operatorCurrentGray(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil {
		return fmt.Errorf("vm: currentgray requires an operand stack")
	}
	state, err := graphicsState(context, "currentgray")
	if err != nil {
		return err
	}
	return context.OperandStack.Push(psobject.Object{Kind: psobject.RealKind, Value: state.CurrentGray()})
}

func operatorCurrentHSBColor(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil {
		return fmt.Errorf("vm: currenthsbcolor requires an operand stack")
	}
	state, err := graphicsState(context, "currenthsbcolor")
	if err != nil {
		return err
	}
	hue, saturation, brightness := state.CurrentHSBColor()
	for _, component := range []float64{hue, saturation, brightness} {
		if err := context.OperandStack.Push(psobject.Object{Kind: psobject.RealKind, Value: component}); err != nil {
			return err
		}
	}
	return nil
}

func operatorSetHSBColor(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil {
		return fmt.Errorf("vm: sethsbcolor requires an operand stack")
	}
	stack := context.OperandStack
	if stack.Len() < 3 {
		return ErrStackUnderflow
	}
	objects := make([]psobject.Object, 3)
	values := make([]float64, 3)
	for index := range objects {
		objects[index], _ = stack.Peek(2 - index)
		value, ok := numeric(objects[index])
		if !ok {
			return postScriptLanguageError(ErrTypeCheck, "vm: sethsbcolor requires three finite numeric operands")
		}
		values[index] = value
	}
	for _, value := range values {
		if value < 0 || value > 1 {
			return postScriptLanguageError(ErrRangeCheck, "vm: sethsbcolor components must be within [0,1]")
		}
	}
	state, err := graphicsState(context, "sethsbcolor")
	if err != nil {
		return err
	}
	if err := state.SetHSBColor(values[0], values[1], values[2]); err != nil {
		return postScriptLanguageError(ErrRangeCheck, fmt.Sprintf("vm: sethsbcolor: %v", err))
	}
	stack.values = stack.values[:stack.Len()-3]
	return nil
}

func operatorSetDash(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil {
		return fmt.Errorf("vm: setdash requires an operand stack")
	}
	stack := context.OperandStack
	if stack.Len() < 2 { return ErrStackUnderflow }
	arrayObject, _ := stack.Peek(1)
	phaseObject, _ := stack.Peek(0)
	if arrayObject.Kind != psobject.ArrayKind {
		return postScriptLanguageError(ErrTypeCheck, "vm: setdash requires an array and numeric phase")
	}
	phase, ok := numeric(phaseObject)
	if !ok { return postScriptLanguageError(ErrTypeCheck, "vm: setdash requires an array and finite numeric phase") }
	var elements []psobject.Object
	if arrayObject.Children != nil {
		elements = append([]psobject.Object(nil), arrayObject.Children...)
	} else if array, valid := arrayObject.Value.(*psobject.Array); valid && array != nil {
		var err error
		elements, err = array.Values()
		if err != nil { return postScriptLanguageError(ErrInvalidAccess, fmt.Sprintf("vm: setdash: %v", err)) }
	} else {
		return postScriptLanguageError(ErrTypeCheck, "vm: setdash requires a readable array")
	}
	pattern := make([]float64, len(elements))
	for i, element := range elements {
		value, valid := numeric(element)
		if !valid { return postScriptLanguageError(ErrTypeCheck, "vm: setdash requires numeric dash lengths") }
		if value < 0 { return postScriptLanguageError(ErrRangeCheck, "vm: setdash dash lengths must be non-negative") }
		pattern[i] = value
	}
	state, err := graphicsState(context, "setdash")
	if err != nil { return err }
	if err := state.SetDash(pattern, phase); err != nil {
		if errors.Is(err, graphics.ErrInvalidDashPattern) || errors.Is(err, graphics.ErrInvalidNumber) {
			return postScriptLanguageError(ErrRangeCheck, fmt.Sprintf("vm: setdash: %v", err))
		}
		return err
	}
	stack.values = stack.values[:stack.Len()-2]
	return nil
}

func operatorSetLineJoin(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil { return fmt.Errorf("vm: setlinejoin requires an operand stack") }
	stack:=context.OperandStack
	if stack.Len()<1 { return ErrStackUnderflow }
	value,_:=stack.Peek(0)
	if value.Kind!=psobject.IntegerKind { return postScriptLanguageError(ErrTypeCheck,"vm: setlinejoin requires an integer operand") }
	number,ok:=value.Value.(int64)
	if !ok { return postScriptLanguageError(ErrTypeCheck,"vm: setlinejoin requires an integer operand") }
	if number<0||number>2 { return postScriptLanguageError(ErrRangeCheck,"vm: setlinejoin requires 0, 1, or 2") }
	state,err:=graphicsState(context,"setlinejoin");if err!=nil{return err}
	if err:=state.SetLineJoin(int(number));err!=nil{return postScriptLanguageError(ErrRangeCheck,fmt.Sprintf("vm: setlinejoin: %v",err))}
	stack.values=stack.values[:stack.Len()-1]
	return nil
}

func operatorSetMiterLimit(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil { return fmt.Errorf("vm: setmiterlimit requires an operand stack") }
	stack := context.OperandStack
	if stack.Len() < 1 { return ErrStackUnderflow }
	value, _ := stack.Peek(0)
	limit, ok := numeric(value)
	if !ok { return postScriptLanguageError(ErrTypeCheck, "vm: setmiterlimit requires a numeric operand") }
	if limit <= 0 { return postScriptLanguageError(ErrRangeCheck, "vm: setmiterlimit requires a positive limit") }
	state, err := graphicsState(context, "setmiterlimit")
	if err != nil { return err }
	if err := state.SetMiterLimit(limit); err != nil { return postScriptLanguageError(ErrRangeCheck, fmt.Sprintf("vm: setmiterlimit: %v", err)) }
	stack.values = stack.values[:stack.Len()-1]
	return nil
}

func operatorSetLineCap(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil {
		return fmt.Errorf("vm: setlinecap requires an operand stack")
	}
	stack := context.OperandStack
	if stack.Len() < 1 { return ErrStackUnderflow }
	value, _ := stack.Peek(0)
	if value.Kind != psobject.IntegerKind {
		return postScriptLanguageError(ErrTypeCheck, "vm: setlinecap requires an integer operand")
	}
	number, ok := value.Value.(int64)
	if !ok { return postScriptLanguageError(ErrTypeCheck, "vm: setlinecap requires an integer operand") }
	if number < 0 || number > 2 {
		return postScriptLanguageError(ErrRangeCheck, "vm: setlinecap requires 0, 1, or 2")
	}
	state, err := graphicsState(context, "setlinecap")
	if err != nil { return err }
	if err := state.SetLineCap(int(number)); err != nil {
		return postScriptLanguageError(ErrRangeCheck, fmt.Sprintf("vm: setlinecap: %v", err))
	}
	stack.values = stack.values[:stack.Len()-1]
	return nil
}

func operatorSetLineWidth(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil { return fmt.Errorf("vm: setlinewidth requires an operand stack") }
	stack := context.OperandStack
	if stack.Len() < 1 { return ErrStackUnderflow }
	value, _ := stack.Peek(0)
	width, ok := numeric(value)
	if !ok { return postScriptLanguageError(ErrTypeCheck, "vm: setlinewidth requires a finite numeric operand") }
	state, err := graphicsState(context, "setlinewidth")
	if err != nil { return err }
	if err := state.SetLineWidth(width); err != nil { return postScriptLanguageError(ErrRangeCheck, fmt.Sprintf("vm: setlinewidth: %v", err)) }
	stack.values = stack.values[:stack.Len()-1]
	return nil
}


func operatorImage(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil {
		return fmt.Errorf("vm: image requires an operand stack")
	}
	stack := context.OperandStack
	if stack.Len() < 1 {
		return ErrStackUnderflow
	}
	operand, _ := stack.Peek(0)
	if operand.Kind == psobject.DictionaryKind {
		return operatorImageDictionary(context, operand)
	}
	if stack.Len() < 5 {
		return ErrStackUnderflow
	}
	wo, _ := stack.Peek(4)
	ho, _ := stack.Peek(3)
	bo, _ := stack.Peek(2)
	mo, _ := stack.Peek(1)
	so, _ := stack.Peek(0)
	if wo.Kind != psobject.IntegerKind || ho.Kind != psobject.IntegerKind || bo.Kind != psobject.IntegerKind {
		return postScriptLanguageError(ErrTypeCheck, "image dimensions and bits per component must be integers")
	}
	w, wok := wo.Value.(int64)
	h, hok := ho.Value.(int64)
	bits, bok := bo.Value.(int64)
	if !wok || !hok || !bok {
		return postScriptLanguageError(ErrTypeCheck, "malformed image dimensions")
	}
	if w <= 0 || h <= 0 || w > int64(^uint(0)>>1) || h > int64(^uint(0)>>1) || (bits != 1 && bits != 2 && bits != 4 && bits != 8 && bits != 12) {
		return postScriptLanguageError(ErrRangeCheck, "image dimensions or bit depth out of range")
	}
	if w > raster.DefaultMaxPixels/h {
		return postScriptLanguageError(ErrLimitCheck, "image dimensions exceed the raster pixel limit")
	}
	matrix, _, err := matrixFromArray(mo)
	if err != nil {
		return err
	}
	if so.Kind == psobject.ProcedureKind {
		if so.Children == nil {
			return postScriptLanguageError(ErrTypeCheck, "malformed image data-source procedure")
		}
		if procedureAccess(so) == psobject.NoAccess {
			return postScriptLanguageError(ErrInvalidAccess, "image data-source procedure is not executable")
		}
		rowBits := w * bits
		rowBytes := (rowBits + 7) / 8
		required := rowBytes * h
		if required <= 0 || required > int64(raster.DefaultMaxPixels) {
			return postScriptLanguageError(ErrLimitCheck, "image data source exceeds the raster byte limit")
		}
		marker := &executionMarker{
			kind: markerImageSource, procedure: so,
			imageWidth: int(w), imageHeight: int(h), imageBits: int(bits), imageChannels: 1,
			imageMatrix: [6]float64{matrix.A, matrix.B, matrix.C, matrix.D, matrix.TX, matrix.TY}, imageBytes: int(required),
			imageData: make([]byte, 0, min(int(required), 64*1024)),
			imageOperandDepth: stack.Len() - 5,
		}
		if err := scheduleImageSource(context.ExecutionStack, marker); err != nil {
			return err
		}
		// The procedure executes after image has accepted its operands. Keeping
		// them on the operand stack would expose them to the data-source code.
		stack.values = stack.values[:stack.Len()-5]
		return nil
	}
	if so.Kind != psobject.StringKind {
		return postScriptLanguageError(ErrTypeCheck, "image data source must be a string or procedure")
	}
	source, ok := so.Value.(*psobject.String)
	if !ok || source == nil {
		return postScriptLanguageError(ErrTypeCheck, "malformed image string")
	}
	data, err := source.Bytes()
	if err != nil {
		return postScriptLanguageError(ErrInvalidAccess, err.Error())
	}
	state, err := graphicsState(context, "image")
	if err != nil {
		return err
	}
	err = state.DrawImage(int(w), int(h), int(bits), matrix, data)
	if err != nil {
		switch {
		case errors.Is(err, graphics.ErrInvalidImageDimensions), errors.Is(err, graphics.ErrUnsupportedImageBits), errors.Is(err, graphics.ErrInvalidImageData), errors.Is(err, graphics.ErrInvalidImageMatrix):
			return postScriptLanguageError(ErrRangeCheck, err.Error())
		default:
			return err
		}
	}
	stack.values = stack.values[:stack.Len()-5]
	return nil
}

// operatorImageDictionary implements the Level 2 ImageType 1 dictionary
// form for supported DeviceGray and DeviceRGB string, file, and procedure data sources.
func operatorImageDictionary(context *ExecutionContext, operand psobject.Object) error {
	dictionary, ok := operand.Value.(*psobject.Dictionary)
	if !ok || dictionary == nil {
		return postScriptLanguageError(ErrTypeCheck, "image requires a valid image dictionary")
	}
	get := func(name string) (psobject.Object, bool, error) {
		return dictionary.Get(psobject.Object{Kind: psobject.LiteralNameKind, Value: name})
	}
	requiredInteger := func(name string) (int64, error) {
		value, found, err := get(name)
		if err != nil {
			return 0, postScriptLanguageError(ErrInvalidAccess, fmt.Sprintf("image dictionary /%s: %v", name, err))
		}
		if !found {
			return 0, postScriptLanguageError(ErrUndefinedName, fmt.Sprintf("image dictionary is missing /%s", name))
		}
		if value.Kind != psobject.IntegerKind {
			return 0, postScriptLanguageError(ErrTypeCheck, fmt.Sprintf("image dictionary /%s must be an integer", name))
		}
		number, valid := value.Value.(int64)
		if !valid {
			return 0, postScriptLanguageError(ErrTypeCheck, fmt.Sprintf("image dictionary /%s is malformed", name))
		}
		return number, nil
	}
	imageType, err := requiredInteger("ImageType")
	if err != nil { return err }
	if imageType != 1 { return postScriptLanguageError(ErrRangeCheck, "image supports only ImageType 1") }
	width, err := requiredInteger("Width")
	if err != nil { return err }
	height, err := requiredInteger("Height")
	if err != nil { return err }
	bits, err := requiredInteger("BitsPerComponent")
	if err != nil { return err }
	if width <= 0 || height <= 0 || width > int64(^uint(0)>>1) || height > int64(^uint(0)>>1) ||
		(bits != 1 && bits != 2 && bits != 4 && bits != 8 && bits != 12) {
		return postScriptLanguageError(ErrRangeCheck, "image dictionary dimensions or bit depth out of range")
	}
	if width > raster.DefaultMaxPixels/height {
		return postScriptLanguageError(ErrLimitCheck, "image dictionary dimensions exceed the raster pixel limit")
	}
	matrixObject, found, err := get("ImageMatrix")
	if err != nil { return postScriptLanguageError(ErrInvalidAccess, err.Error()) }
	if !found { return postScriptLanguageError(ErrUndefinedName, "image dictionary is missing /ImageMatrix") }
	matrix, _, err := matrixFromArray(matrixObject)
	if err != nil { return err }
	colorSpaceObject, hasColorSpace, err := get("ColorSpace")
	if err != nil { return postScriptLanguageError(ErrInvalidAccess, err.Error()) }
	channels := 0
	var imageDeviceN *graphics.DeviceNColorSpace
	if hasColorSpace {
		colorSpaceName := ""
		if colorSpaceObject.Kind == psobject.NameKind || colorSpaceObject.Kind == psobject.LiteralNameKind {
			colorSpaceName, _ = colorSpaceObject.Value.(string)
		} else if colorSpaceObject.Kind == psobject.ArrayKind {
			colorSpaceArray, valid := colorSpaceObject.Value.(*psobject.Array)
			if !valid || colorSpaceArray == nil { return postScriptLanguageError(ErrTypeCheck, "image dictionary /ColorSpace array is malformed") }
			entries, readErr := colorSpaceArray.Values()
			if readErr != nil { return postScriptLanguageError(ErrInvalidAccess, readErr.Error()) }
			if len(entries) == 1 && (entries[0].Kind == psobject.NameKind || entries[0].Kind == psobject.LiteralNameKind) {
				colorSpaceName, _ = entries[0].Value.(string)
			} else if len(entries) == 4 && (entries[0].Kind == psobject.NameKind || entries[0].Kind == psobject.LiteralNameKind) && entries[0].Value == "Separation" {
				if entries[1].Kind != psobject.NameKind && entries[1].Kind != psobject.LiteralNameKind { return postScriptLanguageError(ErrTypeCheck, "image /Separation colorant must be a name") }
				colorant, valid := entries[1].Value.(string)
				if !valid || colorant == "" || colorant == "All" { return postScriptLanguageError(ErrRangeCheck, "image /Separation colorant is invalid") }
				if entries[2].Kind != psobject.NameKind && entries[2].Kind != psobject.LiteralNameKind { return postScriptLanguageError(ErrTypeCheck, "image /Separation alternate space must be a name") }
				alternateName, valid := entries[2].Value.(string)
				if !valid { return postScriptLanguageError(ErrTypeCheck, "image /Separation alternate space is malformed") }
				alternate := map[string]graphics.DeviceNAlternateSpace{"DeviceGray": graphics.DeviceNAlternateGray, "DeviceRGB": graphics.DeviceNAlternateRGB, "DeviceCMYK": graphics.DeviceNAlternateCMYK}[alternateName]
				if alternate == 0 { return postScriptLanguageError(ErrRangeCheck, fmt.Sprintf("unsupported Separation alternate space /%s", alternateName)) }
				procedure, procedureErr := imageTintTransformProcedure(entries[3], "Separation")
				if procedureErr != nil { return procedureErr }
				if len(procedure.Children) > separationTintProcedureStepLimit { return ErrExecutionLimit }
				program := make([]graphics.SeparationTintInstruction, 0, len(procedure.Children))
				for _, instruction := range procedure.Children {
					if instruction.Kind == psobject.IntegerKind || instruction.Kind == psobject.RealKind {
						number, valid := numeric(instruction)
						if !valid || math.IsNaN(number) || math.IsInf(number, 0) { return postScriptLanguageError(ErrTypeCheck, "image /Separation TintTransform contains an invalid number") }
						program = append(program, graphics.SeparationTintInstruction{Number: number, IsNumber: true})
						continue
					}
					operator, valid := instruction.Value.(string)
					if instruction.Kind != psobject.NameKind || !instruction.Executable || !valid { return postScriptLanguageError(ErrTypeCheck, "image /Separation TintTransform contains an unsupported object") }
					switch operator { case "dup", "exch", "pop", "add", "sub", "mul", "div", "neg", "abs", "sqrt": default: return postScriptLanguageError(ErrRangeCheck, "image /Separation TintTransform contains an unsupported operator") }
					program = append(program, graphics.SeparationTintInstruction{Operator: operator})
				}
				imageDeviceN = &graphics.DeviceNColorSpace{
					Colorants: []string{colorant},
					Alternate: alternate,
					TintTransform: func(tints []float64) ([]float64, error) {
						if len(tints) != 1 { return nil, graphics.ErrInvalidDeviceNTintTransform }
						return evaluateSeparationTintProcedure(procedure, tints[0])
					},
					TintProgram: append([]graphics.SeparationTintInstruction(nil), program...),
					TintProgramAvailable: true,
				}
				channels = 1
			} else if len(entries) == 4 && (entries[0].Kind == psobject.NameKind || entries[0].Kind == psobject.LiteralNameKind) && entries[0].Value == "DeviceN" {
				descriptor, descriptorErr := imageDeviceNColorSpace(entries)
				if descriptorErr != nil { return descriptorErr }
				imageDeviceN = &descriptor
				channels = len(descriptor.Colorants)
			} else {
				return postScriptLanguageError(ErrRangeCheck, "unsupported image color-space array")
			}
		} else {
			return postScriptLanguageError(ErrTypeCheck, "image dictionary /ColorSpace must be a name or color-space array")
		}
		if imageDeviceN == nil {
			switch colorSpaceName {
			case "DeviceGray": channels = 1
			case "DeviceRGB": channels = 3
			case "DeviceCMYK": channels = 4
			case "DeviceN":
				// A name-form /DeviceN refers to the currently selected DeviceN
				// descriptor. The four-element array form above is self-contained
				// and must not depend on graphics-state selection.
				state, stateErr := graphicsState(context, "image")
				if stateErr != nil { return stateErr }
				descriptor, selected := state.CurrentDeviceNColorSpace()
				if !selected {
					return postScriptLanguageError(ErrRangeCheck, "image /DeviceN requires a selected DeviceN color space")
				}
				imageDeviceN = &descriptor
				channels = len(descriptor.Colorants)
			default: return postScriptLanguageError(ErrRangeCheck, fmt.Sprintf("unsupported image color space /%s", colorSpaceName))
			}
		}
	} else {
		state, stateErr := graphicsState(context, "image"); if stateErr != nil { return stateErr }
		if descriptor, selected := state.CurrentDeviceNColorSpace(); selected {
			imageDeviceN = &descriptor; channels = len(descriptor.Colorants)
		} else {
			switch state.CurrentDeviceColorSpace() {
			case graphics.DeviceGrayColorSpace: channels = 1
			case graphics.DeviceRGBColorSpace: channels = 3
			case graphics.DeviceCMYKColorSpace: channels = 4
			default: return postScriptLanguageError(ErrRangeCheck, "image requires a supported current color space")
			}
		}
	}
	multipleDataSources := false
	multipleObject, hasMultiple, err := get("MultipleDataSources")
	if err != nil { return postScriptLanguageError(ErrInvalidAccess, err.Error()) }
	if hasMultiple {
		if multipleObject.Kind != psobject.BooleanKind {
			return postScriptLanguageError(ErrTypeCheck, "image dictionary /MultipleDataSources must be a boolean")
		}
		value, valid := multipleObject.Value.(bool)
		if !valid { return postScriptLanguageError(ErrTypeCheck, "image dictionary /MultipleDataSources is malformed") }
		multipleDataSources = value
	}
	sourceObject, found, err := get("DataSource")
	if err != nil { return postScriptLanguageError(ErrInvalidAccess, err.Error()) }
	if !found { return postScriptLanguageError(ErrUndefinedName, "image dictionary is missing /DataSource") }
	var data []byte
	var componentSources [3]psobject.Object
	if multipleDataSources {
		if channels != 3 || imageDeviceN != nil {
			return postScriptLanguageError(ErrRangeCheck, "image dictionary /MultipleDataSources currently requires DeviceRGB")
		}
		if sourceObject.Kind != psobject.ArrayKind {
			return postScriptLanguageError(ErrTypeCheck, "image dictionary /DataSource must be an array when /MultipleDataSources is true")
		}
		array, valid := sourceObject.Value.(*psobject.Array)
		if !valid || array == nil { return postScriptLanguageError(ErrTypeCheck, "image dictionary /DataSource array is malformed") }
		values, readErr := array.Values()
		if readErr != nil { return postScriptLanguageError(ErrInvalidAccess, readErr.Error()) }
		if len(values) != 3 {
			return postScriptLanguageError(ErrRangeCheck, "image dictionary /DataSource must contain three component sources")
		}
		copy(componentSources[:], values)
		for index, source := range componentSources {
			// Array construction can leave executable names in a literal
			// /DataSource array. Resolve those names in the current dictionary
			// stack before validating the three independently supplied planes.
			if source.Kind == psobject.NameKind {
				name := psobject.Object{Kind: psobject.LiteralNameKind, Value: source.Value}
				resolved, found, lookupErr := context.DictionaryStack.Lookup(name)
				if lookupErr != nil {
					return postScriptLanguageErrorWithCause(ErrInvalidAccess, lookupErr, "image dictionary component source name lookup failed")
				}
				if !found {
					return postScriptLanguageError(ErrUndefinedName, fmt.Sprintf("undefined image dictionary component source %v", source.Value))
				}
				source = resolved
				componentSources[index] = resolved
			}
			switch source.Kind {
			case psobject.StringKind:
				value, valid := source.Value.(*psobject.String)
				if !valid || value == nil { return postScriptLanguageError(ErrTypeCheck, "image dictionary component source is a malformed string") }
			case psobject.FileKind:
				// File-backed planes are read independently below, using the
				// same bounded reader and filter-EOF handling as a chunky source.
			case psobject.ProcedureKind:
				if source.Children == nil { return postScriptLanguageError(ErrTypeCheck, "image dictionary component procedure is malformed") }
				if procedureAccess(source) == psobject.NoAccess { return postScriptLanguageError(ErrInvalidAccess, "image dictionary component procedure is not executable") }
			default:
				return postScriptLanguageError(ErrTypeCheck, "image dictionary component sources must be strings, files, or procedures")
			}
		}
	} else if sourceObject.Kind == psobject.StringKind {
		source, valid := sourceObject.Value.(*psobject.String)
		if !valid || source == nil { return postScriptLanguageError(ErrTypeCheck, "image dictionary /DataSource is malformed") }
		data, err = source.Bytes()
		if err != nil { return postScriptLanguageError(ErrInvalidAccess, err.Error()) }
	} else if sourceObject.Kind == psobject.FileKind {
		rowBits := width * bits * int64(channels)
		rowBytes := (rowBits + 7) / 8
		required := rowBytes * height
		if required <= 0 || required > int64(raster.DefaultMaxPixels) {
			return postScriptLanguageError(ErrLimitCheck, "image dictionary data source exceeds the raster byte limit")
		}
		data, err = readImageFileSource(context, sourceObject, int(required))
		if err != nil {
			return err
		}
	} else if sourceObject.Kind == psobject.ProcedureKind {
		if sourceObject.Children == nil {
			return postScriptLanguageError(ErrTypeCheck, "image dictionary /DataSource procedure is malformed")
		}
		if procedureAccess(sourceObject) == psobject.NoAccess {
			return postScriptLanguageError(ErrInvalidAccess, "image dictionary /DataSource procedure is not executable")
		}
	} else {
		return postScriptLanguageError(ErrTypeCheck, "image dictionary /DataSource must be a string, procedure, or readable file")
	}
	interpolate := false
	interpolateObject, hasInterpolate, err := get("Interpolate")
	if err != nil { return postScriptLanguageError(ErrInvalidAccess, err.Error()) }
	if hasInterpolate {
		if interpolateObject.Kind != psobject.BooleanKind {
			return postScriptLanguageError(ErrTypeCheck, "image dictionary /Interpolate must be a boolean")
		}
		value, valid := interpolateObject.Value.(bool)
		if !valid { return postScriptLanguageError(ErrTypeCheck, "image dictionary /Interpolate is malformed") }
		interpolate = value
	}
	var decode []float64
	decodeObject, hasDecode, err := get("Decode")
	if err != nil { return postScriptLanguageError(ErrInvalidAccess, err.Error()) }
	if hasDecode {
		if decodeObject.Kind != psobject.ArrayKind { return postScriptLanguageError(ErrTypeCheck, "image dictionary /Decode must be an array") }
		array, valid := decodeObject.Value.(*psobject.Array)
		if !valid || array == nil { return postScriptLanguageError(ErrTypeCheck, "image dictionary /Decode is malformed") }
		values, readErr := array.Values()
		if readErr != nil { return postScriptLanguageError(ErrInvalidAccess, readErr.Error()) }
		if len(values) != channels*2 { return postScriptLanguageError(ErrRangeCheck, "image dictionary /Decode must contain two values per component") }
		decode = make([]float64, len(values))
		for index, value := range values {
			number, valid := numeric(value)
			if !valid { return postScriptLanguageError(ErrTypeCheck, "image dictionary /Decode values must be finite numbers") }
			decode[index] = number
		}
	}
	state, err := graphicsState(context, "image")
	if err != nil { return err }
	if multipleDataSources {
		planeRowBytes := (width*bits + 7) / 8
		planeBytes := planeRowBytes * height
		if planeBytes <= 0 || planeBytes > int64(raster.DefaultMaxPixels)/3 {
			return postScriptLanguageError(ErrLimitCheck, "image dictionary component planes exceed the raster byte limit")
		}
		marker := &executionMarker{
			kind: markerImageSource, imageWidth: int(width), imageHeight: int(height),
			imageBits: int(bits), imageChannels: 3, imageMulti: true,
			imageOperandDepth: context.OperandStack.Len() - 1,
			imageBytes: int(planeBytes), imagePlaneBytes: int(planeBytes),
			imageMatrix: [6]float64{matrix.A, matrix.B, matrix.C, matrix.D, matrix.TX, matrix.TY},
			imageDecode: append([]float64(nil), decode...), imageInterpolate: interpolate,
		}
		firstProcedure := -1
		for channel, source := range componentSources {
			marker.imageSources[channel] = source
			switch source.Kind {
			case psobject.StringKind:
				value := source.Value.(*psobject.String)
				componentData, readErr := value.Bytes()
				if readErr != nil { return postScriptLanguageError(ErrInvalidAccess, readErr.Error()) }
				if len(componentData) < int(planeBytes) {
					return postScriptLanguageError(ErrRangeCheck, "image dictionary component string is shorter than its packed image data")
				}
				marker.imagePlanes[channel] = append([]byte(nil), componentData[:int(planeBytes)]...)
			case psobject.FileKind:
				componentData, readErr := readImageFileSource(context, source, int(planeBytes))
				if readErr != nil { return readErr }
				marker.imagePlanes[channel] = componentData
			case psobject.ProcedureKind:
				if firstProcedure < 0 { firstProcedure = channel }
			}
		}
		if firstProcedure >= 0 {
			marker.imageSourceIndex = firstProcedure
			marker.procedure = componentSources[firstProcedure]
			marker.imageData = make([]byte, 0, min(int(planeBytes), 64*1024))
			if err := scheduleImageSource(context.ExecutionStack, marker); err != nil { return err }
			_, _ = context.OperandStack.Pop()
			return nil
		}
		interleaved, interleaveErr := interleaveColorImagePlanes(int(width), int(height), int(bits), marker.imagePlanes)
		if interleaveErr != nil { return interleaveErr }
		drawErr := state.DrawColorImageBitsWithDecodeAndInterpolation(int(width), int(height), int(bits), matrix, interleaved, decode, interpolate)
		if drawErr != nil {
			switch {
			case errors.Is(drawErr, graphics.ErrInvalidImageDimensions), errors.Is(drawErr, graphics.ErrUnsupportedImageBits),
				errors.Is(drawErr, graphics.ErrInvalidImageData), errors.Is(drawErr, graphics.ErrInvalidImageMatrix), errors.Is(drawErr, graphics.ErrInvalidImageDecode):
				return postScriptLanguageError(ErrRangeCheck, drawErr.Error())
			default: return drawErr
			}
		}
		_, _ = context.OperandStack.Pop()
		return nil
	}
	if sourceObject.Kind == psobject.ProcedureKind {
		rowBits := width * bits * int64(channels)
		rowBytes := (rowBits + 7) / 8
		required := rowBytes * height
		if required <= 0 || required > int64(raster.DefaultMaxPixels) {
			return postScriptLanguageError(ErrLimitCheck, "image dictionary data source exceeds the raster byte limit")
		}
		marker := &executionMarker{
			kind: markerImageSource, procedure: sourceObject,
			imageWidth: int(width), imageHeight: int(height), imageBits: int(bits), imageChannels: channels,
			imageMatrix: [6]float64{matrix.A, matrix.B, matrix.C, matrix.D, matrix.TX, matrix.TY},
			imageBytes: int(required), imageData: make([]byte, 0, min(int(required), 64*1024)),
			imageOperandDepth: context.OperandStack.Len() - 1,
			imageDecode: append([]float64(nil), decode...), imageInterpolate: interpolate, imageDeviceN: imageDeviceN,
		}
		if err := scheduleImageSource(context.ExecutionStack, marker); err != nil {
			return err
		}
		_, _ = context.OperandStack.Pop()
		return nil
	}
	var drawErr error
	if imageDeviceN != nil {
		drawErr = state.DrawDeviceNImageBitsWithDecodeAndInterpolation(int(width), int(height), int(bits), matrix, data, decode, interpolate, *imageDeviceN)
	} else if channels == 1 {
		drawErr = state.DrawImageWithDecodeAndInterpolation(int(width), int(height), int(bits), matrix, data, decode, interpolate)
	} else if channels == 3 {
		drawErr = state.DrawColorImageBitsWithDecodeAndInterpolation(int(width), int(height), int(bits), matrix, data, decode, interpolate)
	} else if channels == 4 {
		drawErr = state.DrawCMYKImageBitsWithDecodeAndInterpolation(int(width), int(height), int(bits), matrix, data, decode, interpolate)
	} else { return postScriptLanguageError(ErrRangeCheck, "image supports only DeviceGray, DeviceRGB, DeviceCMYK, or DeviceN samples") }
	if drawErr != nil {
		switch {
		case errors.Is(drawErr, graphics.ErrInvalidImageDimensions), errors.Is(drawErr, graphics.ErrUnsupportedImageBits),
			errors.Is(drawErr, graphics.ErrInvalidImageData), errors.Is(drawErr, graphics.ErrInvalidImageMatrix),
			errors.Is(drawErr, graphics.ErrInvalidImageDecode), errors.Is(drawErr, graphics.ErrInvalidDeviceNTintValues), errors.Is(drawErr, graphics.ErrInvalidDeviceNTintTransform):
			return postScriptLanguageError(ErrRangeCheck, drawErr.Error())
		default: return drawErr
		}
	}
	_, _ = context.OperandStack.Pop()
	return nil
}

// readImageFileSource reads only the bounded packed image payload. Filter
// files are drained to their own EOF after the payload so ASCII85 terminators
// are consumed; ordinary currentfile streams are never drained past the image.
func readImageFileSource(context *ExecutionContext, sourceObject psobject.Object, required int) ([]byte, error) {
	if context == nil || required <= 0 || int64(required) > raster.DefaultMaxPixels {
		return nil, postScriptLanguageError(ErrLimitCheck, "image file data source exceeds the raster byte limit")
	}
	source, err := fileOperand(sourceObject, "image")
	if err != nil {
		return nil, err
	}
	if !source.CanRead() {
		return nil, postScriptLanguageError(ErrInvalidAccess, "image data-source file is not readable")
	}
	data := make([]byte, required)
	if _, err := io.ReadFull(source, data); err != nil {
		return nil, postScriptLanguageErrorWithCause(ErrIOError, err, "image data-source file ended before the packed image payload was complete")
	}
	if kind := context.filterKinds[source]; kind == "ASCII85Decode" || kind == "FlateDecode" {
		if _, err := io.Copy(io.Discard, source); err != nil {
			return nil, postScriptLanguageErrorWithCause(ErrIOError, err, "image data-source filter failed while reaching its end")
		}
	}
	return data, nil
}

// scheduleImageSource places a continuation below the source procedure so the
// ordinary interpreter loop executes and budgets every procedure object.
func scheduleImageSource(stack *ExecutionStack, marker *executionMarker) error {
	if stack == nil {
		return fmt.Errorf("vm: image requires an active execution stack")
	}
	if err := validateExecutionMarker(marker); err != nil {
		return err
	}
	if len(marker.procedure.Children)+1 > stack.limit-stack.Len() {
		return ErrExecStackOverflow
	}
	if err := stack.Push(markerObject(marker)); err != nil {
		return err
	}
	if err := scheduleObject(stack, marker.procedure); err != nil {
		_, _ = stack.Pop()
		return err
	}
	return nil
}

// resumeImageSource consumes one string returned by the data-source procedure.
// It re-schedules the procedure until enough bytes exist for the complete image.
func resumeImageSource(context *ExecutionContext, stack *ExecutionStack, marker *executionMarker) error {
	if context == nil || context.OperandStack == nil || marker == nil {
		return fmt.Errorf("vm: invalid image source continuation")
	}
	chunkObject, err := context.OperandStack.Pop()
	if err != nil {
		return postScriptLanguageError(ErrStackUnderflow, "image data-source procedure did not return a string")
	}
	// A data-source invocation returns one string. Discard any temporary
	// operands it left above the caller boundary before rescheduling it.
	for index := marker.imageOperandDepth; index < context.OperandStack.Len(); index++ {
		context.OperandStack.values[index] = psobject.Object{}
	}
	if context.OperandStack.Len() > marker.imageOperandDepth {
		context.OperandStack.values = context.OperandStack.values[:marker.imageOperandDepth]
	}
	if chunkObject.Kind != psobject.StringKind {
		return postScriptLanguageError(ErrTypeCheck, "image data-source procedure must return a string")
	}
	chunk, ok := chunkObject.Value.(*psobject.String)
	if !ok || chunk == nil {
		return postScriptLanguageError(ErrTypeCheck, "image data-source procedure returned a malformed string")
	}
	data, err := chunk.Bytes()
	if err != nil {
		return postScriptLanguageError(ErrInvalidAccess, err.Error())
	}
	remaining := marker.imageBytes - len(marker.imageData)
	if len(data) > remaining {
		data = data[:remaining]
	}
	marker.imageData = append(marker.imageData, data...)
	prematureEnd := len(data) == 0
	if len(marker.imageData) < marker.imageBytes && !prematureEnd {
		return scheduleImageSource(stack, marker)
	}
	if marker.imageMulti {
		if prematureEnd {
			// Keep the bytes already supplied by this component. Planar
			// components have independent byte-aligned rows, so the common
			// complete-row prefix can still be rendered safely after all
			// component sources have been consumed.
			marker.imagePrematureEnd = true
		}
		marker.imagePlanes[marker.imageSourceIndex] = append([]byte(nil), marker.imageData...)
		for channel := marker.imageSourceIndex + 1; channel < 3; channel++ {
			source := marker.imageSources[channel]
			if source.Kind == psobject.StringKind || source.Kind == psobject.FileKind {
				continue
			}
			marker.imageSourceIndex = channel
			marker.procedure = source
			marker.imageData = marker.imageData[:0]
			return scheduleImageSource(stack, marker)
		}

		interleaveHeight := marker.imageHeight
		if marker.imagePrematureEnd {
			// Planar components have independent byte-aligned rows. Once any
			// procedure reaches EOF, only rows complete in every plane may be
			// interleaved; partial bytes from a later row must not be mistaken
			// for a complete chunky RGB scanline.
			planeRowBytes := (marker.imageWidth*marker.imageBits + 7) / 8
			for _, plane := range marker.imagePlanes {
				rows := len(plane) / planeRowBytes
				if rows < interleaveHeight {
					interleaveHeight = rows
				}
			}
			if interleaveHeight == 0 {
				return postScriptLanguageError(ErrRangeCheck, "planar colorimage sources ended before a complete common row")
			}
			for channel := range marker.imagePlanes {
				marker.imagePlanes[channel] = marker.imagePlanes[channel][:interleaveHeight*planeRowBytes]
			}
		}
		var interleaved []byte
		if interleaveHeight > 0 {
			var err error
			interleaved, err = interleaveColorImagePlanes(marker.imageWidth, interleaveHeight, marker.imageBits, marker.imagePlanes)
			if err != nil {
				return err
			}
		}
		marker.imageData = interleaved
		prematureEnd = marker.imagePrematureEnd
		marker.imageMulti = false
	}
	matrix := graphics.Matrix{A: marker.imageMatrix[0], B: marker.imageMatrix[1], C: marker.imageMatrix[2], D: marker.imageMatrix[3], TX: marker.imageMatrix[4], TY: marker.imageMatrix[5]}
	operationName := "image"
	if marker.imageChannels == 3 {
		operationName = "colorimage"
	}
	if marker.imageMask {
		operationName = "imagemask"
	}
	state, err := graphicsState(context, operationName)
	if err != nil {
		return err
	}
	var drawErr error
	if marker.imageMask {
		paint := color.RGBA{R: marker.imageMaskColor[0], G: marker.imageMaskColor[1], B: marker.imageMaskColor[2], A: marker.imageMaskColor[3]}
		if prematureEnd {
			drawErr = state.DrawImageMaskWithColorPartial(marker.imageWidth, marker.imageHeight, marker.imageMaskPolarity, matrix, marker.imageData, paint)
		} else {
			drawErr = state.DrawImageMaskWithColor(marker.imageWidth, marker.imageHeight, marker.imageMaskPolarity, matrix, marker.imageData, paint)
		}
	} else if prematureEnd {
		drawErr = state.DrawImageDataPartialWithDecodeAndInterpolation(marker.imageWidth, marker.imageHeight, marker.imageBits, matrix, marker.imageData, marker.imageChannels, marker.imageDecode, marker.imageInterpolate, marker.imageDeviceN)
	} else if marker.imageDeviceN != nil {
		drawErr = state.DrawDeviceNImageBitsWithDecodeAndInterpolation(marker.imageWidth, marker.imageHeight, marker.imageBits, matrix, marker.imageData, marker.imageDecode, marker.imageInterpolate, *marker.imageDeviceN)
	} else if marker.imageChannels == 3 {
		drawErr = state.DrawColorImageBitsWithDecodeAndInterpolation(marker.imageWidth, marker.imageHeight, marker.imageBits, matrix, marker.imageData, marker.imageDecode, marker.imageInterpolate)
	} else if marker.imageChannels == 4 {
		drawErr = state.DrawCMYKImageBitsWithDecodeAndInterpolation(marker.imageWidth, marker.imageHeight, marker.imageBits, matrix, marker.imageData, marker.imageDecode, marker.imageInterpolate)
	} else {
		drawErr = state.DrawImageWithDecodeAndInterpolation(marker.imageWidth, marker.imageHeight, marker.imageBits, matrix, marker.imageData, marker.imageDecode, marker.imageInterpolate)
	}
	if drawErr != nil {
		switch {
		case errors.Is(drawErr, graphics.ErrInvalidImageDimensions), errors.Is(drawErr, graphics.ErrUnsupportedImageBits), errors.Is(drawErr, graphics.ErrInvalidImageData), errors.Is(drawErr, graphics.ErrInvalidImageMatrix), errors.Is(drawErr, graphics.ErrInvalidImageDecode), errors.Is(drawErr, graphics.ErrInvalidDeviceNTintValues), errors.Is(drawErr, graphics.ErrInvalidDeviceNTintTransform):
			return postScriptLanguageError(ErrRangeCheck, drawErr.Error())
		default:
			return drawErr
		}
	}
	return nil
}



// operatorImageMask implements the five-operand PostScript imagemask form:
// width height polarity matrix data-source imagemask.
func operatorImageMask(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil {
		return fmt.Errorf("vm: imagemask requires an operand stack")
	}
	stack := context.OperandStack
	if stack.Len() < 5 { return ErrStackUnderflow }
	widthObject, _ := stack.Peek(4)
	heightObject, _ := stack.Peek(3)
	polarityObject, _ := stack.Peek(2)
	matrixObject, _ := stack.Peek(1)
	sourceObject, _ := stack.Peek(0)
	if widthObject.Kind != psobject.IntegerKind || heightObject.Kind != psobject.IntegerKind || polarityObject.Kind != psobject.BooleanKind {
		return postScriptLanguageError(ErrTypeCheck, "imagemask requires integer dimensions and a boolean polarity")
	}
	width, widthOK := widthObject.Value.(int64)
	height, heightOK := heightObject.Value.(int64)
	polarity, polarityOK := polarityObject.Value.(bool)
	if !widthOK || !heightOK || !polarityOK {
		return postScriptLanguageError(ErrTypeCheck, "imagemask received malformed dimensions or polarity")
	}
	if width <= 0 || height <= 0 || width > int64(^uint(0)>>1) || height > int64(^uint(0)>>1) {
		return postScriptLanguageError(ErrRangeCheck, "imagemask dimensions must be positive and representable")
	}
	matrix, _, err := matrixFromArray(matrixObject)
	if err != nil { return err }
	if width > raster.DefaultMaxPixels/height {
		return postScriptLanguageError(ErrLimitCheck, "imagemask dimensions exceed the raster pixel limit")
	}
	if sourceObject.Kind == psobject.ProcedureKind {
		if sourceObject.Children == nil {
			return postScriptLanguageError(ErrTypeCheck, "malformed imagemask data-source procedure")
		}
		if procedureAccess(sourceObject) == psobject.NoAccess {
			return postScriptLanguageError(ErrInvalidAccess, "imagemask data-source procedure is not executable")
		}
		rowBytes := (width + 7) / 8
		required := rowBytes * height
		if required <= 0 || required > int64(raster.DefaultMaxPixels) {
			return postScriptLanguageError(ErrLimitCheck, "imagemask data source exceeds the raster byte limit")
		}
		state, err := graphicsState(context, "imagemask")
		if err != nil { return err }
		paint := state.FillColor()
		marker := &executionMarker{
			kind: markerImageSource, procedure: sourceObject,
			imageWidth: int(width), imageHeight: int(height), imageBits: 1, imageChannels: 1,
			imageMatrix: [6]float64{matrix.A, matrix.B, matrix.C, matrix.D, matrix.TX, matrix.TY},
			imageBytes: int(required), imageData: make([]byte, 0, min(int(required), 64*1024)),
			imageOperandDepth: stack.Len() - 5,
			imageMask: true, imageMaskPolarity: polarity,
			imageMaskColor: [4]uint8{paint.R, paint.G, paint.B, paint.A},
		}
		if err := scheduleImageSource(context.ExecutionStack, marker); err != nil {
			return err
		}
		stack.values = stack.values[:stack.Len()-5]
		return nil
	}
	if sourceObject.Kind != psobject.StringKind {
		return postScriptLanguageError(ErrTypeCheck, "imagemask data source must be a string or procedure")
	}
	source, ok := sourceObject.Value.(*psobject.String)
	if !ok || source == nil {
		return postScriptLanguageError(ErrTypeCheck, "imagemask received a malformed string")
	}
	data, err := source.Bytes()
	if err != nil { return postScriptLanguageError(ErrInvalidAccess, err.Error()) }
	state, err := graphicsState(context, "imagemask")
	if err != nil { return err }
	if err := state.DrawImageMask(int(width), int(height), polarity, matrix, data); err != nil {
		switch {
		case errors.Is(err, graphics.ErrInvalidImageDimensions), errors.Is(err, graphics.ErrInvalidImageData), errors.Is(err, graphics.ErrInvalidImageMatrix):
			return postScriptLanguageError(ErrRangeCheck, err.Error())
		default:
			return err
		}
	}
	stack.values = stack.values[:stack.Len()-5]
	return nil
}

func operatorColorImage(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil {
		return fmt.Errorf("vm: colorimage requires an operand stack")
	}
	stack := context.OperandStack
	if stack.Len() < 7 {
		return ErrStackUnderflow
	}
	multiObject, _ := stack.Peek(1)
	componentsObject, _ := stack.Peek(0)
	if multiObject.Kind != psobject.BooleanKind {
		return postScriptLanguageError(ErrTypeCheck, "colorimage requires a boolean multi flag")
	}
	multi, multiOK := multiObject.Value.(bool)
	if !multiOK {
		return postScriptLanguageError(ErrTypeCheck, "colorimage received a malformed multi flag")
	}
	operandOffset := 6
	if multi {
		operandOffset = 8
		if stack.Len() < 9 {
			return ErrStackUnderflow
		}
	}
	widthObject, _ := stack.Peek(operandOffset)
	heightObject, _ := stack.Peek(operandOffset - 1)
	bitsObject, _ := stack.Peek(operandOffset - 2)
	matrixObject, _ := stack.Peek(operandOffset - 3)
	sourceObject, _ := stack.Peek(operandOffset - 4)
	if widthObject.Kind != psobject.IntegerKind || heightObject.Kind != psobject.IntegerKind ||
		bitsObject.Kind != psobject.IntegerKind || componentsObject.Kind != psobject.IntegerKind {
		return postScriptLanguageError(ErrTypeCheck, "colorimage requires integer dimensions, bit depth, and component count")
	}
	width, widthOK := widthObject.Value.(int64)
	height, heightOK := heightObject.Value.(int64)
	bits, bitsOK := bitsObject.Value.(int64)
	components, componentsOK := componentsObject.Value.(int64)
	if !widthOK || !heightOK || !bitsOK || !componentsOK {
		return postScriptLanguageError(ErrTypeCheck, "malformed colorimage operands")
	}
	if width <= 0 || height <= 0 || width > int64(^uint(0)>>1) || height > int64(^uint(0)>>1) ||
		(bits != 1 && bits != 2 && bits != 4 && bits != 8 && bits != 12) || components != 3 {
		return postScriptLanguageError(ErrRangeCheck, "colorimage supports positive dimensions, 1-, 2-, 4-, 8-, or 12-bit samples, and three components")
	}
	if width > raster.DefaultMaxPixels/height {
		return postScriptLanguageError(ErrLimitCheck, "colorimage dimensions exceed the raster pixel limit")
	}
	matrix, _, err := matrixFromArray(matrixObject)
	if err != nil {
		return err
	}
	if multi {
		return operatorColorImageMulti(context, stack, width, height, bits, matrix, [3]psobject.Object{
			stackValueAt(stack, 4), stackValueAt(stack, 3), stackValueAt(stack, 2),
		})
	}

	if sourceObject.Kind == psobject.ProcedureKind {
		if sourceObject.Children == nil {
			return postScriptLanguageError(ErrTypeCheck, "malformed colorimage data-source procedure")
		}
		if procedureAccess(sourceObject) == psobject.NoAccess {
			return postScriptLanguageError(ErrInvalidAccess, "colorimage data-source procedure is not executable")
		}
		rowBits := width * bits * 3
		rowBytes := (rowBits + 7) / 8
		required := rowBytes * height
		if required <= 0 || required > int64(raster.DefaultMaxPixels) {
			return postScriptLanguageError(ErrLimitCheck, "colorimage data source exceeds the raster byte limit")
		}
		marker := &executionMarker{
			kind: markerImageSource, procedure: sourceObject,
			imageWidth: int(width), imageHeight: int(height), imageBits: int(bits), imageChannels: 3,
			imageMatrix: [6]float64{matrix.A, matrix.B, matrix.C, matrix.D, matrix.TX, matrix.TY},
			imageBytes: int(required), imageData: make([]byte, 0, min(int(required), 64*1024)),
			imageOperandDepth: stack.Len() - 7,
		}
		if err := scheduleImageSource(context.ExecutionStack, marker); err != nil {
			return err
		}
		stack.values = stack.values[:stack.Len()-7]
		return nil
	}
	if sourceObject.Kind != psobject.StringKind {
		return postScriptLanguageError(ErrTypeCheck, "colorimage data source must be a string or procedure")
	}
	source, ok := sourceObject.Value.(*psobject.String)
	if !ok || source == nil {
		return postScriptLanguageError(ErrTypeCheck, "malformed colorimage string")
	}
	data, err := source.Bytes()
	if err != nil {
		return postScriptLanguageError(ErrInvalidAccess, err.Error())
	}
	state, err := graphicsState(context, "colorimage")
	if err != nil {
		return err
	}
	if err := state.DrawColorImageBits(int(width), int(height), int(bits), matrix, data); err != nil {
		switch {
		case errors.Is(err, graphics.ErrInvalidImageDimensions), errors.Is(err, graphics.ErrInvalidImageData), errors.Is(err, graphics.ErrInvalidImageMatrix):
			return postScriptLanguageError(ErrRangeCheck, err.Error())
		default:
			return err
		}
	}
	stack.values = stack.values[:stack.Len()-7]
	return nil
}


// operatorColorImageMulti implements the planar three-data-source form of
// colorimage. Each component stream has its own byte-aligned scanlines.
func operatorColorImageMulti(context *ExecutionContext, stack *OperandStack, width, height, bits int64, matrix graphics.Matrix, sources [3]psobject.Object) error {
	rowBits := width * bits
	rowBytes := (rowBits + 7) / 8
	planeBytes := rowBytes * height
	if planeBytes <= 0 || planeBytes > raster.DefaultMaxPixels/3 {
		return postScriptLanguageError(ErrLimitCheck, "combined colorimage component planes exceed the raster byte limit")
	}
	marker := &executionMarker{
		kind: markerImageSource, imageWidth: int(width), imageHeight: int(height),
		imageBits: int(bits), imageChannels: 3, imageMulti: true,
		imageOperandDepth: stack.Len() - 9,
		imageMatrix: [6]float64{matrix.A, matrix.B, matrix.C, matrix.D, matrix.TX, matrix.TY},
		imageBytes: int(planeBytes), imagePlaneBytes: int(planeBytes),
	}
	for channel, source := range sources {
		marker.imageSources[channel] = source
		switch source.Kind {
		case psobject.StringKind:
			value, ok := source.Value.(*psobject.String)
			if !ok || value == nil {
				return postScriptLanguageError(ErrTypeCheck, "colorimage component source is a malformed string")
			}
			data, err := value.Bytes()
			if err != nil {
				return postScriptLanguageError(ErrInvalidAccess, err.Error())
			}
			if len(data) < int(planeBytes) {
				return postScriptLanguageError(ErrRangeCheck, "colorimage component string is shorter than its packed image data")
			}
			marker.imagePlanes[channel] = append([]byte(nil), data[:int(planeBytes)]...)
		case psobject.ProcedureKind:
			if source.Children == nil {
				return postScriptLanguageError(ErrTypeCheck, "malformed colorimage component procedure")
			}
			if procedureAccess(source) == psobject.NoAccess {
				return postScriptLanguageError(ErrInvalidAccess, "colorimage component procedure is not executable")
			}
		default:
			return postScriptLanguageError(ErrTypeCheck, "colorimage component source must be a string or procedure")
		}
	}
	for channel, source := range sources {
		if source.Kind != psobject.ProcedureKind {
			continue
		}
		marker.imageSourceIndex = channel
		marker.procedure = source
		marker.imageData = make([]byte, 0, min(int(planeBytes), 64*1024))
		if err := scheduleImageSource(context.ExecutionStack, marker); err != nil {
			return err
		}
		stack.values = stack.values[:stack.Len()-9]
		return nil
	}
	interleaved, err := interleaveColorImagePlanes(int(width), int(height), int(bits), marker.imagePlanes)
	if err != nil {
		return err
	}
	state, err := graphicsState(context, "colorimage")
	if err != nil {
		return err
	}
	if err := state.DrawColorImageBits(int(width), int(height), int(bits), matrix, interleaved); err != nil {
		switch {
		case errors.Is(err, graphics.ErrInvalidImageDimensions), errors.Is(err, graphics.ErrInvalidImageData), errors.Is(err, graphics.ErrInvalidImageMatrix):
			return postScriptLanguageError(ErrRangeCheck, err.Error())
		default:
			return err
		}
	}
	stack.values = stack.values[:stack.Len()-9]
	return nil
}

func stackValueAt(stack *OperandStack, depth int) psobject.Object {
	value, _ := stack.Peek(depth)
	return value
}

// interleaveColorImagePlanes packs three independently byte-aligned component
// planes into the interleaved RGB sample layout consumed by the graphics layer.
func interleaveColorImagePlanes(width, height, bits int, planes [3][]byte) ([]byte, error) {
	if width <= 0 || height <= 0 || bits != 1 && bits != 2 && bits != 4 && bits != 8 && bits != 12 {
		return nil, postScriptLanguageError(ErrRangeCheck, "invalid planar colorimage dimensions or bit depth")
	}
	planeRowBytes64 := (int64(width)*int64(bits) + 7) / 8
	outputRowBytes64 := (int64(width)*int64(bits)*3 + 7) / 8
	if outputRowBytes64 > raster.DefaultMaxPixels/int64(height) {
		return nil, postScriptLanguageError(ErrLimitCheck, "interleaved colorimage data exceeds the raster byte limit")
	}
	planeRowBytes := int(planeRowBytes64)
	outputRowBytes := int(outputRowBytes64)
	for channel := range planes {
		if len(planes[channel]) < planeRowBytes*height {
			return nil, postScriptLanguageError(ErrRangeCheck, "colorimage component data is incomplete")
		}
	}
	output := make([]byte, outputRowBytes*height)
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			for channel := 0; channel < 3; channel++ {
				sourceBit := x * bits
				destinationBit := (x*3 + channel) * bits
				for bit := 0; bit < bits; bit++ {
					sourceOffset := y*planeRowBytes*8 + sourceBit + bit
					value := (planes[channel][sourceOffset/8] >> uint(7-sourceOffset%8)) & 1
					destinationOffset := y*outputRowBytes*8 + destinationBit + bit
					output[destinationOffset/8] |= value << uint(7-destinationOffset%8)
				}
			}
		}
	}
	return output, nil
}

func operatorCurrentColorSpace(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil {
		return fmt.Errorf("vm: currentcolorspace requires an operand stack")
	}
	state, err := graphicsState(context, "currentcolorspace")
	if err != nil {
		return err
	}
	if descriptor, ok := state.CurrentDeviceNColorSpace(); ok {
		var alternate string
		switch descriptor.Alternate {
		case graphics.DeviceNAlternateGray: alternate = "DeviceGray"
		case graphics.DeviceNAlternateRGB: alternate = "DeviceRGB"
		case graphics.DeviceNAlternateCMYK: alternate = "DeviceCMYK"
		default: return postScriptLanguageError(ErrRangeCheck, "currentcolorspace encountered an unsupported DeviceN alternate space")
		}
		if !descriptor.TintProgramAvailable { return postScriptLanguageError(ErrRangeCheck, "currentcolorspace cannot serialize a programmatic DeviceN transform without a PostScript procedure") }
		if len(descriptor.TintProgram) > separationTintProcedureStepLimit { return ErrExecutionLimit }
		procedure := make([]psobject.Object, 0, len(descriptor.TintProgram))
		for _, instruction := range descriptor.TintProgram {
			if instruction.IsNumber {
				if math.IsNaN(instruction.Number) || math.IsInf(instruction.Number, 0) { return postScriptLanguageError(ErrRangeCheck, "currentcolorspace encountered a non-finite DeviceN TintTransform number") }
				procedure = append(procedure, psobject.Object{Kind: psobject.RealKind, Value: instruction.Number})
				continue
			}
			switch instruction.Operator {
			case "dup", "exch", "pop", "add", "sub", "mul", "div", "neg", "abs", "sqrt":
				procedure = append(procedure, psobject.Object{Kind: psobject.NameKind, Value: instruction.Operator, Executable: true})
			default: return postScriptLanguageError(ErrRangeCheck, "currentcolorspace encountered an invalid DeviceN TintTransform instruction")
			}
		}
		names := make([]psobject.Object, len(descriptor.Colorants))
		for i, colorant := range descriptor.Colorants { names[i] = psobject.Object{Kind: psobject.LiteralNameKind, Value: colorant} }
		array := psobject.ArrayFrom([]psobject.Object{
			{Kind: psobject.LiteralNameKind, Value: "DeviceN"},
			{Kind: psobject.ArrayKind, Value: psobject.ArrayFrom(names)},
			{Kind: psobject.LiteralNameKind, Value: alternate},
			{Kind: psobject.ProcedureKind, Children: procedure},
		})
		return context.OperandStack.Push(psobject.Object{Kind: psobject.ArrayKind, Value: array})
	}
	if descriptor, ok := state.CurrentSeparationColorSpace(); ok {
		var alternate string
		switch descriptor.Alternate {
		case graphics.DeviceNAlternateGray:
			alternate = "DeviceGray"
		case graphics.DeviceNAlternateRGB:
			alternate = "DeviceRGB"
		case graphics.DeviceNAlternateCMYK:
			alternate = "DeviceCMYK"
		default:
			return postScriptLanguageError(ErrRangeCheck, "currentcolorspace encountered an unsupported Separation alternate space")
		}
		if !descriptor.TintProgramAvailable {
			return postScriptLanguageError(ErrRangeCheck, "currentcolorspace cannot serialize a programmatic Separation transform without a PostScript procedure")
		}
		if len(descriptor.TintProgram) > separationTintProcedureStepLimit {
			return ErrExecutionLimit
		}
		procedure := make([]psobject.Object, 0, len(descriptor.TintProgram))
		for _, instruction := range descriptor.TintProgram {
			if instruction.IsNumber {
				if math.IsNaN(instruction.Number) || math.IsInf(instruction.Number, 0) {
					return postScriptLanguageError(ErrRangeCheck, "currentcolorspace encountered a non-finite TintTransform number")
				}
				procedure = append(procedure, psobject.Object{Kind: psobject.RealKind, Value: instruction.Number})
				continue
			}
			switch instruction.Operator {
			case "dup", "exch", "pop", "add", "sub", "mul", "div", "neg", "abs", "sqrt":
				procedure = append(procedure, psobject.Object{Kind: psobject.NameKind, Value: instruction.Operator, Executable: true})
			default:
				return postScriptLanguageError(ErrRangeCheck, "currentcolorspace encountered an invalid TintTransform instruction")
			}
		}
		array := psobject.ArrayFrom([]psobject.Object{
			{Kind: psobject.LiteralNameKind, Value: "Separation"},
			{Kind: psobject.LiteralNameKind, Value: descriptor.Colorant},
			{Kind: psobject.LiteralNameKind, Value: alternate},
			{Kind: psobject.ProcedureKind, Children: procedure},
		})
		return context.OperandStack.Push(psobject.Object{Kind: psobject.ArrayKind, Value: array})
	}
	var name string
	switch state.CurrentDeviceColorSpace() {
	case graphics.DeviceGrayColorSpace:
		name = "DeviceGray"
	case graphics.DeviceRGBColorSpace:
		name = "DeviceRGB"
	case graphics.DeviceCMYKColorSpace:
		name = "DeviceCMYK"
	default:
		return postScriptLanguageError(ErrRangeCheck, "currentcolorspace encountered an unsupported device color space")
	}
	array := psobject.ArrayFrom([]psobject.Object{{Kind: psobject.LiteralNameKind, Value: name}})
	return context.OperandStack.Push(psobject.Object{Kind: psobject.ArrayKind, Value: array})
}

const separationTintProcedureStepLimit = 256
const separationTintProcedureStackLimit = 32

// evaluateSeparationTintProcedure intentionally implements a small, pure
// arithmetic subset. It never dispatches through systemdict or the host VM.
// imageDeviceNColorSpace builds an image-local DeviceN descriptor. ImageType 1
// dictionaries carry their own ordered colorants, alternate space, and
// TintTransform; they must not depend on a matching colorspace selected in the
// surrounding graphics state.
func imageDeviceNColorSpace(entries []psobject.Object) (graphics.DeviceNColorSpace, error) {
	if len(entries) != 4 {
		return graphics.DeviceNColorSpace{}, postScriptLanguageError(ErrRangeCheck, "image /DeviceN color-space array must contain four elements")
	}
	if entries[1].Kind != psobject.ArrayKind {
		return graphics.DeviceNColorSpace{}, postScriptLanguageError(ErrTypeCheck, "image /DeviceN colorants must be an array")
	}
	namesArray, ok := entries[1].Value.(*psobject.Array)
	if !ok || namesArray == nil {
		return graphics.DeviceNColorSpace{}, postScriptLanguageError(ErrTypeCheck, "image /DeviceN colorant array is malformed")
	}
	names, err := namesArray.Values()
	if err != nil {
		return graphics.DeviceNColorSpace{}, postScriptLanguageError(ErrInvalidAccess, err.Error())
	}
	if len(names) == 0 || len(names) > 16 {
		return graphics.DeviceNColorSpace{}, postScriptLanguageError(ErrRangeCheck, "image /DeviceN requires between 1 and 16 colorants")
	}
	colorants := make([]string, len(names))
	seen := make(map[string]struct{}, len(names))
	for index, item := range names {
		if item.Kind != psobject.NameKind && item.Kind != psobject.LiteralNameKind {
			return graphics.DeviceNColorSpace{}, postScriptLanguageError(ErrTypeCheck, "image /DeviceN colorants must be names")
		}
		name, valid := item.Value.(string)
		if !valid || name == "" || name == "All" {
			return graphics.DeviceNColorSpace{}, postScriptLanguageError(ErrRangeCheck, "image /DeviceN colorant name is invalid")
		}
		if name != "None" {
			if _, exists := seen[name]; exists {
				return graphics.DeviceNColorSpace{}, postScriptLanguageError(ErrRangeCheck, "image /DeviceN colorants contain duplicates")
			}
			seen[name] = struct{}{}
		}
		colorants[index] = name
	}
	if entries[2].Kind != psobject.NameKind && entries[2].Kind != psobject.LiteralNameKind {
		return graphics.DeviceNColorSpace{}, postScriptLanguageError(ErrTypeCheck, "image /DeviceN alternate space must be a name")
	}
	alternateName, ok := entries[2].Value.(string)
	if !ok {
		return graphics.DeviceNColorSpace{}, postScriptLanguageError(ErrTypeCheck, "image /DeviceN alternate space is malformed")
	}
	var alternate graphics.DeviceNAlternateSpace
	switch alternateName {
	case "DeviceGray":
		alternate = graphics.DeviceNAlternateGray
	case "DeviceRGB":
		alternate = graphics.DeviceNAlternateRGB
	case "DeviceCMYK":
		alternate = graphics.DeviceNAlternateCMYK
	default:
		return graphics.DeviceNColorSpace{}, postScriptLanguageError(ErrRangeCheck, fmt.Sprintf("unsupported image /DeviceN alternate space /%s", alternateName))
	}
	procedure, err := imageTintTransformProcedure(entries[3], "DeviceN")
	if err != nil {
		return graphics.DeviceNColorSpace{}, err
	}
	if len(procedure.Children) > separationTintProcedureStepLimit {
		return graphics.DeviceNColorSpace{}, ErrExecutionLimit
	}
	program := make([]graphics.SeparationTintInstruction, 0, len(procedure.Children))
	for _, instruction := range procedure.Children {
		if instruction.Kind == psobject.IntegerKind || instruction.Kind == psobject.RealKind {
			number, valid := numeric(instruction)
			if !valid || math.IsNaN(number) || math.IsInf(number, 0) {
				return graphics.DeviceNColorSpace{}, postScriptLanguageError(ErrTypeCheck, "image /DeviceN TintTransform contains an invalid number")
			}
			program = append(program, graphics.SeparationTintInstruction{Number: number, IsNumber: true})
			continue
		}
		operator, valid := instruction.Value.(string)
		if instruction.Kind != psobject.NameKind || !instruction.Executable || !valid {
			return graphics.DeviceNColorSpace{}, postScriptLanguageError(ErrTypeCheck, "image /DeviceN TintTransform contains an unsupported object")
		}
		switch operator {
		case "dup", "exch", "pop", "add", "sub", "mul", "div", "neg", "abs", "sqrt":
		default:
			return graphics.DeviceNColorSpace{}, postScriptLanguageError(ErrRangeCheck, "image /DeviceN TintTransform contains an unsupported operator")
		}
		program = append(program, graphics.SeparationTintInstruction{Operator: operator})
	}
	return graphics.DeviceNColorSpace{
		Colorants: colorants,
		Alternate: alternate,
		TintTransform: func(tints []float64) ([]float64, error) {
			return evaluateDeviceNTintProcedure(procedure, tints)
		},
		TintProgram: program,
		TintProgramAvailable: true,
	}, nil
}

// imageTintTransformProcedure accepts both inline procedure objects and
// executable runtime-array representations. executeonly arrays remain
// executable, so inspect their elements through ExecutableValues rather than
// the ordinary readability-gated Values method.
func imageTintTransformProcedure(value psobject.Object, family string) (psobject.Object, error) {
	switch value.Kind {
	case psobject.ProcedureKind:
		if procedureAccess(value) == psobject.NoAccess {
			return psobject.Object{}, postScriptLanguageError(ErrInvalidAccess, fmt.Sprintf("image /%s TintTransform is not executable", family))
		}
		if value.Children != nil {
			return value, nil
		}
		// Runtime dictionary values may retain procedure identity/access
		// separately while storing their executable body in an Array payload.
		// Materialize a detached instruction snapshot for the bounded evaluator.
		array, ok := value.Value.(*psobject.Array)
		if !ok || array == nil {
			return psobject.Object{}, postScriptLanguageError(ErrTypeCheck, fmt.Sprintf("image /%s TintTransform must be a procedure", family))
		}
		instructions, err := array.ExecutableValues()
		if err != nil {
			return psobject.Object{}, postScriptLanguageError(ErrInvalidAccess, err.Error())
		}
		value.Value = nil
		value.Children = instructions
		return value, nil
	case psobject.ArrayKind:
		array, ok := value.Value.(*psobject.Array)
		if !ok || array == nil || !value.Executable {
			return psobject.Object{}, postScriptLanguageError(ErrTypeCheck, fmt.Sprintf("image /%s TintTransform must be an executable procedure", family))
		}
		if array.Access() == psobject.NoAccess {
			return psobject.Object{}, postScriptLanguageError(ErrInvalidAccess, fmt.Sprintf("image /%s TintTransform is not executable", family))
		}
		instructions, err := array.ExecutableValues()
		if err != nil {
			return psobject.Object{}, postScriptLanguageError(ErrInvalidAccess, err.Error())
		}
		value.Kind = psobject.ProcedureKind
		value.Value = nil
		value.Children = instructions
		return value, nil
	default:
		return psobject.Object{}, postScriptLanguageError(ErrTypeCheck, fmt.Sprintf("image /%s TintTransform must be a procedure", family))
	}
}

func evaluateSeparationTintProcedure(procedure psobject.Object, tint float64) ([]float64, error) {
	return evaluateDeviceNTintProcedure(procedure, []float64{tint})
}

// evaluateDeviceNTintProcedure executes the bounded pure arithmetic subset
// with one initial operand for each declared DeviceN colorant.
func evaluateDeviceNTintProcedure(procedure psobject.Object, tints []float64) ([]float64, error) {
	if procedure.Kind != psobject.ProcedureKind || procedure.Children == nil {
		return nil, postScriptLanguageError(ErrTypeCheck, "DeviceN TintTransform must be a readable procedure")
	}
	if len(procedure.Children) > separationTintProcedureStepLimit {
		return nil, ErrExecutionLimit
	}
	if len(tints) == 0 || len(tints) > 16 { return nil, postScriptLanguageError(ErrRangeCheck, "DeviceN TintTransform input arity is invalid") }
	stack := make([]float64, 0, separationTintProcedureStackLimit)
	stack = append(stack, tints...)
	for _, instruction := range procedure.Children {
		switch instruction.Kind {
		case psobject.IntegerKind, psobject.RealKind:
			value, ok := numeric(instruction)
			if !ok || math.IsNaN(value) || math.IsInf(value, 0) {
				return nil, postScriptLanguageError(ErrTypeCheck, "TintTransform contains an invalid number")
			}
			stack = append(stack, value)
		case psobject.NameKind:
			if !instruction.Executable {
				return nil, postScriptLanguageError(ErrTypeCheck, "TintTransform contains a non-executable name")
			}
			name, ok := instruction.Value.(string)
			if !ok {
				return nil, postScriptLanguageError(ErrTypeCheck, "TintTransform contains a malformed operator name")
			}
			switch name {
			case "dup":
				if len(stack) < 1 { return nil, ErrStackUnderflow }
				stack = append(stack, stack[len(stack)-1])
			case "exch":
				if len(stack) < 2 { return nil, ErrStackUnderflow }
				stack[len(stack)-1], stack[len(stack)-2] = stack[len(stack)-2], stack[len(stack)-1]
			case "pop":
				if len(stack) < 1 { return nil, ErrStackUnderflow }
				stack = stack[:len(stack)-1]
			case "add", "sub", "mul", "div":
				if len(stack) < 2 { return nil, ErrStackUnderflow }
				right, left := stack[len(stack)-1], stack[len(stack)-2]
				stack = stack[:len(stack)-2]
				var result float64
				switch name {
				case "add": result = left + right
				case "sub": result = left - right
				case "mul": result = left * right
				case "div":
					if right == 0 { return nil, postScriptLanguageError(ErrUndefinedResult, "TintTransform division by zero") }
					result = left / right
				}
				if math.IsNaN(result) || math.IsInf(result, 0) {
					return nil, postScriptLanguageError(ErrUndefinedResult, "TintTransform produced a non-finite result")
				}
				stack = append(stack, result)
			case "neg", "abs", "sqrt":
				if len(stack) < 1 { return nil, ErrStackUnderflow }
				value := stack[len(stack)-1]
				switch name {
				case "neg": value = -value
				case "abs": value = math.Abs(value)
				case "sqrt":
					if value < 0 { return nil, postScriptLanguageError(ErrUndefinedResult, "TintTransform square root of a negative value") }
					value = math.Sqrt(value)
				}
				stack[len(stack)-1] = value
			default:
				return nil, postScriptLanguageError(ErrUndefinedName, fmt.Sprintf("TintTransform operator %q is not permitted", name))
			}
		default:
			return nil, postScriptLanguageError(ErrTypeCheck, "TintTransform contains an unsupported object")
		}
		if len(stack) > separationTintProcedureStackLimit { return nil, ErrStackOverflow }
	}
	if len(stack) == 0 { return nil, postScriptLanguageError(ErrRangeCheck, "TintTransform returned no components") }
	return append([]float64(nil), stack...), nil
}

func operatorSetColorSpace(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil { return fmt.Errorf("vm: setcolorspace requires an operand stack") }
	stack := context.OperandStack
	if stack.Len() < 1 { return ErrStackUnderflow }
	value, _ := stack.Peek(0)
	// Device color spaces may be selected directly by name; composite color
	// spaces such as Separation and DeviceN use the array form below.
	if value.Kind == psobject.NameKind || value.Kind == psobject.LiteralNameKind {
		name, ok := value.Value.(string)
		if !ok { return postScriptLanguageError(ErrTypeCheck, "malformed device color-space name") }
		var space graphics.DeviceColorSpace
		switch name {
		case "DeviceGray": space = graphics.DeviceGrayColorSpace
		case "DeviceRGB": space = graphics.DeviceRGBColorSpace
		case "DeviceCMYK": space = graphics.DeviceCMYKColorSpace
		default: return postScriptLanguageError(ErrRangeCheck, fmt.Sprintf("unsupported color space /%s", name))
		}
		state, err := graphicsState(context, "setcolorspace")
		if err != nil { return err }
		if err := state.SetDeviceColorSpace(space); err != nil { return postScriptLanguageError(ErrRangeCheck, err.Error()) }
		_, _ = stack.Pop()
		return nil
	}
	if value.Kind != psobject.ArrayKind { return postScriptLanguageError(ErrTypeCheck, "setcolorspace requires a color-space name or array") }
	array, ok := value.Value.(*psobject.Array)
	if !ok || array == nil { return postScriptLanguageError(ErrTypeCheck, "malformed color-space array") }
	entries, err := array.Values()
	if err != nil { return postScriptLanguageError(ErrInvalidAccess, err.Error()) }
	if len(entries) == 1 {
		if entries[0].Kind != psobject.NameKind && entries[0].Kind != psobject.LiteralNameKind {
			return postScriptLanguageError(ErrTypeCheck, "device color-space array must contain one name")
		}
		name, ok := entries[0].Value.(string)
		if !ok { return postScriptLanguageError(ErrTypeCheck, "malformed device color-space name") }
		var space graphics.DeviceColorSpace
		switch name {
		case "DeviceGray": space = graphics.DeviceGrayColorSpace
		case "DeviceRGB": space = graphics.DeviceRGBColorSpace
		case "DeviceCMYK": space = graphics.DeviceCMYKColorSpace
		default: return postScriptLanguageError(ErrRangeCheck, fmt.Sprintf("unsupported color space /%s", name))
		}
		state, err := graphicsState(context, "setcolorspace")
		if err != nil { return err }
		if err := state.SetDeviceColorSpace(space); err != nil { return postScriptLanguageError(ErrRangeCheck, err.Error()) }
		_, _ = stack.Pop()
		return nil
	}
	if len(entries) == 4 && (entries[0].Kind == psobject.NameKind || entries[0].Kind == psobject.LiteralNameKind) && entries[0].Value == "DeviceN" {
		if entries[1].Kind != psobject.ArrayKind { return postScriptLanguageError(ErrTypeCheck, "DeviceN colorants must be an array of names") }
		namesArray, ok := entries[1].Value.(*psobject.Array)
		if !ok || namesArray == nil { return postScriptLanguageError(ErrTypeCheck, "malformed DeviceN colorant array") }
		names, err := namesArray.Values()
		if err != nil { return postScriptLanguageError(ErrInvalidAccess, err.Error()) }
		if len(names) == 0 || len(names) > 16 { return postScriptLanguageError(ErrRangeCheck, "DeviceN requires between 1 and 16 colorants") }
		colorants := make([]string, len(names))
		seen := make(map[string]struct{}, len(names))
		for i, nameObject := range names {
			if nameObject.Kind != psobject.NameKind && nameObject.Kind != psobject.LiteralNameKind { return postScriptLanguageError(ErrTypeCheck, "DeviceN colorant names must be names") }
			name, ok := nameObject.Value.(string)
			if !ok || name == "" || name == "All" { return postScriptLanguageError(ErrRangeCheck, "invalid DeviceN colorant name") }
			if name != "None" {
				if _, exists := seen[name]; exists { return postScriptLanguageError(ErrRangeCheck, "duplicate DeviceN colorant name") }
				seen[name] = struct{}{}
			}
			colorants[i] = name
		}
		if entries[2].Kind != psobject.NameKind && entries[2].Kind != psobject.LiteralNameKind { return postScriptLanguageError(ErrTypeCheck, "DeviceN alternate space must be a name") }
		alternateName, ok := entries[2].Value.(string)
		if !ok { return postScriptLanguageError(ErrTypeCheck, "malformed DeviceN alternate space") }
		var alternate graphics.DeviceNAlternateSpace
		switch alternateName {
		case "DeviceGray": alternate = graphics.DeviceNAlternateGray
		case "DeviceRGB": alternate = graphics.DeviceNAlternateRGB
		case "DeviceCMYK": alternate = graphics.DeviceNAlternateCMYK
		default: return postScriptLanguageError(ErrRangeCheck, fmt.Sprintf("unsupported DeviceN alternate space /%s", alternateName))
		}
		procedure := entries[3]
		if procedure.Kind != psobject.ProcedureKind || procedure.Children == nil { return postScriptLanguageError(ErrTypeCheck, "DeviceN TintTransform must be a procedure") }
		if len(procedure.Children) > separationTintProcedureStepLimit { return ErrExecutionLimit }
		program := make([]graphics.SeparationTintInstruction, 0, len(procedure.Children))
		for _, instruction := range procedure.Children {
			if instruction.Kind == psobject.IntegerKind || instruction.Kind == psobject.RealKind {
				number, ok := numeric(instruction)
				if !ok || math.IsNaN(number) || math.IsInf(number, 0) { return postScriptLanguageError(ErrTypeCheck, "TintTransform contains an invalid number") }
				program = append(program, graphics.SeparationTintInstruction{Number: number, IsNumber: true})
				continue
			}
			name, ok := instruction.Value.(string)
			if instruction.Kind != psobject.NameKind || !instruction.Executable || !ok { return postScriptLanguageError(ErrTypeCheck, "TintTransform contains an unsupported object") }
			switch name { case "dup", "exch", "pop", "add", "sub", "mul", "div", "neg", "abs", "sqrt": default: return postScriptLanguageError(ErrUndefinedName, fmt.Sprintf("TintTransform operator %q is not permitted", name)) }
			program = append(program, graphics.SeparationTintInstruction{Operator: name})
		}
		state, err := graphicsState(context, "setcolorspace")
		if err != nil { return err }
		transform := func(tints []float64) ([]float64, error) { return evaluateDeviceNTintProcedure(procedure, tints) }
		if err := state.SetDeviceNColorSpaceProgram(colorants, alternate, transform, program, true); err != nil { return postScriptLanguageError(ErrRangeCheck, err.Error()) }
		_, _ = stack.Pop()
		return nil
	}
	if len(entries) != 4 { return postScriptLanguageError(ErrRangeCheck, "Separation color-space array must contain four elements") }
	if entries[0].Kind != psobject.NameKind && entries[0].Kind != psobject.LiteralNameKind {
		return postScriptLanguageError(ErrTypeCheck, "Separation color-space tag must be a name")
	}
	tag, ok := entries[0].Value.(string)
	if !ok { return postScriptLanguageError(ErrTypeCheck, "malformed color-space family name") }
	if tag != "Separation" { return postScriptLanguageError(ErrRangeCheck, fmt.Sprintf("unsupported color-space family /%s", tag)) }
	if entries[1].Kind != psobject.NameKind && entries[1].Kind != psobject.LiteralNameKind {
		return postScriptLanguageError(ErrTypeCheck, "Separation colorant must be a name")
	}
	colorant, ok := entries[1].Value.(string)
	if !ok || colorant == "" { return postScriptLanguageError(ErrTypeCheck, "malformed Separation colorant") }
	if entries[2].Kind != psobject.NameKind && entries[2].Kind != psobject.LiteralNameKind {
		return postScriptLanguageError(ErrTypeCheck, "Separation alternate space must be a name")
	}
	alternateName, ok := entries[2].Value.(string)
	if !ok { return postScriptLanguageError(ErrTypeCheck, "malformed Separation alternate space") }
	var alternate graphics.DeviceNAlternateSpace
	switch alternateName {
	case "DeviceGray": alternate = graphics.DeviceNAlternateGray
	case "DeviceRGB": alternate = graphics.DeviceNAlternateRGB
	case "DeviceCMYK": alternate = graphics.DeviceNAlternateCMYK
	default: return postScriptLanguageError(ErrRangeCheck, fmt.Sprintf("unsupported Separation alternate space /%s", alternateName))
	}
	procedure := entries[3]
	if procedure.Kind != psobject.ProcedureKind || procedure.Children == nil {
		return postScriptLanguageError(ErrTypeCheck, "Separation TintTransform must be a procedure")
	}
	if len(procedure.Children) > separationTintProcedureStepLimit { return ErrExecutionLimit }
	state, err := graphicsState(context, "setcolorspace")
	if err != nil { return err }
	transform := func(tint float64) ([]float64, error) { return evaluateSeparationTintProcedure(procedure, tint) }
	program := make([]graphics.SeparationTintInstruction, 0, len(procedure.Children))
	for _, instruction := range procedure.Children {
		if instruction.Kind == psobject.IntegerKind || instruction.Kind == psobject.RealKind {
			number, ok := numeric(instruction)
			if !ok || math.IsNaN(number) || math.IsInf(number, 0) {
				return postScriptLanguageError(ErrTypeCheck, "TintTransform contains an invalid number")
			}
			program = append(program, graphics.SeparationTintInstruction{Number: number, IsNumber: true})
			continue
		}
		name, ok := instruction.Value.(string)
		if instruction.Kind != psobject.NameKind || !instruction.Executable || !ok {
			return postScriptLanguageError(ErrTypeCheck, "TintTransform contains an unsupported object")
		}
		program = append(program, graphics.SeparationTintInstruction{Operator: name})
	}
	if err := state.SetSeparationColorSpaceProgram(colorant, alternate, transform, program); err != nil {
		return postScriptLanguageError(ErrRangeCheck, err.Error())
	}
	_, _ = stack.Pop()
	return nil
}

func operatorSetColor(context *ExecutionContext) error {
	if context==nil || context.OperandStack==nil { return fmt.Errorf("vm: setcolor requires an operand stack") }
	stack:=context.OperandStack
	state,err:=graphicsState(context,"setcolor"); if err!=nil { return err }
	count := 0
	if descriptor, isDeviceN := state.CurrentDeviceNColorSpace(); isDeviceN {
		count = len(descriptor.Colorants)
	} else if _, isSeparation := state.CurrentSeparationColorSpace(); isSeparation {
		count = 1
	} else {
		switch state.CurrentDeviceColorSpace() {
		case graphics.DeviceGrayColorSpace:
			count = 1
		case graphics.DeviceRGBColorSpace:
			count = 3
		case graphics.DeviceCMYKColorSpace:
			count = 4
		default:
			return postScriptLanguageError(ErrRangeCheck, "unsupported current device color space")
		}
	}
	if stack.Len()<count { return ErrStackUnderflow }
	values:=make([]float64,count)
	for i:=range values {
		value,_:=stack.Peek(count-1-i); number,ok:=numeric(value)
		if !ok { return postScriptLanguageError(ErrTypeCheck,"setcolor requires finite numeric components") }
		if number<0 || number>1 { return postScriptLanguageError(ErrRangeCheck,"setcolor components must be within [0,1]") }
		values[i]=number
	}
	if err:=state.SetColor(values); err!=nil {
		if errors.Is(err,graphics.ErrInvalidNumber)||errors.Is(err,graphics.ErrInvalidColorComponentCount) { return postScriptLanguageError(ErrRangeCheck,err.Error()) }
		return err
	}
	stack.values=stack.values[:stack.Len()-count]; return nil
}

func operatorSetGray(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil {
		return fmt.Errorf("vm: setgray requires an operand stack")
	}
	stack := context.OperandStack
	if stack.Len() < 1 { return ErrStackUnderflow }
	value, _ := stack.Peek(0)
	gray, ok := numeric(value)
	if !ok { return postScriptLanguageError(ErrTypeCheck, "vm: setgray requires a finite numeric operand") }
	state, err := graphicsState(context, "setgray")
	if err != nil { return err }
	if err := state.SetGray(gray); err != nil {
		return postScriptLanguageError(ErrRangeCheck, fmt.Sprintf("vm: setgray: %v", err))
	}
	if err := state.SetDeviceColorSpace(graphics.DeviceGrayColorSpace); err != nil { return err }
	stack.values = stack.values[:stack.Len()-1]
	return nil
}

func operatorRectFill(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil {
		return fmt.Errorf("vm: rectfill requires an operand stack")
	}
	stack := context.OperandStack
	if stack.Len() < 1 {
		return ErrStackUnderflow
	}
	top, _ := stack.Peek(0)
	var rectangles [][4]float64
	operandCount := 1
	if top.Kind == psobject.ArrayKind {
		var values []psobject.Object
		if top.Children != nil {
			values = append([]psobject.Object(nil), top.Children...)
		} else {
			array, ok := top.Value.(*psobject.Array)
			if !ok || array == nil {
				return postScriptLanguageError(ErrTypeCheck, "vm: rectfill requires a readable array of rectangle operands")
			}
			var err error
			values, err = array.Values()
			if err != nil {
				return postScriptLanguageError(ErrInvalidAccess, fmt.Sprintf("vm: rectfill: %v", err))
			}
		}
		if len(values)%4 != 0 {
			return postScriptLanguageError(ErrRangeCheck, "vm: rectfill array length must be a multiple of four")
		}
		rectangles = make([][4]float64, len(values)/4)
		for index, value := range values {
			number, ok := numeric(value)
			if !ok {
				return postScriptLanguageError(ErrTypeCheck, fmt.Sprintf("vm: rectfill array element %d must be a finite number", index))
			}
			rectangles[index/4][index%4] = number
		}
	} else {
		if stack.Len() < 4 {
			return ErrStackUnderflow
		}
		operandCount = 4
		for index := 0; index < 4; index++ {
			value, _ := stack.Peek(3-index)
			number, ok := numeric(value)
			if !ok {
				return postScriptLanguageError(ErrTypeCheck, "vm: rectfill requires four finite numeric operands")
			}
			rectangles = append(rectangles, [4]float64{})
			rectangles[0][index] = number
		}
	}
	state, err := graphicsState(context, "rectfill")
	if err != nil {
		return err
	}
	if err := state.RectFillMany(rectangles); err != nil {
		return postScriptLanguageError(ErrRangeCheck, fmt.Sprintf("vm: rectfill: %v", err))
	}
	stack.values = stack.values[:stack.Len()-operandCount]
	return nil
}

// operatorRectClip intersects the active clipping region with one or more
// rectangles. A successful operation clears the current path.
func operatorRectClip(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil {
		return fmt.Errorf("vm: rectclip requires an operand stack")
	}
	stack := context.OperandStack
	if stack.Len() < 1 {
		return ErrStackUnderflow
	}

	top, _ := stack.Peek(0)
	var rectangles [][4]float64
	operandCount := 1
	if top.Kind == psobject.ArrayKind {
		var values []psobject.Object
		if top.Children != nil {
			// Parser-produced literal arrays carry their elements in Children;
			// runtime-created arrays carry them in the psobject.Array payload.
			values = append([]psobject.Object(nil), top.Children...)
		} else {
			array, ok := top.Value.(*psobject.Array)
			if !ok || array == nil {
				return postScriptLanguageError(ErrTypeCheck, "vm: rectclip requires a readable array of rectangle operands")
			}
			var err error
			values, err = array.Values()
			if err != nil {
				return postScriptLanguageError(ErrInvalidAccess, fmt.Sprintf("vm: rectclip: %v", err))
			}
		}
		if len(values)%4 != 0 {
			return postScriptLanguageError(ErrRangeCheck, "vm: rectclip array length must be a multiple of four")
		}
		rectangles = make([][4]float64, len(values)/4)
		for index, value := range values {
			number, ok := numeric(value)
			if !ok {
				return postScriptLanguageError(ErrTypeCheck, fmt.Sprintf("vm: rectclip array element %d must be a finite number", index))
			}
			rectangles[index/4][index%4] = number
		}
	} else {
		if stack.Len() < 4 {
			return ErrStackUnderflow
		}
		operandCount = 4
		for index := 0; index < 4; index++ {
			value, _ := stack.Peek(3-index)
			number, ok := numeric(value)
			if !ok {
				return postScriptLanguageError(ErrTypeCheck, "vm: rectclip requires four finite numeric operands")
			}
			rectangles = append(rectangles, [4]float64{})
			rectangles[0][index] = number
		}
	}

	state, err := graphicsState(context, "rectclip")
	if err != nil {
		return err
	}
	if err := state.RectClipMany(rectangles); err != nil {
		return postScriptLanguageError(ErrRangeCheck, fmt.Sprintf("vm: rectclip: %v", err))
	}
	stack.values = stack.values[:stack.Len()-operandCount]
	return nil
}

func operatorRectStroke(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil {
		return fmt.Errorf("vm: rectstroke requires an operand stack")
	}
	stack := context.OperandStack
	if stack.Len() < 1 {
		return ErrStackUnderflow
	}

	top, _ := stack.Peek(0)
	var rectangles [][4]float64
	matrix := graphics.Identity()
	operandCount := 1

	// rectstroke accepts x y width height matrix as well as
	// rectangleArray matrix. The matrix is the top operand in both forms.
	scalarMatrixForm := false
	arrayMatrixForm := false
	if top.Kind == psobject.ArrayKind && stack.Len() >= 5 {
		// In scalar-plus-matrix form the top array follows four rectangle
		// operands. Select this operand signature before inspecting the
		// matrix contents: malformed matrix elements must still produce the
		// matrix parser's typecheck/rangecheck rather than rectangle-array
		// validation errors.
		candidateMatrix, _, matrixErr := matrixFromArray(top)
		if matrixErr != nil {
			return matrixErr
		}
		matrix = candidateMatrix
		operandCount = 5
		scalarMatrixForm = true
	}
	if !scalarMatrixForm && top.Kind == psobject.ArrayKind && stack.Len() >= 2 {
		previous, _ := stack.Peek(1)
		topHasMatrixShape := false
		if top.Children != nil {
			topHasMatrixShape = len(top.Children) == graphicsMatrixArrayLength
		} else if array, ok := top.Value.(*psobject.Array); ok && array != nil {
			topHasMatrixShape = array.Len() == graphicsMatrixArrayLength
		}
		if previous.Kind == psobject.ArrayKind && topHasMatrixShape {
			candidateMatrix, _, matrixErr := matrixFromArray(top)
			if matrixErr != nil {
				return matrixErr
			}
			matrix = candidateMatrix
			operandCount = 2
			arrayMatrixForm = true
		}
	}
	readRectangles := func(arrayObject psobject.Object) ([][4]float64, error) {
		var values []psobject.Object
		if arrayObject.Children != nil {
			values = append([]psobject.Object(nil), arrayObject.Children...)
		} else {
			array, ok := arrayObject.Value.(*psobject.Array)
			if !ok || array == nil {
				return nil, postScriptLanguageError(ErrTypeCheck, "vm: rectstroke requires a readable rectangle array")
			}
			var err error
			values, err = array.Values()
			if err != nil {
				return nil, postScriptLanguageError(ErrInvalidAccess, fmt.Sprintf("vm: rectstroke: %v", err))
			}
		}
		// Validate element types before tuple cardinality. This preserves
		// typecheck for a six-element malformed matrix that reaches this
		// array path, rather than masking its bad component as rangecheck.
		for index, value := range values {
			if _, ok := numeric(value); !ok {
				return nil, postScriptLanguageError(ErrTypeCheck, fmt.Sprintf("vm: rectstroke array element %d must be a finite number", index))
			}
		}
		if len(values)%4 != 0 {
			return nil, postScriptLanguageError(ErrRangeCheck, "vm: rectstroke array length must be a multiple of four")
		}
		result := make([][4]float64, len(values)/4)
		for index, value := range values {
			number, ok := numeric(value)
			if !ok {
				return nil, postScriptLanguageError(ErrTypeCheck, fmt.Sprintf("vm: rectstroke array element %d must be a finite number", index))
			}
			result[index/4][index%4] = number
		}
		return result, nil
	}

	switch {
	case scalarMatrixForm:
		xObject, _ := stack.Peek(4)
		yObject, _ := stack.Peek(3)
		widthObject, _ := stack.Peek(2)
		heightObject, _ := stack.Peek(1)
		x, _ := numeric(xObject)
		y, _ := numeric(yObject)
		width, _ := numeric(widthObject)
		height, _ := numeric(heightObject)
		rectangles = [][4]float64{{x, y, width, height}}
	case arrayMatrixForm:
		arrayObject, _ := stack.Peek(1)
		var err error
		rectangles, err = readRectangles(arrayObject)
		if err != nil {
			return err
		}
	case top.Kind == psobject.ArrayKind:
		var err error
		rectangles, err = readRectangles(top)
		if err != nil {
			return err
		}
	default:
		if stack.Len() < 4 {
			return ErrStackUnderflow
		}
		operandCount = 4
		xObject, _ := stack.Peek(3)
		yObject, _ := stack.Peek(2)
		widthObject, _ := stack.Peek(1)
		heightObject, _ := stack.Peek(0)
		x, xOK := numeric(xObject)
		y, yOK := numeric(yObject)
		width, widthOK := numeric(widthObject)
		height, heightOK := numeric(heightObject)
		if !xOK || !yOK || !widthOK || !heightOK {
			return postScriptLanguageError(ErrTypeCheck, "vm: rectstroke requires four finite numeric operands")
		}
		rectangles = [][4]float64{{x, y, width, height}}
	}

	state, err := graphicsState(context, "rectstroke")
	if err != nil {
		return err
	}
	strokeErr := state.RectStrokeManyWithMatrix(rectangles, matrix)
	if strokeErr != nil {
		return postScriptLanguageError(ErrRangeCheck, fmt.Sprintf("vm: rectstroke: %v", strokeErr))
	}
	stack.values = stack.values[:stack.Len()-operandCount]
	return nil
}
func operatorGSave(context *ExecutionContext) error {
	state, err := graphicsState(context, "gsave")
	if err != nil {
		return err
	}
	return state.Save()
}

func operatorGRestore(context *ExecutionContext) error {
	state, err := graphicsState(context, "grestore")
	if err != nil {
		return err
	}
	if err := state.Restore(); err != nil {
		if errors.Is(err, graphics.ErrGraphicsStateStackUnderflow) {
			return postScriptLanguageError(ErrStackUnderflow, "vm: grestore without matching gsave")
		}
		return err
	}
	return nil
}



const graphicsMatrixArrayLength = 6

func matrixFromArray(value psobject.Object) (graphics.Matrix, *psobject.Array, error) {
	if value.Kind != psobject.ArrayKind {
		return graphics.Matrix{}, nil, postScriptLanguageError(ErrTypeCheck, "vm: matrix operand must be an array")
	}
	var values []psobject.Object
	var array *psobject.Array
	if value.Children != nil {
		values = append([]psobject.Object(nil), value.Children...)
	} else {
		var ok bool
		array, ok = value.Value.(*psobject.Array)
		if !ok || array == nil {
			return graphics.Matrix{}, nil, postScriptLanguageError(ErrTypeCheck, "vm: matrix operand must be an array")
		}
		if array.Len() != graphicsMatrixArrayLength {
			return graphics.Matrix{}, nil, postScriptLanguageError(ErrRangeCheck, "vm: matrix array must contain exactly six elements")
		}
		var err error
		values, err = array.Values()
		if err != nil {
			return graphics.Matrix{}, nil, postScriptLanguageError(ErrInvalidAccess, fmt.Sprintf("vm: read matrix array: %v", err))
		}
	}
	if len(values) != graphicsMatrixArrayLength {
		return graphics.Matrix{}, nil, postScriptLanguageError(ErrRangeCheck, "vm: matrix array must contain exactly six elements")
	}
	components := make([]float64, graphicsMatrixArrayLength)
	for i, component := range values {
		number, ok := numeric(component)
		if !ok {
			return graphics.Matrix{}, nil, postScriptLanguageError(ErrTypeCheck, fmt.Sprintf("vm: matrix element %d must be a finite number", i))
		}
		components[i] = number
	}
	return graphics.Matrix{A: components[0], B: components[1], C: components[2], D: components[3], TX: components[4], TY: components[5]}, array, nil
}

func matrixArrayValues(matrix graphics.Matrix) []psobject.Object {
	values := []float64{matrix.A, matrix.B, matrix.C, matrix.D, matrix.TX, matrix.TY}
	objects := make([]psobject.Object, len(values))
	for i, value := range values {
		objects[i] = psobject.Object{Kind: psobject.RealKind, Value: value}
	}
	return objects
}

func operatorConcat(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil { return fmt.Errorf("vm: concat requires an operand stack") }
	stack := context.OperandStack
	if stack.Len() < 1 { return ErrStackUnderflow }
	value, _ := stack.Peek(0)
	matrix, _, err := matrixFromArray(value)
	if err != nil { return err }
	state, err := graphicsState(context, "concat")
	if err != nil { return err }
	if err := state.ConcatCTM(matrix); err != nil {
		return postScriptLanguageError(ErrRangeCheck, fmt.Sprintf("vm: concat: %v", err))
	}
	stack.values = stack.values[:stack.Len()-1]
	return nil
}

func operatorSetMatrix(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil { return fmt.Errorf("vm: setmatrix requires an operand stack") }
	stack := context.OperandStack
	if stack.Len() < 1 { return ErrStackUnderflow }
	value, _ := stack.Peek(0)
	matrix, _, err := matrixFromArray(value)
	if err != nil { return err }
	state, err := graphicsState(context, "setmatrix")
	if err != nil { return err }
	if err := state.SetCTM(matrix); err != nil {
		return postScriptLanguageError(ErrRangeCheck, fmt.Sprintf("vm: setmatrix: %v", err))
	}
	stack.values = stack.values[:stack.Len()-1]
	return nil
}

func operatorCurrentMatrix(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil { return fmt.Errorf("vm: currentmatrix requires an operand stack") }
	stack := context.OperandStack
	if stack.Len() < 1 { return ErrStackUnderflow }
	value, _ := stack.Peek(0)
	_, array, err := matrixFromArray(value)
	if err != nil {
		// currentmatrix only needs a correctly sized writable array; its existing
		// entries are output slots and therefore need not be numeric.
		if value.Kind != psobject.ArrayKind { return err }
		array, _ = value.Value.(*psobject.Array)
		if array == nil { return postScriptLanguageError(ErrTypeCheck, "vm: currentmatrix requires an array") }
		if array.Len() != graphicsMatrixArrayLength { return postScriptLanguageError(ErrRangeCheck, "vm: currentmatrix array must contain exactly six elements") }
	}
	if array.Access() != psobject.ReadWrite {
		return postScriptLanguageError(ErrInvalidAccess, "vm: currentmatrix requires a writable array")
	}
	state, err := graphicsState(context, "currentmatrix")
	if err != nil { return err }
	if err := array.PutRange(0, matrixArrayValues(state.CTM())); err != nil {
		return postScriptLanguageError(ErrInvalidAccess, fmt.Sprintf("vm: currentmatrix: %v", err))
	}
	return nil
}

// operatorShowPage is a page-delivery marker for the single-page raster
// backend. The in-memory target is retained rather than erased, so Render can
// return the completed page. Multi-page separation is handled by a future API.

func finiteGraphicsValues(values ...float64) bool {
	for _, value := range values {
		if math.IsNaN(value) || math.IsInf(value, 0) { return false }
	}
	return true
}


func operatorMatrix(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil { return fmt.Errorf("vm: matrix requires an operand stack") }
	array, err := psobject.NewArray(graphicsMatrixArrayLength)
	if err != nil { return err }
	if err := array.PutRange(0, matrixArrayValues(graphics.Identity())); err != nil { return err }
	return context.OperandStack.Push(psobject.Object{Kind: psobject.ArrayKind, Value: array})
}

func operatorIdentMatrix(context *ExecutionContext) error {
	return outputMatrixArrayOperator(context, "identmatrix", graphics.Identity())
}

func operatorDefaultMatrix(context *ExecutionContext) error {
	// The current raster device uses a one-unit-per-pixel identity default matrix.
	return outputMatrixArrayOperator(context, "defaultmatrix", graphics.Identity())
}

func outputMatrixArrayOperator(context *ExecutionContext, name string, matrix graphics.Matrix) error {
	if context == nil || context.OperandStack == nil { return fmt.Errorf("vm: %s requires an operand stack", name) }
	stack := context.OperandStack
	if stack.Len() < 1 { return ErrStackUnderflow }
	value, _ := stack.Peek(0)
	if value.Kind != psobject.ArrayKind { return postScriptLanguageError(ErrTypeCheck, fmt.Sprintf("vm: %s requires an array", name)) }
	array, ok := value.Value.(*psobject.Array)
	if !ok || array == nil { return postScriptLanguageError(ErrTypeCheck, fmt.Sprintf("vm: %s requires an array", name)) }
	if array.Len() != graphicsMatrixArrayLength { return postScriptLanguageError(ErrRangeCheck, fmt.Sprintf("vm: %s requires a six-element array", name)) }
	if array.Access() != psobject.ReadWrite { return postScriptLanguageError(ErrInvalidAccess, fmt.Sprintf("vm: %s requires a writable array", name)) }
	if err := array.PutRange(0, matrixArrayValues(matrix)); err != nil {
		return postScriptLanguageError(ErrInvalidAccess, fmt.Sprintf("vm: %s: %v", name, err))
	}
	return nil
}

func operatorInitMatrix(context *ExecutionContext) error {
	state, err := graphicsState(context, "initmatrix")
	if err != nil { return err }
	return state.SetCTM(graphics.Identity())
}

func inverseGraphicsMatrix(matrix graphics.Matrix) (graphics.Matrix, error) {
	determinant := matrix.A*matrix.D - matrix.B*matrix.C
	if math.IsNaN(determinant) || math.IsInf(determinant, 0) || determinant == 0 {
		return graphics.Matrix{}, postScriptLanguageError(ErrUndefinedResult, "vm: cannot invert a singular transformation matrix")
	}
	inverse := graphics.Matrix{
		A: matrix.D / determinant, B: -matrix.B / determinant,
		C: -matrix.C / determinant, D: matrix.A / determinant,
	}
	inverse.TX = -(inverse.A*matrix.TX + inverse.C*matrix.TY)
	inverse.TY = -(inverse.B*matrix.TX + inverse.D*matrix.TY)
	if !finiteGraphicsValues(inverse.A, inverse.B, inverse.C, inverse.D, inverse.TX, inverse.TY) {
		return graphics.Matrix{}, postScriptLanguageError(ErrUndefinedResult, "vm: inverse transformation matrix is outside the supported range")
	}
	return inverse, nil
}

func transformPoint(matrix graphics.Matrix, x, y float64, delta bool) (float64, float64, error) {
	if delta {
		x, y = matrix.A*x+matrix.C*y, matrix.B*x+matrix.D*y
	} else {
		x, y = matrix.A*x+matrix.C*y+matrix.TX, matrix.B*x+matrix.D*y+matrix.TY
	}
	if !finiteGraphicsValues(x, y) {
		return 0, 0, postScriptLanguageError(ErrRangeCheck, "vm: transformed coordinates are outside the supported range")
	}
	return x, y, nil
}

func operatorTransform(context *ExecutionContext) error {
	return matrixPointOperator(context, "transform", false, false)
}

func operatorInverseTransform(context *ExecutionContext) error {
	return matrixPointOperator(context, "itransform", false, true)
}

func matrixPointOperator(context *ExecutionContext, name string, delta, inverse bool) error {
	if context == nil || context.OperandStack == nil { return fmt.Errorf("vm: %s requires an operand stack", name) }
	stack := context.OperandStack
	if stack.Len() < 3 { return ErrStackUnderflow }
	xObject, _ := stack.Peek(2)
	yObject, _ := stack.Peek(1)
	matrixObject, _ := stack.Peek(0)
	x, xOK := numeric(xObject)
	y, yOK := numeric(yObject)
	if !xOK || !yOK { return postScriptLanguageError(ErrTypeCheck, fmt.Sprintf("vm: %s requires two finite numeric coordinates", name)) }
	matrix, _, err := matrixFromArray(matrixObject)
	if err != nil { return err }
	if inverse {
		matrix, err = inverseGraphicsMatrix(matrix)
		if err != nil { return err }
	}
	x, y, err = transformPoint(matrix, x, y, delta)
	if err != nil { return err }
	stack.values = stack.values[:stack.Len()-3]
	stack.values = append(stack.values,
		psobject.Object{Kind: psobject.RealKind, Value: x},
		psobject.Object{Kind: psobject.RealKind, Value: y},
	)
	return nil
}

func operatorDTransform(context *ExecutionContext) error {
	return currentMatrixPointOperator(context, "dtransform", true)
}

func operatorInverseDTransform(context *ExecutionContext) error {
	return currentMatrixPointOperator(context, "idtransform", false)
}

func currentMatrixPointOperator(context *ExecutionContext, name string, forward bool) error {
	if context == nil || context.OperandStack == nil { return fmt.Errorf("vm: %s requires an operand stack", name) }
	stack := context.OperandStack
	if stack.Len() < 2 { return ErrStackUnderflow }
	xObject, _ := stack.Peek(1)
	yObject, _ := stack.Peek(0)
	x, xOK := numeric(xObject)
	y, yOK := numeric(yObject)
	if !xOK || !yOK { return postScriptLanguageError(ErrTypeCheck, fmt.Sprintf("vm: %s requires two finite numeric coordinates", name)) }
	state, err := graphicsState(context, name)
	if err != nil { return err }
	matrix := state.CTM()
	if !forward {
		matrix, err = inverseGraphicsMatrix(matrix)
		if err != nil { return err }
	}
	x, y, err = transformPoint(matrix, x, y, true)
	if err != nil { return err }
	stack.values = stack.values[:stack.Len()-2]
	stack.values = append(stack.values,
		psobject.Object{Kind: psobject.RealKind, Value: x},
		psobject.Object{Kind: psobject.RealKind, Value: y},
	)
	return nil
}

func operatorShowPage(context *ExecutionContext) error {
	return context.DeliverPage()
}


// operatorShow paints one bounded-encoding text run and consumes its string
// only after the graphics state accepts the complete operation.

func operatorAShow(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil {
		return fmt.Errorf("vm: ashow requires an operand stack")
	}
	value, err := context.OperandStack.Peek(0)
	if err != nil { return err }
	if value.Kind != psobject.StringKind {
		return postScriptLanguageError(ErrTypeCheck, "ashow requires a string")
	}
	textValue, ok := value.Value.(*psobject.String)
	if !ok || textValue == nil {
		return postScriptLanguageError(ErrTypeCheck, "ashow received a malformed string")
	}
	data, err := textValue.Bytes()
	if err != nil { return postScriptLanguageError(ErrInvalidAccess, err.Error()) }
	yObject, err := context.OperandStack.Peek(1)
	if err != nil { return err }
	xObject, err := context.OperandStack.Peek(2)
	if err != nil { return err }
	number := func(value psobject.Object) (float64, bool) {
		switch value.Kind {
		case psobject.IntegerKind:
			integer, ok := value.Value.(int64)
			return float64(integer), ok
		case psobject.RealKind:
			real, ok := value.Value.(float64)
			return real, ok
		default:
			return 0, false
		}
	}
	ax, okX := number(xObject)
	ay, okY := number(yObject)
	if !okX || !okY {
		return postScriptLanguageError(ErrTypeCheck, "ashow requires numeric character displacements")
	}
	state, err := graphicsState(context, "ashow")
	if err != nil { return err }
	if err := state.AShow(data, ax, ay); err != nil {
		if errors.Is(err, graphics.ErrUnsupportedFontMetrics) {
			return fmt.Errorf("%w: %w", postScriptLanguageError(ErrInvalidFont, err.Error()), err)
		}
		if errors.Is(err, graphics.ErrNoCurrentPoint) {
			return postScriptLanguageError(ErrNoCurrentPoint, "ashow requires a current text position")
		}
		if errors.Is(err, graphics.ErrInvalidNumber) {
			return postScriptLanguageError(ErrRangeCheck, err.Error())
		}
		return postScriptLanguageError(ErrRangeCheck, err.Error())
	}
	_, _ = context.OperandStack.Pop()
	_, _ = context.OperandStack.Pop()
	_, _ = context.OperandStack.Pop()
	return nil
}


func operatorAWidthShow(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil {
		return fmt.Errorf("vm: awidthshow requires an operand stack")
	}
	value, err := context.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	if value.Kind != psobject.StringKind {
		return postScriptLanguageError(ErrTypeCheck, "awidthshow requires a string")
	}
	textValue, ok := value.Value.(*psobject.String)
	if !ok || textValue == nil {
		return postScriptLanguageError(ErrTypeCheck, "awidthshow received a malformed string")
	}
	data, err := textValue.Bytes()
	if err != nil {
		return postScriptLanguageError(ErrInvalidAccess, err.Error())
	}
	number := func(value psobject.Object) (float64, bool) {
		switch value.Kind {
		case psobject.IntegerKind:
			integer, ok := value.Value.(int64)
			return float64(integer), ok
		case psobject.RealKind:
			real, ok := value.Value.(float64)
			return real, ok
		default:
			return 0, false
		}
	}
	ayObject, err := context.OperandStack.Peek(1)
	if err != nil { return err }
	axObject, err := context.OperandStack.Peek(2)
	if err != nil { return err }
	characterObject, err := context.OperandStack.Peek(3)
	if err != nil { return err }
	if characterObject.Kind != psobject.IntegerKind {
		return postScriptLanguageError(ErrTypeCheck, "awidthshow character code must be an integer")
	}
	character, ok := characterObject.Value.(int64)
	if !ok {
		return postScriptLanguageError(ErrTypeCheck, "awidthshow received a malformed character code")
	}
	if character < 0 || character > 255 {
		return postScriptLanguageError(ErrRangeCheck, "awidthshow character code must be between 0 and 255")
	}
	wyObject, err := context.OperandStack.Peek(4)
	if err != nil { return err }
	wxObject, err := context.OperandStack.Peek(5)
	if err != nil { return err }
	ay, okAY := number(ayObject)
	ax, okAX := number(axObject)
	wy, okWY := number(wyObject)
	wx, okWX := number(wxObject)
	if !okAY || !okAX || !okWY || !okWX {
		return postScriptLanguageError(ErrTypeCheck, "awidthshow requires numeric displacement values")
	}
	state, err := graphicsState(context, "awidthshow")
	if err != nil { return err }
	if err := state.AWidthShow(data, wx, wy, byte(character), ax, ay); err != nil {
		if errors.Is(err, graphics.ErrUnsupportedFontMetrics) {
			return fmt.Errorf("%w: %w", postScriptLanguageError(ErrInvalidFont, err.Error()), err)
		}
		if errors.Is(err, graphics.ErrNoCurrentPoint) {
			return postScriptLanguageError(ErrNoCurrentPoint, "awidthshow requires a current text position")
		}
		if errors.Is(err, graphics.ErrInvalidNumber) {
			return postScriptLanguageError(ErrRangeCheck, err.Error())
		}
		return postScriptLanguageError(ErrRangeCheck, err.Error())
	}
	for i := 0; i < 6; i++ {
		_, _ = context.OperandStack.Pop()
	}
	return nil
}

func operatorWidthShow(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil {
		return fmt.Errorf("vm: widthshow requires an operand stack")
	}
	value, err := context.OperandStack.Peek(0)
	if err != nil { return err }
	if value.Kind != psobject.StringKind {
		return postScriptLanguageError(ErrTypeCheck, "widthshow requires a string")
	}
	textValue, ok := value.Value.(*psobject.String)
	if !ok || textValue == nil {
		return postScriptLanguageError(ErrTypeCheck, "widthshow received a malformed string")
	}
	data, err := textValue.Bytes()
	if err != nil { return postScriptLanguageError(ErrInvalidAccess, err.Error()) }
	characterObject, err := context.OperandStack.Peek(1)
	if err != nil { return err }
	if characterObject.Kind != psobject.IntegerKind {
		return postScriptLanguageError(ErrTypeCheck, "widthshow character code must be an integer")
	}
	character, ok := characterObject.Value.(int64)
	if !ok { return postScriptLanguageError(ErrTypeCheck, "widthshow received a malformed character code") }
	if character < 0 || character > 255 {
		return postScriptLanguageError(ErrRangeCheck, "widthshow character code must be between 0 and 255")
	}
	number := func(value psobject.Object) (float64, bool) {
		switch value.Kind {
		case psobject.IntegerKind:
			integer, ok := value.Value.(int64)
			return float64(integer), ok
		case psobject.RealKind:
			real, ok := value.Value.(float64)
			return real, ok
		default:
			return 0, false
		}
	}
	wyObject, err := context.OperandStack.Peek(2)
	if err != nil { return err }
	wxObject, err := context.OperandStack.Peek(3)
	if err != nil { return err }
	wx, okX := number(wxObject)
	wy, okY := number(wyObject)
	if !okX || !okY {
		return postScriptLanguageError(ErrTypeCheck, "widthshow requires numeric displacement values")
	}
	state, err := graphicsState(context, "widthshow")
	if err != nil { return err }
	if err := state.WidthShow(data, wx, wy, byte(character)); err != nil {
		if errors.Is(err, graphics.ErrUnsupportedFontMetrics) {
			return fmt.Errorf("%w: %w", postScriptLanguageError(ErrInvalidFont, err.Error()), err)
		}
		if errors.Is(err, graphics.ErrNoCurrentPoint) {
			return postScriptLanguageError(ErrNoCurrentPoint, "widthshow requires a current text position")
		}
		if errors.Is(err, graphics.ErrInvalidNumber) {
			return postScriptLanguageError(ErrRangeCheck, err.Error())
		}
		return postScriptLanguageError(ErrRangeCheck, err.Error())
	}
	for i := 0; i < 4; i++ { _, _ = context.OperandStack.Pop() }
	return nil
}

// operatorXShow, operatorYShow and operatorXYShow share the same
// operand validation and differ only in how the displacement array is read.
func operatorXShow(context *ExecutionContext) error { return operatorArrayShow(context, 0) }
func operatorYShow(context *ExecutionContext) error { return operatorArrayShow(context, 1) }
func operatorXYShow(context *ExecutionContext) error { return operatorArrayShow(context, 2) }

func operatorArrayShow(context *ExecutionContext, mode int) error {
	if context == nil || context.OperandStack == nil {
		return fmt.Errorf("vm: text show requires an operand stack")
	}
	arrayObject, err := context.OperandStack.Peek(0)
	if err != nil { return err }
	if arrayObject.Kind != psobject.ArrayKind {
		return postScriptLanguageError(ErrTypeCheck, "xshow/yshow/xyshow requires an array")
	}
	var elements []psobject.Object
	if arrayObject.Children != nil {
		elements = append([]psobject.Object(nil), arrayObject.Children...)
	} else if array, ok := arrayObject.Value.(*psobject.Array); ok && array != nil {
		elements, err = array.Values()
		if err != nil { return postScriptLanguageError(ErrInvalidAccess, err.Error()) }
	} else {
		return postScriptLanguageError(ErrTypeCheck, "text displacement operand is not a readable array")
	}
	stringObject, err := context.OperandStack.Peek(1)
	if err != nil { return err }
	if stringObject.Kind != psobject.StringKind {
		return postScriptLanguageError(ErrTypeCheck, "xshow/yshow/xyshow requires a string")
	}
	textValue, ok := stringObject.Value.(*psobject.String)
	if !ok || textValue == nil {
		return postScriptLanguageError(ErrTypeCheck, "text show received a malformed string")
	}
	data, err := textValue.Bytes()
	if err != nil { return postScriptLanguageError(ErrInvalidAccess, err.Error()) }
	multiplier := 1
	if mode == 2 { multiplier = 2 }
	if len(elements) != len(data)*multiplier {
		return postScriptLanguageError(ErrRangeCheck, "text displacement array length does not match string")
	}
	number := func(value psobject.Object) (float64, bool) {
		switch value.Kind {
		case psobject.IntegerKind:
			v, ok := value.Value.(int64); return float64(v), ok
		case psobject.RealKind:
			v, ok := value.Value.(float64); return v, ok
		default: return 0, false
		}
	}
	displacements := make([]graphics.Point, len(data))
	for i := range data {
		if mode == 0 || mode == 2 {
			x, ok := number(elements[i*multiplier])
			if !ok { return postScriptLanguageError(ErrTypeCheck, "text displacement array must contain numbers") }
			displacements[i].X = x
		}
		if mode == 1 {
			y, ok := number(elements[i])
			if !ok { return postScriptLanguageError(ErrTypeCheck, "text displacement array must contain numbers") }
			displacements[i].Y = y
		} else if mode == 2 {
			y, ok := number(elements[i*2+1])
			if !ok { return postScriptLanguageError(ErrTypeCheck, "text displacement array must contain numbers") }
			displacements[i].Y = y
		}
	}
	state, err := graphicsState(context, "xshow/yshow/xyshow")
	if err != nil { return err }
	if err := state.ShowWithDisplacements(data, displacements); err != nil {
		if errors.Is(err, graphics.ErrUnsupportedFontMetrics) {
			return fmt.Errorf("%w: %w", postScriptLanguageError(ErrInvalidFont, err.Error()), err)
		}
		if errors.Is(err, graphics.ErrNoCurrentPoint) {
			return postScriptLanguageError(ErrNoCurrentPoint, err.Error())
		}
		return postScriptLanguageError(ErrRangeCheck, err.Error())
	}
	_, _ = context.OperandStack.Pop()
	_, _ = context.OperandStack.Pop()
	return nil
}

func operatorCharPath(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil {
		return fmt.Errorf("vm: charpath requires an operand stack")
	}
	flag, err := context.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	if flag.Kind != psobject.BooleanKind {
		return postScriptLanguageError(ErrTypeCheck, "charpath requires a boolean stroke flag")
	}
	stroke, ok := flag.Value.(bool)
	if !ok {
		return postScriptLanguageError(ErrTypeCheck, "charpath received a malformed boolean")
	}
	value, err := context.OperandStack.Peek(1)
	if err != nil {
		return err
	}
	if value.Kind != psobject.StringKind {
		return postScriptLanguageError(ErrTypeCheck, "charpath requires a string")
	}
	textValue, ok := value.Value.(*psobject.String)
	if !ok || textValue == nil {
		return postScriptLanguageError(ErrTypeCheck, "charpath received a malformed string")
	}
	data, err := textValue.Bytes()
	if err != nil {
		return postScriptLanguageError(ErrInvalidAccess, err.Error())
	}
	state, err := graphicsState(context, "charpath")
	if err != nil {
		return err
	}
	if err := state.CharPath(data, stroke); err != nil {
		if errors.Is(err, graphics.ErrUnsupportedFontMetrics) || errors.Is(err, graphics.ErrUnsupportedGlyphOutline) {
			return fmt.Errorf("%w: %w", postScriptLanguageError(ErrInvalidFont, err.Error()), err)
		}
		if errors.Is(err, graphics.ErrNoCurrentPoint) {
			return postScriptLanguageError(ErrNoCurrentPoint, "charpath requires a current text position")
		}
		return postScriptLanguageError(ErrRangeCheck, err.Error())
	}
	_, _ = context.OperandStack.Pop()
	_, _ = context.OperandStack.Pop()
	return nil
}

func operatorGlyphShow(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil {
		return fmt.Errorf("vm: glyphshow requires an operand stack")
	}
	value, err := context.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	if value.Kind != psobject.NameKind && value.Kind != psobject.LiteralNameKind {
		return postScriptLanguageError(ErrTypeCheck, "glyphshow requires a glyph name")
	}
	glyphName, ok := value.Value.(string)
	if !ok || glyphName == "" {
		return postScriptLanguageError(ErrTypeCheck, "glyphshow received a malformed glyph name")
	}
	state, err := graphicsState(context, "glyphshow")
	if err != nil {
		return err
	}
	if err := state.GlyphShow(glyphName); err != nil {
		if errors.Is(err, graphics.ErrUnsupportedFontMetrics) {
			return fmt.Errorf("%w: %w", postScriptLanguageError(ErrInvalidFont, err.Error()), err)
		}
		if errors.Is(err, graphics.ErrNoCurrentPoint) {
			return postScriptLanguageError(ErrNoCurrentPoint, "glyphshow requires a current text position")
		}
		return postScriptLanguageError(ErrRangeCheck, err.Error())
	}
	_, _ = context.OperandStack.Pop()
	return nil
}

func operatorShow(context *ExecutionContext) error {
    if context == nil || context.OperandStack == nil {
        return fmt.Errorf("vm: show requires an operand stack")
    }
    value, err := context.OperandStack.Peek(0)
    if err != nil { return err }
    if value.Kind != psobject.StringKind {
        return postScriptLanguageError(ErrTypeCheck, "show requires a string")
    }
    textValue, ok := value.Value.(*psobject.String)
    if !ok || textValue == nil {
        return postScriptLanguageError(ErrTypeCheck, "show received a malformed string")
    }
    data, err := textValue.Bytes()
    if err != nil {
        return postScriptLanguageError(ErrInvalidAccess, err.Error())
    }
    state, err := graphicsState(context, "show")
    if err != nil { return err }
    if err := state.Show(data); err != nil {
        if errors.Is(err, graphics.ErrUnsupportedFontMetrics) {
            return fmt.Errorf("%w: %w", postScriptLanguageError(ErrInvalidFont, err.Error()), err)
        }
        if errors.Is(err, graphics.ErrNoCurrentPoint) {
            return postScriptLanguageError(ErrNoCurrentPoint, "show requires a current text position")
        }
        return postScriptLanguageError(ErrRangeCheck, err.Error())
    }
    _, _ = context.OperandStack.Pop()
    return nil
}
