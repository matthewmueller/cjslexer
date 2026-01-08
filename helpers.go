package cjslexer

// String equality checking functions
func (l *lexer) strEq2(pos int, c1, c2 uint16) bool {
	return l.charAt(pos) == c1 && l.charAt(pos+1) == c2
}

func (l *lexer) strEq3(pos int, c1, c2, c3 uint16) bool {
	return l.charAt(pos) == c1 && l.charAt(pos+1) == c2 && l.charAt(pos+2) == c3
}

func (l *lexer) strEq4(pos int, c1, c2, c3, c4 uint16) bool {
	return l.charAt(pos) == c1 && l.charAt(pos+1) == c2 &&
		l.charAt(pos+2) == c3 && l.charAt(pos+3) == c4
}

func (l *lexer) strEq5(pos int, c1, c2, c3, c4, c5 uint16) bool {
	return l.charAt(pos) == c1 && l.charAt(pos+1) == c2 &&
		l.charAt(pos+2) == c3 && l.charAt(pos+3) == c4 &&
		l.charAt(pos+4) == c5
}

func (l *lexer) strEq6(pos int, c1, c2, c3, c4, c5, c6 uint16) bool {
	return l.charAt(pos) == c1 && l.charAt(pos+1) == c2 &&
		l.charAt(pos+2) == c3 && l.charAt(pos+3) == c4 &&
		l.charAt(pos+4) == c5 && l.charAt(pos+5) == c6
}

func (l *lexer) strEq7(pos int, c1, c2, c3, c4, c5, c6, c7 uint16) bool {
	return l.charAt(pos) == c1 && l.charAt(pos+1) == c2 &&
		l.charAt(pos+2) == c3 && l.charAt(pos+3) == c4 &&
		l.charAt(pos+4) == c5 && l.charAt(pos+5) == c6 &&
		l.charAt(pos+6) == c7
}

func (l *lexer) strEq9(pos int, c1, c2, c3, c4, c5, c6, c7, c8, c9 uint16) bool {
	return l.charAt(pos) == c1 && l.charAt(pos+1) == c2 &&
		l.charAt(pos+2) == c3 && l.charAt(pos+3) == c4 &&
		l.charAt(pos+4) == c5 && l.charAt(pos+5) == c6 &&
		l.charAt(pos+6) == c7 && l.charAt(pos+7) == c8 &&
		l.charAt(pos+8) == c9
}

func (l *lexer) strEq13(pos int, c1, c2, c3, c4, c5, c6, c7, c8, c9, c10, c11, c12, c13 uint16) bool {
	return l.charAt(pos) == c1 && l.charAt(pos+1) == c2 &&
		l.charAt(pos+2) == c3 && l.charAt(pos+3) == c4 &&
		l.charAt(pos+4) == c5 && l.charAt(pos+5) == c6 &&
		l.charAt(pos+6) == c7 && l.charAt(pos+7) == c8 &&
		l.charAt(pos+8) == c9 && l.charAt(pos+9) == c10 &&
		l.charAt(pos+10) == c11 && l.charAt(pos+11) == c12 &&
		l.charAt(pos+12) == c13
}

func (l *lexer) strEq18(pos int, c1, c2, c3, c4, c5, c6, c7, c8, c9, c10, c11, c12, c13, c14, c15, c16, c17, c18 uint16) bool {
	return l.charAt(pos) == c1 && l.charAt(pos+1) == c2 &&
		l.charAt(pos+2) == c3 && l.charAt(pos+3) == c4 &&
		l.charAt(pos+4) == c5 && l.charAt(pos+5) == c6 &&
		l.charAt(pos+6) == c7 && l.charAt(pos+7) == c8 &&
		l.charAt(pos+8) == c9 && l.charAt(pos+9) == c10 &&
		l.charAt(pos+10) == c11 && l.charAt(pos+11) == c12 &&
		l.charAt(pos+12) == c13 && l.charAt(pos+13) == c14 &&
		l.charAt(pos+14) == c15 && l.charAt(pos+15) == c16 &&
		l.charAt(pos+16) == c17 && l.charAt(pos+17) == c18
}

func (l *lexer) strEq22(pos int, c1, c2, c3, c4, c5, c6, c7, c8, c9, c10, c11, c12, c13, c14, c15, c16, c17, c18, c19, c20, c21, c22 uint16) bool {
	return l.charAt(pos) == c1 && l.charAt(pos+1) == c2 &&
		l.charAt(pos+2) == c3 && l.charAt(pos+3) == c4 &&
		l.charAt(pos+4) == c5 && l.charAt(pos+5) == c6 &&
		l.charAt(pos+6) == c7 && l.charAt(pos+7) == c8 &&
		l.charAt(pos+8) == c9 && l.charAt(pos+9) == c10 &&
		l.charAt(pos+10) == c11 && l.charAt(pos+11) == c12 &&
		l.charAt(pos+12) == c13 && l.charAt(pos+13) == c14 &&
		l.charAt(pos+14) == c15 && l.charAt(pos+15) == c16 &&
		l.charAt(pos+16) == c17 && l.charAt(pos+17) == c18 &&
		l.charAt(pos+18) == c19 && l.charAt(pos+19) == c20 &&
		l.charAt(pos+20) == c21 && l.charAt(pos+21) == c22
}

// Character type checking
func (l *lexer) isBr(c uint16) bool {
	return c == '\r' || c == '\n'
}

func (l *lexer) isBrOrWs(c uint16) bool {
	return c > 8 && c < 14 || c == 32 || c == 160
}

func (l *lexer) isBrOrWsOrPunctuatorNotDot(c uint16) bool {
	return c > 8 && c < 14 || c == 32 || c == 160 || l.isPunctuator(c) && c != '.'
}

func (l *lexer) isPunctuator(ch uint16) bool {
	// 23 possible punctuator endings: !%&()*+,-./:;<=>?[]^{}|~
	return ch == '!' || ch == '%' || ch == '&' ||
		ch > 39 && ch < 48 || ch > 57 && ch < 64 ||
		ch == '[' || ch == ']' || ch == '^' ||
		ch > 122 && ch < 127
}

func (l *lexer) isExpressionPunctuator(ch uint16) bool {
	// 20 possible expression endings: !%&(*+,-.:;<=>?[^{|~
	return ch == '!' || ch == '%' || ch == '&' ||
		ch > 39 && ch < 47 && ch != 41 || ch > 57 && ch < 64 ||
		ch == '[' || ch == '^' || ch > 122 && ch < 127 && ch != '}'
}

// keywordStart checks if position is at the start of a keyword
func (l *lexer) keywordStart(pos int) bool {
	if pos == 0 {
		return true
	}
	return l.isBrOrWsOrPunctuatorNotDot(l.charAt(pos - 1))
}

// readPrecedingKeyword functions
func (l *lexer) readPrecedingKeyword1(pos int, c1 uint16) bool {
	if pos < 0 {
		return false
	}
	return l.charAt(pos) == c1 && (pos == 0 || l.isBrOrWsOrPunctuatorNotDot(l.charAt(pos-1)))
}

func (l *lexer) readPrecedingKeyword2(pos int, c1, c2 uint16) bool {
	if pos-1 < 0 {
		return false
	}
	return l.strEq2(pos-1, c1, c2) && (pos-1 == 0 || l.isBrOrWsOrPunctuatorNotDot(l.charAt(pos-2)))
}

func (l *lexer) readPrecedingKeyword3(pos int, c1, c2, c3 uint16) bool {
	if pos-2 < 0 {
		return false
	}
	return l.strEq3(pos-2, c1, c2, c3) && (pos-2 == 0 || l.isBrOrWsOrPunctuatorNotDot(l.charAt(pos-3)))
}

func (l *lexer) readPrecedingKeyword4(pos int, c1, c2, c3, c4 uint16) bool {
	if pos-3 < 0 {
		return false
	}
	return l.strEq4(pos-3, c1, c2, c3, c4) && (pos-3 == 0 || l.isBrOrWsOrPunctuatorNotDot(l.charAt(pos-4)))
}

func (l *lexer) readPrecedingKeyword5(pos int, c1, c2, c3, c4, c5 uint16) bool {
	if pos-4 < 0 {
		return false
	}
	return l.strEq5(pos-4, c1, c2, c3, c4, c5) && (pos-4 == 0 || l.isBrOrWsOrPunctuatorNotDot(l.charAt(pos-5)))
}

func (l *lexer) readPrecedingKeyword6(pos int, c1, c2, c3, c4, c5, c6 uint16) bool {
	if pos-5 < 0 {
		return false
	}
	return l.strEq6(pos-5, c1, c2, c3, c4, c5, c6) && (pos-5 == 0 || l.isBrOrWsOrPunctuatorNotDot(l.charAt(pos-6)))
}

func (l *lexer) readPrecedingKeyword7(pos int, c1, c2, c3, c4, c5, c6, c7 uint16) bool {
	if pos-6 < 0 {
		return false
	}
	return l.strEq7(pos-6, c1, c2, c3, c4, c5, c6, c7) && (pos-6 == 0 || l.isBrOrWsOrPunctuatorNotDot(l.charAt(pos-7)))
}

// isExpressionKeyword detects expression keywords
// Detects one of: case, debugger, delete, do, else, in, instanceof, new,
// return, throw, typeof, void, yield, await
func (l *lexer) isExpressionKeyword(pos int) bool {
	ch := l.charAt(pos)
	switch ch {
	case 'd':
		prev := l.charAt(pos - 1)
		switch prev {
		case 'i':
			// void
			return l.readPrecedingKeyword2(pos-2, 'v', 'o')
		case 'l':
			// yield
			return l.readPrecedingKeyword3(pos-2, 'y', 'i', 'e')
		default:
			return false
		}
	case 'e':
		prev := l.charAt(pos - 1)
		switch prev {
		case 's':
			prev2 := l.charAt(pos - 2)
			switch prev2 {
			case 'l':
				// else
				return l.readPrecedingKeyword1(pos-3, 'e')
			case 'a':
				// case
				return l.readPrecedingKeyword1(pos-3, 'c')
			default:
				return false
			}
		case 't':
			// delete
			return l.readPrecedingKeyword4(pos-2, 'd', 'e', 'l', 'e')
		default:
			return false
		}
	case 'f':
		if l.charAt(pos-1) != 'o' || l.charAt(pos-2) != 'e' {
			return false
		}
		prev3 := l.charAt(pos - 3)
		switch prev3 {
		case 'c':
			// instanceof
			return l.readPrecedingKeyword6(pos-4, 'i', 'n', 's', 't', 'a', 'n')
		case 'p':
			// typeof
			return l.readPrecedingKeyword2(pos-4, 't', 'y')
		default:
			return false
		}
	case 'n':
		// in, return
		return l.readPrecedingKeyword1(pos-1, 'i') || l.readPrecedingKeyword5(pos-1, 'r', 'e', 't', 'u', 'r')
	case 'o':
		// do
		return l.readPrecedingKeyword1(pos-1, 'd')
	case 'r':
		// debugger
		return l.readPrecedingKeyword7(pos-1, 'd', 'e', 'b', 'u', 'g', 'g', 'e')
	case 't':
		// await
		return l.readPrecedingKeyword4(pos-1, 'a', 'w', 'a', 'i')
	case 'w':
		prev := l.charAt(pos - 1)
		switch prev {
		case 'e':
			// new
			return l.readPrecedingKeyword1(pos-2, 'n')
		case 'o':
			// throw
			return l.readPrecedingKeyword3(pos-2, 't', 'h', 'r')
		default:
			return false
		}
	}
	return false
}

// isParenKeyword checks for paren keywords (while, for, if)
func (l *lexer) isParenKeyword(curPos int) bool {
	return l.readPrecedingKeyword5(curPos, 'w', 'h', 'i', 'l', 'e') ||
		l.readPrecedingKeyword3(curPos, 'f', 'o', 'r') ||
		l.readPrecedingKeyword2(curPos, 'i', 'f')
}

// isExpressionTerminator detects expression terminators
// Detects: > ; ) -1 finally catch
func (l *lexer) isExpressionTerminator(curPos int) bool {
	ch := l.charAt(curPos)
	switch ch {
	case '>':
		return l.charAt(curPos-1) == '='
	case ';', ')':
		return true
	case 'h':
		return l.readPrecedingKeyword4(curPos-1, 'c', 'a', 't', 'c')
	case 'y':
		return l.readPrecedingKeyword6(curPos-1, 'f', 'i', 'n', 'a', 'l', 'l')
	case 'e':
		return l.readPrecedingKeyword3(curPos-1, 'e', 'l', 's')
	}
	return false
}

// commentWhitespace skips whitespace and comments
func (l *lexer) commentWhitespace() uint16 {
	for l.pos < l.end {
		ch := l.charAt(l.pos)
		if ch == '/' {
			nextCh := l.charAt(l.pos + 1)
			if nextCh == '/' {
				l.lineComment()
			} else if nextCh == '*' {
				l.blockComment()
			} else {
				return ch
			}
		} else if !l.isBrOrWs(ch) {
			return ch
		}
		l.pos++
	}
	return l.charAt(l.pos)
}

// String and template parsing
func (l *lexer) stringLiteral(quote uint16) {
	for l.pos < l.end {
		l.pos++
		ch := l.charAt(l.pos)
		if ch == quote {
			return
		}
		if ch == '\\' {
			l.pos++
			ch = l.charAt(l.pos)
			if ch == '\r' && l.charAt(l.pos+1) == '\n' {
				l.pos++
			}
		} else if l.isBr(ch) {
			break
		}
	}
	l.syntaxError(ErrUnclosedString)
}

func (l *lexer) templateString() {
	for l.pos < l.end {
		l.pos++
		ch := l.charAt(l.pos)
		if ch == '$' && l.charAt(l.pos+1) == '{' {
			l.pos++
			l.templateStack = append(l.templateStack, l.templateDepth)
			l.templateStackDepth++
			l.openTokenDepth++
			l.templateDepth = l.openTokenDepth
			return
		}
		if ch == '`' {
			return
		}
		if ch == '\\' {
			l.pos++
		}
	}
	l.syntaxError(ErrUnclosedTemplate)
}

// Comment parsing
func (l *lexer) blockComment() {
	l.pos++
	for l.pos < l.end {
		l.pos++
		ch := l.charAt(l.pos)
		if ch == '*' && l.charAt(l.pos+1) == '/' {
			l.pos++
			return
		}
	}
}

func (l *lexer) lineComment() {
	for l.pos < l.end {
		l.pos++
		ch := l.charAt(l.pos)
		if ch == '\n' || ch == '\r' {
			return
		}
	}
}

// Regular expression parsing
func (l *lexer) regularExpression() {
	for l.pos < l.end {
		l.pos++
		ch := l.charAt(l.pos)
		if ch == '/' {
			return
		}
		if ch == '[' {
			l.regexCharacterClass()
		} else if ch == '\\' {
			l.pos++
		} else if ch == '\n' || ch == '\r' {
			break
		}
	}
	l.syntaxError(ErrUnclosedRegex)
}

func (l *lexer) regexCharacterClass() {
	for l.pos < l.end {
		l.pos++
		ch := l.charAt(l.pos)
		if ch == ']' {
			return
		}
		if ch == '\\' {
			l.pos++
		} else if ch == '\n' || ch == '\r' {
			break
		}
	}
	l.syntaxError(ErrUnclosedCharClass)
}
