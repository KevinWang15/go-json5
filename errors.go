package json5

import (
	"errors"
	"fmt"
	"strconv"
)

// A SyntaxError is a description of a JSON5 syntax error.
type SyntaxError struct {
	msg    string
	Line   int
	Column int
}

func (e *SyntaxError) Error() string {
	return fmt.Sprintf("JSON5: %s at %d:%d", e.msg, e.Line, e.Column)
}

// An InvalidUnmarshalError describes an invalid argument passed to Unmarshal.
type InvalidUnmarshalError struct {
	Type string
}

func (e *InvalidUnmarshalError) Error() string {
	if e.Type == "" {
		return "json5: Unmarshal(nil)"
	}
	return "json5: Unmarshal(non-pointer " + e.Type + ")"
}

// An UnmarshalTypeError describes a JSON5 value that was
// not appropriate for a value of a specific Go type.
type UnmarshalTypeError struct {
	Value  string
	Type   string
	Offset int64
	Struct string
	Field  string
}

func (e *UnmarshalTypeError) Error() string {
	if e.Struct != "" || e.Field != "" {
		return "json5: cannot unmarshal " + e.Value + " into Go struct field " + e.Struct + "." + e.Field + " of type " + e.Type
	}
	return "json5: cannot unmarshal " + e.Value + " into Go value of type " + e.Type
}

// An UnsupportedTypeError is returned by Marshal when attempting
// to encode an unsupported value type.
type UnsupportedTypeError struct {
	Type string
}

func (e *UnsupportedTypeError) Error() string {
	return "json5: unsupported type: " + e.Type
}

// An UnsupportedValueError is returned by Marshal when attempting
// to encode an unsupported value.
type UnsupportedValueError struct {
	Value string
	Str   string
}

func (e *UnsupportedValueError) Error() string {
	return "json5: unsupported value: " + e.Str
}

// A MarshalerError represents an error from calling a MarshalJSON or MarshalText method.
type MarshalerError struct {
	Type string
	Err  error
}

func (e *MarshalerError) Error() string {
	return "json5: error calling MarshalJSON for type " + e.Type + ": " + e.Err.Error()
}

func (e *MarshalerError) Unwrap() error { return e.Err }

func syntaxError(msg string, line, column int) *SyntaxError {
	return &SyntaxError{msg: msg, Line: line, Column: column}
}

func invalidChar(c rune, line, column int) *SyntaxError {
	var s string
	if c == 0 {
		s = "invalid end of input"
	} else {
		s = "invalid character " + quoteChar(c)
	}
	return syntaxError(s, line, column)
}

func invalidEOF(line, column int) *SyntaxError {
	return syntaxError("invalid end of input", line, column)
}

func invalidIdentifier(line, column int) *SyntaxError {
	return syntaxError("invalid identifier character", line, column)
}

func unexpectedToken(expected, got string, line, column int) *SyntaxError {
	return syntaxError(fmt.Sprintf("expected %s, got %s", expected, got), line, column)
}

func quoteChar(c rune) string {
	if c == '\'' {
		return `'\''`
	}
	if c == '"' {
		return `'"'`
	}
	s := strconv.Quote(string(c))
	return "'" + s[1:len(s)-1] + "'"
}

var (
	ErrCircularReference = errors.New("json5: circular reference")
)