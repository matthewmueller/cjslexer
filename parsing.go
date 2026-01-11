package cjslexer

// tryParseRequire attempts to parse a require() call
func (l *lexer) tryParseRequire(requireType RequireType) bool {
	revertPos := l.pos
	// require('...')
	if l.strEq6(l.pos+1, 'e', 'q', 'u', 'i', 'r', 'e') {
		l.pos += 7
		ch := l.commentWhitespace()
		if ch == '(' {
			l.pos++
			ch = l.commentWhitespace()
			if ch == '\'' || ch == '"' {
				reexportStart := l.pos + 1 // Skip opening quote
				l.stringLiteral(ch)
				reexportEnd := l.pos // Position of closing quote
				l.pos++
				ch = l.commentWhitespace()
				if ch == ')' {
					switch requireType {
					case ExportStar, ExportAssign:
						l.addReexport(reexportStart, reexportEnd)
						return true
					default:
						// Import case - track for star export binding
						if len(l.starExportStack) < maxStarExports {
							binding := starExportBinding{
								specifierStart: reexportStart,
								specifierEnd:   reexportEnd,
							}
							l.starExportStack = append(l.starExportStack, binding)
						}
						return true
					}
				}
			}
		}
		l.pos = revertPos
	}
	return false
}

// tryBacktrackAddStarExportBinding attempts to backtrack and add star export binding
func (l *lexer) tryBacktrackAddStarExportBinding(bPos int) {
	// Skip backward through whitespace
	for bPos >= 0 && l.charAt(bPos) == ' ' {
		bPos--
	}
	if bPos < 0 || l.charAt(bPos) != '=' {
		return
	}
	bPos--

	// Skip backward through whitespace
	for bPos >= 0 && l.charAt(bPos) == ' ' {
		bPos--
	}

	// Read identifier backwards
	idEnd := bPos
	identifierStart := false
	for bPos >= 0 {
		charCode := l.fullCharCodeAtLast(bPos)
		if charCode == '\\' {
			return
		}
		if !isIdentifierChar(charCode) {
			break
		}
		identifierStart = isIdentifierStart(charCode)
		bPos -= charCodeByteLen(charCode)
	}

	if identifierStart && l.charAt(bPos) == ' ' {
		// Found identifier, now check for var/let/const
		idStart := bPos + 1
		for bPos >= 0 && l.charAt(bPos) == ' ' {
			bPos--
		}

		ch := l.charAt(bPos)
		var isValid bool
		switch ch {
		case 'r':
			// var
			isValid = l.readPrecedingKeyword2(bPos-1, 'v', 'a')
		case 't':
			// let or const
			isValid = l.readPrecedingKeyword2(bPos-1, 'l', 'e') || l.readPrecedingKeyword4(bPos-1, 'c', 'o', 'n', 's')
		default:
			return
		}

		if isValid && len(l.starExportStack) > 0 {
			// Update the last star export binding with the identifier info
			lastIdx := len(l.starExportStack) - 1
			l.starExportStack[lastIdx].idStart = idStart
			l.starExportStack[lastIdx].idEnd = idEnd + 1
		}
	}
}

// throwIfImportStatement throws an error if this is an import statement
func (l *lexer) throwIfImportStatement() {
	startPos := l.pos
	l.pos += 6
	ch := l.commentWhitespace()

	switch ch {
	case '(':
		// dynamic import
		l.openTokenPosStack[l.openTokenDepth] = startPos
		l.openTokenDepth++
		return
	case '.':
		// jump to the end of the expression
		// import.meta...
		for l.pos < l.end {
			l.pos++
			ch = l.charAt(l.pos)
			switch ch {
			case ',', ';', '\n', '\r', ' ', '\t':
				// end of token
				l.pos--
				return
			}
		}
		return
	case '"', '\'', '{', '*':
		// import statement only permitted at base-level
		if l.openTokenDepth != 0 {
			l.pos--
			return
		}
		// import ...
		braceDepth := 0
		for l.pos < l.end {
			ch = l.charAt(l.pos)
			switch ch {
			case '{':
				braceDepth++
			case '}':
				braceDepth--
			case ';':
				l.pos--
				return
			case '\n':
				if braceDepth <= 0 {
					l.pos--
					return
				}
			}
			l.pos++
		}
		return
	default:
		// no space after "import" -> not an import keyword
		if l.pos == startPos+6 {
			break
		}
	}
}

// throwIfExportStatement throws an error if this is an export statement
func (l *lexer) throwIfExportStatement() {
	l.pos += 6
	curPos := l.pos
	ch := l.commentWhitespace()
	if l.pos == curPos && !l.isPunctuator(ch) {
		return
	}
	// export ...
	// jump to the end of line or statement, unless inside braces
	braceDepth := 0
	for l.pos < l.end {
		ch = l.charAt(l.pos)
		switch ch {
		case '{':
			braceDepth++
		case '}':
			braceDepth--
		case ';':
			l.pos--
			return
		case '\n':
			if braceDepth <= 0 {
				l.pos--
				return
			}
		}
		l.pos++
	}
}

// tryParseModuleExportsDotAssign attempts to parse module.exports assignment
func (l *lexer) tryParseModuleExportsDotAssign() {
	l.pos += 6
	revertPos := l.pos - 1
	ch := l.commentWhitespace()
	if ch == '.' {
		l.pos++
		ch = l.commentWhitespace()
		if ch == 'e' && l.strEq6(l.pos+1, 'x', 'p', 'o', 'r', 't', 's') {
			l.tryParseExportsDotAssign(true)
			return
		}
	}
	l.pos = revertPos
}

// tryParseExportsDotAssign attempts to parse exports.xxx or module.exports assignment
func (l *lexer) tryParseExportsDotAssign(assign bool) {
	l.pos += 7
	revertPos := l.pos - 1
	ch := l.commentWhitespace()

	switch ch {
	// exports.asdf
	case '.':
		l.pos++
		ch = l.commentWhitespace()
		startPos := l.pos
		if l.identifier(ch) {
			endPos := l.pos
			ch = l.commentWhitespace()
			if ch == '=' {
				l.addExport(startPos, endPos)
				return
			}
		}

	// exports['asdf']
	case '[':
		l.pos++
		ch = l.commentWhitespace()
		if ch == '\'' || ch == '"' {
			startPos := l.pos + 1 // Skip opening quote
			l.stringLiteral(ch)
			endPos := l.pos // Position of closing quote
			l.pos++
			ch = l.commentWhitespace()
			if ch != ']' {
				break
			}
			l.pos++
			ch = l.commentWhitespace()
			if ch != '=' {
				break
			}
			l.addExport(startPos, endPos)
		}

	// module.exports =
	case '=':
		if assign {
			l.clearReexports()
			l.pos++
			ch = l.commentWhitespace()
			l.hasDefault = true

			// { ... }
			if ch == '{' {
				l.tryParseLiteralExports()
				return
			}

			// require('...')
			if ch == 'r' {
				l.tryParseRequire(ExportAssign)
			}
		}
	}
	l.pos = revertPos
}

// tryParseLiteralExports attempts to parse module.exports = { ... }
func (l *lexer) tryParseLiteralExports() {
	revertPos := l.pos - 1

	for l.pos < l.end {
		l.pos++
		ch := l.commentWhitespace()
		startPos := l.pos

		if l.identifier(ch) {
			endPos := l.pos
			ch = l.commentWhitespace()
			if ch == ':' {
				l.pos++
				ch = l.commentWhitespace()
				// nothing more complex than identifier expressions for now
				if !l.identifier(ch) {
					l.pos = revertPos
					return
				}
				ch = l.charAt(l.pos)
			}
			l.addExport(startPos, endPos)
		} else if ch == '\'' || ch == '"' {
			startPos = l.pos + 1 // Skip opening quote
			l.stringLiteral(ch)
			endPos := l.pos // Position of closing quote
			l.pos++
			ch = l.commentWhitespace()
			if ch == ':' {
				l.pos++
				ch = l.commentWhitespace()
				// nothing more complex than identifier expressions for now
				if !l.identifier(ch) {
					l.pos = revertPos
					return
				}
				ch = l.charAt(l.pos)
				l.addExport(startPos, endPos)
			}
		} else if ch == '.' && l.strEq2(l.pos+1, '.', '.') {
			// Spread operator
			l.pos += 3
			if l.charAt(l.pos) == 'r' && l.tryParseRequire(ExportAssign) {
				l.pos++
			} else if !l.identifier(l.charAt(l.pos)) {
				l.pos = revertPos
				return
			}
			ch = l.commentWhitespace()
		} else {
			l.pos = revertPos
			return
		}

		if ch == '}' {
			return
		}

		if ch != ',' {
			l.pos = revertPos
			return
		}
	}
}

// readExportsOrModuleDotExports reads exports or module.exports
func (l *lexer) readExportsOrModuleDotExports(ch uint16) bool {
	revertPos := l.pos
	if ch == 'm' && l.strEq5(l.pos+1, 'o', 'd', 'u', 'l', 'e') {
		l.pos += 6
		ch = l.commentWhitespace()
		if ch != '.' {
			l.pos = revertPos
			return false
		}
		l.pos++
		ch = l.commentWhitespace()
	}
	if ch == 'e' && l.strEq6(l.pos+1, 'x', 'p', 'o', 'r', 't', 's') {
		l.pos += 7
		return true
	}
	l.pos = revertPos
	return false
}

// tryParseObjectDefineOrKeys attempts to parse Object.defineProperty or Object.keys patterns
func (l *lexer) tryParseObjectDefineOrKeys(keys bool) {
	l.pos += 6
	revertPos := l.pos - 1
	ch := l.commentWhitespace()

	if ch == '.' {
		l.pos++
		ch = l.commentWhitespace()
		if ch == 'd' && l.strEq13(l.pos+1, 'e', 'f', 'i', 'n', 'e', 'P', 'r', 'o', 'p', 'e', 'r', 't', 'y') {
			l.tryParseObjectDefineProperty()
			return
		} else if keys && ch == 'k' && l.strEq3(l.pos+1, 'e', 'y', 's') {
			l.tryParseObjectKeys()
			return
		}
	}
	l.pos = revertPos
}

// tryParseObjectDefineProperty parses Object.defineProperty(exports, 'name', {...})
func (l *lexer) tryParseObjectDefineProperty() {
	var exportStart, exportEnd, revertPos int

	if !l.scanObjectDefineProperty(&exportStart, &exportEnd, &revertPos) {
		if exportEnd > 0 {
			l.addUnsafeGetter(exportStart, exportEnd)
		}
		l.pos = revertPos
	}
}

// scanObjectDefineProperty contains the actual parsing logic.
// It returns true if a safe export was added, false otherwise.
func (l *lexer) scanObjectDefineProperty(exportStart, exportEnd, revertPos *int) bool {
	l.pos += 14
	*revertPos = l.pos - 1
	ch := l.commentWhitespace()
	if ch != '(' {
		return false
	}

	l.pos++
	ch = l.commentWhitespace()
	if !l.readExportsOrModuleDotExports(ch) {
		return false
	}

	ch = l.commentWhitespace()
	if ch != ',' {
		return false
	}

	l.pos++
	ch = l.commentWhitespace()
	if ch != '\'' && ch != '"' {
		return false
	}

	*exportStart = l.pos + 1 // Skip opening quote
	l.stringLiteral(ch)
	*exportEnd = l.pos // Position of closing quote
	l.pos++
	ch = l.commentWhitespace()
	if ch != ',' {
		return false
	}

	l.pos++
	ch = l.commentWhitespace()
	if ch != '{' {
		return false
	}

	l.pos++
	ch = l.commentWhitespace()

	// Check for optional enumerable: true (must be true, not false)
	if ch == 'e' {
		if !l.strEq9(l.pos+1, 'n', 'u', 'm', 'e', 'r', 'a', 'b', 'l', 'e') {
			return false
		}
		l.pos += 10
		ch = l.commentWhitespace()
		if ch != ':' {
			return false
		}
		l.pos++
		ch = l.commentWhitespace()
		// Must be true, not false - if false, this pattern fails
		if ch != 't' || !l.strEq3(l.pos+1, 'r', 'u', 'e') {
			return false
		}
		l.pos += 4
		ch = l.commentWhitespace()
		if ch != ',' {
			return false
		}
		l.pos++
		ch = l.commentWhitespace()
	}

	// Check for value: or get:
	if ch == 'v' {
		if !l.strEq4(l.pos+1, 'a', 'l', 'u', 'e') {
			return false
		}
		l.pos += 5
		ch = l.commentWhitespace()
		if ch != ':' {
			return false
		}
		l.addExport(*exportStart, *exportEnd)
		l.pos = *revertPos
		return true
	} else if ch == 'g' {
		if !l.strEq2(l.pos+1, 'e', 't') {
			return false
		}
		l.pos += 3
		ch = l.commentWhitespace()
		if ch == ':' {
			l.pos++
			ch = l.commentWhitespace()
			if ch != 'f' {
				return false
			}
			if !l.strEq7(l.pos+1, 'u', 'n', 'c', 't', 'i', 'o', 'n') {
				return false
			}
			l.pos += 8
			lastPos := l.pos
			ch = l.commentWhitespace()
			if ch != '(' && (lastPos == l.pos || !l.identifier(ch)) {
				return false
			}
			ch = l.commentWhitespace()
		}
		if ch != '(' {
			return false
		}
		l.pos++
		ch = l.commentWhitespace()
		if ch != ')' {
			return false
		}
		l.pos++
		ch = l.commentWhitespace()
		if ch != '{' {
			return false
		}
		l.pos++
		ch = l.commentWhitespace()
		if ch != 'r' {
			return false
		}
		if !l.strEq5(l.pos+1, 'e', 't', 'u', 'r', 'n') {
			return false
		}
		l.pos += 6
		ch = l.commentWhitespace()
		if !l.identifier(ch) {
			return false
		}
		ch = l.commentWhitespace()
		if ch == '.' {
			l.pos++
			ch = l.commentWhitespace()
			if !l.identifier(ch) {
				return false
			}
			ch = l.commentWhitespace()
		} else if ch == '[' {
			l.pos++
			ch = l.commentWhitespace()
			if ch == '\'' || ch == '"' {
				l.stringLiteral(ch)
			} else {
				return false
			}
			l.pos++
			ch = l.commentWhitespace()
			if ch != ']' {
				return false
			}
			l.pos++
			ch = l.commentWhitespace()
		}
		if ch == ';' {
			l.pos++
			ch = l.commentWhitespace()
		}
		if ch != '}' {
			return false
		}
		l.pos++
		ch = l.commentWhitespace()
		if ch == ',' {
			l.pos++
			ch = l.commentWhitespace()
		}
		if ch != '}' {
			return false
		}
		l.pos++
		ch = l.commentWhitespace()
		if ch != ')' {
			return false
		}
		l.addExport(*exportStart, *exportEnd)
		return true
	}

	return false
}

// tryParseObjectKeys parses Object.keys(x).forEach(...) patterns for reexports
func (l *lexer) tryParseObjectKeys() {
	parsed, matched, revertPos := l.scanObjectKeys()
	// - parse failed          -> rewind
	// - parse succeeded+match -> rewind
	// - parse succeeded+no match -> do NOT rewind
	if !parsed || matched {
		l.pos = revertPos
	}
}

func (l *lexer) scanObjectKeys() (parsed bool, matched bool, revertPos int) {
	l.pos += 4
	revertPos = l.pos - 1
	ch := l.commentWhitespace()
	if ch != '(' {
		return false, false, revertPos
	}

	l.pos++
	ch = l.commentWhitespace()
	idStart := l.pos
	if !l.identifier(ch) {
		return false, false, revertPos
	}
	idLen := l.pos - idStart
	ch = l.commentWhitespace()
	if ch != ')' {
		return false, false, revertPos
	}

	revertPos = l.pos
	l.pos++
	ch = l.commentWhitespace()
	if ch != '.' {
		return false, false, revertPos
	}
	l.pos++
	ch = l.commentWhitespace()
	if ch != 'f' || !l.strEq6(l.pos+1, 'o', 'r', 'E', 'a', 'c', 'h') {
		return false, false, revertPos
	}
	l.pos += 7
	ch = l.commentWhitespace()
	revertPos = l.pos - 1
	if ch != '(' {
		return false, false, revertPos
	}

	// At this point, the Object.keys(...).forEach( pattern has successfully parsed
	parsed = true

	// Check if this identifier matches a star export binding
	for i := range l.starExportStack {
		binding := &l.starExportStack[i]
		if binding.idEnd-binding.idStart == idLen {
			// Check if identifiers match
			match := true
			for j := 0; j < idLen; j++ {
				if l.charAt(idStart+j) != l.charAt(binding.idStart+j) {
					match = false
					break
				}
			}
			if match {
				matched = true
				l.addReexport(binding.specifierStart, binding.specifierEnd)
				return parsed, matched, revertPos
			}
		}
	}

	// parsed = true, matched = false: success but no star-binding match
	return parsed, matched, revertPos
}
