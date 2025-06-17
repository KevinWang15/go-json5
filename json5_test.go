package json5

import (
	"fmt"
	"math"
	"reflect"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected interface{}
		wantErr  bool
	}{
		// Basic values
		{
			name:     "null",
			input:    "null",
			expected: nil,
		},
		{
			name:     "true",
			input:    "true",
			expected: true,
		},
		{
			name:     "false",
			input:    "false",
			expected: false,
		},
		{
			name:     "integer",
			input:    "42",
			expected: 42.0,
		},
		{
			name:     "negative integer",
			input:    "-42",
			expected: -42.0,
		},
		{
			name:     "positive integer",
			input:    "+42",
			expected: 42.0,
		},
		{
			name:     "float",
			input:    "3.14",
			expected: 3.14,
		},
		{
			name:     "leading decimal point",
			input:    ".5",
			expected: 0.5,
		},
		{
			name:     "trailing decimal point",
			input:    "5.",
			expected: 5.0,
		},
		{
			name:     "scientific notation",
			input:    "1e10",
			expected: 1e10,
		},
		{
			name:     "hexadecimal",
			input:    "0xdecaf",
			expected: float64(0xdecaf),
		},
		{
			name:     "infinity",
			input:    "Infinity",
			expected: math.Inf(1),
		},
		{
			name:     "negative infinity",
			input:    "-Infinity",
			expected: math.Inf(-1),
		},
		{
			name:     "NaN",
			input:    "NaN",
			expected: math.NaN(),
		},
		{
			name:     "double quoted string",
			input:    `"hello"`,
			expected: "hello",
		},
		{
			name:     "single quoted string",
			input:    `'hello'`,
			expected: "hello",
		},
		{
			name:     "string with escapes",
			input:    `"hello\nworld"`,
			expected: "hello\nworld",
		},
		{
			name:     "string with unicode escape",
			input:    `"hello\u0020world"`,
			expected: "hello world",
		},

		// Arrays
		{
			name:     "empty array",
			input:    "[]",
			expected: []interface{}{},
		},
		{
			name:     "array with values",
			input:    "[1, 2, 3]",
			expected: []interface{}{1.0, 2.0, 3.0},
		},
		{
			name:     "array with trailing comma",
			input:    "[1, 2, 3,]",
			expected: []interface{}{1.0, 2.0, 3.0},
		},

		// Objects
		{
			name:     "empty object",
			input:    "{}",
			expected: map[string]interface{}{},
		},
		{
			name:     "object with quoted keys",
			input:    `{"a": 1, "b": 2}`,
			expected: map[string]interface{}{"a": 1.0, "b": 2.0},
		},
		{
			name:     "object with unquoted keys",
			input:    `{a: 1, b: 2}`,
			expected: map[string]interface{}{"a": 1.0, "b": 2.0},
		},
		{
			name:     "object with trailing comma",
			input:    `{a: 1, b: 2,}`,
			expected: map[string]interface{}{"a": 1.0, "b": 2.0},
		},

		// Comments
		{
			name:     "single line comment",
			input:    "{a: 1, // comment\nb: 2}",
			expected: map[string]interface{}{"a": 1.0, "b": 2.0},
		},
		{
			name:     "multi line comment",
			input:    `{a: 1, /* comment */ b: 2}`,
			expected: map[string]interface{}{"a": 1.0, "b": 2.0},
		},

		// Complex example
		{
			name: "complex object",
			input: `{
				// comments
				unquoted: 'and you can quote me on that',
				singleQuotes: 'I can use "double quotes" here',
				hexadecimal: 0xdecaf,
				leadingDecimalPoint: .8675309,
				andTrailing: 8675309.,
				positiveSign: +1,
				trailingComma: 'in objects',
				andIn: ['arrays',],
				"backwardsCompatible": "with JSON",
			}`,
			expected: map[string]interface{}{
				"unquoted":            "and you can quote me on that",
				"singleQuotes":        `I can use "double quotes" here`,
				"hexadecimal":         float64(0xdecaf),
				"leadingDecimalPoint": 0.8675309,
				"andTrailing":         8675309.0,
				"positiveSign":        1.0,
				"trailingComma":       "in objects",
				"andIn":               []interface{}{"arrays"},
				"backwardsCompatible": "with JSON",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result interface{}
			err := Unmarshal([]byte(tt.input), &result)

			if tt.wantErr {
				if err == nil {
					t.Errorf("expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			// Special handling for NaN
			if f, ok := tt.expected.(float64); ok && math.IsNaN(f) {
				if resultF, ok := result.(float64); !ok || !math.IsNaN(resultF) {
					t.Errorf("expected NaN, got %v", result)
				}
				return
			}

			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestMarshal(t *testing.T) {
	tests := []struct {
		name     string
		input    interface{}
		expected string
	}{
		{
			name:     "null",
			input:    nil,
			expected: "null",
		},
		{
			name:     "true",
			input:    true,
			expected: "true",
		},
		{
			name:     "false",
			input:    false,
			expected: "false",
		},
		{
			name:     "integer",
			input:    42,
			expected: "42",
		},
		{
			name:     "negative integer",
			input:    -42,
			expected: "-42",
		},
		{
			name:     "float",
			input:    3.14,
			expected: "3.14",
		},
		{
			name:     "infinity",
			input:    math.Inf(1),
			expected: "Infinity",
		},
		{
			name:     "negative infinity",
			input:    math.Inf(-1),
			expected: "-Infinity",
		},
		{
			name:     "NaN",
			input:    math.NaN(),
			expected: "NaN",
		},
		{
			name:     "string",
			input:    "hello",
			expected: `"hello"`,
		},
		{
			name:     "string with escapes",
			input:    "hello\nworld",
			expected: `"hello\nworld"`,
		},
		{
			name:     "empty array",
			input:    []interface{}{},
			expected: "[]",
		},
		{
			name:     "array with values",
			input:    []interface{}{1, 2, 3},
			expected: "[1,2,3]",
		},
		{
			name:     "empty object",
			input:    map[string]interface{}{},
			expected: "{}",
		},
		{
			name:     "object with values",
			input:    map[string]interface{}{"a": 1, "b": 2},
			expected: `{"a":1,"b":2}`,
		},
		{
			name:     "object with quoted key",
			input:    map[string]interface{}{"hello world": 1},
			expected: `{"hello world":1}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Marshal(tt.input)
			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if string(result) != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, string(result))
			}
		})
	}
}

func TestUnmarshalIntoStruct(t *testing.T) {
	type Person struct {
		Name string `json:"name"`
		Age  int    `json:"age"`
	}

	input := `{name: "John", age: 30}`
	var person Person

	err := Unmarshal([]byte(input), &person)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
		return
	}

	expected := Person{Name: "John", Age: 30}
	if person != expected {
		t.Errorf("expected %+v, got %+v", expected, person)
	}
}

func TestErrors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "invalid character",
			input: "@",
		},
		{
			name:  "unterminated string",
			input: `"hello`,
		},
		{
			name:  "unterminated object",
			input: `{a: 1`,
		},
		{
			name:  "unterminated array",
			input: `[1, 2`,
		},
		{
			name:  "invalid JSON syntax",
			input: `{a: }`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result interface{}
			err := Unmarshal([]byte(tt.input), &result)
			if err == nil {
				t.Errorf("expected error but got none")
			}
		})
	}
}

func TestRoundTrip(t *testing.T) {
	tests := []interface{}{
		nil,
		true,
		false,
		42.0, // Use float to match unmarshaled type
		3.14,
		"hello",
		[]interface{}{1.0, 2.0, 3.0}, // Use floats to match unmarshaled types
		map[string]interface{}{"a": 1.0, "b": 2.0}, // Use floats to match unmarshaled types
	}

	for i, original := range tests {
		t.Run(fmt.Sprintf("test_%d", i), func(t *testing.T) {
			// Marshal
			data, err := Marshal(original)
			if err != nil {
				t.Errorf("marshal error: %v", err)
				return
			}

			// Unmarshal
			var result interface{}
			err = Unmarshal(data, &result)
			if err != nil {
				t.Errorf("unmarshal error: %v", err)
				return
			}

			// Compare
			if !reflect.DeepEqual(result, original) {
				t.Errorf("round trip failed: original %v, got %v", original, result)
			}
		})
	}
}
