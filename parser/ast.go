package parser

import "fmt"

type Statement interface {
	stmntNode()
}

type Expression interface {
	exprNode()
	String() string
}

type NumberLiteral struct {
	Value string
}

func (n *NumberLiteral) exprNode()      {}
func (n *NumberLiteral) String() string { return n.Value }

type StringLiteral struct {
	Value string
}

func (s *StringLiteral) exprNode()      {}
func (s *StringLiteral) String() string { return s.Value }

type Identifier struct {
	Name string
}

func (i *Identifier) exprNode()      {}
func (i *Identifier) String() string { return i.Name }

type BinaryExpression struct {
	LEFT     Expression
	Operator string
	RIGHT    Expression
}

func (b *BinaryExpression) exprNode() {}
func (b *BinaryExpression) String() string {
	return fmt.Sprintf("(%s %s %s)", b.LEFT.String(), b.Operator, b.RIGHT.String())
}

type BeStatement struct {
	Name  string
	Value Expression
}

func (s *BeStatement) stmntNode() {}
