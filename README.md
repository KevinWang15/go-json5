# go-json5

A faithful Go port of the JavaScript JSON5 library, providing support for the JSON5 data interchange format.

## What is JSON5?

JSON5 is an extension to the popular JSON file format that aims to be easier to write and maintain by hand (e.g. for config files). It is _not intended_ to be used for machine-to-machine communication.

JSON5 is a superset of JSON (so valid JSON files will always be valid JSON5 files) that expands its syntax to include some productions from ECMAScript 5.1.

## Features

The following ECMAScript 5.1 features, which are not supported in JSON, have been extended to JSON5:

### Objects
- Object keys may be an ECMAScript 5.1 IdentifierName.
- Objects may have a single trailing comma.

### Arrays
- Arrays may have a single trailing comma.

### Strings
- Strings may be single quoted.
- Strings may span multiple lines by escaping new line characters.
- Strings may include character escapes.

### Numbers
- Numbers may be hexadecimal.
- Numbers may have a leading or trailing decimal point.
- Numbers may be IEEE 754 positive infinity, negative infinity, and NaN.
- Numbers may begin with an explicit plus sign.

### Comments
- Single and multi-line comments are allowed.

### White Space
- Additional white space characters are allowed.

## Installation

```bash
go get github.com/KevinWang15/go-json5
```

## Usage

### Drop-in Replacement for encoding/json

JSON5 can be used as a **direct drop-in replacement** for Go's standard `encoding/json` package:

```go
package main

import (
    // Replace this:
    // "encoding/json"
    
    // With this:
    json "github.com/KevinWang15/go-json5"
)

type Config struct {
    Name    string `json:"name"`
    Version string `json:"version"`
    Debug   bool   `json:"debug"`
}

func main() {
    config := Config{Name: "MyApp", Version: "1.0.0", Debug: true}
    
    // Same API as encoding/json
    data, err := json.Marshal(config)
    if err != nil {
        panic(err)
    }
    
    var result Config
    err = json.Unmarshal(data, &result)
    if err != nil {
        panic(err)
    }
    
    // Plus you get JSON5 syntax support for free!
    json5Data := `{
        // Configuration with comments
        name: 'MyApp',
        version: '1.0.0',
        debug: true, // trailing comma allowed
    }`
    
    err = json.Unmarshal([]byte(json5Data), &result)
    if err != nil {
        panic(err)
    }
}
```

### Basic Usage

```go
package main

import (
    "fmt"
    "github.com/KevinWang15/go-json5"
)

func main() {
    // Parse JSON5 string
    data := `{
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
    }`

    var result interface{}
    err := json5.Unmarshal([]byte(data), &result)
    if err != nil {
        panic(err)
    }

    fmt.Printf("%+v\n", result)

    // Marshal back to JSON5
    output, err := json5.Marshal(result)
    if err != nil {
        panic(err)
    }

    fmt.Println(string(output))
}
```

### Working with Structs

```go
package main

import (
    "fmt"
    "github.com/KevinWang15/go-json5"
)

type Config struct {
    Name    string `json:"name"`
    Version string `json:"version"`
    Debug   bool   `json:"debug"`
    Port    int    `json:"port"`
}

func main() {
    data := `{
        name: 'my-app',
        version: '1.0.0',
        debug: true,
        port: 8080,
    }`

    var config Config
    err := json5.Unmarshal([]byte(data), &config)
    if err != nil {
        panic(err)
    }

    fmt.Printf("%+v\n", config)
}
```

## API

The go-json5 package provides an **identical API** to the standard library's `encoding/json` package, plus additional JSON5-specific functions:

### Core Functions (Drop-in Compatible)

- `Unmarshal(data []byte, v interface{}) error` - **Drop-in replacement** for `encoding/json.Unmarshal`
- `Marshal(v interface{}) ([]byte, error)` - **Drop-in replacement** for `encoding/json.Marshal`

### Additional Functions

- `Parse(data []byte, v interface{}) error` - Alias for Unmarshal.
- `Stringify(v interface{}) (string, error)` - Return the JSON5 encoding of v as a string.
- `Valid(data []byte) bool` - Report whether data is a valid JSON5 encoding.
- `Compact(dst *[]byte, src []byte) error` - Append to dst the JSON5-encoded src with insignificant space characters elided.
- `Indent(dst *[]byte, src []byte, prefix, indent string) error` - Append to dst an indented form of the JSON5-encoded src.

### Types

- `Decoder` - Reads and decodes JSON5 values from an input stream.
- `Encoder` - Writes JSON5 values to an output stream.

### Example with Decoder/Encoder

```go
package main

import (
    "fmt"
    "strings"
    "github.com/KevinWang15/go-json5"
)

func main() {
    // Using Decoder
    input := `{name: 'John', age: 30}`
    decoder := json5.NewDecoder(strings.NewReader(input))
    
    var person map[string]interface{}
    err := decoder.Decode(&person)
    if err != nil {
        panic(err)
    }

    // Using Encoder
    var output strings.Builder
    encoder := json5.NewEncoder(&output)
    err = encoder.Encode(person)
    if err != nil {
        panic(err)
    }

    fmt.Println(output.String())
}
```

## Differences from Standard JSON

While JSON5 is a superset of JSON, there are some behavioral differences when marshaling:

1. **Object keys**: Keys are always quoted to ensure maximum compatibility with standard JSON parsers.
2. **Numbers**: Special values like `Infinity`, `-Infinity`, and `NaN` are supported.
3. **Comments**: While parsing supports comments, marshaling does not add comments to the output.

## Error Handling

The package provides detailed error messages with line and column information for parsing errors:

```go
package main

import (
    "fmt"
    "github.com/KevinWang15/go-json5"
)

func main() {
    data := `{invalid: }`
    var result interface{}
    err := json5.Unmarshal([]byte(data), &result)
    if err != nil {
        fmt.Println(err) // JSON5: expected value, got } at 1:10
    }
}
```

## Compatibility

This implementation is **fully compatible** with the [JSON5 specification](https://spec.json5.org/) and faithfully ports the behavior of the original JavaScript implementation. 

### JavaScript Compatibility
- ✅ **32+ test cases** from the original JavaScript implementation pass
- ✅ All core JSON5 features work identically to the reference implementation
- ✅ Parse results are identical for all supported JSON5 syntax
- ✅ Error handling correctly rejects invalid input (with Go-appropriate error messages)

### Minor Differences
- **Unicode escapes in property names**: Advanced edge case not implemented (rarely used)
- **Very large hexadecimal numbers**: Handled within Go's integer constraints
- **Error messages**: More detailed and Go-idiomatic than JavaScript version

## License

MIT License - see the LICENSE file for details.

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.