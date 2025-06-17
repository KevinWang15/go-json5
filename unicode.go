package json5

import (
	"unicode"
)

// isSpaceSeparator reports whether the rune is a Unicode space separator character.
func isSpaceSeparator(r rune) bool {
	switch r {
	case '\u1680', '\u2000', '\u2001', '\u2002', '\u2003', '\u2004', '\u2005', '\u2006',
		'\u2007', '\u2008', '\u2009', '\u200A', '\u202F', '\u205F', '\u3000':
		return true
	default:
		return false
	}
}

// isWhitespace reports whether the rune is a JSON5 whitespace character.
func isWhitespace(r rune) bool {
	switch r {
	case '\t', '\v', '\f', ' ', '\u00A0', '\uFEFF', '\n', '\r', '\u2028', '\u2029':
		return true
	default:
		return isSpaceSeparator(r)
	}
}

// isIdStartChar reports whether the rune can start an identifier.
func isIdStartChar(r rune) bool {
	if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || r == '$' || r == '_' {
		return true
	}
	return unicode.IsLetter(r)
}

// isIdContinueChar reports whether the rune can continue an identifier.
func isIdContinueChar(r rune) bool {
	if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '$' || r == '_' || r == '\u200C' || r == '\u200D' {
		return true
	}
	return unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r)
}

// isDigit reports whether the rune is a decimal digit.
func isDigit(r rune) bool {
	return r >= '0' && r <= '9'
}

// isHexDigit reports whether the rune is a hexadecimal digit.
func isHexDigit(r rune) bool {
	return (r >= '0' && r <= '9') || (r >= 'A' && r <= 'F') || (r >= 'a' && r <= 'f')
}

// isLineTerminator reports whether the rune is a line terminator.
func isLineTerminator(r rune) bool {
	return r == '\n' || r == '\r' || r == '\u2028' || r == '\u2029'
}

// needsQuotes reports whether a string needs to be quoted as a JSON5 property key.
func needsQuotes(s string) bool {
	if len(s) == 0 {
		return true
	}

	runes := []rune(s)
	if !isIdStartChar(runes[0]) {
		return true
	}

	for _, r := range runes[1:] {
		if !isIdContinueChar(r) {
			return true
		}
	}

	return false
}

// isValidRune reports whether the rune is valid Unicode.
func isValidRune(r rune) bool {
	return r != '\uFFFD' || (r >= 0 && r <= 0x10FFFF)
}