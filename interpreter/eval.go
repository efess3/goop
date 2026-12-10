package interpreter

import (
	"fmt"
	"strconv"

	"github.com/efess3/goop/parser"
)

func Eval(prg *parser.Program, env *Environment) {

	for _, stm := range prg.Statements {
		switch s := stm.(type) {
		case *parser.BeStatement:
			val, err := evalExpression(s.Value, env)
			if err != nil {
				panic(err)
			}

			env.Set(s.Name, val)
		}
	}
}

func evalExpression(expr parser.Expression, env *Environment) (Object, error) {
	switch e := expr.(type) {
	case *parser.NumberLiteral:
		v, err := strconv.ParseFloat(e.Value, 64)
		if err != nil {
			panic(err)
		}
		return &Number{Value: v}, nil
	case *parser.StringLiteral:
		return &String{Value: e.Value}, nil
	case *parser.Identifier:
		return env.Get(e.Name)
	case *parser.BinaryExpression:
		leftObj, err := evalExpression(e.LEFT, env)
		if err != nil {
			return nil, err
		}
		rightObj, err := evalExpression(e.RIGHT, env)
		if err != nil {
			return nil, err
		}

		left, okL := leftObj.(*Number)
		right, okR := rightObj.(*Number)
		if !okL || !okR {
			return nil, fmt.Errorf("cannot apply %s to %s and %s", e.Operator, leftObj.Type(), rightObj.Type())
		}

		switch e.Operator {
		case "+":
			return &Number{Value: left.Value + right.Value}, nil
		case "-":
			return &Number{Value: left.Value - right.Value}, nil
		case "*":
			return &Number{Value: left.Value * right.Value}, nil
		case "/":
			return &Number{Value: left.Value / right.Value}, nil
		default:
			return nil, fmt.Errorf("Uknown operatro: %s", e.Operator)
		}
	default:
		return nil, fmt.Errorf("Unknown expression: %s", e.String())
	}
}
