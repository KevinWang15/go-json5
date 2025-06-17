// Package json5 implements encoding and decoding of JSON5 format.
//
// JSON5 is an extension to the popular JSON file format that aims to be easier to write and maintain by hand.
// It is a superset of JSON that expands its syntax to include some productions from ECMAScript 5.1.
//
// This package provides a drop-in replacement for the standard library's encoding/json package:
//
//	// Replace this:
//	// import "encoding/json"
//
//	// With this:
//	import json "github.com/KevinWang15/go-json5"
//
//	// Same API, plus JSON5 syntax support
//	data, err := json.Marshal(value)
//	err = json.Unmarshal(data, &value)
//
// JSON5 features include:
//   - Object keys may be unquoted identifiers
//   - Objects and arrays may have trailing commas
//   - Strings may be single quoted and span multiple lines
//   - Numbers may be hexadecimal, have leading/trailing decimal points, and include Infinity/NaN
//   - Single and multi-line comments are supported
//
// See https://json5.org/ for the complete specification.
package json5

import (
	"io"
)

// Parse parses the JSON5-encoded data and stores the result in the value pointed to by v.
// If v is nil or not a pointer, Parse returns an InvalidUnmarshalError.
func Parse(data []byte, v interface{}) error {
	return Unmarshal(data, v)
}

// Unmarshal parses the JSON5-encoded data and stores the result in the value pointed to by v.
// If v is nil or not a pointer, Unmarshal returns an InvalidUnmarshalError.
// 
// This function is a drop-in replacement for encoding/json.Unmarshal.
func Unmarshal(data []byte, v interface{}) error {
	d := newDecoder(string(data))
	return d.decode(v)
}

// Marshal returns the JSON5 encoding of v.
//
// This function is a drop-in replacement for encoding/json.Marshal.
func Marshal(v interface{}) ([]byte, error) {
	e := &encoder{}
	err := e.marshal(v)
	if err != nil {
		return nil, err
	}
	return []byte(e.String()), nil
}

// Stringify returns the JSON5 encoding of v as a string.
func Stringify(v interface{}) (string, error) {
	data, err := Marshal(v)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// NewDecoder returns a new decoder that reads from r.
func NewDecoder(r io.Reader) *Decoder {
	data, _ := io.ReadAll(r)
	return &Decoder{
		decoder: newDecoder(string(data)),
	}
}

// Decoder reads and decodes JSON5 values from an input stream.
type Decoder struct {
	decoder *decoder
}

// Decode reads the next JSON5-encoded value from its input and stores it in the value pointed to by v.
func (dec *Decoder) Decode(v interface{}) error {
	return dec.decoder.decode(v)
}

// NewEncoder returns a new encoder that writes to w.
func NewEncoder(w io.Writer) *Encoder {
	return &Encoder{w: w}
}

// Encoder writes JSON5 values to an output stream.
type Encoder struct {
	w io.Writer
}

// Encode writes the JSON5 encoding of v to the stream.
func (enc *Encoder) Encode(v interface{}) error {
	data, err := Marshal(v)
	if err != nil {
		return err
	}
	_, err = enc.w.Write(data)
	return err
}

// Valid reports whether data is a valid JSON5 encoding.
func Valid(data []byte) bool {
	d := newDecoder(string(data))
	var v interface{}
	return d.decode(&v) == nil
}

// Compact appends to dst the JSON5-encoded src with insignificant space characters elided.
func Compact(dst *[]byte, src []byte) error {
	var v interface{}
	if err := Unmarshal(src, &v); err != nil {
		return err
	}
	compact, err := Marshal(v)
	if err != nil {
		return err
	}
	*dst = append(*dst, compact...)
	return nil
}

// Indent appends to dst an indented form of the JSON5-encoded src.
func Indent(dst *[]byte, src []byte, prefix, indent string) error {
	var v interface{}
	if err := Unmarshal(src, &v); err != nil {
		return err
	}
	
	e := &encoder{
		indent: indent,
		prefix: prefix,
	}
	if err := e.marshal(v); err != nil {
		return err
	}
	
	*dst = append(*dst, []byte(e.String())...)
	return nil
}

// HTMLEscape appends to dst the JSON5-encoded src with <, >, &, U+2028 and U+2029
// characters inside string literals changed to \u003c, \u003e, \u0026, \u2028, \u2029
// so that the JSON5 will be safe to embed inside HTML <script> tags.
func HTMLEscape(dst *[]byte, src []byte) {
	start := 0
	for i, c := range src {
		if c == '<' || c == '>' || c == '&' {
			if start < i {
				*dst = append(*dst, src[start:i]...)
			}
			*dst = append(*dst, `\u00`...)
			*dst = append(*dst, hex[c>>4], hex[c&0xF])
			start = i + 1
		}
		// Convert 0x2028 and 0x2029 (line/paragraph separators).
		if c == 0xE2 && i+2 < len(src) && src[i+1] == 0x80 && src[i+2]&^1 == 0xA8 {
			if start < i {
				*dst = append(*dst, src[start:i]...)
			}
			*dst = append(*dst, `\u202`...)
			*dst = append(*dst, hex[src[i+2]&0xF])
			start = i + 3
		}
	}
	if start < len(src) {
		*dst = append(*dst, src[start:]...)
	}
}

const hex = "0123456789abcdef"