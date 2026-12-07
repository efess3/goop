package main

import (
	"fmt"

	"github.com/efess3/goop/lexer"
)

func main() {
	input := `be x = 42 "hello \"goop\"" 3.14 0xFF ==`
	_, tokens := lexer.Lex("demo", input)

	for tok := range tokens {
		fmt.Printf("%-8s %q\n", tok.Translate(), tok.Literal)
	}
}
