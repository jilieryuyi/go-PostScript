package vm

import (
	"errors"
	"fmt"
	"sync"

	"github.com/jilieryuyi/go-PostScript/graphics"
	"github.com/jilieryuyi/go-PostScript/object"
)

var (
	ErrStackUnderflow     = errors.New("vm: stack underflow")
	ErrStackOverflow      = errors.New("vm: stack overflow")
	ErrExecutionLimit     = errors.New("vm: execution budget exhausted")
	ErrEmptyDictStack     = errors.New("vm: dictionary stack is empty")
	ErrDictStackUnderflow = errors.New("vm: dictionary stack underflow")

	// PostScript language-level error sentinels. Operators should wrap these
	// with contextual details so callers can classify them with errors.Is.
	ErrTypeCheck           = errors.New("vm: typecheck")
	ErrRangeCheck          = errors.New("vm: rangecheck")
	ErrInvalidAccess       = errors.New("vm: invalidaccess")
	ErrInvalidExit         = errors.New("vm: invalidexit")
	ErrDictFull            = errors.New("vm: dictfull")
	ErrUndefinedResult     = errors.New("vm: undefinedresult")
	ErrUnmatchedMark       = errors.New("vm: unmatchedmark")
	ErrConfigurationError  = errors.New("vm: configurationerror")
	ErrDictStackOverflow   = errors.New("vm: dictstackoverflow")
	ErrExecStackOverflow   = errors.New("vm: execstackoverflow")
	ErrHandleError         = errors.New("vm: handleerror")
	ErrInterrupt           = errors.New("vm: interrupt")
	ErrInvalidFileAccess   = errors.New("vm: invalidfileaccess")
	ErrInvalidFont         = errors.New("vm: invalidfont")
	ErrInvalidRestore      = errors.New("vm: invalidrestore")
	ErrIOError             = errors.New("vm: ioerror")
	ErrLimitCheck          = errors.New("vm: limitcheck")
	ErrNoCurrentPoint      = errors.New("vm: nocurrentpoint")
	ErrSyntaxError         = errors.New("vm: syntaxerror")
	ErrTimeout             = errors.New("vm: timeout")
	ErrUndefinedFilename   = errors.New("vm: undefinedfilename")
	ErrUndefinedResource   = errors.New("vm: undefinedresource")
	ErrUnregistered        = errors.New("vm: unregistered")
	ErrVMError             = errors.New("vm: VMerror")
)

// OperandStack stores operands in bottom-to-top order.
type OperandStack struct {
	values []object.Object
	limit  int
}

// NewOperandStack creates a bounded operand stack.
func NewOperandStack(limit int) (*OperandStack, error) {
	if limit < 0 {
		return nil, fmt.Errorf("vm: negative operand stack limit %d", limit)
	}
	return &OperandStack{values: make([]object.Object, 0, limit), limit: limit}, nil
}

func (s *OperandStack) Len() int {
	if s == nil {
		return 0
	}
	return len(s.values)
}

func (s *OperandStack) Limit() int {
	if s == nil {
		return 0
	}
	return s.limit
}

func (s *OperandStack) Push(value object.Object) error {
	if s == nil {
		return fmt.Errorf("vm: nil operand stack")
	}
	if len(s.values) >= s.limit {
		return ErrStackOverflow
	}
	s.values = append(s.values, value)
	return nil
}

func (s *OperandStack) Pop() (object.Object, error) {
	if s == nil {
		return object.Object{}, fmt.Errorf("vm: nil operand stack")
	}
	if len(s.values) == 0 {
		return object.Object{}, ErrStackUnderflow
	}
	last := len(s.values) - 1
	value := s.values[last]
	s.values[last] = object.Object{}
	s.values = s.values[:last]
	return value, nil
}

// Peek returns the item depth positions below the top (depth 0 is the top).
func (s *OperandStack) Peek(depth int) (object.Object, error) {
	if s == nil {
		return object.Object{}, fmt.Errorf("vm: nil operand stack")
	}
	if depth < 0 || depth >= len(s.values) {
		return object.Object{}, ErrStackUnderflow
	}
	return s.values[len(s.values)-1-depth], nil
}

// At returns an item by bottom-based index.
func (s *OperandStack) At(index int) (object.Object, error) {
	if s == nil {
		return object.Object{}, fmt.Errorf("vm: nil operand stack")
	}
	if index < 0 || index >= len(s.values) {
		return object.Object{}, ErrStackUnderflow
	}
	return s.values[index], nil
}

func (s *OperandStack) Clear() {
	if s == nil {
		return
	}
	for i := range s.values {
		s.values[i] = object.Object{}
	}
	s.values = s.values[:0]
}

// DictionaryStack searches dictionaries from top to bottom.
type DictionaryStack struct {
	values []*object.Dictionary
	limit  int
}

func NewDictionaryStack(limit int) (*DictionaryStack, error) {
	if limit < 0 {
		return nil, fmt.Errorf("vm: negative dictionary stack limit %d", limit)
	}
	return &DictionaryStack{values: make([]*object.Dictionary, 0, limit), limit: limit}, nil
}

func (s *DictionaryStack) Len() int {
	if s == nil {
		return 0
	}
	return len(s.values)
}

func (s *DictionaryStack) Push(dictionary *object.Dictionary) error {
	if s == nil {
		return fmt.Errorf("vm: nil dictionary stack")
	}
	if dictionary == nil {
		return fmt.Errorf("vm: cannot push nil dictionary")
	}
	if len(s.values) >= s.limit {
		return ErrStackOverflow
	}
	s.values = append(s.values, dictionary)
	return nil
}

func (s *DictionaryStack) Pop() (*object.Dictionary, error) {
	if s == nil {
		return nil, fmt.Errorf("vm: nil dictionary stack")
	}
	if len(s.values) == 0 {
		return nil, ErrEmptyDictStack
	}
	last := len(s.values) - 1
	dictionary := s.values[last]
	if dictionary == nil {
		return nil, fmt.Errorf("vm: dictionary stack contains nil dictionary at index %d", last)
	}
	s.values[last] = nil
	s.values = s.values[:last]
	return dictionary, nil
}

func (s *DictionaryStack) Current() (*object.Dictionary, error) {
	if s == nil || len(s.values) == 0 {
		return nil, ErrEmptyDictStack
	}
	current := s.values[len(s.values)-1]
	if current == nil {
		return nil, fmt.Errorf("vm: dictionary stack contains nil dictionary at index %d", len(s.values)-1)
	}
	return current, nil
}

// validateEntries rejects malformed internal stack entries before lookup or
// inspection operations dereference dictionary pointers.
func (s *DictionaryStack) validateEntries() error {
	if s == nil {
		return fmt.Errorf("vm: nil dictionary stack")
	}
	for index, dictionary := range s.values {
		if dictionary == nil {
			return fmt.Errorf("vm: dictionary stack contains nil dictionary at index %d", index)
		}
	}
	return nil
}

func (s *DictionaryStack) Lookup(name object.Object) (object.Object, bool, error) {
	if err := s.validateEntries(); err != nil {
		return object.Object{}, false, err
	}
	for i := len(s.values) - 1; i >= 0; i-- {
		value, found, err := s.values[i].Get(name)
		if err != nil {
			return object.Object{}, false, err
		}
		if found {
			return value, true, nil
		}
	}
	return object.Object{}, false, nil
}

// Find returns the nearest dictionary containing name, searching from top to bottom.
func (s *DictionaryStack) Find(name object.Object) (*object.Dictionary, bool, error) {
	if err := s.validateEntries(); err != nil {
		return nil, false, err
	}
	for i := len(s.values) - 1; i >= 0; i-- {
		_, found, err := s.values[i].Get(name)
		if err != nil {
			return nil, false, err
		}
		if found {
			return s.values[i], true, nil
		}
	}
	return nil, false, nil
}

// executionGuard is shared by shallow copies of an ExecutionContext.
// It serializes admission to the mutable runtime state without making the
// operand or dictionary stacks independently responsible for execution.
type executionGuard struct {
	mu     sync.Mutex
	active bool
}

// executionContextIdentity is shared by shallow copies and pins the logical
// identity of an ExecutionContext across callback boundaries.
type executionContextIdentity struct {
	marker byte
}

func (g *executionGuard) isActive() bool {
	if g == nil {
		return false
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.active
}

// ExecutionContext owns the mutable state of one interpreter execution.
type saveStateManager struct {
	mu     sync.Mutex
	tokens []*saveToken
}

type saveToken struct {
	manager *saveStateManager
}

type ExecutionContext struct {
	// CurrentFile is the active input file exposed by the current execution stream.
	// It is nil for ordinary in-memory programs without an input-file context.
	CurrentFile            *object.File
	filterKinds            map[*object.File]string
	OperandStack           *OperandStack
	DictionaryStack        *DictionaryStack
	ExecutionStack         *ExecutionStack
	GraphicsState          *graphics.State
	SystemDictionary       *object.Dictionary
	UserDictionary         *object.Dictionary
	userDictionaryIdentity *object.Dictionary
	budget                 uint64
	steps                  uint64
	randomState            uint32
	executionGuard         *executionGuard
	identity               *executionContextIdentity
	pagesDelivered         uint64
	pageDeliveryHandler    func(*graphics.State) error
	saveState              *saveStateManager
}

func NewExecutionContext(operandLimit, dictionaryLimit int, budget uint64) (*ExecutionContext, error) {
	operands, err := NewOperandStack(operandLimit)
	if err != nil {
		return nil, err
	}
	dictionaries, err := NewDictionaryStack(dictionaryLimit)
	if err != nil {
		return nil, err
	}
	return &ExecutionContext{OperandStack: operands, DictionaryStack: dictionaries, budget: budget, randomState: 1, executionGuard: &executionGuard{}, identity: &executionContextIdentity{}, saveState: &saveStateManager{}}, nil
}

// AttachGraphicsState makes a raster-backed graphics state available to graphics operators.
func (c *ExecutionContext) AttachGraphicsState(state *graphics.State) error {
	if c == nil {
		return fmt.Errorf("vm: nil execution context")
	}
	if state == nil {
		return fmt.Errorf("vm: nil graphics state")
	}
	c.GraphicsState = state
	return nil
}

// SetPageDeliveryHandler installs an optional callback invoked synchronously
// when showpage delivers the current graphics state. Passing nil disables it.
func (c *ExecutionContext) SetPageDeliveryHandler(handler func(*graphics.State) error) error {
	if c == nil {
		return fmt.Errorf("vm: nil execution context")
	}
	c.pageDeliveryHandler = handler
	return nil
}

// PagesDelivered reports how many page-delivery markers this execution has processed.
func (c *ExecutionContext) PagesDelivered() uint64 {
	if c == nil {
		return 0
	}
	return c.pagesDelivered
}

// DeliverPage records a PostScript page-delivery operation such as showpage.
// It deliberately does not clear or replace GraphicsState: a renderer that
// needs page snapshots must capture them at the delivery boundary.
func (c *ExecutionContext) DeliverPage() error {
	if c == nil {
		return fmt.Errorf("vm: nil execution context")
	}
	if c.pagesDelivered == ^uint64(0) {
		return fmt.Errorf("vm: delivered page counter overflow")
	}
	if c.pageDeliveryHandler != nil {
		if err := c.pageDeliveryHandler(c.GraphicsState); err != nil {
			return fmt.Errorf("vm: deliver page: %w", err)
		}
	}
	c.pagesDelivered++
	return nil
}

func (c *ExecutionContext) Steps() uint64 {
	if c == nil {
		return 0
	}
	return c.steps
}

func (c *ExecutionContext) RemainingBudget() uint64 {
	if c == nil || c.steps >= c.budget {
		return 0
	}
	return c.budget - c.steps
}

// Tick accounts for one unit of interpreter work.
func (c *ExecutionContext) Tick() error {
	if c == nil {
		return fmt.Errorf("vm: nil execution context")
	}
	if c.steps >= c.budget {
		return ErrExecutionLimit
	}
	c.steps++
	return nil
}

// permanentDictionaryDepth validates the interpreter's permanent dictionary
// metadata and returns the number of protected base entries. An uninitialized
// context has no permanent entries; a partially initialized or corrupted base
// is rejected before callers mutate the dictionary stack.
func (c *ExecutionContext) permanentDictionaryDepth() (int, error) {
	if c == nil || c.DictionaryStack == nil {
		return 0, fmt.Errorf("vm: unavailable dictionary stack")
	}
	if c.SystemDictionary == nil && c.UserDictionary == nil && c.userDictionaryIdentity == nil {
		return 0, nil
	}
	if c.SystemDictionary == nil || c.UserDictionary == nil || c.userDictionaryIdentity == nil {
		return 0, fmt.Errorf("vm: incomplete permanent dictionary metadata")
	}
	if c.UserDictionary != c.userDictionaryIdentity {
		return 0, fmt.Errorf("vm: permanent user dictionary metadata does not match initialized userdict")
	}
	if c.DictionaryStack.Len() < 1 {
		return 0, fmt.Errorf("vm: permanent system dictionary stack is incomplete")
	}
	if c.DictionaryStack.values[0] != c.SystemDictionary {
		return 0, fmt.Errorf("vm: permanent systemdict entry does not match execution context")
	}
	// systemdict is the protected base of the dictionary stack. userdict is
	// retained as context metadata but, like any other non-system dictionary,
	// may be removed with end and later reintroduced through the userdict operator.
	return 1, nil
}

// InitializeDictionaries creates the standard systemdict/userdict pair and
// places them on the dictionary stack in lookup order. Repeated initialization
// and non-empty caller-provided stacks are rejected to preserve existing scopes.
// standardEncodingObject materializes Adobe StandardEncoding as the
// 256-entry literal-name array exposed by PostScript systemdict. Each font's
// Encoding array is copied from this value by fontDictionary, so document
// mutations cannot corrupt the shared system resource.
func standardEncodingObject() object.Object {
	entries := make([]object.Object, 256)
	for code := 0; code < len(entries); code++ {
		glyphName, ok := graphics.StandardEncodingGlyphName(byte(code))
		if !ok {
			entries[code] = object.Object{Kind: object.NullKind}
			continue
		}
		entries[code] = object.Object{Kind: object.LiteralNameKind, Value: glyphName}
	}
	return object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(entries)}
}

func (c *ExecutionContext) InitializeDictionaries(operators *OperatorRegistry) error {
	if c == nil || c.OperandStack == nil || c.DictionaryStack == nil {
		return fmt.Errorf("vm: incomplete execution context")
	}
	if operators == nil {
		return fmt.Errorf("vm: nil operator registry")
	}
	if c.SystemDictionary != nil || c.UserDictionary != nil {
		return fmt.Errorf("vm: dictionaries already initialized")
	}
	if c.DictionaryStack.Len() != 0 {
		return fmt.Errorf("vm: cannot initialize dictionaries on a non-empty dictionary stack")
	}
	if c.DictionaryStack.limit < 2 {
		return fmt.Errorf("vm: dictionary stack limit %d cannot hold systemdict and userdict", c.DictionaryStack.limit)
	}
	names := operators.Names()
	// errordict is a standard systemdict entry. Its procedures are ordinary
	// executable stop procedures; opt-in dispatch runs them on the execution stack.
	const errorNames = 10
	errordict, err := object.NewDictionary(errorNames)
	if err != nil {
		return err
	}
	for _, name := range []string{"undefined", "stackunderflow", "stackoverflow", "typecheck", "rangecheck", "invalidaccess", "invalidexit", "dictfull", "undefinedresult", "unmatchedmark"} {
		key := object.Object{Kind: object.LiteralNameKind, Value: name}
		handler := object.Object{Kind: object.ProcedureKind, Identity: &object.Identity{}, Children: []object.Object{{Kind: object.NameKind, Value: "stop", Executable: true}}}
		if err := errordict.Put(key, handler); err != nil {
			return fmt.Errorf("vm: initialize errordict handler %q: %w", name, err)
		}
	}
	// PostScript's boolean and null literals are predefined values in systemdict,
	// not executable operators. Keep them in the same lookup namespace so they
	// can be shadowed and inspected like other built-in names.
	constants := []struct {
		name  string
		value object.Object
	}{
		{name: "true", value: object.Object{Kind: object.BooleanKind, Value: true}},
		{name: "false", value: object.Object{Kind: object.BooleanKind, Value: false}},
		{name: "null", value: object.Object{Kind: object.NullKind}},
		{name: "StandardEncoding", value: standardEncodingObject()},
	}
	// Leave room for document prologs that intentionally install persistent
	// definitions in systemdict (for example, save tokens used after
	// cleardictstack). The logical capacity is inexpensive until entries are added.
	system, err := object.NewDictionary(len(names) + len(constants) + 1 + 1024)
	if err != nil {
		return err
	}
	user, err := object.NewDictionary(1024)
	if err != nil {
		return err
	}
	for _, name := range names {
		key := object.Object{Kind: object.LiteralNameKind, Value: name}
		value := object.Object{Kind: object.OperatorKind, Value: name}
		if err := system.Put(key, value); err != nil {
			return err
		}
	}
	for _, constant := range constants {
		key := object.Object{Kind: object.LiteralNameKind, Value: constant.name}
		if err := system.Put(key, constant.value); err != nil {
			return err
		}
	}
	if err := system.Put(object.Object{Kind: object.LiteralNameKind, Value: "errordict"}, object.Object{Kind: object.DictionaryKind, Value: errordict}); err != nil {
		return fmt.Errorf("vm: install errordict in systemdict: %w", err)
	}
	if err := c.DictionaryStack.Push(system); err != nil {
		return err
	}
	if err := c.DictionaryStack.Push(user); err != nil {
		_, _ = c.DictionaryStack.Pop()
		return err
	}
	c.SystemDictionary, c.UserDictionary = system, user
	c.userDictionaryIdentity = user
	return nil
}
