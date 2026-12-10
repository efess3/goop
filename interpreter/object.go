package interpreter

import "fmt"

type Object interface {
	Type() string
	String() string
}

type Number struct {
	Value float64
}

type String struct {
	Value string
}

type Boolean struct {
	Value bool
}

type Null struct{}

func (n *Number) Type() string {
	return "NUMBER"
}

func (n *String) Type() string {
	return "STRING"
}

func (n *Boolean) Type() string {
	return "BOOLEAN"
}

func (n *Null) Type() string {
	return "NULL"
}

func (n *Number) String() string {
	return fmt.Sprintf("%g", n.Value)
}

func (s *String) String() string {
	return s.Value
}

func (b *Boolean) String() string {
	if b.Value {
		return "true"
	} else {
		return "false"
	}
}

func (n *Null) String() string {
	return "null"
}
