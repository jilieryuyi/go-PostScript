package vm

import (
	"errors"
	"fmt"
	"math"

	"github.com/jilieryuyi/go-PostScript/graphics"
	psobject "github.com/jilieryuyi/go-PostScript/object"
)

func registerGraphicsOperators(registry *OperatorRegistry) error {
	operators := []struct {
		name string
		fn OperatorFunc
	}{
		{"gsave", operatorGSave},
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
		{"moveto", operatorMoveTo},
		{"lineto", operatorLineTo},
		{"curveto", operatorCurveTo},
		{"closepath", operatorClosePath},
		{"stroke", operatorStroke},
		{"fill", operatorFill},
		{"eofill", operatorEOFill},
		{"clip", operatorClip},
		{"eoclip", operatorEOClip},
		{"setrgbcolor", operatorSetRGBColor},
		{"setgray", operatorSetGray},
		{"rectfill", operatorRectFill},
		{"setlinewidth", operatorSetLineWidth},
		{"setlinecap", operatorSetLineCap},
		{"setlinejoin", operatorSetLineJoin},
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
		_ = context.OperandStack.Pop()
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
	stack.values = stack.values[:stack.Len()-1]
	return nil
}

func operatorRectFill(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil {
		return fmt.Errorf("vm: rectfill requires an operand stack")
	}
	stack := context.OperandStack
	if stack.Len() < 4 { return ErrStackUnderflow }
	xObject, _ := stack.Peek(3)
	yObject, _ := stack.Peek(2)
	widthObject, _ := stack.Peek(1)
	heightObject, _ := stack.Peek(0)
	x, xOK := numeric(xObject)
	y, yOK := numeric(yObject)
	width, widthOK := numeric(widthObject)
	height, heightOK := numeric(heightObject)
	if !xOK || !yOK || !widthOK || !heightOK {
		return postScriptLanguageError(ErrTypeCheck, "vm: rectfill requires four finite numeric operands")
	}
	state, err := graphicsState(context, "rectfill")
	if err != nil { return err }
	if err := state.RectFill(x, y, width, height); err != nil {
		return postScriptLanguageError(ErrRangeCheck, fmt.Sprintf("vm: rectfill: %v", err))
	}
	stack.values = stack.values[:stack.Len()-4]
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
	array, ok := value.Value.(*psobject.Array)
	if !ok || array == nil {
		return graphics.Matrix{}, nil, postScriptLanguageError(ErrTypeCheck, "vm: matrix operand must be an array")
	}
	if array.Len() != graphicsMatrixArrayLength {
		return graphics.Matrix{}, nil, postScriptLanguageError(ErrRangeCheck, "vm: matrix array must contain exactly six elements")
	}
	values, err := array.Values()
	if err != nil {
		return graphics.Matrix{}, nil, postScriptLanguageError(ErrInvalidAccess, fmt.Sprintf("vm: read matrix array: %v", err))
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

func operatorShowPage(_ *ExecutionContext) error {
	return nil
}
