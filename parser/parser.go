package parser

import (
	"fmt"
	"layman/lexer"
	"layman/plainerrors"
	"strconv"
)

type Parser struct {
	tokens []lexer.Token
	pos    int
}

func NewParser(tokens []lexer.Token) *Parser {
	return &Parser{
		tokens: tokens,
		pos:    0,
	}
}

func (p *Parser) currentToken() lexer.Token {
	if p.pos >= len(p.tokens) {
		return lexer.Token{Type: lexer.TokenType_EOF, Value: "", Line: 0, Column: 0}
	}
	return p.tokens[p.pos]
}

func (p *Parser) advance() lexer.Token {
	tok := p.currentToken()
	p.pos++
	return tok
}

func (p *Parser) peekToken() lexer.Token {
	if p.pos+1 >= len(p.tokens) {
		return lexer.Token{Type: lexer.TokenType_EOF, Value: "", Line: 0, Column: 0}
	}
	return p.tokens[p.pos+1]
}

func (p *Parser) match(tType lexer.TokenType) bool {
	if p.currentToken().Type == tType {
		p.advance()
		return true
	}
	return false
}

func (p *Parser) expect(tType lexer.TokenType, context string) lexer.Token {
	tok := p.currentToken()
	if tok.Type != tType {
		panic(plainerrors.Expect(plainerrors.PhraseForTokenType(string(tType)), context, tok.Line, tok.Value))
	}
	p.advance()
	return tok
}

func (p *Parser) Parse() (ast *ProgramNode, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%v", r)
		}
	}()

	statements := []Node{}
	for p.currentToken().Type != lexer.TokenType_EOF {
		if p.currentToken().Type == lexer.TokenType_NEWLINE {
			p.advance()
			continue
		}
		stmt := p.statement()
		statements = append(statements, stmt)

		// Expect newline or EOF
		if p.currentToken().Type != lexer.TokenType_EOF && p.currentToken().Type != lexer.TokenType_NEWLINE {
			tok := p.currentToken()
			return nil, fmt.Errorf("%s", plainerrors.NewlineAfterStatement(tok.Line, tok.Column, tok.Value))
		}
	}
	return &ProgramNode{Statements: statements}, nil
}

func (p *Parser) ParseExpression() (node Node, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%v", r)
		}
	}()
	return p.expression(), nil
}


func (p *Parser) statement() Node {
	tok := p.currentToken()

	switch tok.Type {
	case lexer.TokenType_SAY:
		p.advance()
		expr := p.expression()
		return &SayNode{Expr: expr}

	case lexer.TokenType_READ_FROM:
		p.advance() // Skip 'read from'
		filePath := p.expression()
		p.expect(lexer.TokenType_AS, "Expected 'into' (as) after file path in read statement")
		varTok := p.expect(lexer.TokenType_IDENTIFIER, "Expected variable name after 'into'")
		return &ReadFileNode{PathExpr: filePath, VarName: varTok.Value}

	case lexer.TokenType_WRITE:
		p.advance() // Skip 'write'
		content := p.expression()
		p.expect(lexer.TokenType_AS, "Expected 'into' (as) after content in write statement")
		filePath := p.expression()
		return &WriteFileNode{ContentExpr: content, PathExpr: filePath}

	case lexer.TokenType_ASK:
		p.advance()
		prompt := p.expression()
		p.expect(lexer.TokenType_AS, "Expected 'as' in ask statement")
		varTok := p.expect(lexer.TokenType_IDENTIFIER, "Expected variable name in ask statement")
		return &AskNode{PromptExpr: prompt, VariableName: varTok.Value}

	case lexer.TokenType_LET, lexer.TokenType_KEEP:
		p.advance()
		varTok := p.expect(lexer.TokenType_IDENTIFIER, "Expected variable name")
		nextTok := p.currentToken()
		if nextTok.Type == lexer.TokenType_BE || nextTok.Type == lexer.TokenType_AS || nextTok.Type == lexer.TokenType_TO {
			p.advance()
		} else {
			panic(plainerrors.Unexpected(nextTok.Line, nextTok.Value, "after the variable name, write to, be, or is"))
		}
		expr := p.expression()
		return &SetNode{Name: varTok.Value, ValueExpr: expr}

	case lexer.TokenType_IF:
		return p.ifStatement()

	case lexer.TokenType_REPEAT_WHILE, lexer.TokenType_KEEP_GOING_WHILE:
		p.advance()
		cond := p.expression()
		body := p.block()
		return &WhileNode{Condition: cond, Body: body}

	case lexer.TokenType_FOR_EVERY_NUMBER_FROM:
		p.advance()
		startExpr := p.expression()
		p.expect(lexer.TokenType_TO, "Expected 'to' after start value in for loop")
		endExpr := p.expression()
		p.expect(lexer.TokenType_AS, "Expected 'as' after end value in for loop")
		varTok := p.expect(lexer.TokenType_IDENTIFIER, "Expected variable name after 'as' in for loop")
		body := p.block()
		return &ForNode{
			StartExpr: startExpr,
			EndExpr:   endExpr,
			VarName:   varTok.Value,
			Body:      body,
		}

	case lexer.TokenType_TO:
		return p.functionDeclaration()

	case lexer.TokenType_RETURN:
		p.advance()
		expr := p.expression()
		return &ReturnNode{Expr: expr}

	case lexer.TokenType_PAUSE_FOR:
		p.advance()
		expr := p.expression()
		p.expect(lexer.TokenType_SECONDS, "Expected 'seconds' after pause duration")
		return &PauseNode{Expr: expr}

	case lexer.TokenType_WAIT_FOR:
		p.advance()
		taskTok := p.expect(lexer.TokenType_IDENTIFIER, "Expected task variable name after 'wait for'")
		return &WaitNode{TaskVarName: taskTok.Value}

	case lexer.TokenType_ADD:
		p.advance()
		val := p.expression()
		p.expect(lexer.TokenType_TO, "Expected 'to' inside add statement")
		listTok := p.expect(lexer.TokenType_IDENTIFIER, "Expected list variable name in add statement")
		return &AddNode{ValueExpr: val, ListName: listTok.Value}

	case lexer.TokenType_USE_EVERYTHING_FROM:
		p.advance()
		pathTok := p.expect(lexer.TokenType_STRING, "Expected module path as string after 'use everything from'")
		return &BringInNode{Path: pathTok.Value}

	case lexer.TokenType_USE:
		p.advance()
		items := []string{}
		itemTok := p.expect(lexer.TokenType_IDENTIFIER, "Expected identifier after 'use'")
		items = append(items, itemTok.Value)
		for p.match(lexer.TokenType_AND) {
			itemTok := p.expect(lexer.TokenType_IDENTIFIER, "Expected identifier after 'and'")
			items = append(items, itemTok.Value)
		}
		p.expect(lexer.TokenType_AS, "Expected 'from' (as) after items in use statement") // from / as
		pathTok := p.expect(lexer.TokenType_STRING, "Expected module path as string after 'from'")
		return &BorrowNode{Items: items, Path: pathTok.Value}

	case lexer.TokenType_TRY, lexer.TokenType_ATTEMPT:
		p.advance()
		tryStatements := []Node{}
		for p.currentToken().Type != lexer.TokenType_CATCH && p.currentToken().Type != lexer.TokenType_ON_ERROR_AS && p.currentToken().Type != lexer.TokenType_ON_ERROR && p.currentToken().Type != lexer.TokenType_EOF {
			if p.currentToken().Type == lexer.TokenType_NEWLINE {
				p.advance()
				continue
			}
			tryStatements = append(tryStatements, p.statement())
			p.match(lexer.TokenType_NEWLINE)
		}
		tryBlock := &ProgramNode{Statements: tryStatements}

		var errVar string
		if p.match(lexer.TokenType_CATCH) {
			// Backwards compatibility for old catch keyword
		} else if p.match(lexer.TokenType_ON_ERROR) {
			// No error variable
		} else {
			p.expect(lexer.TokenType_ON_ERROR_AS, "Expected 'on error as' after attempt block")
			errTok := p.expect(lexer.TokenType_IDENTIFIER, "Expected error variable name after 'on error as'")
			errVar = errTok.Value
		}
		catchBlock := p.block()
		return &TryCatchNode{TryBlock: tryBlock, ErrorVar: errVar, CatchBlock: catchBlock}

	case lexer.TokenType_VERIFY_THAT:
		p.advance()
		descTok := p.expect(lexer.TokenType_STRING, "Expected string description after 'verify that'")
		body := p.block()
		return &VerifyNode{Description: descTok.Value, Body: body}

	case lexer.TokenType_ENSURE:
		p.advance()
		expr := p.expression()
		return &EnsureNode{Expr: expr}

	case lexer.TokenType_STOP_REPEATING:
		p.advance()
		return &BreakNode{}

	case lexer.TokenType_SKIP_TO_NEXT:
		p.advance()
		return &ContinueNode{}

	case lexer.TokenType_CHECK:
		p.advance() // Skip 'check'
		expr := p.expression()
		p.match(lexer.TokenType_NEWLINE)

		cases := []InspectCase{}
		var defaultBranch *ProgramNode = nil

		for p.currentToken().Type != lexer.TokenType_END && p.currentToken().Type != lexer.TokenType_EOF {
			if p.currentToken().Type == lexer.TokenType_NEWLINE {
				p.advance()
				continue
			}

			if p.currentToken().Type == lexer.TokenType_IF_IT_IS {
				p.advance() // Skip 'if it is'
				valExpr := p.expression()
				p.expect(lexer.TokenType_THEN, "Expected 'then' after check option")
				p.match(lexer.TokenType_NEWLINE)

				bodyStatements := []Node{}
				for p.currentToken().Type != lexer.TokenType_IF_IT_IS &&
					p.currentToken().Type != lexer.TokenType_ELSE &&
					p.currentToken().Type != lexer.TokenType_END &&
					p.currentToken().Type != lexer.TokenType_EOF {
					if p.currentToken().Type == lexer.TokenType_NEWLINE {
						p.advance()
						continue
					}
					bodyStatements = append(bodyStatements, p.statement())
					p.match(lexer.TokenType_NEWLINE)
				}
				cases = append(cases, InspectCase{ValueExpr: valExpr, Body: &ProgramNode{Statements: bodyStatements}})

			} else if p.currentToken().Type == lexer.TokenType_ELSE {
				p.advance() // Skip 'else'
				p.match(lexer.TokenType_NEWLINE)

				bodyStatements := []Node{}
				for p.currentToken().Type != lexer.TokenType_END && p.currentToken().Type != lexer.TokenType_EOF {
					if p.currentToken().Type == lexer.TokenType_NEWLINE {
						p.advance()
						continue
					}
					bodyStatements = append(bodyStatements, p.statement())
					p.match(lexer.TokenType_NEWLINE)
				}
				defaultBranch = &ProgramNode{Statements: bodyStatements}

			} else {
				tok := p.currentToken()
				panic(plainerrors.Unexpected(tok.Line, tok.Value, "in a check block, use if it is ... then or else"))
			}
		}

		p.expect(lexer.TokenType_END, "Expected 'end' at the end of check statement")
		return &InspectNode{Expr: expr, Cases: cases, DefaultBranch: defaultBranch}

	case lexer.TokenType_INCREASE, lexer.TokenType_DECREASE:
		isInc := tok.Type == lexer.TokenType_INCREASE
		p.advance()
		varTok := p.expect(lexer.TokenType_IDENTIFIER, "Expected variable name after increase/decrease")
		p.expect(lexer.TokenType_BY, "Expected 'by' in increase/decrease statement")
		expr := p.expression()
		return &ModifyNode{Name: varTok.Value, IsInc: isInc, Expr: expr}
	}

	// Fetch statement: fetch from [expr] into [var]
	if tok.Type == lexer.TokenType_IDENTIFIER && tok.Value == "fetch" && p.peekToken().Value == "from" {
		p.advance() // fetch
		p.advance() // from
		url := p.expression()
		var payload Node
		if p.match(lexer.TokenType_USING) {
			payload = p.expression()
		}
		p.expect(lexer.TokenType_AS, "Expected 'as' (into) in fetch statement")
		varTok := p.expect(lexer.TokenType_IDENTIFIER, "Expected variable name in fetch statement")
		return &FetchNode{UrlExpr: url, PayloadExpr: payload, VarName: varTok.Value}
	}

	// Run terminal command: run [terminal] command [expr] getting output into [var]
	if tok.Type == lexer.TokenType_IDENTIFIER && tok.Value == "run" && (p.peekToken().Value == "terminal" || p.peekToken().Value == "command") {
		p.advance() // run
		if p.currentToken().Value == "terminal" {
			p.advance() // terminal
		}
		p.expect(lexer.TokenType_IDENTIFIER, "Expected 'command' inside run statement") // command
		cmdExpr := p.expression()
		p.expect(lexer.TokenType_LET, "Expected 'getting' (let) inside command statement") // let / getting
		p.expect(lexer.TokenType_BE, "Expected 'output' (be) inside command statement") // be / output
		p.expect(lexer.TokenType_AS, "Expected 'into' (as) inside command statement") // as / into
		varTok := p.expect(lexer.TokenType_IDENTIFIER, "Expected variable name in command statement")
		return &RunCommandNode{CommandExpr: cmdExpr, OutputVar: varTok.Value}
	}

	// Fallback to standalone expression or inline do call statement
	if tok.Type == lexer.TokenType_IDENTIFIER && (tok.Value == "do" || tok.Value == "execute") {
		p.advance() // Skip do / execute
		nameTok := p.expect(lexer.TokenType_IDENTIFIER, "Expected function name after 'do' or 'execute'")
		args := []Node{}
		if p.match(lexer.TokenType_USING) {
			args = append(args, p.expression())
			for p.match(lexer.TokenType_AND) {
				args = append(args, p.expression())
			}
		}
		
		if p.match(lexer.TokenType_IN_THE_BACKGROUND_AS) {
			taskTok := p.expect(lexer.TokenType_IDENTIFIER, "Expected task variable name after 'in background as'")
			return &BackgroundTaskNode{
				ActionNode:  &CallNode{Name: nameTok.Value, Args: args},
				TaskVarName: taskTok.Value,
			}
		}
		return &CallNode{Name: nameTok.Value, Args: args}
	}

	return p.expression()
}

func (p *Parser) ifStatement() Node {
	p.advance() // Skip if
	cond := p.expression()
	p.expect(lexer.TokenType_THEN, "Expected 'then' after if condition")

	thenStatements := []Node{}
	for p.currentToken().Type != lexer.TokenType_END && p.currentToken().Type != lexer.TokenType_ELSE && p.currentToken().Type != lexer.TokenType_EOF {
		if p.currentToken().Type == lexer.TokenType_NEWLINE {
			p.advance()
			continue
		}
		thenStatements = append(thenStatements, p.statement())
		p.match(lexer.TokenType_NEWLINE)
	}

	var elseBlock *ProgramNode
	if p.match(lexer.TokenType_ELSE) {
		elseStatements := []Node{}
		for p.currentToken().Type != lexer.TokenType_END && p.currentToken().Type != lexer.TokenType_EOF {
			if p.currentToken().Type == lexer.TokenType_NEWLINE {
				p.advance()
				continue
			}
			elseStatements = append(elseStatements, p.statement())
			p.match(lexer.TokenType_NEWLINE)
		}
		elseBlock = &ProgramNode{Statements: elseStatements}
	}

	p.expect(lexer.TokenType_END, "Expected 'end' at the end of if statement")
	return &IfNode{
		Condition:  cond,
		ThenBranch: &ProgramNode{Statements: thenStatements},
		ElseBranch: elseBlock,
	}
}

func (p *Parser) block() *ProgramNode {
	statements := []Node{}
	for p.currentToken().Type != lexer.TokenType_END && p.currentToken().Type != lexer.TokenType_EOF {
		if p.currentToken().Type == lexer.TokenType_NEWLINE {
			p.advance()
			continue
		}
		statements = append(statements, p.statement())
		p.match(lexer.TokenType_NEWLINE)
	}
	p.expect(lexer.TokenType_END, "Expected 'end' at the end of block")
	return &ProgramNode{Statements: statements}
}

func (p *Parser) functionDeclaration() Node {
	p.advance() // Skip to
	nameTok := p.expect(lexer.TokenType_IDENTIFIER, "Expected function name after 'to'")

	params := []FunctionParam{}
	if p.match(lexer.TokenType_USING) {
		pTok := p.expect(lexer.TokenType_IDENTIFIER, "Expected parameter name after 'using'")
		var def Node
		if p.match(lexer.TokenType_DEFAULTING_TO) {
			def = p.expression()
		}
		params = append(params, FunctionParam{Name: pTok.Value, DefaultExpr: def})

		for p.match(lexer.TokenType_AND) {
			pTok2 := p.expect(lexer.TokenType_IDENTIFIER, "Expected parameter name after 'and'")
			var def2 Node
			if p.match(lexer.TokenType_DEFAULTING_TO) {
				def2 = p.expression()
			}
			params = append(params, FunctionParam{Name: pTok2.Value, DefaultExpr: def2})
		}
	}

	body := p.block()
	return &FunctionDeclNode{
		Name:   nameTok.Value,
		Params: params,
		Body:   body,
	}
}

// Expressions parsing with exact precedence levels
func (p *Parser) expression() Node {
	return p.orExpr()
}

func (p *Parser) orExpr() Node {
	node := p.andExpr()
	for p.currentToken().Type == lexer.TokenType_OR {
		op := p.advance().Type
		right := p.andExpr()
		node = &BinaryOpNode{Left: node, Op: op, Right: right}
	}
	return node
}

func (p *Parser) andExpr() Node {
	node := p.comparisonExpr()
	for p.currentToken().Type == lexer.TokenType_AND {
		op := p.advance().Type
		right := p.comparisonExpr()
		node = &BinaryOpNode{Left: node, Op: op, Right: right}
	}
	return node
}

func (p *Parser) comparisonExpr() Node {
	node := p.additiveExpr()
outer:
	for {
		tType := p.currentToken().Type
		switch tType {
		case lexer.TokenType_IS_EQUAL_TO, lexer.TokenType_IS_NOT_EQUAL_TO, lexer.TokenType_IS_GREATER_THAN, lexer.TokenType_IS_LESS_THAN:
			op := p.advance().Type
			right := p.additiveExpr()
			node = &BinaryOpNode{Left: node, Op: op, Right: right}
		case lexer.TokenType_IS_A_NUMBER, lexer.TokenType_IS_A_TEXT, lexer.TokenType_IS_A_BOOLEAN, lexer.TokenType_IS_A_LIST, lexer.TokenType_IS_AN_OBJECT:
			op := p.advance().Type
			var checkType string
			switch op {
			case lexer.TokenType_IS_A_NUMBER:
				checkType = "number"
			case lexer.TokenType_IS_A_TEXT:
				checkType = "text"
			case lexer.TokenType_IS_A_BOOLEAN:
				checkType = "boolean"
			case lexer.TokenType_IS_A_LIST:
				checkType = "list"
			case lexer.TokenType_IS_AN_OBJECT:
				checkType = "object"
			}
			node = &TypeCheckNode{Expr: node, CheckType: checkType}
		default:
			break outer
		}
	}
	return node
}

func (p *Parser) additiveExpr() Node {
	node := p.multiplicativeExpr()
	for {
		tType := p.currentToken().Type
		if tType == lexer.TokenType_PLUS || tType == lexer.TokenType_MINUS {
			op := p.advance().Type
			right := p.multiplicativeExpr()
			node = &BinaryOpNode{Left: node, Op: op, Right: right}
		} else {
			break
		}
	}
	return node
}

func (p *Parser) multiplicativeExpr() Node {
	node := p.powerExpr()
	for {
		tType := p.currentToken().Type
		if tType == lexer.TokenType_TIMES || tType == lexer.TokenType_DIVIDED_BY || tType == lexer.TokenType_WHAT_REMAINS_FROM {
			op := p.advance().Type
			right := p.powerExpr()
			node = &BinaryOpNode{Left: node, Op: op, Right: right}
		} else {
			break
		}
	}
	return node
}

func (p *Parser) powerExpr() Node {
	node := p.unaryExpr()
	for p.currentToken().Type == lexer.TokenType_TO_THE_POWER_OF {
		op := p.advance().Type
		right := p.unaryExpr()
		node = &BinaryOpNode{Left: node, Op: op, Right: right}
	}
	return node
}

func (p *Parser) unaryExpr() Node {
	tType := p.currentToken().Type
	if tType == lexer.TokenType_MINUS {
		p.advance()
		expr := p.unaryExpr()
		return &UnaryOpNode{Op: tType, Expr: expr}
	}
	return p.primaryExpr()
}

func (p *Parser) primaryExpr() Node {
	node := p.basePrimaryExpr()
	for p.currentToken().Type == lexer.TokenType_APOSTROPHE_S {
		p.advance() // Skip 's
		keyTok := p.expect(lexer.TokenType_IDENTIFIER, "Expected key name after 's")
		node = &ObjectAccessNode{ObjExpr: node, KeyName: keyTok.Value}
	}
	return node
}

func (p *Parser) basePrimaryExpr() Node {
	tok := p.currentToken()

	switch tok.Type {
	case lexer.TokenType_NUMBER:
		p.advance()
		val, _ := strconv.ParseFloat(tok.Value, 64)
		return &LiteralNode{Value: val}

	case lexer.TokenType_STRING:
		p.advance()
		return &LiteralNode{Value: tok.Value}

	case lexer.TokenType_BOOLEAN:
		p.advance()
		return &LiteralNode{Value: tok.Value == "true"}

	case lexer.TokenType_EMPTY:
		p.advance()
		return &LiteralNode{Value: nil}

	case lexer.TokenType_IDENTIFIER:
		if tok.Value == "do" || tok.Value == "execute" {
			p.advance() // Skip do / execute
			nameTok := p.expect(lexer.TokenType_IDENTIFIER, "Expected function name after 'do' or 'execute'")
			args := []Node{}
			if p.match(lexer.TokenType_USING) {
				args = append(args, p.comparisonExpr())
				for p.match(lexer.TokenType_AND) {
					args = append(args, p.comparisonExpr())
				}
			}
			return &CallNode{Name: nameTok.Value, Args: args}
		}
		if tok.Value == "item" {
			p.advance() // item
			idx := p.expression()
			p.expect(lexer.TokenType_AS, "Expected 'from' (as) after index in list access") // from / as
			lst := p.expression()
			return &ListAccessNode{IndexExpr: idx, ListExpr: lst}
		}
		if tok.Value == "a" && p.peekToken().Value == "random" {
			p.advance() // a
			p.advance() // random
			p.expect(lexer.TokenType_IDENTIFIER, "Expected 'number' after 'a random'") // number
			p.expect(lexer.TokenType_IDENTIFIER, "Expected 'between' after 'a random number'") // between
			start := p.comparisonExpr()
			p.expect(lexer.TokenType_AND, "Expected 'and' after start duration in random")
			end := p.expression()
			return &RandomNode{StartExpr: start, EndExpr: end}
		}
		// Check for system time, system args keyword matches:
		if tok.Value == "system" && p.peekToken().Value == "arguments" {
			p.advance() // system
			p.advance() // arguments
			return &SystemArgsNode{}
		}
		if tok.Value == "system" && p.peekToken().Value == "time" {
			p.advance() // system
			p.advance() // time
			return &SystemTimeNode{}
		}

		if (tok.Value == "number" || tok.Value == "text" || tok.Value == "boolean" || tok.Value == "list" || tok.Value == "object" || tok.Value == "entity") && p.peekToken().Type == lexer.TokenType_AS {
			p.advance() // type name
			p.advance() // from (as)
			expr := p.expression()
			targetType := tok.Value
			if targetType == "entity" {
				targetType = "object"
			}
			return &CastNode{Expr: expr, TargetType: targetType}
		}

		p.advance()
		return &IdentifierNode{Name: tok.Value}

	case lexer.TokenType_A_LIST_CONTAINING:
		p.advance() // Skip 'a list containing'
		elems := []Node{}
		elems = append(elems, p.expression())
		for p.match(lexer.TokenType_COMMA) {
			elems = append(elems, p.expression())
		}
		return &ListNode{Elements: elems}

	case lexer.TokenType_AN_OBJECT_WHERE:
		p.advance() // Skip 'an object where'
		pairs := []KeyValuePair{}
		kTok := p.expect(lexer.TokenType_IDENTIFIER, "Expected property name in object literal")
		p.expect(lexer.TokenType_BE, "Expected 'be' (is) inside object literal") // is / be
		val := p.comparisonExpr()
		pairs = append(pairs, KeyValuePair{Key: kTok.Value, Value: val})

		for p.match(lexer.TokenType_AND) {
			kTok2 := p.expect(lexer.TokenType_IDENTIFIER, "Expected property name after 'and' in object literal")
			p.expect(lexer.TokenType_BE, "Expected 'be' (is) after property name")
			val2 := p.comparisonExpr()
			pairs = append(pairs, KeyValuePair{Key: kTok2.Value, Value: val2})
		}
		return &EntityNode{Pairs: pairs}

	case lexer.TokenType_AN_ENTITY_WITH:
		p.advance() // Skip 'an entity with'
		pairs := []KeyValuePair{}
		kTok := p.expect(lexer.TokenType_IDENTIFIER, "Expected property name in entity literal")
		val := p.comparisonExpr()
		pairs = append(pairs, KeyValuePair{Key: kTok.Value, Value: val})

		for p.match(lexer.TokenType_AND) {
			kTok2 := p.expect(lexer.TokenType_IDENTIFIER, "Expected property name after 'and' in entity literal")
			val2 := p.comparisonExpr()
			pairs = append(pairs, KeyValuePair{Key: kTok2.Value, Value: val2})
		}
		return &EntityNode{Pairs: pairs}


	case lexer.TokenType_SYSTEM_SECRETS:
		p.advance()
		return &SystemSecretsNode{}

	case lexer.TokenType_WHAT_REMAINS_FROM:
		p.advance() // Skip 'what remains from'
		left := p.powerExpr()
		p.expect(lexer.TokenType_DIVIDED_BY, "Expected 'divided by' in modulo expression")
		right := p.powerExpr()
		return &BinaryOpNode{Left: left, Op: lexer.TokenType_WHAT_REMAINS_FROM, Right: right}

	case lexer.TokenType_MAKE:
		p.advance() // Skip 'make'
		expr := p.expression()
		if p.currentToken().Value == "a" {
			p.advance()
		}
		targetTypeTok := p.expect(lexer.TokenType_IDENTIFIER, "Expected target type after make expression")
		return &CastNode{Expr: expr, TargetType: targetTypeTok.Value}

	case lexer.TokenType_THE_LENGTH_OF:
		p.advance()
		expr := p.expression()
		return &LengthNode{Expr: expr}

	case lexer.TokenType_THE_UPPERCASE_OF:
		p.advance()
		expr := p.expression()
		return &UppercaseNode{Expr: expr}

	case lexer.TokenType_REPLACE:
		p.advance() // Skip 'replace'
		target := p.expression()
		p.expect(lexer.TokenType_USING, "Expected 'with' (using) after target in replace expression")
		replacement := p.expression()
		p.expect(lexer.TokenType_INSIDE, "Expected 'inside' after replacement in replace expression")
		expr := p.expression()
		return &ReplaceNode{Target: target, Replacement: replacement, Expr: expr}

	case lexer.TokenType_ROUND:
		p.advance()
		expr := p.expression()
		return &RoundNode{Expr: expr}

	case lexer.TokenType_THE_POSITIVE_VERSION_OF:
		p.advance()
		expr := p.expression()
		return &AbsNode{Expr: expr}

	case lexer.TokenType_THE_CURRENT_SYSTEM_TIME:
		p.advance()
		return &SystemTimeNode{}

	case lexer.TokenType_JSON_PARSED_FROM:
		p.advance()
		expr := p.expression()
		return &JsonParseNode{Expr: expr}

	case lexer.TokenType_JSON_STRING_OF:
		p.advance()
		expr := p.expression()
		return &JsonStringNode{Expr: expr}

	case lexer.TokenType_LPAREN:
		p.advance()
		expr := p.expression()
		p.expect(lexer.TokenType_RPAREN, "Expected closing paren")
		return expr
	}

	panic(plainerrors.Unexpected(tok.Line, tok.Value, "this is not valid inside an expression"))
}
