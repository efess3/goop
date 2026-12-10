package parser

import (
	"fmt"

	"github.com/efess3/goop/lexer"
)

type Program struct {
	Statements []Statement
}

func NewProgram() *Program {
	return &Program{
		Statements: make([]Statement, 0),
	}
}

func (p *Program) Add(st Statement) {
	p.Statements = append(p.Statements, st)
}

func (p *Parser) ParseProgram() (*Program, error) {
	pr := NewProgram()

	for {
		switch p.current().Type {
		case lexer.EOF:
			return pr, nil
		case lexer.BE:
			stmt, err := p.parseBeStatement()
			if err != nil {
				panic(err)
			}
			pr.Add(stmt)
		default:
			return nil, fmt.Errorf("unexpected token: %s (%q)", p.current().Translate(), p.current().Literal)
		}

	}
}
