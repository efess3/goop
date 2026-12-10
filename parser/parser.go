package parser

import (
	"fmt"

	"github.com/efess3/goop/lexer"
)

type Parser struct {
	tokens []lexer.Token
	pos    int
}

func NewParser(tokens []lexer.Token) *Parser {
	return &Parser{
		tokens,
		0,
	}
}

func (p *Parser) current() lexer.Token {
	if p.pos < len(p.tokens) {
		return p.tokens[p.pos]
	} else {
		panic("Index out of bounds")
	}
}

func (p *Parser) expect(tok_type lexer.TokenType) bool {
	return p.current().Type == tok_type
}

func (p *Parser) advance() {
	if p.pos < len(p.tokens) {
		p.pos += 1
	} else {
		panic("No more tokens")
	}

}

func (p *Parser) backup() {
	if p.pos > 0 {
		p.pos -= 1
	} else {
		panic("Position is 0")
	}
}

func (p *Parser) peek() lexer.Token {
	if p.pos+1 < len(p.tokens) {
		return p.tokens[p.pos+1]
	}
	return lexer.Token{}
}

func (p *Parser) parseExpression(min_prec int) (Expression, error) {

	LEFT, err := p.parsePrimary()
	if err != nil {
		return nil, err
	}
	for {
		current_op_prec, ok := precedences[p.current().Type]
		if !ok || current_op_prec <= min_prec {
			break
		}

		op := p.current().Literal
		p.advance()

		RIGHT, err := p.parseExpression(current_op_prec)
		if err != nil {
			return nil, err
		}

		LEFT = &BinaryExpression{LEFT, op, RIGHT}

		fmt.Println()
	}
	return LEFT, nil
}

func (p *Parser) parsePrimary() (Expression, error) {
	switch p.current().Type {
	case lexer.NUMBER:
		v := &NumberLiteral{p.current().Literal}
		p.advance()
		return v, nil
	case lexer.STRING:
		v := &StringLiteral{p.current().Literal}
		p.advance()
		return v, nil
	case lexer.IDENT:
		v := &Identifier{p.current().Literal}
		p.advance()
		return v, nil
	case lexer.LPAREN:
		p.advance()
		expr, err := p.parseExpression(LOWEST)

		if err != nil {
			return nil, err
		}

		if !p.expect(lexer.RPAREN) {
			return nil, fmt.Errorf("expected ')', got %s", p.current().Translate())
		}
		p.advance()
		return expr, nil
	default:
		return nil, fmt.Errorf("Expected value, got %s", p.current().Translate())
	}
}

func (p *Parser) parseBeStatement() (*BeStatement, error) {
	p.advance() // advance from be -> IDENT

	if !p.expect(lexer.IDENT) {
		return nil, fmt.Errorf("expected identifier, got %s", p.current().Type)
	}

	name := p.current().Literal // IDENT name

	p.advance() // advance from IDENT -> '='

	if !p.expect(lexer.ASSIGN) {
		return nil, fmt.Errorf("expected '=', got %s", p.current().Type)
	}

	p.advance() // advance from '=' -> expression

	value, err := p.parseExpression(LOWEST)
	if err != nil {
		return nil, err
	}

	return &BeStatement{
		Name:  name,
		Value: value,
	}, nil
}
