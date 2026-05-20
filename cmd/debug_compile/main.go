package main

import (
	"fmt"
	"io/ioutil"
	"layman/compiler"
	"layman/lexer"
	"layman/parser"
	"os"
)

func main() {
	content, err := ioutil.ReadFile(os.Args[1])
	if err != nil {
		fmt.Println("Read error:", err)
		os.Exit(1)
	}
	fmt.Println("1. File read OK")

	l := lexer.NewLexer(string(content))
	tokens, err := l.Tokenize()
	if err != nil {
		fmt.Println("Lex error:", err)
		os.Exit(1)
	}
	fmt.Printf("2. Lexed %d tokens OK\n", len(tokens))

	p := parser.NewParser(tokens)
	ast, err := p.Parse()
	if err != nil {
		fmt.Println("Parse error:", err)
		os.Exit(1)
	}
	fmt.Printf("3. Parsed %d statements OK\n", len(ast.Statements))

	linker := compiler.NewLinker()
	linked, err := linker.Link(os.Args[1])
	if err != nil {
		fmt.Println("Link error:", err)
		os.Exit(1)
	}
	fmt.Printf("4. Linked %d statements OK\n", len(linked.Statements))
	_ = ast

	transpiler := compiler.NewTranspiler()
	goCode, err := transpiler.Transpile(linked)
	if err != nil {
		fmt.Println("Transpile error:", err)
		os.Exit(1)
	}
	fmt.Printf("5. Transpiled OK (%d bytes)\n", len(goCode))
	fmt.Println(goCode)
}
