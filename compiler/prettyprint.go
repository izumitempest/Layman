package compiler

import (
	"fmt"
	"layman/lexer"
	"layman/parser"
	"strings"
)

// PrettyPrint formats a parsed program using Layman English style and block indentation.
func PrettyPrint(program *parser.ProgramNode) string {
	pp := &prettyPrinter{indent: 0}
	for i, stmt := range program.Statements {
		pp.printStmt(stmt)
		if i < len(program.Statements)-1 {
			pp.sb.WriteString("\n")
		}
	}
	return strings.TrimRight(pp.sb.String(), "\n")
}

type prettyPrinter struct {
	sb     strings.Builder
	indent int
}

func (pp *prettyPrinter) pad() {
	pp.sb.WriteString(strings.Repeat("    ", pp.indent))
}

func (pp *prettyPrinter) printProgram(prog *parser.ProgramNode) {
	for i, stmt := range prog.Statements {
		pp.printStmt(stmt)
		if i < len(prog.Statements)-1 {
			pp.sb.WriteString("\n")
		}
	}
}

func (pp *prettyPrinter) printBlock(prog *parser.ProgramNode) {
	pp.indent++
	for i, stmt := range prog.Statements {
		pp.printStmt(stmt)
		if i < len(prog.Statements)-1 {
			pp.sb.WriteString("\n")
		}
	}
	pp.indent--
}

func (pp *prettyPrinter) printStmt(node parser.Node) {
	pp.pad()
	switch n := node.(type) {
	case *parser.SayNode:
		pp.sb.WriteString("say ")
		pp.printExpr(n.Expr)
	case *parser.AskNode:
		pp.sb.WriteString("ask ")
		pp.printExpr(n.PromptExpr)
		pp.sb.WriteString(" as ")
		pp.sb.WriteString(n.VariableName)
	case *parser.SetNode:
		pp.sb.WriteString("set ")
		pp.sb.WriteString(n.Name)
		pp.sb.WriteString(" to ")
		pp.printExpr(n.ValueExpr)
	case *parser.IfNode:
		pp.sb.WriteString("if ")
		pp.printExpr(n.Condition)
		pp.sb.WriteString(" then")
		pp.sb.WriteString("\n")
		pp.printBlock(n.ThenBranch)
		if n.ElseBranch != nil && len(n.ElseBranch.Statements) > 0 {
			pp.sb.WriteString("\n")
			pp.pad()
			pp.sb.WriteString("otherwise\n")
			pp.printBlock(n.ElseBranch)
		}
		pp.sb.WriteString("\n")
		pp.pad()
		pp.sb.WriteString("finish")
	case *parser.WhileNode:
		pp.sb.WriteString("repeat while ")
		pp.printExpr(n.Condition)
		pp.sb.WriteString("\n")
		pp.printBlock(n.Body)
		pp.sb.WriteString("\n")
		pp.pad()
		pp.sb.WriteString("end")
	case *parser.ForNode:
		pp.sb.WriteString("for every number from ")
		pp.printExpr(n.StartExpr)
		pp.sb.WriteString(" to ")
		pp.printExpr(n.EndExpr)
		pp.sb.WriteString(" as ")
		pp.sb.WriteString(n.VarName)
		pp.sb.WriteString("\n")
		pp.printBlock(n.Body)
		pp.sb.WriteString("\n")
		pp.pad()
		pp.sb.WriteString("end")
	case *parser.FunctionDeclNode:
		pp.sb.WriteString("how to ")
		pp.sb.WriteString(n.Name)
		if len(n.Params) > 0 {
			pp.sb.WriteString(" with ")
			for i, param := range n.Params {
				if i > 0 {
					pp.sb.WriteString(" and ")
				}
				pp.sb.WriteString(param.Name)
				if param.DefaultExpr != nil {
					pp.sb.WriteString(" defaulting to ")
					pp.printExpr(param.DefaultExpr)
				}
			}
		}
		pp.sb.WriteString("\n")
		pp.printBlock(n.Body)
		pp.sb.WriteString("\n")
		pp.pad()
		pp.sb.WriteString("finish")
	case *parser.ReturnNode:
		pp.sb.WriteString("give back ")
		pp.printExpr(n.Expr)
	case *parser.CallNode:
		pp.sb.WriteString("execute ")
		pp.sb.WriteString(n.Name)
		if len(n.Args) > 0 {
			pp.sb.WriteString(" with ")
			for i, arg := range n.Args {
				if i > 0 {
					pp.sb.WriteString(" and ")
				}
				pp.printExpr(arg)
			}
		}
	case *parser.BreakNode:
		pp.sb.WriteString("stop repeating")
	case *parser.ContinueNode:
		pp.sb.WriteString("skip to next")
	case *parser.TryCatchNode:
		pp.sb.WriteString("attempt\n")
		pp.printBlock(n.TryBlock)
		pp.sb.WriteString("\n")
		pp.pad()
		pp.sb.WriteString("on error as ")
		pp.sb.WriteString(n.ErrorVar)
		pp.sb.WriteString("\n")
		pp.printBlock(n.CatchBlock)
		pp.sb.WriteString("\n")
		pp.pad()
		pp.sb.WriteString("end")
	case *parser.BringInNode:
		pp.sb.WriteString("use everything from ")
		pp.sb.WriteString(strconvQuote(n.Path))
	case *parser.FetchNode:
		pp.sb.WriteString("fetch from ")
		pp.printExpr(n.UrlExpr)
		if n.PayloadExpr != nil {
			pp.sb.WriteString(" with ")
			pp.printExpr(n.PayloadExpr)
		}
		pp.sb.WriteString(" into ")
		pp.sb.WriteString(n.VarName)
	case *parser.WaitNode:
		pp.sb.WriteString("wait for ")
		pp.sb.WriteString(n.TaskVarName)
	case *parser.PauseNode:
		pp.sb.WriteString("pause for ")
		pp.printExpr(n.Expr)
		pp.sb.WriteString(" seconds")
	case *parser.BackgroundTaskNode:
		if call, ok := n.ActionNode.(*parser.CallNode); ok {
			pp.indent++
			pp.pad()
			pp.sb.WriteString("execute ")
			pp.sb.WriteString(call.Name)
			if len(call.Args) > 0 {
				pp.sb.WriteString(" with ")
				for i, arg := range call.Args {
					if i > 0 {
						pp.sb.WriteString(" and ")
					}
					pp.printExpr(arg)
				}
			}
			pp.sb.WriteString(" in the background as ")
			pp.sb.WriteString(n.TaskVarName)
			pp.indent--
		}
	case *parser.ModifyNode:
		if n.IsInc {
			pp.sb.WriteString("increase ")
		} else {
			pp.sb.WriteString("decrease ")
		}
		pp.sb.WriteString(n.Name)
		pp.sb.WriteString(" by ")
		pp.printExpr(n.Expr)
	default:
		// Expression statement
		pp.printExpr(node)
	}
}

func (pp *prettyPrinter) printExpr(node parser.Node) {
	switch n := node.(type) {
	case *parser.LiteralNode:
		switch v := n.Value.(type) {
		case string:
			pp.sb.WriteString(strconvQuote(v))
		case float64:
			if v == float64(int64(v)) {
				pp.sb.WriteString(fmt.Sprintf("%.0f", v))
			} else {
				pp.sb.WriteString(fmt.Sprintf("%g", v))
			}
		case bool:
			if v {
				pp.sb.WriteString("true")
			} else {
				pp.sb.WriteString("false")
			}
		default:
			pp.sb.WriteString("nothing")
		}
	case *parser.IdentifierNode:
		pp.sb.WriteString(n.Name)
	case *parser.BinaryOpNode:
		needParen := needsParen(n)
		if needParen {
			pp.sb.WriteString("(")
		}
		pp.printExpr(n.Left)
		pp.sb.WriteString(" ")
		pp.sb.WriteString(opWord(n.Op))
		pp.sb.WriteString(" ")
		pp.printExpr(n.Right)
		if needParen {
			pp.sb.WriteString(")")
		}
	case *parser.UnaryOpNode:
		pp.sb.WriteString(opWord(n.Op))
		pp.sb.WriteString(" ")
		pp.printExpr(n.Expr)
	case *parser.CallNode:
		pp.sb.WriteString("execute ")
		pp.sb.WriteString(n.Name)
		if len(n.Args) > 0 {
			pp.sb.WriteString(" with ")
			for i, arg := range n.Args {
				if i > 0 {
					pp.sb.WriteString(" and ")
				}
				pp.printExpr(arg)
			}
		}
	case *parser.ListNode:
		pp.sb.WriteString("a list containing ")
		for i, el := range n.Elements {
			if i > 0 {
				pp.sb.WriteString(", ")
			}
			pp.printExpr(el)
		}
	case *parser.EntityNode:
		pp.sb.WriteString("an object where ")
		for i, pair := range n.Pairs {
			if i > 0 {
				pp.sb.WriteString(" and ")
			}
			pp.sb.WriteString(pair.Key)
			pp.sb.WriteString(" is ")
			pp.printExpr(pair.Value)
		}
	case *parser.ObjectAccessNode:
		pp.printExpr(n.ObjExpr)
		pp.sb.WriteString("'s ")
		pp.sb.WriteString(n.KeyName)
	case *parser.ListAccessNode:
		pp.sb.WriteString("item ")
		pp.printExpr(n.IndexExpr)
		pp.sb.WriteString(" of ")
		pp.printExpr(n.ListExpr)
	case *parser.JsonParseNode:
		pp.sb.WriteString("json parsed from ")
		pp.printExpr(n.Expr)
	case *parser.JsonStringNode:
		pp.sb.WriteString("json string of ")
		pp.printExpr(n.Expr)
	default:
		pp.sb.WriteString("nothing")
	}
}

func needsParen(n *parser.BinaryOpNode) bool {
	_, ok := n.Left.(*parser.BinaryOpNode)
	return ok
}

func opWord(op lexer.TokenType) string {
	switch op {
	case lexer.TokenType_PLUS:
		return "plus"
	case lexer.TokenType_MINUS:
		return "minus"
	case lexer.TokenType_TIMES:
		return "times"
	case lexer.TokenType_DIVIDED_BY:
		return "divided by"
	case lexer.TokenType_WHAT_REMAINS_FROM:
		return "what remains from"
	case lexer.TokenType_TO_THE_POWER_OF:
		return "to the power of"
	case lexer.TokenType_IS_EQUAL_TO:
		return "is equal to"
	case lexer.TokenType_IS_NOT_EQUAL_TO:
		return "is not equal to"
	case lexer.TokenType_IS_GREATER_THAN:
		return "is greater than"
	case lexer.TokenType_IS_LESS_THAN:
		return "is less than"
	case lexer.TokenType_AND:
		return "and"
	case lexer.TokenType_OR:
		return "or"
	default:
		return string(op)
	}
}

func strconvQuote(s string) string {
	return fmt.Sprintf("%q", s)
}
