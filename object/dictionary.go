package object

import (
	"fmt"
	"math"

	"github.com/jilieryuyi/go-PostScript/lexer"
)

// Entry is one key/value pair stored in a Dictionary.
type Entry struct {
	Key   Object
	Value Object
}

// Dictionary is an insertion-ordered PostScript dictionary container.
// Capacity is a fixed maximum entry count; replacing an existing key does
// not consume additional capacity. Composite keys are rejected until the
// object model has explicit reference-identity semantics.
type Dictionary struct {
	capacity int
	entries  []Entry
	access   Access
	index    map[dictionaryKeyIndex]int
}

// NewDictionary creates an empty dictionary with the requested maximum size.
func NewDictionary(capacity int) (*Dictionary, error) {
	if capacity < 0 {
		return nil, fmt.Errorf("object: negative dictionary capacity %d", capacity)
	}
	return &Dictionary{capacity: capacity, entries: make([]Entry, 0), access: ReadWrite}, nil
}

// Len returns the number of key/value pairs.
func (d *Dictionary) Len() int {
	if d == nil {
		return 0
	}
	return len(d.entries)
}

// Access returns the dictionary's current access mode.
func (d *Dictionary) Access() Access {
	if d == nil {
		return NoAccess
	}
	return d.access
}

// SetAccess can only restrict dictionary permissions.
func (d *Dictionary) SetAccess(access Access) error {
	if d == nil {
		return fmt.Errorf("object: nil dictionary")
	}
	if access > NoAccess {
		return fmt.Errorf("object: invalid access mode %d", access)
	}
	if !accessCanRestrict(d.access, access) {
		return fmt.Errorf("object: dictionary access cannot be increased from %d to %d", d.access, access)
	}
	d.access = access
	return nil
}

// Capacity returns the dictionary's maximum number of entries.
func (d *Dictionary) Capacity() int {
	if d == nil {
		return 0
	}
	return d.capacity
}

// Entries returns a detached snapshot of the insertion-ordered entry slice
// when the dictionary is readable. It returns nil for nil, execute-only, or
// no-access dictionaries. Object values are copied shallowly: composite
// payloads retain their backing storage so shared object relationships remain
// observable through the returned snapshot.
func (d *Dictionary) Entries() []Entry {
	if d == nil || d.access == ExecuteOnly || d.access == NoAccess {
		return nil
	}
	entries := make([]Entry, len(d.entries))
	copy(entries, d.entries)
	return entries
}

// Get retrieves a value by scalar key.
func (d *Dictionary) Get(key Object) (Object, bool, error) {
	if d == nil {
		return Object{}, false, fmt.Errorf("object: nil dictionary")
	}
	if d.access == ExecuteOnly || d.access == NoAccess {
		return Object{}, false, fmt.Errorf("object: dictionary is not readable")
	}
	if err := validateDictionaryKey(key); err != nil {
		return Object{}, false, err
	}
	index := d.lookupIndex()
	if position, found := index[dictionaryKeyFor(key)]; found {
		return d.entries[position].Value, true, nil
	}
	return Object{}, false, nil
}

// Put inserts or replaces a key/value pair while preserving insertion order.
func (d *Dictionary) Put(key, value Object) error {
	if d == nil {
		return fmt.Errorf("object: nil dictionary")
	}
	if d.access != ReadWrite {
		return fmt.Errorf("object: dictionary is not writable")
	}
	if err := validateDictionaryKey(key); err != nil {
		return err
	}
	key = canonicalDictionaryKey(key)
	index := d.lookupIndex()
	indexKey := dictionaryKeyFor(key)
	if position, found := index[indexKey]; found {
		d.entries[position].Value = value
		return nil
	}
	if len(d.entries) >= d.capacity {
		return fmt.Errorf("object: dictionary capacity %d exceeded", d.capacity)
	}
	d.entries = append(d.entries, Entry{Key: key, Value: value})
	index[indexKey] = len(d.entries) - 1
	return nil
}

// CopyFrom copies source entries into d, replacing matching keys and retaining
// destination-only entries. All access and capacity checks happen before mutation.
func (d *Dictionary) CopyFrom(source *Dictionary) error {
	if d == nil {
		return fmt.Errorf("object: nil destination dictionary")
	}
	if source == nil {
		return fmt.Errorf("object: nil source dictionary")
	}
	if d.access != ReadWrite {
		return fmt.Errorf("object: destination dictionary is not writable")
	}
	if source.access == ExecuteOnly || source.access == NoAccess {
		return fmt.Errorf("object: source dictionary is not readable")
	}
	if d == source {
		return nil
	}

	// Normalize both snapshots before calculating capacity. This keeps CopyFrom
	// deterministic for legacy/internal snapshots containing equivalent aliases,
	// and rejects malformed entries without partially repairing either dictionary.
	normalizedDestination, err := normalizeDictionaryEntries(d.Entries())
	if err != nil {
		return fmt.Errorf("object: invalid destination dictionary entry: %w", err)
	}
	normalizedSource, err := normalizeDictionaryEntries(source.Entries())
	if err != nil {
		return fmt.Errorf("object: invalid source dictionary entry: %w", err)
	}

	// Build the complete result off to the side. A failed capacity check or
	// invalid key must leave the destination untouched.
	candidate := normalizedDestination
	for _, entry := range normalizedSource {
		replaced := false
		for i := range candidate {
			if equalDictionaryKey(candidate[i].Key, entry.Key) {
				candidate[i].Value = entry.Value
				replaced = true
				break
			}
		}
		if !replaced {
			candidate = append(candidate, entry)
		}
	}
	if len(candidate) > d.capacity {
		return fmt.Errorf("object: dictionary copy requires %d entries but capacity is %d", len(candidate), d.capacity)
	}
	d.entries = candidate
	d.index = nil
	return nil
}

// normalizeDictionaryEntries validates keys, canonicalizes aliases, and
// deduplicates equivalent entries. The first occurrence determines insertion
// position and canonical key; the last occurrence supplies the stored value.
func normalizeDictionaryEntries(entries []Entry) ([]Entry, error) {
	normalized := make([]Entry, 0, len(entries))
	for _, entry := range entries {
		if err := validateDictionaryKey(entry.Key); err != nil {
			return nil, err
		}
		entry.Key = canonicalDictionaryKey(entry.Key)
		found := false
		for i := range normalized {
			if equalDictionaryKey(normalized[i].Key, entry.Key) {
				normalized[i].Value = entry.Value
				found = true
				break
			}
		}
		if !found {
			normalized = append(normalized, entry)
		}
	}
	return normalized, nil
}

// Delete removes a key and returns its previous value, if present.
func (d *Dictionary) Delete(key Object) (Object, bool, error) {
	if d == nil {
		return Object{}, false, fmt.Errorf("object: nil dictionary")
	}
	if d.access != ReadWrite {
		return Object{}, false, fmt.Errorf("object: dictionary is not writable")
	}
	if err := validateDictionaryKey(key); err != nil {
		return Object{}, false, err
	}
	index := d.lookupIndex()
	if position, found := index[dictionaryKeyFor(key)]; found {
		value := d.entries[position].Value
		copy(d.entries[position:], d.entries[position+1:])
		d.entries[len(d.entries)-1] = Entry{}
		d.entries = d.entries[:len(d.entries)-1]
		d.index = nil
		return value, true, nil
	}
	return Object{}, false, nil
}

func validateDictionaryKey(key Object) error {
	switch key.Kind {
	case NullKind:
		return fmt.Errorf("object: null is not a valid dictionary key")
	case IntegerKind:
		if _, ok := key.Value.(int64); !ok {
			return fmt.Errorf("object: integer dictionary key has payload %T", key.Value)
		}
	case RealKind:
		value, ok := key.Value.(float64)
		if !ok {
			return fmt.Errorf("object: real dictionary key has payload %T", key.Value)
		}
		if math.IsNaN(value) {
			return fmt.Errorf("object: NaN is not a valid dictionary key")
		}
	case BooleanKind:
		if _, ok := key.Value.(bool); !ok {
			return fmt.Errorf("object: boolean dictionary key has payload %T", key.Value)
		}
	case StringKind, NameKind, LiteralNameKind, ImmediateNameKind:
		if _, ok := key.Value.(string); !ok {
			return fmt.Errorf("object: %s dictionary key has payload %T", key.Kind, key.Value)
		}
	case EncodedNameKind:
		encoded, ok := key.Value.(lexer.EncodedSystemName)
		if !ok {
			return fmt.Errorf("object: encoded-name dictionary key has payload %T", key.Value)
		}
		if _, ok := (lexer.PLRMSystemNameTable{}).ResolveSystemName(encoded.Index); !ok {
			return fmt.Errorf("object: encoded-name dictionary key index %d is not defined by the PostScript system-name table", encoded.Index)
		}
	default:
		return fmt.Errorf("object: dictionary key kind %s is not supported as a scalar key", key.Kind)
	}
	return nil
}

// dictionaryName returns the character sequence represented by a string or
// name object. PostScript dictionary lookup converts strings to names, and
// name literal/executable attributes do not participate in identity.
func dictionaryName(key Object) (string, bool) {
	switch key.Kind {
	case StringKind, NameKind, LiteralNameKind, ImmediateNameKind:
		value, ok := key.Value.(string)
		return value, ok
	case EncodedNameKind:
		encoded, ok := key.Value.(lexer.EncodedSystemName)
		if !ok {
			return "", false
		}
		return (lexer.PLRMSystemNameTable{}).ResolveSystemName(encoded.Index)
	default:
		return "", false
	}
}

// canonicalDictionaryKey stores string/name aliases as literal names, matching
// the conversion performed when a PostScript string is used as a dictionary key.
func canonicalDictionaryKey(key Object) Object {
	if name, ok := dictionaryName(key); ok {
		return Object{Kind: LiteralNameKind, Value: name}
	}
	return key
}

// dictionaryKeyIndex is the comparable, normalized form used by the lookup
// index. Integral real keys share the integer representation, and all name
// aliases (including encoded system names) share their canonical text.
type dictionaryKeyIndex struct {
	kind    Kind
	integer int64
	real    float64
	boolean bool
	text    string
}

func dictionaryKeyFor(key Object) dictionaryKeyIndex {
	if name, ok := dictionaryName(key); ok {
		return dictionaryKeyIndex{kind: LiteralNameKind, text: name}
	}
	switch key.Kind {
	case IntegerKind:
		return dictionaryKeyIndex{kind: IntegerKind, integer: key.Value.(int64)}
	case RealKind:
		value := key.Value.(float64)
		if value >= -0x1p63 && value < 0x1p63 && math.Trunc(value) == value {
			return dictionaryKeyIndex{kind: IntegerKind, integer: int64(value)}
		}
		return dictionaryKeyIndex{kind: RealKind, real: value}
	case BooleanKind:
		return dictionaryKeyIndex{kind: BooleanKind, boolean: key.Value.(bool)}
	default:
		return dictionaryKeyIndex{kind: key.Kind}
	}
}

// lookupIndex lazily builds a hash index while preserving entries as the
// authoritative insertion-ordered representation.
func (d *Dictionary) lookupIndex() map[dictionaryKeyIndex]int {
	if d.index == nil {
		d.index = make(map[dictionaryKeyIndex]int, len(d.entries))
		for position, entry := range d.entries {
			d.index[dictionaryKeyFor(entry.Key)] = position
		}
	}
	return d.index
}

// equalIntegerAndReal compares an integer and a real without rounding the
// integer through float64. The range check also avoids converting +2^63 to
// int64, which is outside the representable int64 interval.
func equalIntegerAndReal(integer int64, real float64) bool {
	if math.IsNaN(real) || math.IsInf(real, 0) || real < -0x1p63 || real >= 0x1p63 {
		return false
	}
	if math.Trunc(real) != real {
		return false
	}
	return int64(real) == integer
}

func equalDictionaryKey(left, right Object) bool {
	leftName, leftIsName := dictionaryName(left)
	rightName, rightIsName := dictionaryName(right)
	if leftIsName || rightIsName {
		return leftIsName && rightIsName && leftName == rightName
	}
	if left.Kind == IntegerKind && right.Kind == RealKind {
		integer, integerOK := left.Value.(int64)
		real, realOK := right.Value.(float64)
		return integerOK && realOK && equalIntegerAndReal(integer, real)
	}
	if left.Kind == RealKind && right.Kind == IntegerKind {
		real, realOK := left.Value.(float64)
		integer, integerOK := right.Value.(int64)
		return realOK && integerOK && equalIntegerAndReal(integer, real)
	}
	if left.Kind != right.Kind {
		return false
	}
	switch left.Kind {
	case NullKind:
		return false
	case IntegerKind:
		l, lok := left.Value.(int64)
		r, rok := right.Value.(int64)
		return lok && rok && l == r
	case RealKind:
		l, lok := left.Value.(float64)
		r, rok := right.Value.(float64)
		return lok && rok && l == r
	case BooleanKind:
		l, lok := left.Value.(bool)
		r, rok := right.Value.(bool)
		return lok && rok && l == r
	case StringKind, NameKind, LiteralNameKind, ImmediateNameKind:
		l, lok := left.Value.(string)
		r, rok := right.Value.(string)
		return lok && rok && l == r
	case EncodedNameKind:
		// Valid encoded names are resolved by dictionaryName above. An
		// unresolved or malformed payload has no comparable dictionary identity.
		return false
	default:
		return false
	}
}
