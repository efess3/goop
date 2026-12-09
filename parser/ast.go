package parser

type Statement interface {
	stmntNode()
}

type Expression interface {
	exprNode()
}

type NumberLiteral struct {
	Value string
}

func (n *NumberLiteral) exprNode() {}

type StringLiteral struct {
	Value string
}

func (s *StringLiteral) exprNode() {}

type Identifier struct {
	Name string
}

func (i *Identifier) exprNode() {}

type BinaryExpression struct {
	LEFT     Expression
	Operator string
	RIGHT    Expression
}

func (b *BinaryExpression) exprNode() {}

type BeStatement struct {
	Name  string
	Value Expression
}
