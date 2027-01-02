package vm

import (
	"context"
	"errors"
	"fmt"
	"math"
	"reflect"

	"github.com/jilieryuyi/go-PostScript/graphics"
	"github.com/jilieryuyi/go-PostScript/object"
)

var ErrUndefinedName = errors.New("vm: undefined name")

type classifiedLanguageError struct {
	message string
	causes  []error
}

func (e *classifiedLanguageError) Error() string {
	if e == nil {
		return "vm: PostScript language error"
	}
	return e.message
}

func (e *classifiedLanguageError) Unwrap() []error {
	if e == nil {
		return nil
	}
	return e.causes
}

// postScriptLanguageError preserves an operator's established diagnostic text
// while making its standard PostScript error category discoverable via errors.Is.
func postScriptLanguageError(cause error, message string) error {
	return &classifiedLanguageError{message: message, causes: []error{cause}}
}

func postScriptLanguageErrorWithCause(cause, underlying error, message string) error {
	return &classifiedLanguageError{message: message, causes: []error{cause, underlying}}
}

// PostScriptErrorName reports the standard PostScript error name associated
// with a classified VM language error. Unknown and host/resource errors are
// deliberately not inferred from their text.
func PostScriptErrorName(err error) (string, bool) {
	switch {
	case errors.Is(err, ErrUndefinedName):
		return "undefined", true
	case errors.Is(err, ErrStackUnderflow):
		return "stackunderflow", true
	case errors.Is(err, ErrStackOverflow):
		return "stackoverflow", true
	case errors.Is(err, ErrTypeCheck):
		return "typecheck", true
	case errors.Is(err, ErrRangeCheck):
		return "rangecheck", true
	case errors.Is(err, ErrInvalidAccess):
		return "invalidaccess", true
	case errors.Is(err, ErrInvalidExit):
		return "invalidexit", true
	case errors.Is(err, ErrDictFull):
		return "dictfull", true
	case errors.Is(err, ErrUndefinedResult):
		return "undefinedresult", true
	case errors.Is(err, ErrUnmatchedMark):
		return "unmatchedmark", true
	case errors.Is(err, ErrConfigurationError):
		return "configurationerror", true
	case errors.Is(err, ErrDictStackOverflow):
		return "dictstackoverflow", true
	case errors.Is(err, ErrDictStackUnderflow):
		return "dictstackunderflow", true
	case errors.Is(err, ErrExecStackOverflow):
		return "execstackoverflow", true
	case errors.Is(err, ErrHandleError):
		return "handleerror", true
	case errors.Is(err, ErrInterrupt):
		return "interrupt", true
	case errors.Is(err, ErrInvalidFileAccess):
		return "invalidfileaccess", true
	case errors.Is(err, ErrInvalidFont):
		return "invalidfont", true
	case errors.Is(err, ErrInvalidRestore):
		return "invalidrestore", true
	case errors.Is(err, ErrIOError):
		return "ioerror", true
	case errors.Is(err, ErrLimitCheck):
		return "limitcheck", true
	case errors.Is(err, ErrNoCurrentPoint):
		return "nocurrentpoint", true
	case errors.Is(err, ErrSyntaxError):
		return "syntaxerror", true
	case errors.Is(err, ErrTimeout):
		return "timeout", true
	case errors.Is(err, ErrUndefinedFilename):
		return "undefinedfilename", true
	case errors.Is(err, ErrUndefinedResource):
		return "undefinedresource", true
	case errors.Is(err, ErrUnregistered):
		return "unregistered", true
	case errors.Is(err, ErrVMError):
		return "VMerror", true
	default:
		return "", false
	}
}

// executionIntegrityError marks host/VM invariant violations that must keep
// their historical Error text and must never be reinterpreted as language
// execution failures tied to a PostScript source object.
type executionIntegrityError struct {
	err error
}

func (e *executionIntegrityError) Error() string {
	if e == nil || e.err == nil {
		return "vm: execution integrity violation"
	}
	return e.err.Error()
}

func (e *executionIntegrityError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.err
}

func newExecutionIntegrityError(message string) error {
	return &executionIntegrityError{err: errors.New(message)}
}

// errorHandlerFailure preserves both the original language error and the
// error raised while executing its errordict procedure.
type errorHandlerFailure struct {
	original error
	handler  error
}

func (e *errorHandlerFailure) Error() string {
	if e == nil {
		return "vm: errordict handler failed"
	}
	return fmt.Sprintf("vm: errordict handler failed after %v: %v", e.original, e.handler)
}

func (e *errorHandlerFailure) Unwrap() []error {
	if e == nil {
		return nil
	}
	return []error{e.original, e.handler}
}

// RuntimeError associates an execution failure with the PostScript object that
// was being evaluated. Err remains unwrap-compatible with errors.Is/errors.As.
type RuntimeError struct {
	Object object.Object
	Err    error
}

func (e *RuntimeError) Error() string {
	if e == nil {
		return "vm: <nil runtime error>"
	}
	if e.Object.Start.Line > 0 && e.Object.Start.Column > 0 {
		return fmt.Sprintf("vm: runtime error at %d:%d (bytes %d:%d): %v",
			e.Object.Start.Line, e.Object.Start.Column, e.Object.Start.Offset, e.Object.End.Offset, e.Err)
	}
	// Objects created manually (or by synthetic callers) have no reliable
	// source span. Preserve the underlying error text in that case so adding
	// RuntimeError does not break callers that compare established integrity
	// and operator error messages. The wrapper remains discoverable via
	// errors.As and the cause remains discoverable via errors.Is.
	if e.Err == nil {
		return "vm: runtime error"
	}
	return e.Err.Error()
}

// Unwrap exposes the original execution error for standard Go error matching.
func (e *RuntimeError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

func withRuntimeObject(value object.Object, err error) error {
	if err == nil {
		return nil
	}
	var integrityErr *executionIntegrityError
	if errors.As(err, &integrityErr) {
		return err
	}
	var existing *RuntimeError
	if errors.As(err, &existing) {
		// A nested Execute has a more precise failing object than its caller's
		// operator boundary. Preserve that innermost source association.
		return err
	}
	return &RuntimeError{Object: value, Err: err}
}

// ExecutionStack is a bounded LIFO stack of objects awaiting execution.
type ExecutionStack struct {
	values []object.Object
	limit  int
}

// NewExecutionStack creates an execution stack with a fixed capacity.
func NewExecutionStack(limit int) (*ExecutionStack, error) {
	if limit < 0 {
		return nil, fmt.Errorf("vm: negative execution stack limit %d", limit)
	}
	return &ExecutionStack{values: make([]object.Object, 0, limit), limit: limit}, nil
}

func (s *ExecutionStack) Len() int {
	if s == nil {
		return 0
	}
	return len(s.values)
}

func (s *ExecutionStack) Push(value object.Object) error {
	if s == nil {
		return fmt.Errorf("vm: nil execution stack")
	}
	if len(s.values) >= s.limit {
		return ErrStackOverflow
	}
	s.values = append(s.values, value)
	return nil
}

func (s *ExecutionStack) Pop() (object.Object, error) {
	if s == nil {
		return object.Object{}, ErrStackUnderflow
	}
	if len(s.values) == 0 {
		return object.Object{}, ErrStackUnderflow
	}
	i := len(s.values) - 1
	value := s.values[i]
	s.values[i] = object.Object{}
	s.values = s.values[:i]
	return value, nil
}

type executionMarkerKind uint8

const (
	markerRepeat executionMarkerKind = iota + 1
	markerLoop
	markerStopped
	markerFor
	markerForall
	markerErrorHandler
	markerImageSource
	markerDictionaryLiteral
	markerArrayLiteral
)

type executionMarker struct {
	kind      executionMarkerKind
	procedure object.Object
	remaining int64
	current   object.Object
	terminal  bool
	increment object.Object
	limit     object.Object
	values    []object.Object
	valuesOwned bool
	index     int
	width     int

	imageWidth  int
	imageHeight int
	imageBits   int
	imageChannels int
	imageMatrix [6]float64
	imageData   []byte
	imageBytes  int
	imageOperandDepth int
	imageDecode []float64
	imageInterpolate bool
	imageDeviceN *graphics.DeviceNColorSpace
	imageMask   bool
	imageMaskPolarity bool
	imageMaskColor [4]uint8
	imageMulti bool
	imageSources [3]object.Object
	imagePlanes [3][]byte
	imageSourceIndex int
	imagePlaneBytes int
	imagePrematureEnd bool
	dictionaryOperandDepth int
	arrayOperandDepth      int
}

func markerObject(marker *executionMarker) object.Object {
	return object.Object{Kind: object.InvalidKind, Value: marker}
}

func validateExecutionMarker(marker *executionMarker) error {
	if marker == nil {
		return fmt.Errorf("vm: nil execution marker")
	}
	switch marker.kind {
	case markerRepeat:
		if marker.remaining <= 0 {
			return fmt.Errorf("vm: repeat marker has invalid remaining count %d", marker.remaining)
		}
	case markerLoop, markerStopped, markerErrorHandler:
	case markerFor:
		if _, err := compareNumericOperands(marker.current, marker.limit); err != nil {
			return fmt.Errorf("vm: invalid for marker current/limit: %w", err)
		}
		step, err := compareNumericOperands(marker.increment, object.Object{Kind: object.IntegerKind, Value: int64(0)})
		if err != nil {
			return fmt.Errorf("vm: invalid for marker increment: %w", err)
		}
		if step == 0 {
			return fmt.Errorf("vm: for marker has zero increment")
		}
	case markerForall:
		if marker.width != 1 && marker.width != 2 {
			return fmt.Errorf("vm: forall marker has invalid item width %d", marker.width)
		}
		if len(marker.values)%marker.width != 0 || marker.index < 1 || marker.index > len(marker.values)/marker.width {
			return fmt.Errorf("vm: forall marker has invalid snapshot index %d", marker.index)
		}
	case markerDictionaryLiteral:
		if marker.dictionaryOperandDepth < 0 {
			return fmt.Errorf("vm: malformed dictionary literal continuation")
		}
		return nil
	case markerArrayLiteral:
		if marker.arrayOperandDepth < 0 {
			return fmt.Errorf("vm: malformed array literal continuation")
		}
		return nil
	case markerImageSource:
		if marker.imageWidth <= 0 || marker.imageHeight <= 0 || marker.imageBits != 1 && marker.imageBits != 2 && marker.imageBits != 4 && marker.imageBits != 8 && marker.imageBits != 12 || marker.imageChannels != 1 && marker.imageChannels != 3 && marker.imageChannels != 4 && (marker.imageDeviceN == nil || marker.imageChannels != len(marker.imageDeviceN.Colorants)) || marker.imageBytes <= 0 || marker.imageOperandDepth < 0 || len(marker.imageData) > marker.imageBytes {
			return fmt.Errorf("vm: malformed image source continuation")
		}
		if marker.imageDecode != nil {
			if len(marker.imageDecode) != marker.imageChannels*2 {
				return fmt.Errorf("vm: malformed image Decode continuation")
			}
			for _, value := range marker.imageDecode {
				if math.IsNaN(value) || math.IsInf(value, 0) {
					return fmt.Errorf("vm: non-finite image Decode continuation")
				}
			}
		}
		if marker.imageMask && (marker.imageBits != 1 || marker.imageChannels != 1) {
			return fmt.Errorf("vm: malformed imagemask source continuation")
		}
		if marker.imageMulti && (marker.imageChannels != 3 || marker.imagePlaneBytes <= 0 || marker.imageSourceIndex < 0 || marker.imageSourceIndex > 2) {
			return fmt.Errorf("vm: malformed planar colorimage continuation")
		}
	default:
		return fmt.Errorf("vm: unknown execution marker %d", marker.kind)
	}
	if marker.procedure.Kind != object.ProcedureKind {
		return fmt.Errorf("vm: execution marker procedure has kind %s, want procedure", marker.procedure.Kind)
	}
	if marker.procedure.Identity != nil && marker.procedure.Children == nil {
		return fmt.Errorf("vm: execution marker procedure has no valid contents")
	}
	if procedureAccess(marker.procedure) == object.NoAccess {
		return fmt.Errorf("vm: execution marker procedure is not executable")
	}
	return nil
}

func (s *ExecutionStack) pushProcedureScope(marker *executionMarker) error {
	if s == nil {
		return fmt.Errorf("vm: nil execution stack")
	}
	if err := validateExecutionMarker(marker); err != nil {
		return err
	}
	// Reserve the complete scope before mutation, then store the marker
	// below the reversed procedure body for normal LIFO execution.
	children := marker.procedure.Children
	required := len(children) + 1
	if required > s.limit-s.Len() {
		return ErrStackOverflow
	}
	start := len(s.values)
	s.values = append(s.values, make([]object.Object, required)...)
	// The execution stack owns the control metadata from scheduling time.
	// Keep the procedure object itself shared: Repeat intentionally snapshots
	// its current children for each subsequent iteration.
	scheduledMarker := *marker
	// Detach the caller-owned snapshot once. Continuations then share this
	// execution-stack-owned immutable slice instead of copying it per iteration.
	if marker.kind == markerForall && !marker.valuesOwned {
		scheduledMarker.values = append([]object.Object(nil), marker.values...)
		scheduledMarker.valuesOwned = true
	}
	s.values[start] = markerObject(&scheduledMarker)
	for n := range children {
		s.values[start+1+n] = children[len(children)-1-n]
	}
	return nil
}

// hasMarker reports whether a control scope of kind is active without
// changing pending execution work.
func (s *ExecutionStack) hasMarker(kind executionMarkerKind) bool {
	if s == nil {
		return false
	}
	for n := len(s.values) - 1; n >= 0; n-- {
		marker, ok := s.values[n].Value.(*executionMarker)
		if s.values[n].Kind == object.InvalidKind && ok && marker != nil && marker.kind == kind {
			return true
		}
	}
	return false
}

// removeNearestMarker discards pending work through the nearest marker whose
// kind is in kinds. The removed backing slots are cleared before truncation.
func (s *ExecutionStack) removeNearestMarker(kinds ...executionMarkerKind) (executionMarkerKind, bool) {
	if s == nil {
		return 0, false
	}
	for n := len(s.values) - 1; n >= 0; n-- {
		marker, ok := s.values[n].Value.(*executionMarker)
		if s.values[n].Kind != object.InvalidKind || !ok || marker == nil {
			continue
		}
		for _, kind := range kinds {
			if marker.kind != kind {
				continue
			}
			for j := n; j < len(s.values); j++ {
				s.values[j] = object.Object{}
			}
			s.values = s.values[:n]
			return kind, true
		}
	}
	return 0, false
}

// removeThroughMarker discards pending work through the nearest marker of kind.
func (s *ExecutionStack) removeThroughMarker(kind executionMarkerKind) bool {
	_, removed := s.removeNearestMarker(kind)
	return removed
}

func pushExecutionObjects(stack *ExecutionStack, values []object.Object) error {
	if stack == nil {
		return fmt.Errorf("vm: nil execution stack")
	}
	if len(values) > stack.limit-stack.Len() {
		return ErrStackOverflow
	}
	// Capacity is checked for the complete batch before changing the stack.
	// Append in reverse so source order is preserved when the stack is popped.
	start := len(stack.values)
	stack.values = append(stack.values, make([]object.Object, len(values))...)
	for n := range values {
		stack.values[start+n] = values[len(values)-1-n]
	}
	return nil
}

// scheduleObject schedules an object for execution. Procedures and executable
// arrays expand onto the execution stack; other objects are dispatched normally.
func scheduleObject(stack *ExecutionStack, value object.Object) error {
	return scheduleObjectWithContext(nil, stack, value)
}

func scheduleObjectWithContext(context *ExecutionContext, stack *ExecutionStack, value object.Object) error {
	switch value.Kind {
	case object.ProcedureKind:
		if value.Children == nil {
			return fmt.Errorf("vm: procedure has no valid contents")
		}
		if procedureAccess(value) == object.NoAccess {
			return fmt.Errorf("vm: procedure is not executable")
		}
		return pushExecutionObjects(stack, value.Children)
	case object.DictionaryKind:
		if dictionary, ok := value.Value.(*object.Dictionary); ok && dictionary != nil { return stack.Push(value) }
		if value.Value != nil || value.Children == nil { return fmt.Errorf("vm: dictionary has malformed contents") }
		if context == nil || context.OperandStack == nil { return fmt.Errorf("vm: dictionary literal requires an active execution context") }
		return pushDictionaryLiteralScopeAtDepth(stack, value.Children, context.OperandStack.Len())
	case object.ArrayKind:
		if value.ArrayLiteral {
			if context == nil || context.OperandStack == nil {
				return fmt.Errorf("vm: array literal requires an active execution context")
			}
			return pushArrayLiteralScopeAtDepth(stack, context.OperandStack, value.Children, context.OperandStack.Len())
		}
		if !value.Executable {
			return stack.Push(normalizeRuntimeObject(value))
		}
		if value.Children != nil {
			return pushExecutionObjects(stack, value.Children)
		}
		if value.Value == nil {
			return fmt.Errorf("vm: executable array has no valid contents")
		}
		if array, ok := value.Value.(*object.Array); ok && array != nil {
			values, err := array.ExecutableValues()
			if err != nil {
				return err
			}
			return pushExecutionObjects(stack, values)
		}
		return fmt.Errorf("vm: executable array has no valid contents")
	default:
		return stack.Push(normalizeRuntimeObject(value))
	}
}


func pushDictionaryLiteralScopeAtDepth(stack *ExecutionStack, children []object.Object, operandDepth int) error {
	if stack == nil {
		return fmt.Errorf("vm: nil execution stack")
	}
	if operandDepth < 0 {
		return fmt.Errorf("vm: dictionary literal requires a valid operand boundary")
	}
	if len(children)+1 > stack.limit-stack.Len() {
		return ErrStackOverflow
	}
	marker := &executionMarker{
		kind: markerDictionaryLiteral,
		dictionaryOperandDepth: operandDepth,
	}
	stack.values = append(stack.values, markerObject(marker))
	for index := len(children) - 1; index >= 0; index-- {
		stack.values = append(stack.values, children[index])
	}
	return nil
}

func finishDictionaryLiteral(context *ExecutionContext, marker *executionMarker) error {
	if context == nil || context.OperandStack == nil || marker == nil {
		return fmt.Errorf("vm: incomplete dictionary literal continuation")
	}
	depth := marker.dictionaryOperandDepth
	if depth < 0 || depth > context.OperandStack.Len() {
		return fmt.Errorf("vm: dictionary literal has an invalid operand boundary")
	}
	count := context.OperandStack.Len() - depth
	if count%2 != 0 {
		return fmt.Errorf("vm: dictionary literal produced %d operands; key/value pairs require an even count", count)
	}
	pairCount := count / 2
	dictionary, err := object.NewDictionary(pairCount)
	if err != nil {
		return err
	}
	for index := 0; index < pairCount; index++ {
		key := context.OperandStack.values[depth+index*2]
		value := context.OperandStack.values[depth+index*2+1]
		key, err = normalizeRuntimeDictionaryKey(key)
		if err != nil {
			return fmt.Errorf("vm: dictionary literal key %d: %w", index, err)
		}
		if err := dictionary.Put(key, value); err != nil {
			return fmt.Errorf("vm: dictionary literal entry %d: %w", index, err)
		}
	}
	context.OperandStack.values = context.OperandStack.values[:depth]
	return context.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: dictionary})
}

// pushArrayLiteralScopeAtDepth evaluates the contents of source-level [ ... ]
// syntax before its closing continuation snapshots the produced operands.
func pushArrayLiteralScopeAtDepth(stack *ExecutionStack, operands *OperandStack, children []object.Object, operandDepth int) error {
	if stack == nil || operands == nil {
		return fmt.Errorf("vm: array literal requires execution and operand stacks")
	}
	if operandDepth < 0 || operandDepth != operands.Len() {
		return fmt.Errorf("vm: array literal requires a valid operand boundary")
	}
	if len(children)+1 > stack.limit-stack.Len() {
		return ErrStackOverflow
	}
	// PostScript [ is a mark-producing operator. Keeping the real mark on
	// the operand stack gives pop/counttomark/cleartomark their normal
	// semantics while the continuation retains the mark's expected index.
	if err := operands.Push(object.Object{Kind: object.MarkKind}); err != nil {
		return err
	}
	marker := &executionMarker{
		kind: markerArrayLiteral,
		arrayOperandDepth: operandDepth,
	}
	stack.values = append(stack.values, markerObject(marker))
	for index := len(children) - 1; index >= 0; index-- {
		stack.values = append(stack.values, children[index])
	}
	return nil
}

// finishArrayLiteral collects all operands produced since the opening bracket
// and pushes one non-executable runtime array, matching PostScript [ ... ].
func finishArrayLiteral(context *ExecutionContext, marker *executionMarker) error {
	if context == nil || context.OperandStack == nil || marker == nil {
		return fmt.Errorf("vm: incomplete array literal continuation")
	}
	depth := marker.arrayOperandDepth
	if depth < 0 || depth >= context.OperandStack.Len() || context.OperandStack.values[depth].Kind != object.MarkKind {
		return fmt.Errorf("%w: array literal has no matching mark", ErrUnmatchedMark)
	}
	values := context.OperandStack.values[depth+1:]
	array := object.ArrayFrom(values)
	for index := depth; index < len(context.OperandStack.values); index++ {
		context.OperandStack.values[index] = object.Object{}
	}
	context.OperandStack.values = context.OperandStack.values[:depth]
	return context.OperandStack.Push(object.Object{Kind: object.ArrayKind, Value: array})
}

// scheduleExecObject applies the explicit PostScript exec operator semantics.
// Unlike ordinary dispatch, exec invokes an array even when the array object is
// literal (non-executable). Array access is still enforced and contents are
// copied before scheduling so mutation cannot change already-pending work.
func scheduleExecObject(stack *ExecutionStack, value object.Object) error {
	if value.Kind != object.ArrayKind {
		return scheduleObject(stack, value)
	}
	if value.Children != nil {
		return pushExecutionObjects(stack, value.Children)
	}
	if value.Value == nil {
		return fmt.Errorf("vm: exec array has no valid contents")
	}
	array, ok := value.Value.(*object.Array)
	if !ok || array == nil {
		return fmt.Errorf("vm: exec array has no valid contents")
	}
	values, err := array.ExecutableValues()
	if err != nil {
		return err
	}
	return pushExecutionObjects(stack, values)
}

// Interpreter combines an execution context with a registry of built-in operators.
type Interpreter struct {
	Context         *ExecutionContext
	Operators       *OperatorRegistry
	ExecutionStack  *ExecutionStack
	executionGuard  *executionGuard
	contextIdentity *executionContextIdentity
}

// NewInterpreter constructs an interpreter with bounded operand, dictionary,
// and execution stacks. The supplied operator registry is used as-is.
func NewInterpreter(context *ExecutionContext, operators *OperatorRegistry, executionLimit int) (*Interpreter, error) {
	if context == nil {
		return nil, fmt.Errorf("vm: nil execution context")
	}
	if context.OperandStack == nil {
		return nil, fmt.Errorf("vm: nil operand stack")
	}
	if context.DictionaryStack == nil {
		return nil, fmt.Errorf("vm: nil dictionary stack")
	}
	if err := context.DictionaryStack.validateEntries(); err != nil {
		return nil, fmt.Errorf("vm: invalid dictionary stack: %w", err)
	}
	if _, err := context.permanentDictionaryDepth(); err != nil {
		return nil, fmt.Errorf("vm: invalid permanent dictionary state: %w", err)
	}
	if operators == nil {
		return nil, fmt.Errorf("vm: nil operator registry")
	}
	stack, err := NewExecutionStack(executionLimit)
	if err != nil {
		return nil, err
	}
	if context.DictionaryStack.Len() == 0 && context.DictionaryStack.limit >= 2 {
		if err := context.InitializeDictionaries(operators); err != nil {
			return nil, err
		}
	}
	return &Interpreter{Context: context, Operators: operators, ExecutionStack: stack, executionGuard: context.executionGuard, contextIdentity: context.identity}, nil
}

// Execute runs a sequence of already-converted objects. Procedure literals are
// pushed as operands; executable names resolve through the dictionary stack, and
// invoked procedures/executable arrays are scheduled in source order. Control
// markers implement bounded loops and stopped scopes; file and graphics
// operators are intentionally outside this VM increment.
// ExecuteOptions controls opt-in PostScript language execution behavior.
type ExecuteOptions struct {
	// Context cancels execution between PostScript objects. A nil context disables cancellation.
	Context context.Context
	// RecoverLanguageOperands restores the operand stack to the start of the
	// failing PostScript object and pushes that object when its error has a
	// stable PostScript language classification. Host/integrity/resource
	// failures are never recovered.
	RecoverLanguageOperands bool
	// DispatchErrorHandlers opts into errordict dispatch for classified
	// PostScript language errors. It implies operand-boundary recovery.
	DispatchErrorHandlers bool
}

// Execute preserves the host-facing Go error contract. Language-level operand
// recovery is available only through ExecuteWithOptions.
func (i *Interpreter) Execute(program *object.Program) error {
	return i.ExecuteWithOptions(program, ExecuteOptions{})
}

// ExecuteWithOptions executes a program with explicitly selected recovery
// and language error behavior. RecoverLanguageOperands restores the operand
// stack to the current object's shallow entry snapshot and pushes the failing
// object once. DispatchErrorHandlers additionally invokes a matching errordict
// procedure in the same execution transaction and implies operand recovery.
func (i *Interpreter) ExecuteWithOptions(program *object.Program, options ExecuteOptions) (executeErr error) {
	if options.Context != nil {
		if err := options.Context.Err(); err != nil {
			return err
		}
	}
	if i == nil {
		return fmt.Errorf("vm: incomplete interpreter")
	}
	if program == nil {
		return fmt.Errorf("vm: nil object program")
	}
	// The interpreter's guard is the stable admission point. Do not inspect
	// mutable context or interpreter configuration until this guard is held:
	// an active operator callback may be changing those fields.
	guard := i.executionGuard
	if guard == nil {
		return fmt.Errorf("vm: execution context has no execution guard")
	}
	guard.mu.Lock()
	if guard.active {
		guard.mu.Unlock()
		return fmt.Errorf("vm: execution already in progress")
	}
	guard.active = true
	guard.mu.Unlock()
	defer func() {
		guard.mu.Lock()
		guard.active = false
		guard.mu.Unlock()
	}()

	if i.Context == nil || i.Operators == nil || i.ExecutionStack == nil {
		return fmt.Errorf("vm: incomplete interpreter")
	}
	context := i.Context
	operatorRegistry := i.Operators
	executionStack := i.ExecutionStack
	identity := i.contextIdentity
	if identity == nil || context.identity != identity {
		return fmt.Errorf("vm: interpreter execution context identity mismatch")
	}
	if context.executionGuard != guard {
		return fmt.Errorf("vm: interpreter execution context guard mismatch")
	}
	// Read mutable stack pointers only after acquiring the shared guard. A
	// competing Execute must not inspect them while an active callback changes
	// the context's stack fields.
	if context.OperandStack == nil {
		return fmt.Errorf("vm: nil operand stack")
	}
	if context.DictionaryStack == nil {
		return fmt.Errorf("vm: nil dictionary stack")
	}
	if err := context.DictionaryStack.validateEntries(); err != nil {
		return fmt.Errorf("vm: invalid dictionary stack: %w", err)
	}
	if _, err := context.permanentDictionaryDepth(); err != nil {
		return fmt.Errorf("vm: invalid permanent dictionary state: %w", err)
	}
	if context.ExecutionStack == i.ExecutionStack {
		return fmt.Errorf("vm: interpreter execution stack is already attached to context")
	}
	if executionStack.Len() != 0 {
		return fmt.Errorf("vm: execution stack is not empty")
	}
	operandStack := context.OperandStack
	// Keep an entry snapshot for panic rollback. Ordinary language/operator
	// errors preserve the live operand stack so operators that reject work
	// atomically can leave their operands available for inspection or retry.
	operandValuesAtEntry := append([]object.Object(nil), operandStack.values...)
	// Keep the last operand state established by non-operator program objects.
	// A callback panic rolls back completed operator effects, but must not erase
	// literal operands that were already evaluated before the panicking callback.
	operandValuesAtRecovery := append([]object.Object(nil), operandValuesAtEntry...)
	operandValuesAtPanic := append([]object.Object(nil), operandValuesAtEntry...)
	dictionaryStack := context.DictionaryStack
	defer executionStack.Clear()

	// Preserve stack identities across arbitrary registered operator callbacks.
	// Dictionary entries are additionally rolled back on failure, because an
	// error may occur after an end operator has popped a caller-owned scope.
	previousExecutionStack := context.ExecutionStack
	systemDictionary := context.SystemDictionary
	userDictionary := context.UserDictionary
	userDictionaryIdentity := context.userDictionaryIdentity
	executionBudget := context.budget
	randomStateAtEntry := context.randomState
	stepsAtEntry := context.steps
	dictionariesAtEntry := append([]*object.Dictionary(nil), dictionaryStack.values...)
	// Unauthorized dictionary-stack mutations are always rolled back.
	// Successful begin-only scope changes persist across Execute calls, while
	// any dictionary-stack change made by an Execute that later fails is
	// restored to its entry snapshot during deferred cleanup.
	dictionaryIntegrityViolation := false
	permanentDictionaryViolation := false
	// cleardictstack is a valid operation, but it destroys caller scopes.
	// If later execution fails, restore the complete entry scope chain.
	dictionaryRollbackOnError := false
	// A recovered panic can be wrapped by nested Execute/operator boundaries.
	// Remember it at the innermost operator boundary so step accounting does
	// not depend on the final error chain retaining its concrete wrapper.
	operatorPanicObserved := false
	operatorPanicMutatedSteps := false
	defer func() {
		panicValue := recover()
		panicking := panicValue != nil
		integrityChanged := false
		if i.Context != context {
			i.Context = context
			integrityChanged = true
		}
		if i.Operators != operatorRegistry {
			i.Operators = operatorRegistry
			integrityChanged = true
		}
		if i.ExecutionStack != executionStack {
			i.ExecutionStack = executionStack
			integrityChanged = true
		}
		if i.executionGuard != guard {
			i.executionGuard = guard
			integrityChanged = true
		}
		if i.contextIdentity != identity {
			i.contextIdentity = identity
			integrityChanged = true
		}
		if context.OperandStack != operandStack {
			context.OperandStack = operandStack
			integrityChanged = true
		}
		if context.DictionaryStack != dictionaryStack {
			context.DictionaryStack = dictionaryStack
			integrityChanged = true
		}
		if context.ExecutionStack != executionStack {
			integrityChanged = true
		}
		context.ExecutionStack = previousExecutionStack
		if context.SystemDictionary != systemDictionary {
			context.SystemDictionary = systemDictionary
			integrityChanged = true
		}
		if context.UserDictionary != userDictionary {
			context.UserDictionary = userDictionary
			integrityChanged = true
		}
		if context.userDictionaryIdentity != userDictionaryIdentity {
			context.userDictionaryIdentity = userDictionaryIdentity
			integrityChanged = true
		}
		identityChanged := context.identity != identity
		if identityChanged {
			context.identity = identity
			integrityChanged = true
		}
		guardChanged := context.executionGuard != guard
		if guardChanged {
			context.executionGuard = guard
			integrityChanged = true
		}
		if context.budget != executionBudget {
			context.budget = executionBudget
			integrityChanged = true
		}
		var recoveredOperatorPanic *operatorPanicError
		operatorPanicked := operatorPanicObserved || errors.As(executeErr, &recoveredOperatorPanic)
		// Execution steps are consumed work, even when an operator or later
		// control-scope completion returns an error. Never roll them back here.
		if context.steps < stepsAtEntry {
			context.steps = stepsAtEntry
			integrityChanged = true
		}
		if context.steps > executionBudget {
			context.steps = executionBudget
			integrityChanged = true
		}
		if panicking || operatorPanicMutatedSteps {
			// A direct panic or a callback that corrupts the step counter
			// aborts its execution transaction. A nested Execute whose
			// callback panics without changing accounting still consumes the
			// work completed before the panic.
			context.steps = stepsAtEntry
		}
		if executeErr != nil || panicking {
			// Random-state changes are Execute-transactional: a later error
			// rolls back an earlier successful srand in the same program.
			context.randomState = randomStateAtEntry
		}
		if panicking || operatorPanicked {
			// Operand rollback is narrower than general error cleanup. Ordinary
			// operator errors preserve their validated operands (e.g. repeat's
			// count/procedure or an array rejected for capacity); only a panic
			// discards mutations made by the failed execution transaction.
			for n := range operandStack.values {
				operandStack.values[n] = object.Object{}
			}
			operandStack.values = append(operandStack.values[:0], operandValuesAtPanic...)
		}
		// Treat integrity failures discovered during deferred cleanup exactly
		// like errors returned by the execution loop: the dictionary stack must
		// be restored before Execute returns.
		if integrityChanged && executeErr == nil {
			executeErr = fmt.Errorf("vm: operator replaced an execution context stack")
		}
		if permanentDictionaryViolation {
			// Permanent metadata mutation invalidates the whole operand
			// transaction even when a later language error takes precedence.
			// Restore the entry stack before returning either failure.
			for n := range operandStack.values {
				operandStack.values[n] = object.Object{}
			}
			operandStack.values = append(operandStack.values[:0], operandValuesAtEntry...)
		}
		// A failed Execute must not leak dictionary scopes opened by
		// nested control procedures (repeat/loop) or by an earlier begin in
		// the same program. Operand effects remain non-transactional for
		// ordinary language errors; only the dictionary scope chain is restored.
		if executeErr != nil && !dictionaryRollbackOnError {
			prefixUnchanged := len(dictionaryStack.values) >= len(dictionariesAtEntry)
			if prefixUnchanged {
				for index, dictionary := range dictionariesAtEntry {
					if dictionaryStack.values[index] != dictionary {
						prefixUnchanged = false
						break
					}
				}
			}
			stackChanged := !prefixUnchanged || len(dictionaryStack.values) != len(dictionariesAtEntry)
			if stackChanged {
				// A single unbalanced begin is treated as a leaked temporary
				// scope and rolled back. Multiple explicitly nested scopes are
				// retained after an ordinary language error so callers can
				// inspect/recover them with end. Control operators are different:
				// their pending marker owns the scope lifetime, so any failure
				// while a control scope is active restores the Execute entry.
				nestedRecoverableScopes := prefixUnchanged &&
					len(dictionaryStack.values) > len(dictionariesAtEntry)+1
				controlScopeActive := executionStack.hasMarker(markerRepeat) ||
					executionStack.hasMarker(markerLoop) ||
					executionStack.hasMarker(markerFor) ||
					executionStack.hasMarker(markerForall) ||
					executionStack.hasMarker(markerStopped) ||
					executionStack.hasMarker(markerErrorHandler)
				if !nestedRecoverableScopes || controlScopeActive {
					dictionaryRollbackOnError = true
				}
			}
		}
		if panicking || operatorPanicked || (executeErr != nil && (dictionaryIntegrityViolation || dictionaryRollbackOnError)) {
			for n := range dictionaryStack.values {
				dictionaryStack.values[n] = nil
			}
			dictionaryStack.values = append(dictionaryStack.values[:0], dictionariesAtEntry...)
		}
		if panicking {
			panic(panicValue)
		}
	}()

	context.ExecutionStack = executionStack
	var currentObject object.Object
	hasCurrentObject := false
	skipCurrentObjectAttribution := false
	var operandValuesAtObjectStart []object.Object
	handlingError := false
	var originalLanguageError error
	dispatchLanguageError := func(languageErr error) (bool, error) {
		if !options.DispatchErrorHandlers || handlingError {
			return false, languageErr
		}
		errorName, classified := PostScriptErrorName(languageErr)
		if !classified {
			return false, languageErr
		}
		errordictObject, found, lookupErr := dictionaryStack.Lookup(object.Object{Kind: object.LiteralNameKind, Value: "errordict"})
		if lookupErr != nil || !found || errordictObject.Kind != object.DictionaryKind {
			return false, languageErr
		}
		errordict, ok := errordictObject.Value.(*object.Dictionary)
		if !ok || errordict == nil {
			return false, languageErr
		}
		handler, found, handlerErr := errordict.Get(object.Object{Kind: object.LiteralNameKind, Value: errorName})
		if handlerErr != nil || !found || handler.Kind != object.ProcedureKind {
			return false, languageErr
		}
		wrappedOriginal := withRuntimeObject(currentObject, languageErr)
		for index := range operandStack.values {
			operandStack.values[index] = object.Object{}
		}
		operandStack.values = append(operandStack.values[:0], operandValuesAtObjectStart...)
		if len(operandStack.values) >= operandStack.limit {
			return false, fmt.Errorf("%w (errordict recovery could not push failing object: %w)", wrappedOriginal, ErrStackOverflow)
		}
		operandStack.values = append(operandStack.values, currentObject)
		if err := executionStack.pushProcedureScope(&executionMarker{kind: markerErrorHandler, procedure: handler}); err != nil {
			return false, &errorHandlerFailure{original: wrappedOriginal, handler: err}
		}
		handlingError = true
		originalLanguageError = wrappedOriginal
		return true, nil
	}
	executeOperator := func(name string) error {
		stepsBefore := context.steps
		randomStateBefore := context.randomState
		dictionaryEntriesBefore := append([]*object.Dictionary(nil), dictionaryStack.values...)
		operandValuesBeforeOperator := append([]object.Object(nil), operandStack.values...)
		callbackErr := operatorRegistry.Execute(name, context)
		var callbackPanic *operatorPanicError
		if errors.As(callbackErr, &callbackPanic) {
			operatorPanicObserved = true
			dispatchSteps := callbackPanic.stepsAtDispatch
			if callbackPanic.stepsAtPanic != dispatchSteps {
				operatorPanicMutatedSteps = true
			}
			// The registry captures the exact counter immediately after
			// charging this dispatch and again at the panic boundary. This
			// distinguishes genuine nested panic work from callback tampering.
			context.steps = dispatchSteps
			callbackValues := callbackPanic.operandValues
			callbackAppend := []object.Object(nil)
			if len(callbackValues) >= len(operandValuesBeforeOperator) {
				// The registry snapshot is taken from the stack object captured
				// at dispatch, before the callback can replace context.OperandStack.
				// Validate the pre-dispatch prefix rather than relying on the
				// context's possibly replaced stack pointer.
				prefixUnchanged := true
				for index, value := range operandValuesBeforeOperator {
					if !reflect.DeepEqual(callbackValues[index], value) {
						prefixUnchanged = false
						break
					}
				}
				if prefixUnchanged {
					callbackAppend = append(callbackAppend, callbackValues[len(operandValuesBeforeOperator):]...)
				}
			}
			operandValuesAtPanic = append(operandValuesAtRecovery[:0:0], operandValuesAtRecovery...)
			operandValuesAtPanic = append(operandValuesAtPanic, callbackAppend...)
		}

		// Validate every protected field before selecting the returned error.
		// A callback's own failure remains primary, but all mutations are still
		// detected so the deferred transaction cleanup can restore the context.
		randomStateChanged := context.randomState != randomStateBefore
		if randomStateChanged && name != "rand" && name != "srand" {
			context.randomState = randomStateBefore
		}
		identityChanged := context.identity != identity
		if identityChanged {
			context.identity = identity
		}
		guardChanged := context.executionGuard != guard
		if guardChanged {
			context.executionGuard = guard
		}

		interpreterConfigurationChanged := i.Context != context || i.Operators != operatorRegistry ||
			i.ExecutionStack != executionStack || i.executionGuard != guard || i.contextIdentity != identity
		contextStackChanged := context.OperandStack != operandStack || context.DictionaryStack != dictionaryStack ||
			context.ExecutionStack != executionStack
		dictionaryMetadataChanged := context.SystemDictionary != systemDictionary ||
			context.UserDictionary != userDictionary || context.userDictionaryIdentity != userDictionaryIdentity
		dictionaryEntriesChanged := false
		if operatorRegistry.isScopeOperator(name) {
			// Only the actual core begin/end registrations are allowed to change
			// dictionary-stack membership, and only by one valid scope step.
			switch name {
			case "begin":
				// begin must append exactly one dictionary and preserve every
				// pre-existing entry in its original position.
				if len(dictionaryStack.values) != len(dictionaryEntriesBefore)+1 {
					dictionaryEntriesChanged = true
				} else {
					for index, dictionary := range dictionaryEntriesBefore {
						if dictionaryStack.values[index] != dictionary {
							dictionaryEntriesChanged = true
							break
						}
					}
				}
			case "end":
				// end must remove exactly the previous top dictionary. A
				// same-depth replacement or reorder is never a valid scope step.
				if len(dictionaryEntriesBefore) != len(dictionaryStack.values)+1 {
					dictionaryEntriesChanged = true
				} else {
					for index, dictionary := range dictionaryStack.values {
						if dictionaryEntriesBefore[index] != dictionary {
							dictionaryEntriesChanged = true
							break
						}
					}
				}
			case "cleardictstack":
				permanentDepth, err := context.permanentDictionaryDepth()
				// cleardictstack removes every temporary scope, not merely a
				// valid prefix of them. Preserve the exact permanent base.
				if err != nil || len(dictionaryStack.values) != permanentDepth ||
					len(dictionaryEntriesBefore) < permanentDepth {
					dictionaryEntriesChanged = true
				} else {
					for index := 0; index < permanentDepth; index++ {
						if dictionaryStack.values[index] != dictionaryEntriesBefore[index] {
							dictionaryEntriesChanged = true
							break
						}
					}
				}
			}
		} else if len(dictionaryStack.values) != len(dictionaryEntriesBefore) {
			dictionaryEntriesChanged = true
		} else {
			for index, dictionary := range dictionaryEntriesBefore {
				if dictionaryStack.values[index] != dictionary {
					dictionaryEntriesChanged = true
					break
				}
			}
		}

		budgetChanged := context.budget != executionBudget
		if budgetChanged {
			context.budget = executionBudget
		}
		// Each dispatch is charged to the context executing this callback.
		// A nested Execute has its own context and budget; exhausting it must
		// never refund or suppress the caller's already charged dispatch.
		integrityChanged := budgetChanged
		minimumSteps := stepsBefore
		if stepsBefore < executionBudget {
			minimumSteps++
		}
		if context.steps < minimumSteps {
			// The dispatch itself has already consumed one step. If a callback
			// rewrites the counter, restore the minimum accounted value rather
			// than refunding the dispatch that invoked it.
			context.steps = minimumSteps
			integrityChanged = true
		}
		if context.steps > executionBudget {
			context.steps = executionBudget
			integrityChanged = true
		}

		var dictionaryStackErr error
		if err := dictionaryStack.validateEntries(); err != nil {
			dictionaryStackErr = err
		}
		if contextStackChanged || dictionaryStackErr != nil || dictionaryEntriesChanged {
			dictionaryIntegrityViolation = true
		}
		// Any successful scope contraction is transactional for the
		// enclosing Execute call. Detect the actual stack transition instead
		// of relying on an operator's spelling: aliases and dictionary-resolved
		// Operator objects can dispatch the same scope mutation under another
		// name. A strict prefix proves that existing caller entries were only
		// removed from the top; begin-only growth keeps its recovery semantics.
		if callbackErr == nil && len(dictionaryStack.values) < len(dictionaryEntriesBefore) {
			validContraction := true
			for index, dictionary := range dictionaryStack.values {
				if dictionaryEntriesBefore[index] != dictionary {
					validContraction = false
					break
				}
			}
			if validContraction {
				dictionaryRollbackOnError = true
			}
		}
		if callbackErr == nil && !dictionaryEntriesChanged {
			switch name {
			case "end":
				// Removing a scope that existed at Execute entry is reversible
				// transactionally: a later failure must not strand the caller
				// without its dictionary. Begin-only temporary scopes remain
				// observable after ordinary errors (PostScript recovery behavior).
				dictionaryRollbackOnError = true
			case "begin":
				// Reintroducing a permanent dictionary into a stack from which
				// it was previously removed is also transactional. A failed
				// execution must leave the caller's original permanent base.
				if len(dictionaryStack.values) > 0 {
					added := dictionaryStack.values[len(dictionaryStack.values)-1]
					if added == systemDictionary || added == userDictionary {
						dictionaryRollbackOnError = true
					}
				}
			case "cleardictstack":
				dictionaryRollbackOnError = true
			}
		}
		var permanentDictionaryErr error
		// Validate permanent dictionary metadata against the original stack,
		// not a callback-supplied replacement. Stack identity corruption is
		// already tracked separately by contextStackChanged; treating an empty
		// replacement as missing permanent dictionaries incorrectly escalates
		// an ordinary operator error or panic into a permanent-metadata
		// violation, which would erase completed operand effects.
		if !contextStackChanged {
			currentDictionaryStack := context.DictionaryStack
			context.DictionaryStack = dictionaryStack
			_, permanentDepthErr := context.permanentDictionaryDepth()
			context.DictionaryStack = currentDictionaryStack
			if permanentDepthErr != nil {
				permanentDictionaryErr = permanentDepthErr
			}
		}
		if dictionaryMetadataChanged || permanentDictionaryErr != nil {
			dictionaryIntegrityViolation = true
			permanentDictionaryViolation = true
			// Restore the protected metadata immediately so later objects in
			// this same program execute against the original dictionaries. The
			// integrity error is deferred until successful completion, allowing
			// a later language/runtime error to remain the primary result.
			context.SystemDictionary = systemDictionary
			context.UserDictionary = userDictionary
			context.userDictionaryIdentity = userDictionaryIdentity
		}

		// stop performs a non-local execution-stack unwind. If that unwind
		// crossed the active errordict marker, the handler will never reach its
		// normal marker completion case below; release the per-execution guard
		// here so later language errors can be dispatched independently.
		if callbackErr == nil && name == "stop" && handlingError && !executionStack.hasMarker(markerErrorHandler) {
			handlingError = false
			originalLanguageError = nil
		}

		if callbackErr != nil {
			// A failed dictionary write must not leave a temporary scope opened
			// earlier in this Execute call installed on the caller's dictionary
			// stack. In particular, store against a ReadOnly shadow is an
			// atomic failure: it must neither fall through to an outer dictionary
			// nor strand the begin scope that exposed the shadow.
			if name == "store" {
				// A failed store is atomic with respect to the dictionary scope
				// chain. Restore the Execute-entry chain even when the temporary
				// scope was introduced by an earlier begin in this same program.
				dictionaryRollbackOnError = true
			}
			operatorErr := fmt.Errorf("vm: operator %s: %w", name, callbackErr)
			if handled, dispatchErr := dispatchLanguageError(operatorErr); handled {
				return nil
			} else if dispatchErr != operatorErr {
				return dispatchErr
			}
			if handlingError {
				return &errorHandlerFailure{original: originalLanguageError, handler: withRuntimeObject(currentObject, operatorErr)}
			}
			return operatorErr
		}
		if randomStateChanged && name != "rand" && name != "srand" {
			return newExecutionIntegrityError("vm: operator modified random state")
		}
		if identityChanged {
			return newExecutionIntegrityError("vm: operator replaced execution context identity")
		}
		if guardChanged {
			return newExecutionIntegrityError("vm: operator modified execution context guard")
		}
		// A replaced stack identity is the primary integrity violation. The
		// permanent-dictionary checks below may also fail as a consequence of
		// inspecting the replacement, so report identity corruption first.
		if contextStackChanged {
			return newExecutionIntegrityError("vm: operator replaced an execution context stack")
		}
		if dictionaryStackErr != nil {
			return &executionIntegrityError{err: fmt.Errorf("vm: operator modified dictionary stack: %w", dictionaryStackErr)}
		}
		if dictionaryEntriesChanged {
			return newExecutionIntegrityError("vm: operator modified dictionary stack entries")
		}
		if interpreterConfigurationChanged {
			return newExecutionIntegrityError("vm: operator modified interpreter configuration")
		}
		if integrityChanged {
			return newExecutionIntegrityError("vm: operator modified execution budget state")
		}
		return nil
	}
	if err := pushExecutionObjects(executionStack, program.Objects); err != nil {
		return err
	}
	cleanupImageSourceOperands := func(marker *executionMarker) {
		if marker == nil || marker.kind != markerImageSource {
			return
		}
		// A data-source procedure may leave intermediate operands before its
		// final string. Once its execution is aborted, discard every value
		// above the caller boundary, not merely the most recent chunk.
		for operandStack.Len() > marker.imageOperandDepth {
			if _, err := operandStack.Pop(); err != nil {
				break
			}
		}
	}
	defer func() {
		if executeErr != nil {
			if marker, ok := currentObject.Value.(*executionMarker); hasCurrentObject && currentObject.Kind == object.InvalidKind && ok {
				cleanupImageSourceOperands(marker)
			} else {
				// Any failure inside a data-source procedure aborts its pending
				// image continuation. Discard procedure temporaries back to the
				// caller boundary, not just when the execution budget is spent.
				for index := executionStack.Len() - 1; index >= 0; index-- {
					pending := executionStack.values[index]
					if pending.Kind != object.InvalidKind {
						continue
					}
					marker, ok := pending.Value.(*executionMarker)
					if ok && marker != nil && marker.kind == markerImageSource {
						cleanupImageSourceOperands(marker)
						break
					}
				}
			}
		}
		if executeErr != nil && handlingError {
			var alreadyWrapped *errorHandlerFailure
			if !errors.As(executeErr, &alreadyWrapped) {
				handlerErr := executeErr
				// Malformed internal execution markers (notably a typed nil
				// marker) must never enter runtime-object attribution. The
				// ordinary attribution guard below also protects this path,
				// but error-handler wrapping runs before that guard.
				if hasCurrentObject && !skipCurrentObjectAttribution {
					handlerErr = withRuntimeObject(currentObject, handlerErr)
				}
				executeErr = &errorHandlerFailure{
					original: originalLanguageError,
					handler:  handlerErr,
				}
			}
			handlingError = false
		}
		if executeErr == nil || skipCurrentObjectAttribution || !hasCurrentObject {
			return
		}
		if currentObject.Kind == object.InvalidKind {
			return
		}
		executeErr = withRuntimeObject(currentObject, executeErr)
		if !options.RecoverLanguageOperands {
			return
		}
		if _, classified := PostScriptErrorName(executeErr); !classified {
			return
		}
		// Restore only the current object's operand boundary. Composite object
		// payloads remain shallow/shared, matching the object model contract.
		for index := range operandStack.values {
			operandStack.values[index] = object.Object{}
		}
		operandStack.values = append(operandStack.values[:0], operandValuesAtObjectStart...)
		if len(operandStack.values) >= operandStack.limit {
			// Preserve the classified cause while reporting that the required
			// diagnostic object itself could not fit on the bounded stack.
			executeErr = fmt.Errorf("%w (operand recovery could not push failing object: %w)", executeErr, ErrStackOverflow)
			return
		}
		operandStack.values = append(operandStack.values, currentObject)
	}()
	for executionStack.Len() > 0 {
		if options.Context != nil {
			if err := options.Context.Err(); err != nil { return err }
		}
		hasCurrentObject = false
		if context.OperandStack != operandStack || context.DictionaryStack != dictionaryStack || context.ExecutionStack != executionStack {
			return fmt.Errorf("vm: operator replaced an execution context stack")
		}
		current, err := executionStack.Pop()
		if err != nil {
			return err
		}
		currentObject = current
		hasCurrentObject = true
		operandValuesAtObjectStart = append(operandValuesAtObjectStart[:0], operandStack.values...)
		if current.Kind == object.InvalidKind {
			if marker, ok := current.Value.(*executionMarker); ok {
				if err := validateExecutionMarker(marker); err != nil {
					// A typed nil marker is malformed input, not a runtime object
					// that can be attributed or recovered at the object boundary.
					// Clear the current-object attribution before returning so the
					// deferred language-error wrapper never inspects its nil payload.
					if marker == nil {
						// Keep malformed internal control data out of the deferred
						// runtime-object attribution path entirely.
						skipCurrentObjectAttribution = true
					}
					return err
				}
				if err := context.Tick(); err != nil {
					// The marker is already popped from the execution stack at
					// this point. If charging it exhausts the budget, the source
					// procedure's returned string is still on the operand stack;
					// remove only that continuation-owned value before returning.
					if errors.Is(err, ErrExecutionLimit) {
						cleanupImageSourceOperands(marker)
					}
					return err
				}
				switch marker.kind {
				case markerRepeat:
					if marker.remaining > 1 {
						marker.remaining--
						if err := executionStack.pushProcedureScope(marker); err != nil {
							return err
						}
					}
				case markerLoop:
					if err := executionStack.pushProcedureScope(marker); err != nil {
						return err
					}
				case markerFor:
					if err := advanceForMarker(context, executionStack, marker); err != nil {
						return err
					}
				case markerForall:
					if err := advanceForallMarker(context, executionStack, marker); err != nil {
						return err
					}
				case markerStopped:
					if err := context.OperandStack.Push(object.Object{Kind: object.BooleanKind, Value: false}); err != nil {
						return err
					}
				case markerErrorHandler:
					handlingError = false
					originalLanguageError = nil
				case markerImageSource:
					if err := resumeImageSource(context, executionStack, marker); err != nil { return err }
				case markerDictionaryLiteral:
					if err := finishDictionaryLiteral(context, marker); err != nil { return err }
				case markerArrayLiteral:
					if err := finishArrayLiteral(context, marker); err != nil { return err }
				default:
					return fmt.Errorf("vm: unknown execution marker %d", marker.kind)
				}
				continue
			}
		}
		if current.Kind == object.OperatorKind {
			name, ok := current.Value.(string)
			if !ok {
				return fmt.Errorf("vm: operator object has malformed payload %T", current.Value)
			}
			if err := executeOperator(name); err != nil {
				return err
			}
			continue
		}
		if current.Kind == object.NameKind && current.Executable {
			name, ok := current.Value.(string)
			if !ok {
				return fmt.Errorf("vm: executable name has malformed payload %T", current.Value)
			}
			key := object.Object{Kind: object.LiteralNameKind, Value: name}
			resolved, found, err := context.DictionaryStack.Lookup(key)
			if err != nil {
				return err
			}
			// Dictionary definitions take precedence over built-ins, matching
			// PostScript's dictionary-based dynamic name lookup.
			if found {
				if resolved.Kind == object.OperatorKind {
					operatorName, ok := resolved.Value.(string)
					if !ok {
						return fmt.Errorf("vm: malformed operator object payload %T", resolved.Value)
					}
					if err := executeOperator(operatorName); err != nil {
						return err
					}
					continue
				}
				if err := context.Tick(); err != nil {
					return err
				}
				if err := scheduleObjectWithContext(context, executionStack, resolved); err != nil {
					return err
				}
				continue
			}
			if operatorRegistry.Has(name) {
				if err := executeOperator(name); err != nil {
					return err
				}
				continue
			}
			undefinedErr := fmt.Errorf("%w: %s", ErrUndefinedName, name)
			if handled, dispatchErr := dispatchLanguageError(undefinedErr); handled {
				continue
			} else if dispatchErr != undefinedErr {
				return dispatchErr
			}
			if handlingError {
				return &errorHandlerFailure{original: originalLanguageError, handler: withRuntimeObject(currentObject, undefinedErr)}
			}
			return undefinedErr
		}
		if err := context.Tick(); err != nil {
			return err
		}
		if current.Kind == object.ArrayKind && (current.Executable || current.ArrayLiteral) {
			if err := scheduleObjectWithContext(context, executionStack, current); err != nil {
				// Expansion is atomic: if access validation or capacity checks
				// reject the array, retain the object on the operand stack so
				// callers can inspect it or retry after handling the error.
				if restoreErr := context.OperandStack.Push(current); restoreErr != nil {
					return fmt.Errorf("%w (could not restore executable array: %v)", err, restoreErr)
				}
				return err
			}
			continue
		}
		if current.Kind == object.DictionaryKind {
			if dictionary, ok := current.Value.(*object.Dictionary); ok && dictionary != nil {
				if err := context.OperandStack.Push(current); err != nil {
					return err
				}
				operandValuesAtRecovery = append(operandValuesAtRecovery[:0:0], operandStack.values...)
				continue
			}
			if err := scheduleObjectWithContext(context, executionStack, current); err != nil {
				return err
			}
			continue
		}
		// Procedure syntax constructs an executable procedure object; it does
		// not invoke it. Invocation is explicit via exec or a resolved name.
		if err := context.OperandStack.Push(normalizeRuntimeObject(current)); err != nil {
			return err
		}
		// Literal objects are completed program work, not speculative effects
		// of an operator callback. Retain them if a later callback panics.
		operandValuesAtRecovery = append(operandValuesAtRecovery[:0:0], operandStack.values...)
	}
	hasCurrentObject = false
	if permanentDictionaryViolation {
		return fmt.Errorf("vm: operator modified permanent dictionary stack metadata")
	}
	return nil
}

// Clear discards all pending execution objects and releases their references.
func (s *ExecutionStack) Clear() {
	if s == nil {
		return
	}
	for n := range s.values {
		s.values[n] = object.Object{}
	}
	s.values = s.values[:0]
}
