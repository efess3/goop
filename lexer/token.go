package lexer

type TokenType string

const (
	ERROR  TokenType = "ERROR"
	IDENT  TokenType = "IDENT"
	NUMBER TokenType = "NUMBER"
	STRING TokenType = "STRING"
	ASSIGN TokenType = "ASSIGN"
	EQ     TokenType = "EQ"
	BE     TokenType = "BE"
	EOF    TokenType = "EOF"
)

// Token represents a token returned from the scanner
type Token struct {
	Type    TokenType
	Literal string
}

var Keywords = map[string]TokenType{
	"be": BE,
}
