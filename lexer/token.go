package lexer

import "fmt"

type TokenType int

const (
	ERROR TokenType = iota
	IDENT
	NUMBER
	STRING
	ASSIGN
	PLUS
	MINUS
	AST
	FSLASH
	SEMI
	LPAREN
	RPAREN
	EQ
	BE
	EOF
)

// Token represents a token returned from the scanner
type Token struct {
	Type    TokenType
	Literal string
}

var Keywords = map[string]TokenType{
	"be": BE,
}

func (token Token) Translate() string {
	return fmt.Sprintf("%s", TokenTypeString(token.Type))
}

func TokenTypeString(t TokenType) string {
	switch t {
	case ERROR:
		return "ERROR"
	case IDENT:
		return "IDENT"
	case NUMBER:
		return "NUMBER"
	case STRING:
		return "STRING"
	case ASSIGN:
		return "ASSIGN"
	case PLUS:
		return "+"
	case MINUS:
		return "-"
	case AST:
		return "*"
	case FSLASH:
		return "/"
	case SEMI:
		return ";"
	case LPAREN:
		return "("
	case RPAREN:
		return ")"
	case EQ:
		return "=="
	case BE:
		return "BE"
	case EOF:
		return "EOF"
	default:
		return ""
	}
}
