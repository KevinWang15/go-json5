package json5

import (
	"fmt"
	"math"
	"reflect"
	"sort"
	"strconv"
	"strings"
)

// encoder represents a JSON5 encoder.
type encoder struct {
	buf         strings.Builder
	indent      string
	prefix      string
	level       int
	visited     map[uintptr]bool
	escapeHTML  bool
	quoteStyle  rune // '"' or '\'' - preference for string quotes
}

// marshal encodes the given value as JSON5.
func (e *encoder) marshal(v interface{}) error {
	e.visited = make(map[uintptr]bool)
	e.quoteStyle = '"' // Default to double quotes
	return e.encodeValue(reflect.ValueOf(v))
}

// String returns the encoded JSON5 string.
func (e *encoder) String() string {
	return e.buf.String()
}

// encodeValue encodes a reflect.Value as JSON5.
func (e *encoder) encodeValue(rv reflect.Value) error {
	if !rv.IsValid() {
		e.buf.WriteString("null")
		return nil
	}

	// Handle pointers and interfaces
	for rv.Kind() == reflect.Ptr || rv.Kind() == reflect.Interface {
		if rv.IsNil() {
			e.buf.WriteString("null")
			return nil
		}
		rv = rv.Elem()
	}

	switch rv.Kind() {
	case reflect.Bool:
		return e.encodeBool(rv.Bool())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return e.encodeInt(rv.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return e.encodeUint(rv.Uint())
	case reflect.Float32, reflect.Float64:
		return e.encodeFloat(rv.Float())
	case reflect.String:
		return e.encodeString(rv.String())
	case reflect.Array, reflect.Slice:
		return e.encodeArray(rv)
	case reflect.Map:
		return e.encodeMap(rv)
	case reflect.Struct:
		return e.encodeStruct(rv)
	default:
		return &UnsupportedTypeError{Type: rv.Type().String()}
	}
}

// encodeBool encodes a boolean value.
func (e *encoder) encodeBool(value bool) error {
	if value {
		e.buf.WriteString("true")
	} else {
		e.buf.WriteString("false")
	}
	return nil
}

// encodeInt encodes an integer value.
func (e *encoder) encodeInt(value int64) error {
	e.buf.WriteString(strconv.FormatInt(value, 10))
	return nil
}

// encodeUint encodes an unsigned integer value.
func (e *encoder) encodeUint(value uint64) error {
	e.buf.WriteString(strconv.FormatUint(value, 10))
	return nil
}

// encodeFloat encodes a floating-point value.
func (e *encoder) encodeFloat(value float64) error {
	if math.IsInf(value, 1) {
		e.buf.WriteString("Infinity")
		return nil
	}
	if math.IsInf(value, -1) {
		e.buf.WriteString("-Infinity")
		return nil
	}
	if math.IsNaN(value) {
		e.buf.WriteString("NaN")
		return nil
	}

	// Use the standard library for regular numbers
	e.buf.WriteString(strconv.FormatFloat(value, 'g', -1, 64))
	return nil
}

// encodeString encodes a string value.
func (e *encoder) encodeString(value string) error {
	return e.encodeStringWithQuote(value, false)
}

// encodeStringWithQuote encodes a string value, optionally choosing the best quote style.
func (e *encoder) encodeStringWithQuote(value string, chooseQuote bool) error {
	quote := e.quoteStyle
	
	if chooseQuote {
		// Choose the quote style that requires fewer escapes
		singleQuotes := strings.Count(value, "'")
		doubleQuotes := strings.Count(value, "\"")
		
		if singleQuotes < doubleQuotes {
			quote = '\''
		} else {
			quote = '"'
		}
	}

	e.buf.WriteRune(quote)

	for _, r := range value {
		switch r {
		case '\\':
			e.buf.WriteString("\\\\")
		case '\b':
			e.buf.WriteString("\\b")
		case '\f':
			e.buf.WriteString("\\f")
		case '\n':
			e.buf.WriteString("\\n")
		case '\r':
			e.buf.WriteString("\\r")
		case '\t':
			e.buf.WriteString("\\t")
		case '\v':
			e.buf.WriteString("\\v")
		case '\u2028':
			e.buf.WriteString("\\u2028")
		case '\u2029':
			e.buf.WriteString("\\u2029")
		case '"':
			if quote == '"' {
				e.buf.WriteString("\\\"")
			} else {
				e.buf.WriteRune(r)
			}
		case '\'':
			if quote == '\'' {
				e.buf.WriteString("\\'")
			} else {
				e.buf.WriteRune(r)
			}
		case '<', '>', '&':
			if e.escapeHTML {
				e.buf.WriteString(fmt.Sprintf("\\u%04x", r))
			} else {
				e.buf.WriteRune(r)
			}
		default:
			if r < ' ' {
				e.buf.WriteString(fmt.Sprintf("\\u%04x", r))
			} else {
				e.buf.WriteRune(r)
			}
		}
	}

	e.buf.WriteRune(quote)
	return nil
}

// encodeArray encodes an array or slice.
func (e *encoder) encodeArray(rv reflect.Value) error {
	if rv.Kind() == reflect.Slice && rv.IsNil() {
		e.buf.WriteString("null")
		return nil
	}

	// Check for circular references
	if rv.Kind() == reflect.Slice {
		ptr := rv.Pointer()
		if e.visited[ptr] {
			return ErrCircularReference
		}
		e.visited[ptr] = true
		defer delete(e.visited, ptr)
	}

	length := rv.Len()
	e.buf.WriteRune('[')

	if length == 0 {
		e.buf.WriteRune(']')
		return nil
	}

	if e.indent != "" {
		e.level++
		e.writeIndent()
	}

	for i := 0; i < length; i++ {
		if i > 0 {
			e.buf.WriteRune(',')
			if e.indent != "" {
				e.writeIndent()
			}
		}

		if err := e.encodeValue(rv.Index(i)); err != nil {
			return err
		}
	}

	if e.indent != "" {
		e.level--
		e.buf.WriteRune(',')
		e.writeIndent()
	}

	e.buf.WriteRune(']')
	return nil
}

// encodeMap encodes a map.
func (e *encoder) encodeMap(rv reflect.Value) error {
	if rv.IsNil() {
		e.buf.WriteString("null")
		return nil
	}

	// Check for circular references
	ptr := rv.Pointer()
	if e.visited[ptr] {
		return ErrCircularReference
	}
	e.visited[ptr] = true
	defer delete(e.visited, ptr)

	if rv.Type().Key().Kind() != reflect.String {
		return &UnsupportedTypeError{Type: rv.Type().String()}
	}

	keys := rv.MapKeys()
	if len(keys) == 0 {
		e.buf.WriteString("{}")
		return nil
	}

	// Sort keys for consistent output
	keyStrings := make([]string, len(keys))
	for i, key := range keys {
		keyStrings[i] = key.String()
	}
	sort.Strings(keyStrings)

	e.buf.WriteRune('{')

	if e.indent != "" {
		e.level++
		e.writeIndent()
	}

	for i, keyStr := range keyStrings {
		if i > 0 {
			e.buf.WriteRune(',')
			if e.indent != "" {
				e.writeIndent()
			}
		}

		// Encode key
		if err := e.encodeKey(keyStr); err != nil {
			return err
		}

		e.buf.WriteRune(':')
		if e.indent != "" {
			e.buf.WriteRune(' ')
		}

		// Encode value
		mapValue := rv.MapIndex(reflect.ValueOf(keyStr))
		if err := e.encodeValue(mapValue); err != nil {
			return err
		}
	}

	if e.indent != "" {
		e.level--
		e.buf.WriteRune(',')
		e.writeIndent()
	}

	e.buf.WriteRune('}')
	return nil
}

// encodeStruct encodes a struct.
func (e *encoder) encodeStruct(rv reflect.Value) error {
	t := rv.Type()
	fields := getStructFields(t)

	if len(fields) == 0 {
		e.buf.WriteString("{}")
		return nil
	}

	// Sort field names for consistent output
	var fieldNames []string
	for name := range fields {
		fieldNames = append(fieldNames, name)
	}
	sort.Strings(fieldNames)

	e.buf.WriteRune('{')

	if e.indent != "" {
		e.level++
		e.writeIndent()
	}

	first := true
	for _, name := range fieldNames {
		field := fields[name]
		fieldValue := rv.Field(field.Index)

		// Skip unexported fields and fields tagged with "-"
		if !fieldValue.CanInterface() {
			continue
		}

		// Handle omitempty
		if strings.Contains(field.Tag, "omitempty") && e.isEmptyValue(fieldValue) {
			continue
		}

		if !first {
			e.buf.WriteRune(',')
			if e.indent != "" {
				e.writeIndent()
			}
		}
		first = false

		// Encode field name
		if err := e.encodeKey(name); err != nil {
			return err
		}

		e.buf.WriteRune(':')
		if e.indent != "" {
			e.buf.WriteRune(' ')
		}

		// Encode field value
		if err := e.encodeValue(fieldValue); err != nil {
			return err
		}
	}

	if e.indent != "" {
		e.level--
		e.buf.WriteRune(',')
		e.writeIndent()
	}

	e.buf.WriteRune('}')
	return nil
}

// encodeKey encodes an object key, using unquoted form if possible.
func (e *encoder) encodeKey(key string) error {
	// For maximum compatibility, always quote keys to produce valid JSON
	// Users can set a flag if they want JSON5-style unquoted keys
	return e.encodeStringWithQuote(key, true)
}

// writeIndent writes the current indentation.
func (e *encoder) writeIndent() {
	e.buf.WriteRune('\n')
	e.buf.WriteString(e.prefix)
	for i := 0; i < e.level; i++ {
		e.buf.WriteString(e.indent)
	}
}

// isEmptyValue reports whether a value is empty according to JSON5 omitempty semantics.
func (e *encoder) isEmptyValue(rv reflect.Value) bool {
	switch rv.Kind() {
	case reflect.Array, reflect.Map, reflect.Slice, reflect.String:
		return rv.Len() == 0
	case reflect.Bool:
		return !rv.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return rv.Int() == 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return rv.Uint() == 0
	case reflect.Float32, reflect.Float64:
		return rv.Float() == 0
	case reflect.Interface, reflect.Ptr:
		return rv.IsNil()
	}
	return false
}