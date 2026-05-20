package compiler

import (
	"fmt"
	"layman/lexer"
	"layman/parser"
	"strings"
)

// GO_PRELUDE: Static Go imports and prelude helper runtime functions
const GO_PRELUDE = `package main

import (
	"fmt"
	"time"
	"os"
	"strconv"
	"encoding/json"
	"math"
	"math/rand"
	"os/exec"
	"net/http"
	"io"
	"strings"
)

// Suppress unused import warnings statically
var (
	_ = time.Second
	_ = os.Args
	_ = math.Sin
	_ = rand.Int
	_ = exec.Command
	_ = http.Get
	_ = io.EOF
	_ = strings.ToUpper
)

// Dynamic plus operator for overloading number arithmetic, string concat, and list joins
func plus(a, b interface{}) interface{} {
	switch va := a.(type) {
	case float64:
		if vb, ok := b.(float64); ok {
			return va + vb
		}
	case string:
		if vb, ok := b.(string); ok {
			return va + vb
		}
		return va + fmt.Sprint(b)
	case []interface{}:
		if vb, ok := b.([]interface{}); ok {
			return append(va, vb...)
		}
	}
	panic(fmt.Sprintf("Invalid operands for plus: %T and %T", a, b))
}

// Dynamic subtraction
func minus(a, b interface{}) float64 {
	return a.(float64) - b.(float64)
}

// Dynamic multiplication
func times(a, b interface{}) float64 {
	return a.(float64) * b.(float64)
}

// Dynamic division
func divided_by(a, b interface{}) float64 {
	return a.(float64) / b.(float64)
}

// Modulo helper (true mathematical modulo)
func modulo(a, b interface{}) float64 {
	x := toFloat64(a)
	y := toFloat64(b)
	r := math.Mod(x, y)
	if (r < 0 && y > 0) || (r > 0 && y < 0) {
		r += y
	}
	return r
}

// Power helper
func power(a, b interface{}) float64 {
	return math.Pow(a.(float64), b.(float64))
}

// Safe property retriever for objects
func get(obj interface{}, key string) interface{} {
	if m, ok := obj.(map[string]interface{}); ok {
		return m[key]
	}
	panic(fmt.Sprintf("Cannot access property '%s' on non-object: %T", key, obj))
}

// Safe property setter for objects
func set_prop(obj interface{}, key string, val interface{}) {
	if m, ok := obj.(map[string]interface{}); ok {
		m[key] = val
		return
	}
	panic(fmt.Sprintf("Cannot set property '%s' on non-object: %T", key, obj))
}

// Safe index retriever for lists
func list_get(index interface{}, list interface{}) interface{} {
	idx := int(index.(float64)) - 1
	sl := list.([]interface{})
	if idx < 0 || idx >= len(sl) {
		panic("List index out of bounds")
	}
	return sl[idx]
}

// Append item to list helper
func list_add(list interface{}, val interface{}) []interface{} {
	if sl, ok := list.([]interface{}); ok {
		return append(sl, val)
	}
	panic(fmt.Sprintf("Cannot append item to non-list type: %T", list))
}

// Type checking helpers
func is_number(val interface{}) bool {
	_, ok := val.(float64)
	return ok
}

func is_text(val interface{}) bool {
	_, ok := val.(string)
	return ok
}

func is_boolean(val interface{}) bool {
	_, ok := val.(bool)
	return ok
}

func is_list(val interface{}) bool {
	_, ok := val.([]interface{})
	return ok
}

func is_object(val interface{}) bool {
	_, ok := val.(map[string]interface{})
	return ok
}

// Type casting helpers
func to_number(val interface{}) float64 {
	switch v := val.(type) {
	case float64:
		return v
	case string:
		f, err := strconv.ParseFloat(v, 64)
		if err != nil {
			panic("Cannot cast string to number: " + v)
		}
		return f
	case bool:
		if v {
			return 1.0
		}
		return 0.0
	}
	panic(fmt.Sprintf("Cannot cast to number: %T", val))
}

func to_text(val interface{}) string {
	switch v := val.(type) {
	case string:
		return v
	case float64:
		if v == float64(int(v)) {
			return strconv.Itoa(int(v))
		}
		return strconv.FormatFloat(v, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(v)
	case nil:
		return "empty"
	}
	return fmt.Sprintf("%v", val)
}

func to_boolean(val interface{}) bool {
	switch v := val.(type) {
	case bool:
		return v
	case float64:
		return v != 0
	case string:
		return v != "" && v != "false"
	case nil:
		return false
	}
	return true
}

// Stdlib builtins helpers
func list_len(val interface{}) float64 {
	if sl, ok := val.([]interface{}); ok {
		return float64(len(sl))
	}
	if s, ok := val.(string); ok {
		return float64(len(s))
	}
	panic(fmt.Sprintf("Cannot get length of non-list/non-string type: %T", val))
}

func to_upper(val interface{}) string {
	return strings.ToUpper(val.(string))
}

func str_replace(target, replacement, val interface{}) string {
	return strings.ReplaceAll(val.(string), target.(string), replacement.(string))
}

func math_round(val interface{}) float64 {
	return math.Round(val.(float64))
}

func math_abs(val interface{}) float64 {
	return math.Abs(val.(float64))
}

func read_file(path interface{}) string {
	bytes, err := os.ReadFile(path.(string))
	if err != nil {
		panic("Failed to read file: " + err.Error())
	}
	return string(bytes)
}

func write_file(content, path interface{}) {
	err := os.WriteFile(path.(string), []byte(content.(string)), 0644)
	if err != nil {
		panic("Failed to write file: " + err.Error())
	}
}

func negate(val interface{}) float64 {
	return -val.(float64)
}

// JSON parsing
func json_parse(jsonStr interface{}) interface{} {
	var result interface{}
	err := json.Unmarshal([]byte(jsonStr.(string)), &result)
	if err != nil {
		panic("JSON parse failed: " + err.Error())
	}
	return result
}

// JSON stringification
func json_string(val interface{}) string {
	bytes, err := json.Marshal(val)
	if err != nil {
		panic("JSON stringification failed: " + err.Error())
	}
	return string(bytes)
}

// Run Terminal Command helper
func run_command(cmdStr interface{}) map[string]interface{} {
	parts := strings.Fields(cmdStr.(string))
	if len(parts) == 0 {
		return map[string]interface{}{"stdout": "", "stderr": "Empty command", "exit_code": 1.0}
	}
	
	cmd := exec.Command(parts[0], parts[1:]...)
	stdoutBytes, errOut := cmd.Output()
	exitCode := 0.0
	
	var stderrStr string
	if errOut != nil {
		stderrStr = errOut.Error()
		if exitErr, ok := errOut.(*exec.ExitError); ok {
			exitCode = float64(exitErr.ExitCode())
		} else {
			exitCode = 1.0
		}
	}
	
	return map[string]interface{}{
		"stdout": string(stdoutBytes),
		"stderr": stderrStr,
		"exit_code": exitCode,
	}
}

// Fetch helper
func fetch(urlStr interface{}, options interface{}) map[string]interface{} {
	var req *http.Request
	var err error
	
	url := urlStr.(string)
	
	if options != nil {
		optMap := options.(map[string]interface{})
		method := "GET"
		if m, ok := optMap["method"]; ok {
			method = m.(string)
		}
		
		var body io.Reader
		if b, ok := optMap["body"]; ok {
			body = strings.NewReader(b.(string))
		}
		
		req, err = http.NewRequest(method, url, body)
		
		if headers, ok := optMap["headers"]; ok {
			for k, v := range headers.(map[string]interface{}) {
				req.Header.Set(k, v.(string))
			}
		}
	} else {
		req, err = http.NewRequest("GET", url, nil)
	}
	
	if err != nil {
		return map[string]interface{}{"status": 500.0, "body": err.Error(), "headers": map[string]interface{}{}}
	}
	
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return map[string]interface{}{"status": 500.0, "body": err.Error(), "headers": map[string]interface{}{}}
	}
	defer resp.Body.Close()
	
	bodyBytes, _ := io.ReadAll(resp.Body)
	respHeaders := map[string]interface{}{}
	for k, v := range resp.Header {
		respHeaders[k] = v[0]
	}
	
	return map[string]interface{}{
		"status": float64(resp.StatusCode),
		"body": string(bodyBytes),
		"headers": respHeaders,
	}
}

// Convert system arguments
func get_args() []interface{} {
	args := []interface{}{}
	for _, arg := range os.Args[1:] {
		args = append(args, arg)
	}
	return args
}

// Convert system secrets (env vars)
func get_secrets() map[string]string {
	secrets := make(map[string]string)
	for _, env := range os.Environ() {
		parts := strings.SplitN(env, "=", 2)
		if len(parts) == 2 {
			secrets[parts[0]] = parts[1]
		}
	}
	return secrets
}

// Convert any type to string representation without reflection overhead for basic types
func to_str(v interface{}) string {
	if v == nil {
		return "nothing"
	}
	switch val := v.(type) {
	case string:
		return val
	case float64:
		return strconv.FormatFloat(val, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(val)
	default:
		return fmt.Sprintf("%v", val)
	}
}

// Pause helper
func pause(sec interface{}) {
	var duration time.Duration
	switch s := sec.(type) {
	case float64:
		duration = time.Duration(s * float64(time.Second))
	case int:
		duration = time.Duration(s) * time.Second
	default:
		panic(fmt.Sprintf("Invalid duration type: %T", sec))
	}
	time.Sleep(duration)
}

// Truthiness helper
func isTrue(val interface{}) bool {
	if val == nil {
		return false
	}
	if b, ok := val.(bool); ok {
		return b
	}
	return true
}

// Variable modification helper
func modify(val interface{}, op string, amount interface{}) interface{} {
	var v float64
	switch typedVal := val.(type) {
	case float64:
		v = typedVal
	case int:
		v = float64(typedVal)
	default:
		panic(fmt.Sprintf("Invalid type for variable modification: %T", val))
	}

	var amt float64
	switch typedAmt := amount.(type) {
	case float64:
		amt = typedAmt
	case int:
		amt = float64(typedAmt)
	default:
		panic(fmt.Sprintf("Invalid type for modification amount: %T", amount))
	}

	if op == "+" {
		return v + amt
	}
	return v - amt
}

func toFloat64(val interface{}) float64 {
	switch v := val.(type) {
	case float64:
		return v
	case int:
		return float64(v)
	default:
		panic(fmt.Sprintf("Cannot convert %T to float64", val))
	}
}

func asFloat64(val interface{}) float64 {
	if f, ok := val.(float64); ok {
		return f
	}
	panic(fmt.Sprintf("DVN Runtime Type Error: expected number, got %T", val))
}

func asString(val interface{}) string {
	if s, ok := val.(string); ok {
		return s
	}
	panic(fmt.Sprintf("DVN Runtime Type Error: expected text, got %T", val))
}

func asBool(val interface{}) bool {
	if b, ok := val.(bool); ok {
		return b
	}
	panic(fmt.Sprintf("DVN Runtime Type Error: expected boolean, got %T", val))
}
`

// TypeInferrer: Static compile-time type validation pass
type TypeInferrer struct {
	Environment map[string]string
}

// VisitBorrowNode implements [parser.Visitor].
func (ti *TypeInferrer) VisitBorrowNode(n *parser.BorrowNode) interface{} {
	return nil
}

func NewTypeInferrer() *TypeInferrer {
	return &TypeInferrer{
		Environment: make(map[string]string),
	}
}

func (ti *TypeInferrer) Infer(node parser.Node) error {
	defer func() {
		if r := recover(); r != nil {
			// Catch internal panic errors
		}
	}()
	node.Accept(ti)
	return nil
}

func (ti *TypeInferrer) VisitProgramNode(n *parser.ProgramNode) interface{} {
	for _, stmt := range n.Statements {
		stmt.Accept(ti)
	}
	return nil
}

func (ti *TypeInferrer) VisitSetNode(n *parser.SetNode) interface{} {
	exprType := n.ValueExpr.Accept(ti).(string)
	if currentType, ok := ti.Environment[n.Name]; ok {
		if currentType != exprType {
			panic(fmt.Sprintf("Static Type Conflict: Inferred variable '%s' (%s) cannot be reassigned a value of type %s", n.Name, currentType, exprType))
		}
	} else {
		ti.Environment[n.Name] = exprType
	}
	return nil
}

func (ti *TypeInferrer) VisitSayNode(n *parser.SayNode) interface{} {
	n.Expr.Accept(ti)
	return nil
}

func (ti *TypeInferrer) VisitAskNode(n *parser.AskNode) interface{} {
	n.PromptExpr.Accept(ti)
	ti.Environment[n.VariableName] = "string"
	return nil
}

func (ti *TypeInferrer) VisitListNode(n *parser.ListNode) interface{} {
	for _, el := range n.Elements {
		el.Accept(ti)
	}
	return "[]interface{}"
}

func (ti *TypeInferrer) VisitListAccessNode(n *parser.ListAccessNode) interface{} {
	n.IndexExpr.Accept(ti)
	n.ListExpr.Accept(ti)
	return "interface{}"
}

func (ti *TypeInferrer) VisitEntityNode(n *parser.EntityNode) interface{} {
	for _, pair := range n.Pairs {
		pair.Value.Accept(ti)
	}
	return "map[string]interface{}"
}

func (ti *TypeInferrer) VisitObjectAccessNode(n *parser.ObjectAccessNode) interface{} {
	n.ObjExpr.Accept(ti)
	return "interface{}"
}

func (ti *TypeInferrer) VisitIfNode(n *parser.IfNode) interface{} {
	n.Condition.Accept(ti)
	n.ThenBranch.Accept(ti)
	if n.ElseBranch != nil {
		n.ElseBranch.Accept(ti)
	}
	return nil
}

func (ti *TypeInferrer) VisitInspectNode(n *parser.InspectNode) interface{} {
	n.Expr.Accept(ti)
	for _, c := range n.Cases {
		c.ValueExpr.Accept(ti)
		c.Body.Accept(ti)
	}
	if n.DefaultBranch != nil {
		n.DefaultBranch.Accept(ti)
	}
	return nil
}

func (ti *TypeInferrer) VisitWhileNode(n *parser.WhileNode) interface{} {
	n.Condition.Accept(ti)
	n.Body.Accept(ti)
	return nil
}

func (ti *TypeInferrer) VisitForNode(n *parser.ForNode) interface{} {
	n.StartExpr.Accept(ti)
	n.EndExpr.Accept(ti)
	ti.Environment[n.VarName] = "float64"
	n.Body.Accept(ti)
	return nil
}

func (ti *TypeInferrer) VisitFunctionDeclNode(n *parser.FunctionDeclNode) interface{} {
	// Function closures
	ti.Environment[n.Name] = "func"
	for _, param := range n.Params {
		ti.Environment[param.Name] = "interface{}"
	}
	n.Body.Accept(ti)
	return nil
}

func (ti *TypeInferrer) VisitReturnNode(n *parser.ReturnNode) interface{} {
	return n.Expr.Accept(ti)
}

func (ti *TypeInferrer) VisitCallNode(n *parser.CallNode) interface{} {
	for _, arg := range n.Args {
		arg.Accept(ti)
	}
	return "interface{}"
}

func (ti *TypeInferrer) VisitBinaryOpNode(n *parser.BinaryOpNode) interface{} {
	leftT := n.Left.Accept(ti).(string)
	rightT := n.Right.Accept(ti).(string)

	if n.Op == lexer.TokenType_PLUS {
		if leftT == "float64" && rightT == "float64" {
			return "float64"
		}
		if leftT == "string" || rightT == "string" {
			return "string"
		}
		return "interface{}"
	}

	if n.Op == lexer.TokenType_MINUS || n.Op == lexer.TokenType_TIMES || n.Op == lexer.TokenType_DIVIDED_BY || n.Op == lexer.TokenType_WHAT_REMAINS_FROM || n.Op == lexer.TokenType_TO_THE_POWER_OF {
		return "float64"
	}

	if n.Op == lexer.TokenType_AND || n.Op == lexer.TokenType_OR || n.Op == lexer.TokenType_IS_EQUAL_TO || n.Op == lexer.TokenType_IS_NOT_EQUAL_TO || n.Op == lexer.TokenType_IS_GREATER_THAN || n.Op == lexer.TokenType_IS_LESS_THAN {
		return "bool"
	}

	return "interface{}"
}

func (ti *TypeInferrer) VisitUnaryOpNode(n *parser.UnaryOpNode) interface{} {
	return n.Expr.Accept(ti)
}

func (ti *TypeInferrer) VisitLiteralNode(n *parser.LiteralNode) interface{} {
	switch n.Value.(type) {
	case float64:
		return "float64"
	case string:
		return "string"
	case bool:
		return "bool"
	}
	return "interface{}"
}

func (ti *TypeInferrer) VisitIdentifierNode(n *parser.IdentifierNode) interface{} {
	if t, ok := ti.Environment[n.Name]; ok {
		return t
	}
	return "interface{}"
}

func (ti *TypeInferrer) VisitTryCatchNode(n *parser.TryCatchNode) interface{} {
	n.TryBlock.Accept(ti)
	if n.ErrorVar != "" {
		ti.Environment[n.ErrorVar] = "string"
	}
	n.CatchBlock.Accept(ti)
	return nil
}

func (ti *TypeInferrer) VisitVerifyNode(n *parser.VerifyNode) interface{} {
	n.Body.Accept(ti)
	return nil
}

func (ti *TypeInferrer) VisitEnsureNode(n *parser.EnsureNode) interface{} {
	n.Expr.Accept(ti)
	return nil
}

func (ti *TypeInferrer) VisitBreakNode(n *parser.BreakNode) interface{} {
	return nil
}

func (ti *TypeInferrer) VisitContinueNode(n *parser.ContinueNode) interface{} {
	return nil
}

func (ti *TypeInferrer) VisitModifyNode(n *parser.ModifyNode) interface{} {
	n.Expr.Accept(ti)
	ti.Environment[n.Name] = "float64"
	return nil
}

func (ti *TypeInferrer) VisitAddNode(n *parser.AddNode) interface{} {
	n.ValueExpr.Accept(ti)
	return nil
}

func (ti *TypeInferrer) VisitCastNode(n *parser.CastNode) interface{} {
	n.Expr.Accept(ti)
	switch n.TargetType {
	case "number":
		return "float64"
	case "text":
		return "string"
	case "boolean":
		return "bool"
	}
	return "interface{}"
}

func (ti *TypeInferrer) VisitTypeCheckNode(n *parser.TypeCheckNode) interface{} {
	n.Expr.Accept(ti)
	return "bool"
}

func (ti *TypeInferrer) VisitLengthNode(n *parser.LengthNode) interface{} {
	n.Expr.Accept(ti)
	return "float64"
}

func (ti *TypeInferrer) VisitUppercaseNode(n *parser.UppercaseNode) interface{} {
	n.Expr.Accept(ti)
	return "string"
}

func (ti *TypeInferrer) VisitReplaceNode(n *parser.ReplaceNode) interface{} {
	n.Target.Accept(ti)
	n.Replacement.Accept(ti)
	n.Expr.Accept(ti)
	return "string"
}

func (ti *TypeInferrer) VisitRoundNode(n *parser.RoundNode) interface{} {
	n.Expr.Accept(ti)
	return "float64"
}

func (ti *TypeInferrer) VisitAbsNode(n *parser.AbsNode) interface{} {
	n.Expr.Accept(ti)
	return "float64"
}

func (ti *TypeInferrer) VisitReadFileNode(n *parser.ReadFileNode) interface{} {
	n.PathExpr.Accept(ti)
	ti.Environment[n.VarName] = "string"
	return nil
}

func (ti *TypeInferrer) VisitWriteFileNode(n *parser.WriteFileNode) interface{} {
	n.ContentExpr.Accept(ti)
	n.PathExpr.Accept(ti)
	return nil
}

func (ti *TypeInferrer) VisitSystemArgsNode(n *parser.SystemArgsNode) interface{} {
	return "[]interface{}"
}

func (ti *TypeInferrer) VisitSystemTimeNode(n *parser.SystemTimeNode) interface{} {
	return "float64"
}

func (ti *TypeInferrer) VisitSystemSecretsNode(n *parser.SystemSecretsNode) interface{} {
	return "map[string]interface{}"
}

func (ti *TypeInferrer) VisitRunCommandNode(n *parser.RunCommandNode) interface{} {
	n.CommandExpr.Accept(ti)
	ti.Environment[n.OutputVar] = "map[string]interface{}"
	return nil
}

func (ti *TypeInferrer) VisitFetchNode(n *parser.FetchNode) interface{} {
	n.UrlExpr.Accept(ti)
	if n.PayloadExpr != nil {
		n.PayloadExpr.Accept(ti)
	}
	ti.Environment[n.VarName] = "map[string]interface{}"
	return nil
}

func (ti *TypeInferrer) VisitBackgroundTaskNode(n *parser.BackgroundTaskNode) interface{} {
	n.ActionNode.Accept(ti)
	ti.Environment[n.TaskVarName] = "chan interface{}"
	return nil
}

func (ti *TypeInferrer) VisitWaitNode(n *parser.WaitNode) interface{} {
	ti.Environment[n.TaskVarName] = "interface{}"
	return nil
}

func (ti *TypeInferrer) VisitJsonParseNode(n *parser.JsonParseNode) interface{} {
	n.Expr.Accept(ti)
	return "interface{}"
}

func (ti *TypeInferrer) VisitJsonStringNode(n *parser.JsonStringNode) interface{} {
	n.Expr.Accept(ti)
	return "string"
}

func (ti *TypeInferrer) VisitPauseNode(n *parser.PauseNode) interface{} {
	n.Expr.Accept(ti)
	return nil
}

func (ti *TypeInferrer) VisitRandomNode(n *parser.RandomNode) interface{} {
	n.StartExpr.Accept(ti)
	n.EndExpr.Accept(ti)
	return "float64"
}

func (ti *TypeInferrer) VisitBringInNode(n *parser.BringInNode) interface{} {
	return nil
}

type TranspilerScope struct {
	Declared []string
}

// Transpiler: Go Code Generator using hyper-efficient strings.Builder
type Transpiler struct {
	builder      *strings.Builder
	funcsBuilder *strings.Builder
	indentVal    int
	declaredVars map[string]bool
	functions    map[string]*parser.FunctionDeclNode
	inferrer     *TypeInferrer
	scopes       []*TranspilerScope
	varUsed      map[string]bool
}

// VisitBorrowNode implements [parser.Visitor].
func (t *Transpiler) VisitBorrowNode(n *parser.BorrowNode) interface{} {
	return nil
}

func NewTranspiler() *Transpiler {
	return &Transpiler{
		builder:      &strings.Builder{},
		funcsBuilder: &strings.Builder{},
		declaredVars: make(map[string]bool),
		functions:    make(map[string]*parser.FunctionDeclNode),
		varUsed:      make(map[string]bool),
	}
}

func (t *Transpiler) indent() string {
	return strings.Repeat("\t", t.indentVal)
}

func (t *Transpiler) Transpile(node parser.Node) (out string, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("❌ Structured Compiler Error: Unexpected AST validation panic: %v", r)
		}
	}()

	// Run TypeInference validation first
	ti := NewTypeInferrer()
	if err := ti.Infer(node); err != nil {
		return "", err
	}
	t.inferrer = ti
	t.collectFunctions(node)

	t.indentVal = 1
	node.Accept(t)

	// Assemble final Go source with package-level functions outside main block
	var finalBuilder strings.Builder
	finalBuilder.WriteString(GO_PRELUDE)
	finalBuilder.WriteString("\n\n")
	finalBuilder.WriteString(t.funcsBuilder.String())
	finalBuilder.WriteString("\nfunc main() {\n")
	finalBuilder.WriteString(t.builder.String())
	finalBuilder.WriteString("}\n")

	return finalBuilder.String(), nil
}

func (t *Transpiler) collectFunctions(node parser.Node) {
	if node == nil {
		return
	}
	switch n := node.(type) {
	case *parser.ProgramNode:
		for _, stmt := range n.Statements {
			t.collectFunctions(stmt)
		}
	case *parser.FunctionDeclNode:
		t.functions[n.Name] = n
		t.collectFunctions(n.Body)
	case *parser.IfNode:
		t.collectFunctions(n.ThenBranch)
		if n.ElseBranch != nil {
			t.collectFunctions(n.ElseBranch)
		}
	case *parser.WhileNode:
		t.collectFunctions(n.Body)
	case *parser.ForNode:
		t.collectFunctions(n.Body)
	case *parser.TryCatchNode:
		t.collectFunctions(n.TryBlock)
		t.collectFunctions(n.CatchBlock)
	}
}

func (t *Transpiler) getValAsType(node parser.Node, nodeStr string, targetType string) string {
	inferredType := "interface{}"
	if t.inferrer != nil && node != nil {
		if tName, ok := node.Accept(t.inferrer).(string); ok {
			inferredType = tName
		}
	}
	if inferredType == targetType {
		return nodeStr
	}
	switch targetType {
	case "float64":
		return fmt.Sprintf("asFloat64(%s)", nodeStr)
	case "string":
		return fmt.Sprintf("asString(%s)", nodeStr)
	case "bool":
		return fmt.Sprintf("asBool(%s)", nodeStr)
	}
	return fmt.Sprintf("%s.(%s)", nodeStr, targetType)
}

func (t *Transpiler) pushScope() {
	t.scopes = append(t.scopes, &TranspilerScope{Declared: []string{}})
}

func (t *Transpiler) popScope() {
	if len(t.scopes) == 0 {
		return
	}
	scope := t.scopes[len(t.scopes)-1]
	t.scopes = t.scopes[:len(t.scopes)-1]

	for _, name := range scope.Declared {
		if !t.varUsed[name] {
			t.builder.WriteString(t.indent() + fmt.Sprintf("_ = %s\n", name))
		}
	}
}

func (t *Transpiler) declareVar(name string) {
	t.declaredVars[name] = true
	if len(t.scopes) > 0 {
		t.scopes[len(t.scopes)-1].Declared = append(t.scopes[len(t.scopes)-1].Declared, name)
	}
}

func (t *Transpiler) VisitProgramNode(n *parser.ProgramNode) interface{} {
	t.pushScope()
	for _, stmt := range n.Statements {
		res := stmt.Accept(t)
		if str, ok := res.(string); ok && str != "" {
			t.builder.WriteString(t.indent() + str + "\n")
		}
	}
	t.popScope()
	return nil
}

func (t *Transpiler) VisitSetNode(n *parser.SetNode) interface{} {
	valStr := n.ValueExpr.Accept(t).(string)
	t.builder.WriteString(t.indent())
	if t.declaredVars[n.Name] {
		t.builder.WriteString(fmt.Sprintf("%s = %s\n", n.Name, valStr))
	} else {
		t.declareVar(n.Name)
		if valStr == "nil" {
			t.builder.WriteString(fmt.Sprintf("%s := interface{}(nil)\n", n.Name))
		} else {
			t.builder.WriteString(fmt.Sprintf("%s := %s\n", n.Name, valStr))
		}
	}
	return nil
}

func (t *Transpiler) VisitSayNode(n *parser.SayNode) interface{} {
	exprStr := n.Expr.Accept(t).(string)
	t.builder.WriteString(t.indent() + fmt.Sprintf("fmt.Println(%s)\n", exprStr))
	return nil
}

func (t *Transpiler) VisitAskNode(n *parser.AskNode) interface{} {
	promptStr := n.PromptExpr.Accept(t).(string)
	t.builder.WriteString(t.indent() + fmt.Sprintf("fmt.Println(%s)\n", promptStr))
	t.builder.WriteString(t.indent())
	if t.declaredVars[n.VariableName] {
		t.builder.WriteString(fmt.Sprintf("fmt.Scanln(&%s)\n", n.VariableName))
	} else {
		t.declareVar(n.VariableName)
		t.builder.WriteString(fmt.Sprintf("var %s string\n", n.VariableName))
		t.builder.WriteString(t.indent() + fmt.Sprintf("fmt.Scanln(&%s)\n", n.VariableName))
	}
	return nil
}

func (t *Transpiler) VisitIfNode(n *parser.IfNode) interface{} {
	condStr := n.Condition.Accept(t).(string)
	t.builder.WriteString(t.indent() + fmt.Sprintf("if %s {\n", condStr))
	t.indentVal++
	t.pushScope()
	n.ThenBranch.Accept(t)
	t.popScope()
	t.indentVal--

	if n.ElseBranch != nil {
		t.builder.WriteString(t.indent() + "} else {\n")
		t.indentVal++
		t.pushScope()
		n.ElseBranch.Accept(t)
		t.popScope()
		t.indentVal--
	}
	t.builder.WriteString(t.indent() + "}\n")
	return nil
}

func (t *Transpiler) VisitInspectNode(n *parser.InspectNode) interface{} {
	exprStr := n.Expr.Accept(t).(string)
	t.builder.WriteString(t.indent() + fmt.Sprintf("switch %s {\n", exprStr))
	for _, c := range n.Cases {
		valStr := c.ValueExpr.Accept(t).(string)
		t.builder.WriteString(t.indent() + fmt.Sprintf("case %s:\n", valStr))
		t.indentVal++
		t.pushScope()
		c.Body.Accept(t)
		t.popScope()
		t.indentVal--
	}
	if n.DefaultBranch != nil {
		t.builder.WriteString(t.indent() + "default:\n")
		t.indentVal++
		t.pushScope()
		n.DefaultBranch.Accept(t)
		t.popScope()
		t.indentVal--
	}
	t.builder.WriteString(t.indent() + "}\n")
	return nil
}

func (t *Transpiler) VisitWhileNode(n *parser.WhileNode) interface{} {
	condStr := n.Condition.Accept(t).(string)
	t.builder.WriteString(t.indent() + fmt.Sprintf("for %s {\n", condStr))
	t.indentVal++
	t.pushScope()
	n.Body.Accept(t)
	t.popScope()
	t.indentVal--
	t.builder.WriteString(t.indent() + "}\n")
	return nil
}

func (t *Transpiler) VisitForNode(n *parser.ForNode) interface{} {
	startStr := n.StartExpr.Accept(t).(string)
	endStr := n.EndExpr.Accept(t).(string)

	t.builder.WriteString(t.indent())
	t.builder.WriteString(fmt.Sprintf("for %s := %s; %s <= %s; %s++ {\n", n.VarName, startStr, n.VarName, endStr, n.VarName))
	t.indentVal++
	t.pushScope()
	t.declareVar(n.VarName)
	n.Body.Accept(t)
	t.popScope()
	t.indentVal--
	t.builder.WriteString(t.indent() + "}\n")
	return nil
}

func (t *Transpiler) VisitFunctionDeclNode(n *parser.FunctionDeclNode) interface{} {
	// Temporarily redirect builder output to funcsBuilder to define at package level
	oldBuilder := t.builder
	t.builder = t.funcsBuilder
	oldIndent := t.indentVal
	t.indentVal = 0

	paramNames := []string{}
	for _, param := range n.Params {
		paramNames = append(paramNames, param.Name)
	}

	sig := ""
	if len(paramNames) > 0 {
		sig = strings.Join(paramNames, ", ") + " interface{}"
	}
	t.builder.WriteString(t.indent() + fmt.Sprintf("func %s(%s) interface{} {\n", n.Name, sig))
	t.indentVal++

	// Function scope variables tracking
	oldVars := make(map[string]bool)
	for k, v := range t.declaredVars {
		oldVars[k] = v
	}

	t.pushScope()
	for _, param := range n.Params {
		t.declareVar(param.Name)
	}

	n.Body.Accept(t)
	t.popScope()

	// Restore parent scopes
	t.declaredVars = oldVars
	t.builder.WriteString(t.indent() + "return nil\n")
	t.indentVal--
	t.builder.WriteString(t.indent() + "}\n\n")

	// Restore builder output and indentation level
	t.funcsBuilder = t.builder
	t.builder = oldBuilder
	t.indentVal = oldIndent

	t.declaredVars[n.Name] = true
	return nil
}

func (t *Transpiler) VisitReturnNode(n *parser.ReturnNode) interface{} {
	exprStr := n.Expr.Accept(t).(string)
	t.builder.WriteString(t.indent() + fmt.Sprintf("return %s\n", exprStr))
	return nil
}

func (t *Transpiler) VisitRunCommandNode(n *parser.RunCommandNode) interface{} {
	cmdStr := n.CommandExpr.Accept(t).(string)
	t.builder.WriteString(t.indent())
	if t.declaredVars[n.OutputVar] {
		t.builder.WriteString(fmt.Sprintf("%s = run_command(%s)\n", n.OutputVar, cmdStr))
	} else {
		t.declareVar(n.OutputVar)
		t.builder.WriteString(fmt.Sprintf("%s := run_command(%s)\n", n.OutputVar, cmdStr))
	}
	return nil
}

func (t *Transpiler) VisitFetchNode(n *parser.FetchNode) interface{} {
	urlStr := n.UrlExpr.Accept(t).(string)
	payloadStr := "nil"
	if n.PayloadExpr != nil {
		payloadStr = n.PayloadExpr.Accept(t).(string)
	}

	t.builder.WriteString(t.indent())
	if t.declaredVars[n.VarName] {
		t.builder.WriteString(fmt.Sprintf("%s = fetch(%s, %s)\n", n.VarName, urlStr, payloadStr))
	} else {
		t.declareVar(n.VarName)
		t.builder.WriteString(fmt.Sprintf("%s := fetch(%s, %s)\n", n.VarName, urlStr, payloadStr))
	}
	return nil
}

func (t *Transpiler) VisitBackgroundTaskNode(n *parser.BackgroundTaskNode) interface{} {
	chanName := fmt.Sprintf("%s_chan", n.TaskVarName)
	t.builder.WriteString(t.indent() + fmt.Sprintf("%s := make(chan interface{}, 1)\n", chanName))
	t.builder.WriteString(t.indent() + "go func() {\n")
	t.indentVal++

	actionStr := n.ActionNode.Accept(t).(string)
	t.builder.WriteString(t.indent() + fmt.Sprintf("%s <- %s\n", chanName, actionStr))
	t.builder.WriteString(t.indent() + fmt.Sprintf("close(%s)\n", chanName))
	t.indentVal--
	t.builder.WriteString(t.indent() + "}()\n")
	return nil
}

func (t *Transpiler) VisitWaitNode(n *parser.WaitNode) interface{} {
	chanName := fmt.Sprintf("%s_chan", n.TaskVarName)
	t.builder.WriteString(t.indent())
	if t.declaredVars[n.TaskVarName] {
		t.builder.WriteString(fmt.Sprintf("%s = <-%s\n", n.TaskVarName, chanName))
	} else {
		t.declareVar(n.TaskVarName)
		t.builder.WriteString(fmt.Sprintf("%s := <-%s\n", n.TaskVarName, chanName))
	}
	return nil
}

func (t *Transpiler) VisitPauseNode(n *parser.PauseNode) interface{} {
	exprStr := n.Expr.Accept(t).(string)
	t.builder.WriteString(t.indent() + fmt.Sprintf("pause(%s)\n", exprStr))
	return nil
}

func (t *Transpiler) VisitRandomNode(n *parser.RandomNode) interface{} {
	startStr := n.StartExpr.Accept(t).(string)
	endStr := n.EndExpr.Accept(t).(string)
	return fmt.Sprintf("(rand.Float64() * (toFloat64(%s) - toFloat64(%s)) + toFloat64(%s))", endStr, startStr, startStr)
}

func (t *Transpiler) VisitTryCatchNode(n *parser.TryCatchNode) interface{} {
	t.builder.WriteString(t.indent() + "func() {\n")
	t.builder.WriteString(t.indent() + "\tdefer func() {\n")
	t.builder.WriteString(t.indent() + "\t\tif r := recover(); r != nil {\n")
	t.indentVal += 3
	t.pushScope()
	if n.ErrorVar != "" {
		t.declareVar(n.ErrorVar)
		t.builder.WriteString(t.indent() + fmt.Sprintf("%s := fmt.Sprintf(\"%%v\", r)\n", n.ErrorVar))
	}
	n.CatchBlock.Accept(t)
	t.popScope()
	t.indentVal -= 3
	t.builder.WriteString(t.indent() + "\t\t}\n")
	t.builder.WriteString(t.indent() + "\t}()\n")
	t.indentVal++
	t.pushScope()
	n.TryBlock.Accept(t)
	t.popScope()
	t.indentVal--
	t.builder.WriteString(t.indent() + "}()\n")
	return nil
}

func (t *Transpiler) VisitVerifyNode(n *parser.VerifyNode) interface{} {
	t.builder.WriteString(t.indent() + fmt.Sprintf("fmt.Printf(\"=== RUN   %%s\\n\", %q)\n", n.Description))
	t.builder.WriteString(t.indent() + "func() {\n")
	t.indentVal++
	t.builder.WriteString(t.indent() + "defer func() {\n")
	t.builder.WriteString(t.indent() + "\tif r := recover(); r != nil {\n")
	t.builder.WriteString(t.indent() + "\t\tfmt.Printf(\"--- FAIL: %%s (%%v)\\n\", " + fmt.Sprintf("%q", n.Description) + ", r)\n")
	t.builder.WriteString(t.indent() + "\t}\n")
	t.builder.WriteString(t.indent() + "}()\n")
	n.Body.Accept(t)
	t.builder.WriteString(t.indent() + fmt.Sprintf("fmt.Printf(\"--- PASS: %%s\\n\", %q)\n", n.Description))
	t.indentVal--
	t.builder.WriteString(t.indent() + "}()\n")
	return nil
}

func (t *Transpiler) VisitEnsureNode(n *parser.EnsureNode) interface{} {
	exprStr := n.Expr.Accept(t).(string)
	t.builder.WriteString(t.indent() + fmt.Sprintf("if !isTrue(%s) {\n", exprStr))
	t.builder.WriteString(t.indent() + "\tpanic(\"assertion failed\")\n")
	t.builder.WriteString(t.indent() + "}\n")
	return nil
}

func (t *Transpiler) VisitBreakNode(n *parser.BreakNode) interface{} {
	t.builder.WriteString(t.indent() + "break\n")
	return nil
}

func (t *Transpiler) VisitContinueNode(n *parser.ContinueNode) interface{} {
	t.builder.WriteString(t.indent() + "continue\n")
	return nil
}

func (t *Transpiler) VisitModifyNode(n *parser.ModifyNode) interface{} {
	exprStr := n.Expr.Accept(t).(string)
	op := "+"
	if !n.IsInc {
		op = "-"
	}
	t.builder.WriteString(t.indent() + fmt.Sprintf("%s = modify(%s, %q, %s).(float64)\n", n.Name, n.Name, op, exprStr))
	return nil
}

func (t *Transpiler) VisitAddNode(n *parser.AddNode) interface{} {
	valStr := n.ValueExpr.Accept(t).(string)
	t.builder.WriteString(t.indent() + fmt.Sprintf("%s = list_add(%s, %s)\n", n.ListName, n.ListName, valStr))
	return nil
}

func (t *Transpiler) VisitCastNode(n *parser.CastNode) interface{} {
	exprStr := n.Expr.Accept(t).(string)
	switch n.TargetType {
	case "number":
		return fmt.Sprintf("to_number(%s)", exprStr)
	case "text":
		return fmt.Sprintf("to_text(%s)", exprStr)
	case "boolean":
		return fmt.Sprintf("to_boolean(%s)", exprStr)
	}
	return exprStr
}

func (t *Transpiler) VisitTypeCheckNode(n *parser.TypeCheckNode) interface{} {
	exprStr := n.Expr.Accept(t).(string)
	return fmt.Sprintf("is_%s(%s)", n.CheckType, exprStr)
}

func (t *Transpiler) VisitLengthNode(n *parser.LengthNode) interface{} {
	exprStr := n.Expr.Accept(t).(string)
	return fmt.Sprintf("list_len(%s)", exprStr)
}

func (t *Transpiler) VisitUppercaseNode(n *parser.UppercaseNode) interface{} {
	exprStr := n.Expr.Accept(t).(string)
	return fmt.Sprintf("to_upper(%s)", exprStr)
}

func (t *Transpiler) VisitReplaceNode(n *parser.ReplaceNode) interface{} {
	targetStr := n.Target.Accept(t).(string)
	replacementStr := n.Replacement.Accept(t).(string)
	exprStr := n.Expr.Accept(t).(string)
	return fmt.Sprintf("str_replace(%s, %s, %s)", targetStr, replacementStr, exprStr)
}

func (t *Transpiler) VisitRoundNode(n *parser.RoundNode) interface{} {
	exprStr := n.Expr.Accept(t).(string)
	return fmt.Sprintf("math_round(%s)", exprStr)
}

func (t *Transpiler) VisitAbsNode(n *parser.AbsNode) interface{} {
	exprStr := n.Expr.Accept(t).(string)
	return fmt.Sprintf("math_abs(%s)", exprStr)
}

func (t *Transpiler) VisitReadFileNode(n *parser.ReadFileNode) interface{} {
	pathStr := n.PathExpr.Accept(t).(string)
	t.builder.WriteString(t.indent())
	if t.declaredVars[n.VarName] {
		t.builder.WriteString(fmt.Sprintf("%s = read_file(%s)\n", n.VarName, pathStr))
	} else {
		t.declareVar(n.VarName)
		t.builder.WriteString(fmt.Sprintf("%s := read_file(%s)\n", n.VarName, pathStr))
	}
	return nil
}

func (t *Transpiler) VisitWriteFileNode(n *parser.WriteFileNode) interface{} {
	contentStr := n.ContentExpr.Accept(t).(string)
	pathStr := n.PathExpr.Accept(t).(string)
	t.builder.WriteString(t.indent() + fmt.Sprintf("write_file(%s, %s)\n", contentStr, pathStr))
	return nil
}

func (t *Transpiler) VisitLiteralNode(n *parser.LiteralNode) interface{} {
	switch v := n.Value.(type) {
	case string:
		if !strings.Contains(v, "{") {
			cleanVal := strings.ReplaceAll(v, "\"", "\\\"")
			return fmt.Sprintf(`"%s"`, cleanVal)
		}

		var parts []string
		var args []string
		var argNodes []parser.Node
		runes := []rune(v)
		inBrace := false
		var currentPart []rune
		var currentExpr []rune

		for i := 0; i < len(runes); i++ {
			r := runes[i]
			if r == '{' && !inBrace {
				inBrace = true
				if len(currentPart) > 0 {
					parts = append(parts, strings.ReplaceAll(string(currentPart), "\"", "\\\""))
					currentPart = nil
				}
			} else if r == '}' && inBrace {
				inBrace = false
				if len(currentExpr) > 0 {
					exprStr := string(currentExpr)
					exprNode, err := parseStringExpr(exprStr)
					if err == nil && exprNode != nil {
						transpiledExpr := exprNode.Accept(t).(string)
						args = append(args, transpiledExpr)
						argNodes = append(argNodes, exprNode)
						parts = append(parts, "%v")
					} else {
						args = append(args, exprStr)
						argNodes = append(argNodes, nil)
						parts = append(parts, "%v")
					}
					currentExpr = nil
				}
			} else {
				if inBrace {
					currentExpr = append(currentExpr, r)
				} else {
					currentPart = append(currentPart, r)
				}
			}
		}
		if len(currentPart) > 0 {
			parts = append(parts, strings.ReplaceAll(string(currentPart), "\"", "\\\""))
		}

		var concatParts []string
		argIdx := 0
		for _, part := range parts {
			if part == "%v" {
				if argIdx < len(args) {
					argNode := argNodes[argIdx]
					inferredType := "interface{}"
					if argNode != nil && t.inferrer != nil {
						if tName, ok := argNode.Accept(t.inferrer).(string); ok {
							inferredType = tName
						}
					}

					if inferredType == "string" {
						concatParts = append(concatParts, args[argIdx])
					} else {
						concatParts = append(concatParts, fmt.Sprintf("to_str(%s)", args[argIdx]))
					}
					argIdx++
				}
			} else if part != "" {
				concatParts = append(concatParts, fmt.Sprintf(`"%s"`, part))
			}
		}
		if len(concatParts) == 0 {
			return `""`
		}
		return strings.Join(concatParts, " + ")

	case float64:
		return fmt.Sprintf("%f", v)
	case bool:
		if v {
			return "true"
		}
		return "false"
	case nil:
		return "nil"
	}
	return "nil"
}

func parseStringExpr(exprStr string) (parser.Node, error) {
	l := lexer.NewLexer(exprStr)
	tokens, err := l.Tokenize()
	if err != nil {
		return nil, err
	}
	p := parser.NewParser(tokens)
	return p.ParseExpression()
}

func (t *Transpiler) VisitIdentifierNode(n *parser.IdentifierNode) interface{} {
	if t.varUsed != nil {
		t.varUsed[n.Name] = true
	}
	return n.Name
}

func (t *Transpiler) VisitListNode(n *parser.ListNode) interface{} {
	elems := []string{}
	for _, el := range n.Elements {
		elems = append(elems, el.Accept(t).(string))
	}
	return fmt.Sprintf("[]interface{}{%s}", strings.Join(elems, ", "))
}

func (t *Transpiler) VisitListAccessNode(n *parser.ListAccessNode) interface{} {
	idxStr := n.IndexExpr.Accept(t).(string)
	listStr := n.ListExpr.Accept(t).(string)
	return fmt.Sprintf("list_get(%s, %s)", idxStr, listStr)
}

func (t *Transpiler) VisitEntityNode(n *parser.EntityNode) interface{} {
	pairs := []string{}
	for _, p := range n.Pairs {
		pairs = append(pairs, fmt.Sprintf(`"%s": %s`, p.Key, p.Value.Accept(t).(string)))
	}
	return fmt.Sprintf("map[string]interface{}{%s}", strings.Join(pairs, ", "))
}

func (t *Transpiler) VisitObjectAccessNode(n *parser.ObjectAccessNode) interface{} {
	objStr := n.ObjExpr.Accept(t).(string)
	return fmt.Sprintf("get(%s, \"%s\")", objStr, n.KeyName)
}

func (t *Transpiler) VisitCallNode(n *parser.CallNode) interface{} {
	decl, exists := t.functions[n.Name]
	argsList := []string{}
	if exists {
		for i, param := range decl.Params {
			if i < len(n.Args) {
				argsList = append(argsList, n.Args[i].Accept(t).(string))
			} else {
				if param.DefaultExpr != nil {
					argsList = append(argsList, param.DefaultExpr.Accept(t).(string))
				} else {
					argsList = append(argsList, "nil")
				}
			}
		}
	} else {
		for _, arg := range n.Args {
			argsList = append(argsList, arg.Accept(t).(string))
		}
	}
	return fmt.Sprintf("%s(%s)", n.Name, strings.Join(argsList, ", "))
}

func (t *Transpiler) VisitBinaryOpNode(n *parser.BinaryOpNode) interface{} {
	leftStr := n.Left.Accept(t).(string)
	rightStr := n.Right.Accept(t).(string)

	leftType := "interface{}"
	rightType := "interface{}"
	if t.inferrer != nil {
		if tName, ok := n.Left.Accept(t.inferrer).(string); ok {
			leftType = tName
		}
		if tName, ok := n.Right.Accept(t.inferrer).(string); ok {
			rightType = tName
		}
	}

	switch n.Op {
	case lexer.TokenType_PLUS:
		if leftType == "float64" && rightType == "float64" {
			return fmt.Sprintf("(%s + %s)", t.getValAsType(n.Left, leftStr, "float64"), t.getValAsType(n.Right, rightStr, "float64"))
		}
		if leftType == "string" && rightType == "string" {
			return fmt.Sprintf("(%s + %s)", t.getValAsType(n.Left, leftStr, "string"), t.getValAsType(n.Right, rightStr, "string"))
		}
		exprType := "interface{}"
		if t.inferrer != nil {
			if tName, ok := n.Accept(t.inferrer).(string); ok {
				exprType = tName
			}
		}
		switch exprType {
case "float64":
			return fmt.Sprintf("asFloat64(plus(%s, %s))", leftStr, rightStr)
		case "string":
			return fmt.Sprintf("asString(plus(%s, %s))", leftStr, rightStr)
		case "bool":
			return fmt.Sprintf("asBool(plus(%s, %s))", leftStr, rightStr)
		}
		return fmt.Sprintf("plus(%s, %s)", leftStr, rightStr)
	case lexer.TokenType_MINUS:
		if leftType == "float64" && rightType == "float64" {
			return fmt.Sprintf("(%s - %s)", t.getValAsType(n.Left, leftStr, "float64"), t.getValAsType(n.Right, rightStr, "float64"))
		}
		return fmt.Sprintf("minus(%s, %s)", leftStr, rightStr)
	case lexer.TokenType_TIMES:
		if leftType == "float64" && rightType == "float64" {
			return fmt.Sprintf("(%s * %s)", t.getValAsType(n.Left, leftStr, "float64"), t.getValAsType(n.Right, rightStr, "float64"))
		}
		return fmt.Sprintf("times(%s, %s)", leftStr, rightStr)
	case lexer.TokenType_DIVIDED_BY:
		if leftType == "float64" && rightType == "float64" {
			if rightStr != "0.000000" && rightStr != "0" && rightStr != "0.0" {
				return fmt.Sprintf("(%s / %s)", t.getValAsType(n.Left, leftStr, "float64"), t.getValAsType(n.Right, rightStr, "float64"))
			}
		}
		return fmt.Sprintf("divided_by(%s, %s)", leftStr, rightStr)
	case lexer.TokenType_WHAT_REMAINS_FROM:
		if leftType == "float64" && rightType == "float64" {
			leftVal := t.getValAsType(n.Left, leftStr, "float64")
			rightVal := t.getValAsType(n.Right, rightStr, "float64")
			return fmt.Sprintf("func(x, y float64) float64 { r := math.Mod(x, y); if (r < 0 && y > 0) || (r > 0 && y < 0) { r += y }; return r }(%s, %s)", leftVal, rightVal)
		}
		return fmt.Sprintf("modulo(%s, %s)", leftStr, rightStr)
	case lexer.TokenType_TO_THE_POWER_OF:
		if leftType == "float64" && rightType == "float64" {
			return fmt.Sprintf("math.Pow(%s, %s)", t.getValAsType(n.Left, leftStr, "float64"), t.getValAsType(n.Right, rightStr, "float64"))
		}
		return fmt.Sprintf("power(%s, %s)", leftStr, rightStr)
	case lexer.TokenType_AND:
		return fmt.Sprintf("(%s && %s)", t.getValAsType(n.Left, leftStr, "bool"), t.getValAsType(n.Right, rightStr, "bool"))
	case lexer.TokenType_OR:
		return fmt.Sprintf("(%s || %s)", t.getValAsType(n.Left, leftStr, "bool"), t.getValAsType(n.Right, rightStr, "bool"))
	case lexer.TokenType_IS_EQUAL_TO:
		return fmt.Sprintf("(%s == %s)", leftStr, rightStr)
	case lexer.TokenType_IS_NOT_EQUAL_TO:
		return fmt.Sprintf("(%s != %s)", leftStr, rightStr)
	case lexer.TokenType_IS_GREATER_THAN:
		if leftType == "float64" && rightType == "float64" {
			return fmt.Sprintf("(%s > %s)", t.getValAsType(n.Left, leftStr, "float64"), t.getValAsType(n.Right, rightStr, "float64"))
		}
		return fmt.Sprintf("(toFloat64(%s) > toFloat64(%s))", leftStr, rightStr)
	case lexer.TokenType_IS_LESS_THAN:
		if leftType == "float64" && rightType == "float64" {
			return fmt.Sprintf("(%s < %s)", t.getValAsType(n.Left, leftStr, "float64"), t.getValAsType(n.Right, rightStr, "float64"))
		}
		return fmt.Sprintf("(toFloat64(%s) < toFloat64(%s))", leftStr, rightStr)
	}
	return fmt.Sprintf("(%s %s %s)", leftStr, n.Op, rightStr)
}

func (t *Transpiler) VisitUnaryOpNode(n *parser.UnaryOpNode) interface{} {
	exprStr := n.Expr.Accept(t).(string)
	if n.Op == lexer.TokenType_MINUS {
		exprType := "interface{}"
		if t.inferrer != nil {
			if tName, ok := n.Expr.Accept(t.inferrer).(string); ok {
				exprType = tName
			}
		}
		if exprType == "float64" {
			return fmt.Sprintf("-%s", t.getValAsType(n.Expr, exprStr, "float64"))
		}
		return fmt.Sprintf("negate(%s)", exprStr)
	}
	return exprStr
}

func (t *Transpiler) VisitSystemArgsNode(n *parser.SystemArgsNode) interface{} {
	return "get_args()"
}

func (t *Transpiler) VisitSystemTimeNode(n *parser.SystemTimeNode) interface{} {
	return "float64(time.Now().Unix())"
}

func (t *Transpiler) VisitSystemSecretsNode(n *parser.SystemSecretsNode) interface{} {
	return "get_secrets()"
}

func (t *Transpiler) VisitJsonParseNode(n *parser.JsonParseNode) interface{} {
	exprStr := n.Expr.Accept(t).(string)
	return fmt.Sprintf("json_parse(%s)", exprStr)
}

func (t *Transpiler) VisitJsonStringNode(n *parser.JsonStringNode) interface{} {
	exprStr := n.Expr.Accept(t).(string)
	return fmt.Sprintf("json_string(%s)", exprStr)
}

func (t *Transpiler) VisitBringInNode(n *parser.BringInNode) interface{} {
	// Resolved at compile time, no-op for transpilation
	return ""
}
