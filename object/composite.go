package object

import "fmt"

// Access describes monotonically restrictive runtime permissions.
type Access uint8

const (
	ReadWrite Access = iota
	ReadOnly
	ExecuteOnly
	NoAccess
)

// accessState stores the access mode for one Array view. It is intentionally
// unsynchronized.
type accessState struct {
	access Access
}

// Array is a mutable, reference-backed sequence of PostScript objects.
// Ordinary slices share element storage but keep independent, monotonically
// restrictive access attributes. Slices of procedure-identity views retain the
// shared identity access state. Array values and their views are not safe for
// concurrent access without external synchronization.
type Array struct {
	values       []Object
	state        *accessState
	sharedAccess bool
}

// NewArray creates an array of the requested length, initialized with null objects.
func NewArray(length int) (*Array, error) {
	if length < 0 {
		return nil, fmt.Errorf("object: negative array length %d", length)
	}
	values := make([]Object, length)
	for i := range values {
		values[i] = Object{Kind: NullKind}
	}
	return &Array{values: values, state: &accessState{access: ReadWrite}}, nil
}

// ArrayFrom creates an array initialized from a copy of values.
func ArrayFrom(values []Object) *Array {
	return &Array{values: append([]Object(nil), values...), state: &accessState{access: ReadWrite}}
}

func (a *Array) Len() int {
	if a == nil {
		return 0
	}
	return len(a.values)
}

func (a *Array) Access() Access {
	if a == nil {
		return NoAccess
	}
	if a.state == nil {
		return ReadWrite
	}
	return a.state.access
}

// CanExecute reports whether execute access is permitted.
func (a *Array) CanExecute() bool {
	return a != nil && (a.Access() == ReadWrite || a.Access() == ReadOnly || a.Access() == ExecuteOnly)
}

// SetAccess can only restrict permissions; access cannot be re-enabled.
func (a *Array) SetAccess(access Access) error {
	if a == nil {
		return fmt.Errorf("object: nil array")
	}
	if access > NoAccess {
		return fmt.Errorf("object: invalid access mode %d", access)
	}
	if !accessCanRestrict(a.Access(), access) {
		return fmt.Errorf("object: array access cannot be increased from %d to %d", a.Access(), access)
	}
	if a.state == nil {
		a.state = &accessState{access: a.Access()}
	}
	a.state.access = access
	return nil
}

func (a *Array) Get(index int) (Object, error) {
	if a == nil {
		return Object{}, fmt.Errorf("object: nil array")
	}
	if a.Access() == ExecuteOnly || a.Access() == NoAccess {
		return Object{}, fmt.Errorf("object: array is not readable")
	}
	if index < 0 || index >= len(a.values) {
		return Object{}, fmt.Errorf("object: array index %d out of range [0,%d)", index, len(a.values))
	}
	return a.values[index], nil
}

func (a *Array) Put(index int, value Object) error {
	if a == nil {
		return fmt.Errorf("object: nil array")
	}
	if a.Access() != ReadWrite {
		return fmt.Errorf("object: array is not writable")
	}
	if index < 0 || index >= len(a.values) {
		return fmt.Errorf("object: array index %d out of range [0,%d)", index, len(a.values))
	}
	a.values[index] = value
	return nil
}

// PutRange replaces a complete array range after validating access and bounds.
// The input is copied, so callers may safely pass a snapshot derived from an
// overlapping view of the same backing array.
func (a *Array) PutRange(start int, values []Object) error {
	if a == nil {
		return fmt.Errorf("object: nil array")
	}
	if a.Access() != ReadWrite {
		return fmt.Errorf("object: array is not writable")
	}
	if start < 0 || start > len(a.values) || len(values) > len(a.values)-start {
		return fmt.Errorf("object: array range starting at %d with length %d out of range for length %d", start, len(values), len(a.values))
	}
	copy(a.values[start:start+len(values)], values)
	return nil
}

func (a *Array) Slice(start, end int) (*Array, error) {
	if a == nil {
		return nil, fmt.Errorf("object: nil array")
	}
	if a.Access() == ExecuteOnly || a.Access() == NoAccess {
		return nil, fmt.Errorf("object: array is not readable")
	}
	if start < 0 || end < start || end > len(a.values) {
		return nil, fmt.Errorf("object: invalid array slice [%d,%d) for length %d", start, end, len(a.values))
	}
	view := &Array{
		values: a.values[start:end:end],
		state:  &accessState{access: a.Access()},
	}
	if a.sharedAccess {
		view.state = a.state
		view.sharedAccess = true
	}
	return view, nil
}

func (a *Array) Values() ([]Object, error) {
	if a == nil {
		return nil, fmt.Errorf("object: nil array")
	}
	if a.Access() == ExecuteOnly || a.Access() == NoAccess {
		return nil, fmt.Errorf("object: array is not readable")
	}
	if len(a.values) == 0 {
		return make([]Object, 0), nil
	}
	values := make([]Object, len(a.values))
	copy(values, a.values)
	return values, nil
}

// ExecutableValues returns a detached snapshot when execute access is allowed.
// Unlike Values, it intentionally permits ExecuteOnly arrays.
func (a *Array) ExecutableValues() ([]Object, error) {
	if a == nil {
		return nil, fmt.Errorf("object: nil array")
	}
	if !a.CanExecute() {
		return nil, fmt.Errorf("object: array is not executable")
	}
	if len(a.values) == 0 {
		return make([]Object, 0), nil
	}
	values := make([]Object, len(a.values))
	copy(values, a.values)
	return values, nil
}

// String is a mutable byte string; Len reports bytes rather than Unicode runes. Slices share backing storage while retaining independent access attributes.
type String struct {
	bytes  []byte
	access Access
}

func NewString(data []byte) *String {
	return &String{bytes: append([]byte(nil), data...), access: ReadWrite}
}

func StringFromText(text string) *String {
	return NewString([]byte(text))
}

func (s *String) Len() int {
	if s == nil {
		return 0
	}
	return len(s.bytes)
}

func (s *String) Access() Access {
	if s == nil {
		return NoAccess
	}
	return s.access
}

// CanExecute reports whether execute access is permitted.
func (s *String) CanExecute() bool {
	return s != nil && (s.Access() == ReadWrite || s.Access() == ReadOnly || s.Access() == ExecuteOnly)
}

// SetAccess can only restrict permissions; access cannot be re-enabled.
func (s *String) SetAccess(access Access) error {
	if s == nil {
		return fmt.Errorf("object: nil string")
	}
	if access > NoAccess {
		return fmt.Errorf("object: invalid access mode %d", access)
	}
	if !accessCanRestrict(s.Access(), access) {
		return fmt.Errorf("object: string access cannot be increased from %d to %d", s.Access(), access)
	}
	s.access = access
	return nil
}

func (s *String) Get(index int) (byte, error) {
	if s == nil {
		return 0, fmt.Errorf("object: nil string")
	}
	if s.Access() == ExecuteOnly || s.Access() == NoAccess {
		return 0, fmt.Errorf("object: string is not readable")
	}
	if index < 0 || index >= len(s.bytes) {
		return 0, fmt.Errorf("object: string index %d out of range [0,%d)", index, len(s.bytes))
	}
	return s.bytes[index], nil
}

func (s *String) Put(index int, value byte) error {
	if s == nil {
		return fmt.Errorf("object: nil string")
	}
	if s.Access() != ReadWrite {
		return fmt.Errorf("object: string is not writable")
	}
	if index < 0 || index >= len(s.bytes) {
		return fmt.Errorf("object: string index %d out of range [0,%d)", index, len(s.bytes))
	}
	s.bytes[index] = value
	return nil
}

// PutRange replaces a complete byte range after validating access and bounds.
// The input is copied, preserving correctness for overlapping source views.
func (s *String) PutRange(start int, data []byte) error {
	if s == nil {
		return fmt.Errorf("object: nil string")
	}
	if s.Access() != ReadWrite {
		return fmt.Errorf("object: string is not writable")
	}
	if start < 0 || start > len(s.bytes) || len(data) > len(s.bytes)-start {
		return fmt.Errorf("object: string range starting at %d with length %d out of range for length %d", start, len(data), len(s.bytes))
	}
	copy(s.bytes[start:start+len(data)], data)
	return nil
}

// Slice returns a byte-string view over [start,end), sharing backing storage.
func (s *String) Slice(start, end int) (*String, error) {
	if s == nil {
		return nil, fmt.Errorf("object: nil string")
	}
	if s.Access() == ExecuteOnly || s.Access() == NoAccess {
		return nil, fmt.Errorf("object: string is not readable")
	}
	if start < 0 || end < start || end > len(s.bytes) {
		return nil, fmt.Errorf("object: invalid string slice [%d,%d) for length %d", start, end, len(s.bytes))
	}
	return &String{bytes: s.bytes[start:end:end], access: s.access}, nil
}

func (s *String) Bytes() ([]byte, error) {
	if s == nil {
		return nil, fmt.Errorf("object: nil string")
	}
	if s.Access() == ExecuteOnly || s.Access() == NoAccess {
		return nil, fmt.Errorf("object: string is not readable")
	}
	if len(s.bytes) == 0 {
		return make([]byte, 0), nil
	}
	data := make([]byte, len(s.bytes))
	copy(data, s.bytes)
	return data, nil
}

// ExecutableBytes returns a detached source snapshot when execute access is
// permitted, including for execute-only strings.
func (s *String) ExecutableBytes() ([]byte, error) {
	if s == nil {
		return nil, fmt.Errorf("object: nil string")
	}
	if !s.CanExecute() {
		return nil, fmt.Errorf("object: string is not executable")
	}
	if len(s.bytes) == 0 {
		return make([]byte, 0), nil
	}
	data := make([]byte, len(s.bytes))
	copy(data, s.bytes)
	return data, nil
}

func (s *String) Text() (string, error) {
	data, err := s.Bytes()
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func accessCanRestrict(current, next Access) bool {
	allowsRead := func(access Access) bool { return access == ReadWrite || access == ReadOnly }
	allowsWrite := func(access Access) bool { return access == ReadWrite }
	allowsExecute := func(access Access) bool { return access == ReadWrite || access == ReadOnly || access == ExecuteOnly }
	return (!allowsRead(next) || allowsRead(current)) &&
		(!allowsWrite(next) || allowsWrite(current)) &&
		(!allowsExecute(next) || allowsExecute(current))
}


// Access reports the current access mode of a procedure identity.
// A nil identity is handled by Object as an unrestricted legacy procedure.
func (i *Identity) Access() Access {
	if i == nil {
		return NoAccess
	}
	if i.state != nil {
		return i.state.access
	}
	return i.access
}

// SetAccess can only restrict permissions on a shared procedure identity.
func (i *Identity) SetAccess(access Access) error {
	if i == nil {
		return fmt.Errorf("object: nil procedure identity")
	}
	if access > NoAccess {
		return fmt.Errorf("object: invalid access mode %d", access)
	}
	if !accessCanRestrict(i.Access(), access) {
		return fmt.Errorf("object: procedure access cannot be increased from %d to %d", i.Access(), access)
	}
	if i.state == nil {
		i.state = &accessState{access: i.access}
	}
	i.state.access = access
	i.access = access
	return nil
}


// ArrayView creates a reference-backed array view over existing object slots.
// The view shares element storage with the supplied slice and starts with the
// requested access mode; later access restrictions remain local to the view.
func ArrayView(values []Object, access Access) (*Array, error) {
	if access > NoAccess {
		return nil, fmt.Errorf("object: invalid access mode %d", access)
	}
	return &Array{values: values, state: &accessState{access: access}}, nil
}

// ArrayViewForIdentity creates an array view over procedure storage and shares
// the procedure's access state, so later restrictions apply to every alias and
// to slices derived from this identity-backed view.
func ArrayViewForIdentity(values []Object, identity *Identity) (*Array, error) {
	if identity == nil {
		return &Array{values: values, state: &accessState{access: ReadWrite}}, nil
	}
	if identity.state == nil {
		identity.state = &accessState{access: identity.access}
	}
	return &Array{values: values, state: identity.state, sharedAccess: true}, nil
}
