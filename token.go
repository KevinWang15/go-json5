package json5

import "fmt"

// tokenType represents the type of a JSON5 token.
type tokenType int

const (
	tokenEOF tokenType = iota
	tokenError
	tokenNull
	tokenBool
	tokenNumber
	tokenString
	tokenIdentifier
	tokenLeftBrace    // {
	tokenRightBrace   // }
	tokenLeftBracket  // [
	tokenRightBracket // ]
	tokenColon        // :
	tokenComma        // ,
)

// token represents a JSON5 token.
type token struct {
	Type   tokenType
	Value  interface{}
	Line   int
	Column int
	Raw    string
}

func (t token) String() string {
	switch t.Type {
	case tokenEOF:
		return "EOF"
	case tokenError:
		return fmt.Sprintf("ERROR(%v)", t.Value)
	case tokenNull:
		return "NULL"
	case tokenBool:
		return fmt.Sprintf("BOOL(%v)", t.Value)
	case tokenNumber:
		return fmt.Sprintf("NUMBER(%v)", t.Value)
	case tokenString:
		return fmt.Sprintf("STRING(%q)", t.Value)
	case tokenIdentifier:
		return fmt.Sprintf("IDENTIFIER(%s)", t.Value)
	case tokenLeftBrace:
		return "{"
	case tokenRightBrace:
		return "}"
	case tokenLeftBracket:
		return "["
	case tokenRightBracket:
		return "]"
	case tokenColon:
		return ":"
	case tokenComma:
		return ","
	default:
		return fmt.Sprintf("UNKNOWN(%d)", t.Type)
	}
}

func newToken(typ tokenType, value interface{}, line, column int, raw string) token {
	return token{
		Type:   typ,
		Value:  value,
		Line:   line,
		Column: column,
		Raw:    raw,
	}
}

func newEOFToken(line, column int) token {
	return newToken(tokenEOF, nil, line, column, "")
}

func newErrorToken(err error, line, column int) token {
	return newToken(tokenError, err, line, column, "")
}

func newNullToken(line, column int) token {
	return newToken(tokenNull, nil, line, column, "null")
}

func newBoolToken(value bool, line, column int, raw string) token {
	return newToken(tokenBool, value, line, column, raw)
}

func newNumberToken(value float64, line, column int, raw string) token {
	return newToken(tokenNumber, value, line, column, raw)
}

func newStringToken(value string, line, column int, raw string) token {
	return newToken(tokenString, value, line, column, raw)
}

func newIdentifierToken(value string, line, column int, raw string) token {
	return newToken(tokenIdentifier, value, line, column, raw)
}

func newPunctuatorToken(typ tokenType, line, column int, raw string) token {
	return newToken(typ, raw, line, column, raw)
}