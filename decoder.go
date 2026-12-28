package json5

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

// decoder represents a JSON5 decoder.
type decoder struct {
	lexer  *lexer
	token  token
	peeked bool
}

// newDecoder creates a new decoder for the given source text.
func newDecoder(source string) *decoder {
	return &decoder{
		lexer: newLexer(source),
	}
}

// decode decodes the JSON5 input into the given value.
func (d *decoder) decode(v interface{}) error {
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Ptr || rv.IsNil() {
		return &InvalidUnmarshalError{Type: reflect.TypeOf(v).String()}
	}

	d.nextToken()
	if d.token.Type == tokenError {
		return d.token.Value.(error)
	}

	return d.decodeValue(rv.Elem())
}

// nextToken advances to the next token.
func (d *decoder) nextToken() {
	if d.peeked {
		d.peeked = false
		return
	}
	d.token = d.lexer.nextToken()
}

// peekToken returns the next token without consuming it.
func (d *decoder) peekToken() token {
	if !d.peeked {
		d.nextToken()
		d.peeked = true
	}
	return d.token
}

// decodeValue decodes a JSON5 value into the given reflect.Value.
func (d *decoder) decodeValue(rv reflect.Value) error {
	if d.token.Type == tokenError {
		return d.token.Value.(error)
	}

	// Decode null into the pointer itself so it can clear an existing value.
	// For other values, reuse the pointee or allocate one for this element.
	if rv.Kind() == reflect.Ptr && d.token.Type != tokenNull {
		if rv.IsNil() {
			rv.Set(reflect.New(rv.Type().Elem()))
		}
		rv = rv.Elem()
	}

	switch d.token.Type {
	case tokenNull:
		return d.decodeNull(rv)
	case tokenBool:
		return d.decodeBool(rv)
	case tokenNumber:
		return d.decodeNumber(rv)
	case tokenString:
		return d.decodeString(rv)
	case tokenLeftBrace:
		return d.decodeObject(rv)
	case tokenLeftBracket:
		return d.decodeArray(rv)
	case tokenEOF:
		return invalidEOF(d.token.Line, d.token.Column)
	default:
		return unexpectedToken("value", d.token.String(), d.token.Line, d.token.Column)
	}
}

// decodeNull decodes a null value.
func (d *decoder) decodeNull(rv reflect.Value) error {
	switch rv.Kind() {
	case reflect.Interface:
		rv.Set(reflect.Zero(rv.Type()))
	case reflect.Ptr, reflect.Map, reflect.Slice:
		rv.Set(reflect.Zero(rv.Type()))
	default:
		return &UnmarshalTypeError{
			Value:  "null",
			Type:   rv.Type().String(),
			Offset: int64(d.lexer.pos),
		}
	}
	return nil
}

// decodeBool decodes a boolean value.
func (d *decoder) decodeBool(rv reflect.Value) error {
	value := d.token.Value.(bool)

	switch rv.Kind() {
	case reflect.Bool:
		rv.SetBool(value)
	case reflect.Interface:
		rv.Set(reflect.ValueOf(value))
	default:
		return &UnmarshalTypeError{
			Value:  strconv.FormatBool(value),
			Type:   rv.Type().String(),
			Offset: int64(d.lexer.pos),
		}
	}
	return nil
}

// decodeNumber decodes a numeric value.
func (d *decoder) decodeNumber(rv reflect.Value) error {
	value := d.token.Value.(float64)

	switch rv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if value != float64(int64(value)) {
			return &UnmarshalTypeError{
				Value:  fmt.Sprintf("number %g", value),
				Type:   rv.Type().String(),
				Offset: int64(d.lexer.pos),
			}
		}
		rv.SetInt(int64(value))
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		if value < 0 || value != float64(uint64(value)) {
			return &UnmarshalTypeError{
				Value:  fmt.Sprintf("number %g", value),
				Type:   rv.Type().String(),
				Offset: int64(d.lexer.pos),
			}
		}
		rv.SetUint(uint64(value))
	case reflect.Float32, reflect.Float64:
		rv.SetFloat(value)
	case reflect.Interface:
		rv.Set(reflect.ValueOf(value))
	default:
		return &UnmarshalTypeError{
			Value:  fmt.Sprintf("number %g", value),
			Type:   rv.Type().String(),
			Offset: int64(d.lexer.pos),
		}
	}
	return nil
}

// decodeString decodes a string value.
func (d *decoder) decodeString(rv reflect.Value) error {
	value := d.token.Value.(string)

	switch rv.Kind() {
	case reflect.String:
		rv.SetString(value)
	case reflect.Interface:
		rv.Set(reflect.ValueOf(value))
	default:
		return &UnmarshalTypeError{
			Value:  "string",
			Type:   rv.Type().String(),
			Offset: int64(d.lexer.pos),
		}
	}
	return nil
}

// decodeObject decodes a JSON5 object.
func (d *decoder) decodeObject(rv reflect.Value) error {
	switch rv.Kind() {
	case reflect.Map:
		return d.decodeMap(rv)
	case reflect.Struct:
		return d.decodeStruct(rv)
	case reflect.Interface:
		return d.decodeInterface(rv)
	default:
		return &UnmarshalTypeError{
			Value:  "object",
			Type:   rv.Type().String(),
			Offset: int64(d.lexer.pos),
		}
	}
}

// decodeMap decodes a JSON5 object into a map.
func (d *decoder) decodeMap(rv reflect.Value) error {
	t := rv.Type()
	if t.Key().Kind() != reflect.String {
		return &UnmarshalTypeError{
			Value:  "object",
			Type:   rv.Type().String(),
			Offset: int64(d.lexer.pos),
		}
	}

	if rv.IsNil() {
		rv.Set(reflect.MakeMap(t))
	}

	d.nextToken()

	// Handle empty object
	if d.token.Type == tokenRightBrace {
		return nil
	}

	for {
		// Expect property name
		var key string
		switch d.token.Type {
		case tokenString:
			key = d.token.Value.(string)
		case tokenIdentifier:
			key = d.token.Value.(string)
		default:
			return unexpectedToken("property name", d.token.String(), d.token.Line, d.token.Column)
		}

		d.nextToken()
		if d.token.Type != tokenColon {
			return unexpectedToken(":", d.token.String(), d.token.Line, d.token.Column)
		}

		d.nextToken()
		elemValue := reflect.New(t.Elem()).Elem()
		if err := d.decodeValue(elemValue); err != nil {
			return err
		}

		rv.SetMapIndex(reflect.ValueOf(key), elemValue)

		d.nextToken()
		if d.token.Type == tokenRightBrace {
			break
		}
		if d.token.Type == tokenComma {
			d.nextToken()
			// Allow trailing comma
			if d.token.Type == tokenRightBrace {
				break
			}
			continue
		}
		return unexpectedToken(", or }", d.token.String(), d.token.Line, d.token.Column)
	}

	return nil
}

// decodeStruct decodes a JSON5 object into a struct.
func (d *decoder) decodeStruct(rv reflect.Value) error {
	t := rv.Type()
	fields := getStructFields(t)

	d.nextToken()

	// Handle empty object
	if d.token.Type == tokenRightBrace {
		return nil
	}

	for {
		// Expect property name
		var key string
		switch d.token.Type {
		case tokenString:
			key = d.token.Value.(string)
		case tokenIdentifier:
			key = d.token.Value.(string)
		default:
			return unexpectedToken("property name", d.token.String(), d.token.Line, d.token.Column)
		}

		d.nextToken()
		if d.token.Type != tokenColon {
			return unexpectedToken(":", d.token.String(), d.token.Line, d.token.Column)
		}

		d.nextToken()

		// Find the field for this key
		field, ok := fields[key]
		if ok {
			fieldValue := rv.Field(field.Index)
			if err := d.decodeValue(fieldValue); err != nil {
				return err
			}
		} else {
			// Skip unknown field
			if err := d.skipValue(); err != nil {
				return err
			}
		}

		d.nextToken()
		if d.token.Type == tokenRightBrace {
			break
		}
		if d.token.Type == tokenComma {
			d.nextToken()
			// Allow trailing comma
			if d.token.Type == tokenRightBrace {
				break
			}
			continue
		}
		return unexpectedToken(", or }", d.token.String(), d.token.Line, d.token.Column)
	}

	return nil
}

// decodeInterface decodes a JSON5 object into an interface{}.
func (d *decoder) decodeInterface(rv reflect.Value) error {
	m := make(map[string]interface{})
	mapValue := reflect.ValueOf(&m).Elem()
	if err := d.decodeMap(mapValue); err != nil {
		return err
	}
	rv.Set(mapValue)
	return nil
}

// decodeArray decodes a JSON5 array.
func (d *decoder) decodeArray(rv reflect.Value) error {
	switch rv.Kind() {
	case reflect.Slice:
		return d.decodeSlice(rv)
	case reflect.Array:
		return d.decodeArrayFixed(rv)
	case reflect.Interface:
		slice := []interface{}{}
		sliceValue := reflect.ValueOf(&slice).Elem()
		if err := d.decodeSlice(sliceValue); err != nil {
			return err
		}
		rv.Set(sliceValue)
		return nil
	default:
		return &UnmarshalTypeError{
			Value:  "array",
			Type:   rv.Type().String(),
			Offset: int64(d.lexer.pos),
		}
	}
}

// decodeSlice decodes a JSON5 array into a slice.
func (d *decoder) decodeSlice(rv reflect.Value) error {
	t := rv.Type()
	if rv.IsNil() {
		rv.Set(reflect.MakeSlice(t, 0, 0))
	}

	d.nextToken()

	// Handle empty array
	if d.token.Type == tokenRightBracket {
		return nil
	}

	for {
		elemValue := reflect.New(t.Elem()).Elem()
		if err := d.decodeValue(elemValue); err != nil {
			return err
		}

		rv.Set(reflect.Append(rv, elemValue))

		d.nextToken()
		if d.token.Type == tokenRightBracket {
			break
		}
		if d.token.Type == tokenComma {
			d.nextToken()
			// Allow trailing comma
			if d.token.Type == tokenRightBracket {
				break
			}
			continue
		}
		return unexpectedToken(", or ]", d.token.String(), d.token.Line, d.token.Column)
	}

	return nil
}

// decodeArrayFixed decodes a JSON5 array into a fixed-size array.
func (d *decoder) decodeArrayFixed(rv reflect.Value) error {
	length := rv.Len()
	index := 0

	d.nextToken()

	// Handle empty array
	if d.token.Type == tokenRightBracket {
		return nil
	}

	for {
		if index >= length {
			// Skip extra elements
			if err := d.skipValue(); err != nil {
				return err
			}
		} else {
			elemValue := rv.Index(index)
			if err := d.decodeValue(elemValue); err != nil {
				return err
			}
		}
		index++

		d.nextToken()
		if d.token.Type == tokenRightBracket {
			break
		}
		if d.token.Type == tokenComma {
			d.nextToken()
			// Allow trailing comma
			if d.token.Type == tokenRightBracket {
				break
			}
			continue
		}
		return unexpectedToken(", or ]", d.token.String(), d.token.Line, d.token.Column)
	}

	return nil
}

// skipValue skips over a JSON5 value without decoding it.
func (d *decoder) skipValue() error {
	switch d.token.Type {
	case tokenNull, tokenBool, tokenNumber, tokenString:
		return nil
	case tokenLeftBrace:
		return d.skipObject()
	case tokenLeftBracket:
		return d.skipArray()
	default:
		return unexpectedToken("value", d.token.String(), d.token.Line, d.token.Column)
	}
}

// skipObject skips over a JSON5 object.
func (d *decoder) skipObject() error {
	d.nextToken()

	// Handle empty object
	if d.token.Type == tokenRightBrace {
		return nil
	}

	for {
		// Skip property name
		if d.token.Type != tokenString && d.token.Type != tokenIdentifier {
			return unexpectedToken("property name", d.token.String(), d.token.Line, d.token.Column)
		}

		d.nextToken()
		if d.token.Type != tokenColon {
			return unexpectedToken(":", d.token.String(), d.token.Line, d.token.Column)
		}

		d.nextToken()
		if err := d.skipValue(); err != nil {
			return err
		}

		d.nextToken()
		if d.token.Type == tokenRightBrace {
			break
		}
		if d.token.Type == tokenComma {
			d.nextToken()
			// Allow trailing comma
			if d.token.Type == tokenRightBrace {
				break
			}
			continue
		}
		return unexpectedToken(", or }", d.token.String(), d.token.Line, d.token.Column)
	}

	return nil
}

// skipArray skips over a JSON5 array.
func (d *decoder) skipArray() error {
	d.nextToken()

	// Handle empty array
	if d.token.Type == tokenRightBracket {
		return nil
	}

	for {
		if err := d.skipValue(); err != nil {
			return err
		}

		d.nextToken()
		if d.token.Type == tokenRightBracket {
			break
		}
		if d.token.Type == tokenComma {
			d.nextToken()
			// Allow trailing comma
			if d.token.Type == tokenRightBracket {
				break
			}
			continue
		}
		return unexpectedToken(", or ]", d.token.String(), d.token.Line, d.token.Column)
	}

	return nil
}

// structField represents information about a struct field.
type structField struct {
	Name  string
	Index int
	Tag   string
}

// getStructFields returns a map of field names to struct field information.
func getStructFields(t reflect.Type) map[string]structField {
	fields := make(map[string]structField)

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		if !field.IsExported() {
			continue
		}

		name := field.Name
		tag := field.Tag.Get("json")
		if tag != "" {
			parts := strings.Split(tag, ",")
			if parts[0] != "" {
				if parts[0] == "-" {
					continue
				}
				name = parts[0]
			}
		}

		fields[name] = structField{
			Name:  name,
			Index: i,
			Tag:   tag,
		}
	}

	return fields
}
