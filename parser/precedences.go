package parser

import "github.com/efess3/goop/lexer"

const (
	LOWEST = iota
	EQUALS
	LESS_GREATER
	ADD_SUB
	MUL_DIV
)

var precedences = map[lexer.TokenType]int{
	lexer.PLUS:   ADD_SUB,
	lexer.MINUS:  ADD_SUB,
	lexer.AST:    MUL_DIV,
	lexer.FSLASH: MUL_DIV,
	lexer.EQ:     EQUALS,
}
