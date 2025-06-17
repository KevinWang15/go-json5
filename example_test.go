package json5_test

import (
	"fmt"
	"sort"
	"strings"

	"github.com/KevinWang15/go-json5"
)

func ExampleUnmarshal() {
	data := `{
		// This is a JSON5 example
		name: 'JSON5 Example',
		version: 1.0,
		features: [
			'comments',
			'unquoted keys',
			'trailing commas',
		],
		hexNumber: 0xFF,
		positiveSign: +1,
		trailingComma: true,
	}`

	var result map[string]interface{}
	err := json5.Unmarshal([]byte(data), &result)
	if err != nil {
		panic(err)
	}

	fmt.Printf("Name: %s\n", result["name"])
	fmt.Printf("Version: %g\n", result["version"])
	fmt.Printf("Hex Number: %g\n", result["hexNumber"])
	// Output:
	// Name: JSON5 Example
	// Version: 1
	// Hex Number: 255
}

func ExampleMarshal() {
	data := map[string]interface{}{
		"name":    "example",
		"version": 1.0,
		"active":  true,
		"tags":    []string{"json5", "go"},
	}

	result, err := json5.Marshal(data)
	if err != nil {
		panic(err)
	}

	fmt.Println(string(result))
	// Output: {"active":true,"name":"example","tags":["json5","go"],"version":1}
}

func ExampleStringify() {
	data := map[string]interface{}{
		"greeting": "Hello, World!",
		"number":   42,
	}

	result, err := json5.Stringify(data)
	if err != nil {
		panic(err)
	}

	fmt.Println(result)
	// Output: {"greeting":"Hello, World!","number":42}
}

func ExampleParse() {
	data := `{
		unquoted: 'key',
		'single': "quotes",
		number: 42,
		infinity: Infinity,
		nan: NaN,
	}`

	var result map[string]interface{}
	err := json5.Parse([]byte(data), &result)
	if err != nil {
		panic(err)
	}

	fmt.Printf("Keys: %v\n", getKeys(result))
	// Output: Keys: [infinity nan number single unquoted]
}

func ExampleNewDecoder() {
	input := `{
		// Configuration file
		name: 'my-app',
		port: 8080,
		debug: true,
	}`

	decoder := json5.NewDecoder(strings.NewReader(input))
	var config map[string]interface{}
	err := decoder.Decode(&config)
	if err != nil {
		panic(err)
	}

	fmt.Printf("App: %s, Port: %g, Debug: %v\n", 
		config["name"], config["port"], config["debug"])
	// Output: App: my-app, Port: 8080, Debug: true
}

func ExampleNewEncoder() {
	var output strings.Builder
	encoder := json5.NewEncoder(&output)

	data := map[string]interface{}{
		"status": "ok",
		"count":  3,
	}

	err := encoder.Encode(data)
	if err != nil {
		panic(err)
	}

	fmt.Print(output.String())
	// Output: {"count":3,"status":"ok"}
}

// Helper function for the example
func getKeys(m map[string]interface{}) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	// Sort for consistent output in examples
	sort.Strings(keys)
	return keys
}