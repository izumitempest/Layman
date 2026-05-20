package compiler

import (
	"fmt"
	"io/ioutil"
	"path/filepath"
	"reflect"
	"strings"
	"layman/lexer"
	"layman/parser"
)

// Linker handles recursive module parsing, topological sorting, and namespace mangling.
type Linker struct {
	modules map[string]*parser.ProgramNode
	deps    map[string][]string
}

func NewLinker() *Linker {
	return &Linker{
		modules: make(map[string]*parser.ProgramNode),
		deps:    make(map[string][]string),
	}
}

// Link parses the main file, recursively resolves imports, detects circular dependencies,
// mangles symbols, and returns a single merged AST.
func (lk *Linker) Link(mainPath string) (*parser.ProgramNode, error) {
	absMain, err := filepath.Abs(mainPath)
	if err != nil {
		return nil, fmt.Errorf("failed to get absolute path for %s: %w", mainPath, err)
	}

	// Step 1: Recursively parse all modules
	if err := lk.parseRecursive(absMain); err != nil {
		return nil, err
	}

	// Step 2: Topological sort with cycle detection
	order, err := lk.topologicalSort(absMain)
	if err != nil {
		return nil, err
	}

	// Step 3: Extract global symbols for each module
	fileSymbols := make(map[string]map[string]string) // file -> (originalName -> mangledName)
	for _, file := range order {
		fileSymbols[file] = make(map[string]string)
		ns := getNamespace(file)
		ast := lk.modules[file]
		for _, stmt := range ast.Statements {
			switch s := stmt.(type) {
			case *parser.SetNode:
				if file == absMain {
					fileSymbols[file][s.Name] = s.Name
				} else {
					fileSymbols[file][s.Name] = ns + "_" + s.Name
				}
			case *parser.FunctionDeclNode:
				if file == absMain {
					fileSymbols[file][s.Name] = s.Name
				} else {
					fileSymbols[file][s.Name] = ns + "_" + s.Name
				}
			}
		}
	}

	// Step 4: Rewrite ASTs using namespace mangling
	for _, file := range order {
		visibleSymbols := make(map[string]string)

		// A file's own global symbols are visible to it (and mangled if it is a module)
		for orig, mangled := range fileSymbols[file] {
			visibleSymbols[orig] = mangled
		}

		// Imported modules' symbols are visible to it
		dir := filepath.Dir(file)
		for _, stmt := range lk.modules[file].Statements {
			if bringIn, ok := stmt.(*parser.BringInNode); ok {
				absImp, _ := filepath.Abs(filepath.Join(dir, bringIn.Path))
				for orig, mangled := range fileSymbols[absImp] {
					if _, selfDeclared := fileSymbols[file][orig]; !selfDeclared {
						visibleSymbols[orig] = mangled
					}
				}
			} else if borrow, ok := stmt.(*parser.BorrowNode); ok {
				absImp, _ := filepath.Abs(filepath.Join(dir, borrow.Path))
				borrowSet := make(map[string]bool)
				for _, item := range borrow.Items {
					borrowSet[item] = true
				}
				for orig, mangled := range fileSymbols[absImp] {
					if borrowSet[orig] {
						if _, selfDeclared := fileSymbols[file][orig]; !selfDeclared {
							visibleSymbols[orig] = mangled
						}
					}
				}
			}
		}

		rewriteAST(lk.modules[file], visibleSymbols, make(map[string]bool))
	}

	// Step 5: Merge all statement lists in topological order
	mergedStatements := []parser.Node{}
	for _, file := range order {
		// Filter out BringInNodes since they are now resolved statically
		for _, stmt := range lk.modules[file].Statements {
			if _, isBringIn := stmt.(*parser.BringInNode); !isBringIn {
				mergedStatements = append(mergedStatements, stmt)
			}
		}
	}

	return &parser.ProgramNode{Statements: mergedStatements}, nil
}

func (lk *Linker) parseRecursive(absPath string) error {
	if _, parsed := lk.modules[absPath]; parsed {
		return nil
	}

	content, err := ioutil.ReadFile(absPath)
	if err != nil {
		return fmt.Errorf("Could not read file: %w", err)
	}

	l := lexer.NewLexer(string(content))
	tokens, err := l.Tokenize()
	if err != nil {
		return fmt.Errorf("Lexer error in %s: %w", absPath, err)
	}

	p := parser.NewParser(tokens)
	ast, err := p.Parse()
	if err != nil {
		return fmt.Errorf("Parser error in %s: %w", absPath, err)
	}

	lk.modules[absPath] = ast

	// Discover imports at the root level of the AST
	dir := filepath.Dir(absPath)
	for _, stmt := range ast.Statements {
		if bringIn, ok := stmt.(*parser.BringInNode); ok {
			impPath := filepath.Join(dir, bringIn.Path)
			absImp, err := filepath.Abs(impPath)
			if err != nil {
				return fmt.Errorf("failed to resolve import path %s in %s: %w", bringIn.Path, absPath, err)
			}

			lk.deps[absPath] = append(lk.deps[absPath], absImp)
			if err := lk.parseRecursive(absImp); err != nil {
				return err
			}
		} else if borrow, ok := stmt.(*parser.BorrowNode); ok {
			impPath := filepath.Join(dir, borrow.Path)
			absImp, err := filepath.Abs(impPath)
			if err != nil {
				return fmt.Errorf("failed to resolve borrow import path %s in %s: %w", borrow.Path, absPath, err)
			}

			lk.deps[absPath] = append(lk.deps[absPath], absImp)
			if err := lk.parseRecursive(absImp); err != nil {
				return err
			}
		}
	}

	return nil
}

func (lk *Linker) topologicalSort(mainPath string) ([]string, error) {
	var order []string
	visited := make(map[string]bool)
	visiting := make(map[string]bool)

	var visit func(string) error
	visit = func(node string) error {
		if visiting[node] {
			return fmt.Errorf("❌ Circular Dependency Detected: %s", filepath.Base(node))
		}
		if !visited[node] {
			visiting[node] = true
			for _, dep := range lk.deps[node] {
				if err := visit(dep); err != nil {
					return fmt.Errorf("%w -> %s", err, filepath.Base(node))
				}
			}
			visiting[node] = false
			visited[node] = true
			order = append(order, node)
		}
		return nil
	}

	if err := visit(mainPath); err != nil {
		return nil, err
	}
	return order, nil
}

func getNamespace(filePath string) string {
	base := filepath.Base(filePath)
	ext := filepath.Ext(filePath)
	ns := strings.TrimSuffix(base, ext)

	var clean []rune
	for _, r := range ns {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' {
			clean = append(clean, r)
		} else {
			clean = append(clean, '_')
		}
	}
	return string(clean)
}

func isNilNode(node parser.Node) bool {
	if node == nil {
		return true
	}
	v := reflect.ValueOf(node)
	return v.Kind() == reflect.Ptr && v.IsNil()
}

func rewriteAST(node parser.Node, globalSymbols map[string]string, localVars map[string]bool) {
	if isNilNode(node) {
		return
	}
	switch n := node.(type) {
	case *parser.ProgramNode:
		for _, stmt := range n.Statements {
			rewriteAST(stmt, globalSymbols, localVars)
		}
	case *parser.SetNode:
		if !localVars[n.Name] {
			if mangled, ok := globalSymbols[n.Name]; ok {
				n.Name = mangled
			}
		}
		rewriteAST(n.ValueExpr, globalSymbols, localVars)

	case *parser.SayNode:
		rewriteAST(n.Expr, globalSymbols, localVars)

	case *parser.AskNode:
		rewriteAST(n.PromptExpr, globalSymbols, localVars)
		if !localVars[n.VariableName] {
			if mangled, ok := globalSymbols[n.VariableName]; ok {
				n.VariableName = mangled
			}
		}

	case *parser.IdentifierNode:
		if !localVars[n.Name] {
			if mangled, ok := globalSymbols[n.Name]; ok {
				n.Name = mangled
			}
		}

	case *parser.CallNode:
		if !localVars[n.Name] {
			if mangled, ok := globalSymbols[n.Name]; ok {
				n.Name = mangled
			}
		}
		for _, arg := range n.Args {
			rewriteAST(arg, globalSymbols, localVars)
		}

	case *parser.FunctionDeclNode:
		if !localVars[n.Name] {
			if mangled, ok := globalSymbols[n.Name]; ok {
				n.Name = mangled
			}
		}
		for _, p := range n.Params {
			rewriteAST(p.DefaultExpr, globalSymbols, localVars)
		}
		nextLocals := make(map[string]bool)
		for k, v := range localVars {
			nextLocals[k] = v
		}
		for _, p := range n.Params {
			nextLocals[p.Name] = true
		}
		rewriteAST(n.Body, globalSymbols, nextLocals)

	case *parser.IfNode:
		rewriteAST(n.Condition, globalSymbols, localVars)
		rewriteAST(n.ThenBranch, globalSymbols, localVars)
		rewriteAST(n.ElseBranch, globalSymbols, localVars)

	case *parser.WhileNode:
		rewriteAST(n.Condition, globalSymbols, localVars)
		rewriteAST(n.Body, globalSymbols, localVars)

	case *parser.ForNode:
		rewriteAST(n.StartExpr, globalSymbols, localVars)
		rewriteAST(n.EndExpr, globalSymbols, localVars)
		nextLocals := make(map[string]bool)
		for k, v := range localVars {
			nextLocals[k] = v
		}
		nextLocals[n.VarName] = true
		rewriteAST(n.Body, globalSymbols, nextLocals)

	case *parser.ReturnNode:
		rewriteAST(n.Expr, globalSymbols, localVars)

	case *parser.BinaryOpNode:
		rewriteAST(n.Left, globalSymbols, localVars)
		rewriteAST(n.Right, globalSymbols, localVars)

	case *parser.UnaryOpNode:
		rewriteAST(n.Expr, globalSymbols, localVars)

	case *parser.ListNode:
		for _, elem := range n.Elements {
			rewriteAST(elem, globalSymbols, localVars)
		}

	case *parser.ListAccessNode:
		rewriteAST(n.IndexExpr, globalSymbols, localVars)
		rewriteAST(n.ListExpr, globalSymbols, localVars)

	case *parser.EntityNode:
		for _, pair := range n.Pairs {
			rewriteAST(pair.Value, globalSymbols, localVars)
		}

	case *parser.ObjectAccessNode:
		rewriteAST(n.ObjExpr, globalSymbols, localVars)

	case *parser.TryCatchNode:
		rewriteAST(n.TryBlock, globalSymbols, localVars)
		nextLocals := make(map[string]bool)
		for k, v := range localVars {
			nextLocals[k] = v
		}
		nextLocals[n.ErrorVar] = true
		rewriteAST(n.CatchBlock, globalSymbols, nextLocals)

	case *parser.InspectNode:
		rewriteAST(n.Expr, globalSymbols, localVars)
		for _, c := range n.Cases {
			rewriteAST(c.ValueExpr, globalSymbols, localVars)
			rewriteAST(c.Body, globalSymbols, localVars)
		}
		rewriteAST(n.DefaultBranch, globalSymbols, localVars)

	case *parser.VerifyNode:
		rewriteAST(n.Body, globalSymbols, localVars)

	case *parser.EnsureNode:
		rewriteAST(n.Expr, globalSymbols, localVars)

	case *parser.ModifyNode:
		if !localVars[n.Name] {
			if mangled, ok := globalSymbols[n.Name]; ok {
				n.Name = mangled
			}
		}
		rewriteAST(n.Expr, globalSymbols, localVars)

	case *parser.JsonParseNode:
		rewriteAST(n.Expr, globalSymbols, localVars)

	case *parser.JsonStringNode:
		rewriteAST(n.Expr, globalSymbols, localVars)

	case *parser.PauseNode:
		rewriteAST(n.Expr, globalSymbols, localVars)

	case *parser.RandomNode:
		rewriteAST(n.StartExpr, globalSymbols, localVars)
		rewriteAST(n.EndExpr, globalSymbols, localVars)

	case *parser.BackgroundTaskNode:
		rewriteAST(n.ActionNode, globalSymbols, localVars)
		if !localVars[n.TaskVarName] {
			if mangled, ok := globalSymbols[n.TaskVarName]; ok {
				n.TaskVarName = mangled
			}
		}

	case *parser.WaitNode:
		if !localVars[n.TaskVarName] {
			if mangled, ok := globalSymbols[n.TaskVarName]; ok {
				n.TaskVarName = mangled
			}
		}

	case *parser.RunCommandNode:
		rewriteAST(n.CommandExpr, globalSymbols, localVars)
		if !localVars[n.OutputVar] {
			if mangled, ok := globalSymbols[n.OutputVar]; ok {
				n.OutputVar = mangled
			}
		}

	case *parser.FetchNode:
		rewriteAST(n.UrlExpr, globalSymbols, localVars)
		rewriteAST(n.PayloadExpr, globalSymbols, localVars)
		if !localVars[n.VarName] {
			if mangled, ok := globalSymbols[n.VarName]; ok {
				n.VarName = mangled
			}
		}

	case *parser.AddNode:
		rewriteAST(n.ValueExpr, globalSymbols, localVars)
		if !localVars[n.ListName] {
			if mangled, ok := globalSymbols[n.ListName]; ok {
				n.ListName = mangled
			}
		}

	case *parser.CastNode:
		rewriteAST(n.Expr, globalSymbols, localVars)

	case *parser.TypeCheckNode:
		rewriteAST(n.Expr, globalSymbols, localVars)

	case *parser.LengthNode:
		rewriteAST(n.Expr, globalSymbols, localVars)

	case *parser.UppercaseNode:
		rewriteAST(n.Expr, globalSymbols, localVars)

	case *parser.ReplaceNode:
		rewriteAST(n.Target, globalSymbols, localVars)
		rewriteAST(n.Replacement, globalSymbols, localVars)
		rewriteAST(n.Expr, globalSymbols, localVars)

	case *parser.RoundNode:
		rewriteAST(n.Expr, globalSymbols, localVars)

	case *parser.AbsNode:
		rewriteAST(n.Expr, globalSymbols, localVars)

	case *parser.ReadFileNode:
		rewriteAST(n.PathExpr, globalSymbols, localVars)
		if !localVars[n.VarName] {
			if mangled, ok := globalSymbols[n.VarName]; ok {
				n.VarName = mangled
			}
		}

	case *parser.WriteFileNode:
		rewriteAST(n.ContentExpr, globalSymbols, localVars)
		rewriteAST(n.PathExpr, globalSymbols, localVars)
	}
}
