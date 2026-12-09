package lexer

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

type lexer struct {
	name   string     // used only for error reports
	input  string     // the string being scanend
	start  int        // start position of this Token
	pos    int        // current position in the input
	width  int        // width of the last rune read
	tokens chan Token // channel of scanned tokens
}

// recursive function type
type stateFn func(*lexer) stateFn

const eof rune = -1

func Lex(name, input string) (*lexer, chan Token) {
	l := &lexer{
		name:   name,
		input:  input,
		tokens: make(chan Token),
	}
	go l.run()
	return l, l.tokens
}

func (l *lexer) run() {
	for state := lexStart; state != nil; {
		state = state(l)
	}
	close(l.tokens)
}

// passes an item back to the client.
func (l *lexer) emit(t TokenType) {
	l.tokens <- Token{t, l.input[l.start:l.pos]}
	l.start = l.pos
}

// moves pos cursor by rune width
func (l *lexer) next() rune {
	if l.pos >= len(l.input) {
		l.width = 0
		return eof
	}
	r, w := utf8.DecodeRuneInString(l.input[l.pos:])
	l.width = w
	l.pos += l.width
	return r
}

// ignore skips over the pending input, for skipping spaces etc.
func (l *lexer) ignore() {
	l.start = l.pos
}

// steps back one rune
func (l *lexer) backup() {
	l.pos -= l.width
}

// peek returns but does not consume the next rune in the input. Used for checking what rune is coming next.
func (l *lexer) peek() rune {
	r := l.next()
	l.backup()
	return r
}

func isSpace(r rune) bool {
	return r == ' ' || r == '\t' || r == '\n' || r == '\r'
}

func isAlpha(r rune) bool {
	return unicode.IsLetter(r) || r == '_'
}

func isAlphaNumeric(r rune) bool {
	return isAlpha(r) || unicode.IsDigit(r)
}

func isOperator(r rune) bool {
	return r == '+' || r == '-' || r == '/' || r == '*' || r == '(' || r == ')'
}

func (l *lexer) errorf(format string, args ...any) stateFn {
	l.tokens <- Token{
		Type:    ERROR,
		Literal: fmt.Sprintf(format, args...),
	}
	return nil
}

// accept consumes the next rune if it's from valid set.
func (l *lexer) accept(valid string) bool {
	if strings.ContainsRune(valid, l.next()) {
		return true
	}
	l.backup()
	return false
}

// acceptRun consumes a run of runes from the valid set.
func (l *lexer) acceptRun(valid string) {
	for strings.ContainsRune(valid, l.next()) {
	}
	l.backup()
}

func lexNumber(l *lexer) stateFn {
	digits := "0123456789"

	if l.accept("0") && l.accept("xX") {
		digits = "0123456789abcdefABCDEF"
	}

	l.acceptRun(digits) // accept until digit

	if l.accept(".") {
		l.acceptRun(digits)
	}

	if l.accept("eE") {
		l.accept("+-")
		l.acceptRun("0123456789")
	}

	if isAlphaNumeric(l.peek()) {
		l.next()
		return l.errorf("bad number syntax: %q", l.input[l.start:l.pos])
	}

	l.emit(NUMBER)
	return lexStart
}

func lexQuote(l *lexer) stateFn {
	for {
		switch l.next() {
		case '\\':
			if r := l.next(); r != eof && r != '\n' {
				break
			}
			fallthrough
		case eof, '\n':
			return l.errorf("unterminated quoted string")
		case '"':
			l.emit(STRING)
			return lexStart
		}
	}
}

// func lexRawQuote(l *lexer) stateFn {

// }

func lexIdentifier(l *lexer) stateFn {
	for isAlphaNumeric(l.next()) {
	}
	l.backup()
	word := l.input[l.start:l.pos]
	if tokType, ok := Keywords[word]; ok {
		l.emit(tokType)
	} else {
		l.emit(IDENT)
	}
	return lexStart
}

func lexOperator(l *lexer) stateFn {
	switch r := l.next(); {
	case r == '+':
		l.emit(PLUS)
	case r == '-':
		l.emit(MINUS)
	case r == '/':
		l.emit(FSLASH)
	case r == '*':
		l.emit(AST)
	case r == '(':
		l.emit(LPAREN)
	case r == ')':
		l.emit(RPAREN)
	}
	return lexStart
}

func lexStart(l *lexer) stateFn {
	for {
		switch r := l.next(); {
		case r == eof:
			l.emit(EOF)
			return nil

		case isSpace(r):
			l.ignore()
		case r == '"':
			return lexQuote
		// case r == '`':
		// 	return lexRawQuote
		case r == '=':
			if l.accept("=") {
				l.emit(EQ)
			} else {
				l.emit(ASSIGN)
			}
		case isOperator(r):
			l.backup()
			return lexOperator

		case '0' <= r && r <= '9':
			l.backup()
			return lexNumber
		case isAlpha(r):
			l.backup()
			return lexIdentifier
		default:
			l.ignore()
		}

	}
}
