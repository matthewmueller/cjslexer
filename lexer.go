package cjslexer

import (
	"fmt"
	"unicode/utf16"
)

const (
	stackDepth       = 2048
	maxStarExports   = 256
	maxTemplateDepth = 0xFFFF
)

// RequireType indicates the type of require statement
type RequireType int

const (
	Import RequireType = iota
	ExportAssign
	ExportStar
)

// ParseResult contains the exports and reexports found in the CommonJS module
type ParseResult struct {
	Exports   []string
	Reexports []string
}

// ParseError represents a parsing error
type ParseError struct {
	Code    int
	Message string
	Pos     int
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("%s at position %d (code %d)", e.Message, e.Pos, e.Code)
}

// Error codes
const (
	ErrUnexpectedCloseBrace = 2
	ErrUnclosedTemplate     = 3
	ErrTemplateOverflow     = 4
	ErrImportMeta           = 5
	ErrImportStatement      = 6
	ErrExportStatement      = 7
	ErrUnclosedParen        = 8
	ErrUnclosedString       = 9
	ErrUnclosedCharClass    = 10
	ErrUnclosedRegex        = 11
)

// slice represents a slice of the source
type slice struct {
	start int
	end   int
}

// starExportBinding tracks variable bindings for star exports
type starExportBinding struct {
	specifierStart int
	specifierEnd   int
	idStart        int
	idEnd          int
}

// lexer holds the state during parsing
type lexer struct {
	source []uint16
	pos    int
	end    int

	lastSlashWasDivision bool
	templateStackDepth   int
	openTokenDepth       int
	templateDepth        int
	braceDepth           int
	lastTokenPos         int
	nextBraceIsClass     bool

	templateStack     []int
	openTokenPosStack []int
	openClassPosStack []bool
	starExportStack   []starExportBinding

	exports       []slice
	reexports     []slice
	unsafeGetters []slice

	err *ParseError
}

// newLexer creates a new lexer for the given source
func newLexer(source string) *lexer {
	// Convert string to UTF-16
	runes := []rune(source)
	utf16Source := utf16.Encode(runes)

	return &lexer{
		source:            utf16Source,
		end:               len(utf16Source),
		templateDepth:     maxTemplateDepth,
		lastTokenPos:      -1,
		templateStack:     make([]int, 0, stackDepth),
		openTokenPosStack: make([]int, stackDepth),
		openClassPosStack: make([]bool, stackDepth),
		starExportStack:   make([]starExportBinding, 0, maxStarExports),
		exports:           make([]slice, 0),
		reexports:         make([]slice, 0),
		unsafeGetters:     make([]slice, 0),
	}
}

// Parse parses a CommonJS module and returns the exports and reexports
func Parse(source string) (*ParseResult, error) {
	l := newLexer(source)
	if err := l.parse(); err != nil {
		return nil, err
	}

	// Build unsafe getters set for fast lookup
	unsafeSet := make(map[string]bool)
	for _, unsafe := range l.unsafeGetters {
		name := l.sliceToString(unsafe.start, unsafe.end)
		unsafeSet[name] = true
	}

	// Deduplicate exports and filter out unsafe getters
	seen := make(map[string]bool)
	exports := make([]string, 0, len(l.exports))
	for _, exp := range l.exports {
		name := l.sliceToString(exp.start, exp.end)
		// Skip if already seen or if it's an unsafe getter
		if seen[name] || unsafeSet[name] {
			continue
		}
		seen[name] = true
		exports = append(exports, name)
	}

	// Convert reexports (no deduplication needed for reexports)
	reexports := make([]string, len(l.reexports))
	for i, reexp := range l.reexports {
		reexports[i] = l.sliceToString(reexp.start, reexp.end)
	}

	result := &ParseResult{
		Exports:   exports,
		Reexports: reexports,
	}

	return result, nil
}

// sliceToString converts a UTF-16 slice to a string, decoding JavaScript escape sequences
func (l *lexer) sliceToString(start, end int) string {
	if start < 0 || end > len(l.source) || start >= end {
		return ""
	}
	return l.decodeString(start, end)
}

// decodeString decodes a JavaScript string, handling escape sequences
func (l *lexer) decodeString(start, end int) string {
	result := make([]rune, 0, end-start)
	pos := start

	for pos < end {
		ch := l.charAt(pos)
		if ch == '\\' && pos+1 < end {
			pos++
			next := l.charAt(pos)
			switch next {
			case 'n':
				result = append(result, '\n')
				pos++
			case 'r':
				result = append(result, '\r')
				pos++
			case 't':
				result = append(result, '\t')
				pos++
			case 'b':
				result = append(result, '\b')
				pos++
			case 'f':
				result = append(result, '\f')
				pos++
			case 'v':
				result = append(result, '\v')
				pos++
			case '0', '1', '2', '3', '4', '5', '6', '7':
				// Octal escape
				val := int(next - '0')
				pos++
				if pos < end && l.charAt(pos) >= '0' && l.charAt(pos) <= '7' {
					val = val*8 + int(l.charAt(pos)-'0')
					pos++
					if pos < end && l.charAt(pos) >= '0' && l.charAt(pos) <= '7' {
						val = val*8 + int(l.charAt(pos)-'0')
						pos++
					}
				}
				result = append(result, rune(val))
			case 'x':
				// Hex escape \xXX
				pos++
				if pos+1 < end {
					h1 := hexValue(l.charAt(pos))
					h2 := hexValue(l.charAt(pos + 1))
					if h1 >= 0 && h2 >= 0 {
						result = append(result, rune(h1*16+h2))
						pos += 2
					}
				}
			case 'u':
				// Unicode escape \uXXXX or \u{XXXXX}
				pos++
				if pos < end && l.charAt(pos) == '{' {
					// ES6 Unicode code point \u{XXXXX}
					pos++
					val := 0
					for pos < end && l.charAt(pos) != '}' {
						h := hexValue(l.charAt(pos))
						if h < 0 {
							break
						}
						val = val*16 + h
						pos++
					}
					if pos < end && l.charAt(pos) == '}' {
						pos++
						// Check if it's a valid Unicode scalar value (not a lone surrogate)
						if val >= 0 && val <= 0x10FFFF && !(val >= 0xD800 && val <= 0xDFFF) {
							result = append(result, rune(val))
						}
						// Skip lone surrogates - don't add them to result
					}
				} else if pos+3 < end {
					// 4-digit hex \uXXXX
					h1 := hexValue(l.charAt(pos))
					h2 := hexValue(l.charAt(pos + 1))
					h3 := hexValue(l.charAt(pos + 2))
					h4 := hexValue(l.charAt(pos + 3))
					if h1 >= 0 && h2 >= 0 && h3 >= 0 && h4 >= 0 {
						val := h1*4096 + h2*256 + h3*16 + h4
						result = append(result, rune(val))
						pos += 4
					}
				}
			case '\\', '\'', '"':
				result = append(result, rune(next))
				pos++
			default:
				// Unknown escape, treat as literal
				result = append(result, rune(next))
				pos++
			}
		} else {
			// Regular character
			code := l.fullCharCode(ch)
			result = append(result, rune(code))
			pos += charCodeByteLen(code)
		}
	}

	return string(result)
}

// hexValue converts a hex character to its numeric value
func hexValue(ch uint16) int {
	if ch >= '0' && ch <= '9' {
		return int(ch - '0')
	}
	if ch >= 'a' && ch <= 'f' {
		return int(ch - 'a' + 10)
	}
	if ch >= 'A' && ch <= 'F' {
		return int(ch - 'A' + 10)
	}
	return -1
}

// parse is the main parsing function
func (l *lexer) parse() error {
	l.pos = -1

	// Handle shebang (#!)
	if len(l.source) >= 2 && l.source[0] == '#' && l.source[1] == '!' {
		if len(l.source) == 2 {
			return nil
		}
		l.pos = 1
		for l.pos < l.end {
			l.pos++
			ch := l.source[l.pos]
			if ch == '\n' || ch == '\r' {
				break
			}
		}
	}

	for l.pos < l.end {
		l.pos++
		if l.pos >= l.end {
			break
		}

		ch := l.source[l.pos]

		// Skip whitespace
		if ch == 32 || (ch < 14 && ch > 8) {
			continue
		}

		// Top-level parsing
		if l.openTokenDepth == 0 {
			switch ch {
			case 'i':
				if l.strEq5(l.pos+1, 'm', 'p', 'o', 'r', 't') && l.keywordStart(l.pos) {
					l.throwIfImportStatement()
				}
				l.lastTokenPos = l.pos
				continue
			case 'r':
				startPos := l.pos
				if l.tryParseRequire(Import) && l.keywordStart(startPos) {
					l.tryBacktrackAddStarExportBinding(startPos - 1)
				}
				l.lastTokenPos = l.pos
				continue
			case '_':
				if l.strEq22(l.pos+1, 'i', 'n', 't', 'e', 'r', 'o', 'p', 'R', 'e', 'q', 'u', 'i', 'r', 'e', 'W', 'i', 'l', 'd', 'c', 'a', 'r', 'd') &&
					(l.keywordStart(l.pos) || l.charAt(l.pos-1) == '.') {
					startPos := l.pos
					l.pos += 23
					if l.charAt(l.pos) == '(' {
						l.pos++
						l.openTokenPosStack[l.openTokenDepth] = l.lastTokenPos
						l.openTokenDepth++
						if l.tryParseRequire(Import) && l.keywordStart(startPos) {
							l.tryBacktrackAddStarExportBinding(startPos - 1)
						}
					}
				} else if l.strEq7(l.pos+1, '_', 'e', 'x', 'p', 'o', 'r', 't') &&
					(l.keywordStart(l.pos) || l.charAt(l.pos-1) == '.') {
					l.pos += 8
					if l.strEq4(l.pos, 'S', 't', 'a', 'r') {
						l.pos += 4
					}
					if l.charAt(l.pos) == '(' {
						l.openTokenPosStack[l.openTokenDepth] = l.lastTokenPos
						l.openTokenDepth++
						if l.charAt(l.pos+1) == 'r' {
							l.pos++
							l.tryParseRequire(ExportStar)
						}
					}
				}
				l.lastTokenPos = l.pos
				continue
			}
		}

		// General token parsing
		switch ch {
		case 'e':
			if l.strEq5(l.pos+1, 'x', 'p', 'o', 'r', 't') && l.keywordStart(l.pos) {
				if l.charAt(l.pos+6) == 's' {
					l.tryParseExportsDotAssign(false)
				} else if l.openTokenDepth == 0 {
					l.throwIfExportStatement()
				}
			}
		case 'c':
			if l.keywordStart(l.pos) && l.strEq4(l.pos+1, 'l', 'a', 's', 's') && l.isBrOrWs(l.charAt(l.pos+5)) {
				l.nextBraceIsClass = true
			}
		case 'm':
			if l.strEq5(l.pos+1, 'o', 'd', 'u', 'l', 'e') && l.keywordStart(l.pos) {
				l.tryParseModuleExportsDotAssign()
			}
		case 'O':
			if l.strEq5(l.pos+1, 'b', 'j', 'e', 'c', 't') && l.keywordStart(l.pos) {
				l.tryParseObjectDefineOrKeys(l.openTokenDepth == 0)
			}
		case '(':
			l.openTokenPosStack[l.openTokenDepth] = l.lastTokenPos
			l.openTokenDepth++
		case ')':
			if l.openTokenDepth == 0 {
				return l.syntaxError(ErrUnclosedParen)
			}
			l.openTokenDepth--
		case '{':
			l.openClassPosStack[l.openTokenDepth] = l.nextBraceIsClass
			l.nextBraceIsClass = false
			l.openTokenPosStack[l.openTokenDepth] = l.lastTokenPos
			l.openTokenDepth++
		case '}':
			if l.openTokenDepth == 0 {
				return l.syntaxError(ErrUnexpectedCloseBrace)
			}
			if l.openTokenDepth == l.templateDepth {
				l.openTokenDepth--
				if len(l.templateStack) > 0 {
					l.templateStackDepth--
					l.templateDepth = l.templateStack[l.templateStackDepth]
					l.templateStack = l.templateStack[:l.templateStackDepth]
				} else {
					l.templateDepth = maxTemplateDepth
				}
				l.templateString()
			} else {
				l.openTokenDepth--
				if l.templateDepth != maxTemplateDepth && l.openTokenDepth < l.templateDepth {
					return l.syntaxError(ErrUnclosedTemplate)
				}
			}
		case '\'', '"':
			l.stringLiteral(ch)
		case '/':
			nextCh := l.charAt(l.pos + 1)
			if nextCh == '/' {
				l.lineComment()
				continue
			} else if nextCh == '*' {
				l.blockComment()
				continue
			} else {
				// Division / regex ambiguity
				lastToken := l.charAt(l.lastTokenPos)
				if l.isExpressionPunctuator(lastToken) &&
					!(lastToken == '.' && l.isDigit(l.charAt(l.lastTokenPos-1))) &&
					!(lastToken == '+' && l.charAt(l.lastTokenPos-1) == '+') &&
					!(lastToken == '-' && l.charAt(l.lastTokenPos-1) == '-') ||
					lastToken == ')' && l.isParenKeyword(l.getOpenTokenPos()) ||
					lastToken == '}' && (l.isExpressionTerminator(l.getOpenTokenPos()) || l.getOpenClass()) ||
					lastToken == '/' && l.lastSlashWasDivision ||
					l.isExpressionKeyword(l.lastTokenPos) ||
					lastToken == 0 {
					l.regularExpression()
					l.lastSlashWasDivision = false
				} else {
					l.lastSlashWasDivision = true
				}
			}
		case '`':
			if l.templateDepth == maxTemplateDepth-1 {
				return l.syntaxError(ErrTemplateOverflow)
			}
			l.templateString()
		}

		l.lastTokenPos = l.pos
	}

	if l.templateDepth != maxTemplateDepth || l.openTokenDepth != 0 || l.err != nil {
		if l.err != nil {
			return l.err
		}
		return fmt.Errorf("unexpected end of input")
	}

	return nil
}

// Helper methods for accessing characters safely
func (l *lexer) charAt(pos int) uint16 {
	if pos < 0 || pos >= len(l.source) {
		return 0
	}
	return l.source[pos]
}

func (l *lexer) getOpenTokenPos() int {
	if l.openTokenDepth >= 0 && l.openTokenDepth < len(l.openTokenPosStack) {
		return l.openTokenPosStack[l.openTokenDepth]
	}
	return -1
}

func (l *lexer) getOpenClass() bool {
	if l.openTokenDepth >= 0 && l.openTokenDepth < len(l.openClassPosStack) {
		return l.openClassPosStack[l.openTokenDepth]
	}
	return false
}

// syntaxError creates a syntax error
func (l *lexer) syntaxError(code int) error {
	if l.err == nil {
		messages := map[int]string{
			ErrUnexpectedCloseBrace: "Unexpected closing brace",
			ErrUnclosedTemplate:     "Unclosed template",
			ErrTemplateOverflow:     "Template depth overflow",
			ErrImportMeta:           "import.meta is not supported in CommonJS",
			ErrImportStatement:      "import statements are not allowed in CommonJS",
			ErrExportStatement:      "export statements are not allowed in CommonJS",
			ErrUnclosedParen:        "Unclosed parenthesis",
			ErrUnclosedString:       "Unclosed string",
			ErrUnclosedCharClass:    "Unclosed character class",
			ErrUnclosedRegex:        "Unclosed regex",
		}
		l.err = &ParseError{
			Code:    code,
			Message: messages[code],
			Pos:     l.pos,
		}
		l.pos = l.end + 1
	}
	return l.err
}

// isDigit checks if a character is a digit
func (l *lexer) isDigit(ch uint16) bool {
	return ch >= '0' && ch <= '9'
}

// addExport adds an export to the list
func (l *lexer) addExport(start, end int) {
	// Check if this export is marked as unsafe getter
	for _, ug := range l.unsafeGetters {
		if ug.start == start && ug.end == end {
			return // Skip unsafe getters
		}
	}
	l.exports = append(l.exports, slice{start: start, end: end})
}

// addReexport adds a reexport to the list
func (l *lexer) addReexport(start, end int) {
	l.reexports = append(l.reexports, slice{start: start, end: end})
}

// addUnsafeGetter marks an export as an unsafe getter
func (l *lexer) addUnsafeGetter(start, end int) {
	l.unsafeGetters = append(l.unsafeGetters, slice{start: start, end: end})
}

// clearReexports clears all reexports
func (l *lexer) clearReexports() {
	l.reexports = l.reexports[:0]
}
