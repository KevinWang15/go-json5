package json5

import (
	"math"
	"strconv"
	"strings"
	"unicode/utf8"
)

// lexer represents a lexical analyzer for JSON5.
type lexer struct {
	source string
	pos    int
	line   int
	column int
}

// newLexer creates a new lexer for the given source text.
func newLexer(source string) *lexer {
	return &lexer{
		source: source,
		pos:    0,
		line:   1,
		column: 0,
	}
}

// nextToken returns the next token from the input.
func (l *lexer) nextToken() token {
	for {
		if l.pos >= len(l.source) {
			return newEOFToken(l.line, l.column)
		}

		// Skip whitespace and comments
		if l.skipWhitespaceAndComments() {
			continue
		}

		r, size := utf8.DecodeRuneInString(l.source[l.pos:])
		if r == utf8.RuneError {
			return newErrorToken(invalidChar(r, l.line, l.column), l.line, l.column)
		}

		startLine, startColumn := l.line, l.column

		switch r {
		case '{':
			l.advance(size)
			return newPunctuatorToken(tokenLeftBrace, startLine, startColumn, "{")
		case '}':
			l.advance(size)
			return newPunctuatorToken(tokenRightBrace, startLine, startColumn, "}")
		case '[':
			l.advance(size)
			return newPunctuatorToken(tokenLeftBracket, startLine, startColumn, "[")
		case ']':
			l.advance(size)
			return newPunctuatorToken(tokenRightBracket, startLine, startColumn, "]")
		case ':':
			l.advance(size)
			return newPunctuatorToken(tokenColon, startLine, startColumn, ":")
		case ',':
			l.advance(size)
			return newPunctuatorToken(tokenComma, startLine, startColumn, ",")
		case '"', '\'':
			return l.lexString(r, startLine, startColumn)
		case 'n':
			return l.lexNull(startLine, startColumn)
		case 't':
			return l.lexTrue(startLine, startColumn)
		case 'f':
			return l.lexFalse(startLine, startColumn)
		case 'I':
			return l.lexInfinity(startLine, startColumn)
		case 'N':
			return l.lexNaN(startLine, startColumn)
		case '+', '-':
			return l.lexNumber(startLine, startColumn)
		case '.':
			if l.pos+1 < len(l.source) && isDigit(rune(l.source[l.pos+1])) {
				return l.lexNumber(startLine, startColumn)
			}
			return newErrorToken(invalidChar(r, l.line, l.column), l.line, l.column)
		case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
			return l.lexNumber(startLine, startColumn)
		default:
			if isIdStartChar(r) {
				return l.lexIdentifier(startLine, startColumn)
			}
			return newErrorToken(invalidChar(r, l.line, l.column), l.line, l.column)
		}
	}
}

// advance moves the position forward by n bytes and updates line/column.
func (l *lexer) advance(n int) {
	for i := 0; i < n && l.pos < len(l.source); i++ {
		if l.source[l.pos] == '\n' {
			l.line++
			l.column = 0
		} else {
			l.column++
		}
		l.pos++
	}
}

// peek returns the rune at the current position without advancing.
func (l *lexer) peek() rune {
	if l.pos >= len(l.source) {
		return 0
	}
	r, _ := utf8.DecodeRuneInString(l.source[l.pos:])
	return r
}

// peekAhead returns the rune at position pos+n without advancing.
func (l *lexer) peekAhead(n int) rune {
	pos := l.pos + n
	if pos >= len(l.source) {
		return 0
	}
	r, _ := utf8.DecodeRuneInString(l.source[pos:])
	return r
}

// skipWhitespaceAndComments skips whitespace and comments, returning true if any were skipped.
func (l *lexer) skipWhitespaceAndComments() bool {
	skipped := false
	
	for l.pos < len(l.source) {
		r := l.peek()
		
		if isWhitespace(r) {
			_, size := utf8.DecodeRuneInString(l.source[l.pos:])
			l.advance(size)
			skipped = true
			continue
		}
		
		if r == '/' && l.pos+1 < len(l.source) {
			next := l.peekAhead(1)
			if next == '/' {
				// Single-line comment
				l.advance(2)
				for l.pos < len(l.source) && !isLineTerminator(l.peek()) {
					_, size := utf8.DecodeRuneInString(l.source[l.pos:])
					l.advance(size)
				}
				// Skip the line terminator too
				if l.pos < len(l.source) && isLineTerminator(l.peek()) {
					_, size := utf8.DecodeRuneInString(l.source[l.pos:])
					l.advance(size)
				}
				skipped = true
				continue
			} else if next == '*' {
				// Multi-line comment
				l.advance(2)
				for l.pos+1 < len(l.source) {
					if l.peek() == '*' && l.peekAhead(1) == '/' {
						l.advance(2)
						break
					}
					_, size := utf8.DecodeRuneInString(l.source[l.pos:])
					l.advance(size)
				}
				skipped = true
				continue
			}
		}
		
		break
	}
	
	return skipped
}

// lexString lexes a string literal.
func (l *lexer) lexString(quote rune, startLine, startColumn int) token {
	_, size := utf8.DecodeRuneInString(l.source[l.pos:])
	l.advance(size) // Skip opening quote
	
	var buf strings.Builder
	startPos := l.pos
	
	for l.pos < len(l.source) {
		r, size := utf8.DecodeRuneInString(l.source[l.pos:])
		
		if r == quote {
			l.advance(size)
			raw := l.source[startPos-1 : l.pos]
			return newStringToken(buf.String(), startLine, startColumn, raw)
		}
		
		if r == '\\' {
			l.advance(size)
			if l.pos >= len(l.source) {
				return newErrorToken(invalidEOF(l.line, l.column), l.line, l.column)
			}
			
			escaped, err := l.lexEscapeSequence()
			if err != nil {
				return newErrorToken(err, l.line, l.column)
			}
			buf.WriteString(escaped)
			continue
		}
		
		if isLineTerminator(r) && r != '\u2028' && r != '\u2029' {
			return newErrorToken(invalidChar(r, l.line, l.column), l.line, l.column)
		}
		
		buf.WriteRune(r)
		l.advance(size)
	}
	
	return newErrorToken(invalidEOF(l.line, l.column), l.line, l.column)
}

// lexEscapeSequence lexes an escape sequence in a string.
func (l *lexer) lexEscapeSequence() (string, error) {
	if l.pos >= len(l.source) {
		return "", invalidEOF(l.line, l.column)
	}
	
	r, size := utf8.DecodeRuneInString(l.source[l.pos:])
	l.advance(size)
	
	switch r {
	case 'b':
		return "\b", nil
	case 'f':
		return "\f", nil
	case 'n':
		return "\n", nil
	case 'r':
		return "\r", nil
	case 't':
		return "\t", nil
	case 'v':
		return "\v", nil
	case '0':
		// Check if followed by digit (invalid in JSON5)
		if l.pos < len(l.source) && isDigit(l.peek()) {
			return "", invalidChar(l.peek(), l.line, l.column)
		}
		return "\x00", nil
	case 'x':
		return l.lexHexEscape(2)
	case 'u':
		return l.lexHexEscape(4)
	case '\n', '\u2028', '\u2029':
		return "", nil // Line continuation
	case '\r':
		// Handle \r\n as single line continuation
		if l.pos < len(l.source) && l.peek() == '\n' {
			l.advance(1)
		}
		return "", nil
	case '1', '2', '3', '4', '5', '6', '7', '8', '9':
		return "", invalidChar(r, l.line, l.column)
	default:
		return string(r), nil
	}
}

// lexHexEscape lexes a hexadecimal escape sequence.
func (l *lexer) lexHexEscape(digits int) (string, error) {
	var buf strings.Builder
	
	for i := 0; i < digits; i++ {
		if l.pos >= len(l.source) {
			return "", invalidEOF(l.line, l.column)
		}
		
		r := l.peek()
		if !isHexDigit(r) {
			return "", invalidChar(r, l.line, l.column)
		}
		
		buf.WriteRune(r)
		l.advance(1)
	}
	
	code, err := strconv.ParseInt(buf.String(), 16, 32)
	if err != nil {
		return "", err
	}
	
	return string(rune(code)), nil
}

// lexNull lexes the null literal.
func (l *lexer) lexNull(startLine, startColumn int) token {
	if l.matchLiteral("null") {
		return newNullToken(startLine, startColumn)
	}
	return l.lexIdentifier(startLine, startColumn)
}

// lexTrue lexes the true literal.
func (l *lexer) lexTrue(startLine, startColumn int) token {
	if l.matchLiteral("true") {
		return newBoolToken(true, startLine, startColumn, "true")
	}
	return l.lexIdentifier(startLine, startColumn)
}

// lexFalse lexes the false literal.
func (l *lexer) lexFalse(startLine, startColumn int) token {
	if l.matchLiteral("false") {
		return newBoolToken(false, startLine, startColumn, "false")
	}
	return l.lexIdentifier(startLine, startColumn)
}

// lexInfinity lexes the Infinity literal.
func (l *lexer) lexInfinity(startLine, startColumn int) token {
	if l.matchLiteral("Infinity") {
		return newNumberToken(math.Inf(1), startLine, startColumn, "Infinity")
	}
	return l.lexIdentifier(startLine, startColumn)
}

// lexNaN lexes the NaN literal.
func (l *lexer) lexNaN(startLine, startColumn int) token {
	if l.matchLiteral("NaN") {
		return newNumberToken(math.NaN(), startLine, startColumn, "NaN")
	}
	return l.lexIdentifier(startLine, startColumn)
}

// matchLiteral checks if the current position matches the given literal.
func (l *lexer) matchLiteral(literal string) bool {
	if l.pos+len(literal) > len(l.source) {
		return false
	}
	
	if l.source[l.pos:l.pos+len(literal)] != literal {
		return false
	}
	
	// Check that it's not part of a larger identifier
	if l.pos+len(literal) < len(l.source) {
		next, _ := utf8.DecodeRuneInString(l.source[l.pos+len(literal):])
		if isIdContinueChar(next) {
			return false
		}
	}
	
	l.advance(len(literal))
	return true
}

// lexNumber lexes a numeric literal.
func (l *lexer) lexNumber(startLine, startColumn int) token {
	startPos := l.pos
	sign := 1.0
	
	// Handle sign
	r := l.peek()
	if r == '+' || r == '-' {
		if r == '-' {
			sign = -1
		}
		l.advance(1)
		r = l.peek()
	}
	
	// Handle special values after sign
	if r == 'I' && l.matchLiteral("Infinity") {
		raw := l.source[startPos:l.pos]
		return newNumberToken(sign*math.Inf(1), startLine, startColumn, raw)
	}
	if r == 'N' && l.matchLiteral("NaN") {
		raw := l.source[startPos:l.pos]
		return newNumberToken(math.NaN(), startLine, startColumn, raw)
	}
	
	var buf strings.Builder
	
	// Handle leading decimal point
	if r == '.' {
		buf.WriteRune('.')
		l.advance(1)
		
		if !isDigit(l.peek()) {
			return newErrorToken(invalidChar(l.peek(), l.line, l.column), l.line, l.column)
		}
		
		for isDigit(l.peek()) {
			buf.WriteRune(l.peek())
			l.advance(1)
		}
	} else {
		// Regular number
		if r == '0' {
			buf.WriteRune('0')
			l.advance(1)
			
			// Check for hexadecimal
			if l.peek() == 'x' || l.peek() == 'X' {
				l.advance(1)
				return l.lexHexNumber(sign, startPos, startLine, startColumn)
			}
		} else {
			// Decimal integer part
			for isDigit(l.peek()) {
				buf.WriteRune(l.peek())
				l.advance(1)
			}
		}
		
		// Decimal point
		if l.peek() == '.' {
			buf.WriteRune('.')
			l.advance(1)
			
			for isDigit(l.peek()) {
				buf.WriteRune(l.peek())
				l.advance(1)
			}
		}
	}
	
	// Exponent
	if l.peek() == 'e' || l.peek() == 'E' {
		buf.WriteRune(l.peek())
		l.advance(1)
		
		if l.peek() == '+' || l.peek() == '-' {
			buf.WriteRune(l.peek())
			l.advance(1)
		}
		
		if !isDigit(l.peek()) {
			return newErrorToken(invalidChar(l.peek(), l.line, l.column), l.line, l.column)
		}
		
		for isDigit(l.peek()) {
			buf.WriteRune(l.peek())
			l.advance(1)
		}
	}
	
	value, err := strconv.ParseFloat(buf.String(), 64)
	if err != nil {
		return newErrorToken(err, l.line, l.column)
	}
	
	raw := l.source[startPos:l.pos]
	return newNumberToken(sign*value, startLine, startColumn, raw)
}

// lexHexNumber lexes a hexadecimal number.
func (l *lexer) lexHexNumber(sign float64, startPos, startLine, startColumn int) token {
	var buf strings.Builder
	
	if !isHexDigit(l.peek()) {
		return newErrorToken(invalidChar(l.peek(), l.line, l.column), l.line, l.column)
	}
	
	for isHexDigit(l.peek()) {
		buf.WriteRune(l.peek())
		l.advance(1)
	}
	
	value, err := strconv.ParseInt(buf.String(), 16, 64)
	if err != nil {
		return newErrorToken(err, l.line, l.column)
	}
	
	raw := l.source[startPos:l.pos]
	return newNumberToken(sign*float64(value), startLine, startColumn, raw)
}

// lexIdentifier lexes an identifier.
func (l *lexer) lexIdentifier(startLine, startColumn int) token {
	startPos := l.pos
	var buf strings.Builder
	
	// Handle Unicode escape sequences in identifier start
	r := l.peek()
	if r == '\\' && l.peekAhead(1) == 'u' {
		l.advance(2)
		escaped, err := l.lexHexEscape(4)
		if err != nil {
			return newErrorToken(err, l.line, l.column)
		}
		r = []rune(escaped)[0]
		if !isIdStartChar(r) {
			return newErrorToken(invalidIdentifier(l.line, l.column), l.line, l.column)
		}
		buf.WriteString(escaped)
	} else {
		if !isIdStartChar(r) {
			return newErrorToken(invalidChar(r, l.line, l.column), l.line, l.column)
		}
		buf.WriteRune(r)
		_, size := utf8.DecodeRuneInString(l.source[l.pos:])
		l.advance(size)
	}
	
	// Continue with identifier characters
	for l.pos < len(l.source) {
		r = l.peek()
		
		if r == '\\' && l.peekAhead(1) == 'u' {
			l.advance(2)
			escaped, err := l.lexHexEscape(4)
			if err != nil {
				return newErrorToken(err, l.line, l.column)
			}
			r = []rune(escaped)[0]
			if !isIdContinueChar(r) {
				return newErrorToken(invalidIdentifier(l.line, l.column), l.line, l.column)
			}
			buf.WriteString(escaped)
		} else if isIdContinueChar(r) {
			buf.WriteRune(r)
			_, size := utf8.DecodeRuneInString(l.source[l.pos:])
			l.advance(size)
		} else {
			break
		}
	}
	
	raw := l.source[startPos:l.pos]
	return newIdentifierToken(buf.String(), startLine, startColumn, raw)
}