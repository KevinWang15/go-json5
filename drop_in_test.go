package json5_test

import (
	"encoding/json"
	"testing"

	"github.com/KevinWang15/go-json5"
)

// TestDropInReplacement demonstrates that json5.Marshal and json5.Unmarshal
// can be used as direct drop-in replacements for encoding/json.Marshal and encoding/json.Unmarshal
func TestDropInReplacement(t *testing.T) {
	type Person struct {
		Name string `json:"name"`
		Age  int    `json:"age"`
		City string `json:"city"`
	}

	original := Person{
		Name: "John Doe",
		Age:  30,
		City: "New York",
	}

	// Test 1: json5.Marshal produces valid JSON that standard json.Unmarshal can read
	t.Run("json5_marshal_to_json_unmarshal", func(t *testing.T) {
		// Marshal with json5
		data, err := json5.Marshal(original)
		if err != nil {
			t.Fatalf("json5.Marshal failed: %v", err)
		}

		// Unmarshal with standard json
		var result Person
		err = json.Unmarshal(data, &result)
		if err != nil {
			t.Fatalf("json.Unmarshal failed: %v", err)
		}

		if result != original {
			t.Errorf("Round trip failed: expected %+v, got %+v", original, result)
		}
	})

	// Test 2: Standard json.Marshal produces JSON that json5.Unmarshal can read
	t.Run("json_marshal_to_json5_unmarshal", func(t *testing.T) {
		// Marshal with standard json
		data, err := json.Marshal(original)
		if err != nil {
			t.Fatalf("json.Marshal failed: %v", err)
		}

		// Unmarshal with json5
		var result Person
		err = json5.Unmarshal(data, &result)
		if err != nil {
			t.Fatalf("json5.Unmarshal failed: %v", err)
		}

		if result != original {
			t.Errorf("Round trip failed: expected %+v, got %+v", original, result)
		}
	})

	// Test 3: json5.Unmarshal can read JSON5 syntax that standard json cannot
	t.Run("json5_specific_syntax", func(t *testing.T) {
		// JSON5 with comments, unquoted keys, and trailing comma
		json5Data := `{
			// Person information
			name: 'John Doe',
			age: 30,
			city: "New York", // trailing comma allowed
		}`

		// json5.Unmarshal should work
		var result Person
		err := json5.Unmarshal([]byte(json5Data), &result)
		if err != nil {
			t.Fatalf("json5.Unmarshal failed: %v", err)
		}

		if result != original {
			t.Errorf("JSON5 parsing failed: expected %+v, got %+v", original, result)
		}

		// Standard json.Unmarshal should fail
		var jsonResult Person
		err = json.Unmarshal([]byte(json5Data), &jsonResult)
		if err == nil {
			t.Errorf("Expected standard json.Unmarshal to fail on JSON5 syntax, but it succeeded")
		}
	})

	// Test 4: Function signatures are identical
	t.Run("identical_signatures", func(t *testing.T) {
		// This test ensures the function signatures match exactly
		var data []byte
		var v interface{}

		// These should compile identically
		_ = json.Unmarshal(data, &v)
		_ = json5.Unmarshal(data, &v)

		// These should compile identically  
		_, _ = json.Marshal(v)
		_, _ = json5.Marshal(v)
	})
}

// Example_dropInReplacement shows how to replace encoding/json with json5
func Example_dropInReplacement() {
	type Config struct {
		Name    string `json:"name"`
		Version string `json:"version"`
		Debug   bool   `json:"debug"`
	}

	// Instead of:
	// import "encoding/json"
	// data, err := json.Marshal(config)
	// err = json.Unmarshal(data, &config)

	// Simply use:
	config := Config{
		Name:    "MyApp",
		Version: "1.0.0", 
		Debug:   true,
	}

	// Drop-in replacement for json.Marshal
	data, err := json5.Marshal(config)
	if err != nil {
		panic(err)
	}

	// Drop-in replacement for json.Unmarshal
	var result Config
	err = json5.Unmarshal(data, &result)
	if err != nil {
		panic(err)
	}

	// Plus you get JSON5 syntax support for free!
	json5Config := `{
		// App configuration
		name: 'MyApp',
		version: '1.0.0',
		debug: true, // trailing comma allowed
	}`

	err = json5.Unmarshal([]byte(json5Config), &result)
	if err != nil {
		panic(err)
	}
}