#!/usr/bin/env python3
import sys
import os
from lexer import Lexer, TokenType
from parser_dvn import Parser
import ast_nodes

# Go Prelude: Essential runtime helper functions for the Layman target
GO_PRELUDE = """package main

import (
\t"fmt"
\t"time"
\t"os"
\t"encoding/json"
\t"math"
\t"math/rand"
\t"os/exec"
\t"net/http"
\t"io"
\t"strings"
)

// Suppress unused import compiler errors
var (
\t_ = time.Second
\t_ = os.Args
\t_ = math.Sin
\t_ = rand.Int
\t_ = exec.Command
\t_ = http.Get
\t_ = io.EOF
\t_ = strings.ToUpper
)

// Dynamic plus operator for overloading number arithmetic, string concat, and list joins
func plus(a, b interface{}) interface{} {
\tswitch va := a.(type) {
\tcase float64:
\t\tif vb, ok := b.(float64); ok {
\t\t\treturn va + vb
\t\t}
\tcase string:
\t\tif vb, ok := b.(string); ok {
\t\t\treturn va + vb
\t\t}
\t\treturn va + fmt.Sprint(b)
\tcase []interface{}:
\t\tif vb, ok := b.([]interface{}); ok {
\t\t\treturn append(va, vb...)
\t\t}
\t}
\tpanic(fmt.Sprintf("Invalid operands for plus: %T and %T", a, b))
}

// Dynamic subtraction
func minus(a, b interface{}) float64 {
\treturn a.(float64) - b.(float64)
}

// Dynamic multiplication
func times(a, b interface{}) float64 {
\treturn a.(float64) * b.(float64)
}

// Dynamic division
func divided_by(a, b interface{}) float64 {
\treturn a.(float64) / b.(float64)
}

// Modulo helper
func modulo(a, b interface{}) float64 {
\treturn math.Mod(a.(float64), b.(float64))
}

// Power helper
func power(a, b interface{}) float64 {
\treturn math.Pow(a.(float64), b.(float64))
}

// Safe property retriever for objects
func get(obj interface{}, key string) interface{} {
\tif m, ok := obj.(map[string]interface{}); ok {
\t\treturn m[key]
\t}
\tpanic(fmt.Sprintf("Cannot access property '%s' on non-object: %T", key, obj))
}

// Safe property setter for objects
func set_prop(obj interface{}, key string, val interface{}) {
\tif m, ok := obj.(map[string]interface{}); ok {
\t\tm[key] = val
\t\treturn
\t}
\tpanic(fmt.Sprintf("Cannot set property '%s' on non-object: %T", key, obj))
}

// Safe index retriever for lists
func list_get(index interface{}, list interface{}) interface{} {
\tidx := int(index.(float64))
\tsl := list.([]interface{})
\tif idx < 0 || idx >= len(sl) {
\t\tpanic("List index out of bounds")
\t}
\treturn sl[idx]
}

// JSON parsing
func json_parse(jsonStr interface{}) interface{} {
\tvar result interface{}
\terr := json.Unmarshal([]byte(jsonStr.(string)), &result)
\tif err != nil {
\t\tpanic("JSON parse failed: " + err.Error())
\t}
\treturn result
}

// JSON stringification
func json_string(val interface{}) string {
\tbytes, err := json.Marshal(val)
\tif err != nil {
\t\tpanic("JSON stringification failed: " + err.Error())
\t}
\treturn string(bytes)
}

// Run Terminal Command helper
func run_command(cmdStr interface{}) map[string]interface{} {
\tparts := strings.Fields(cmdStr.(string))
\tif len(parts) == 0 {
\t\treturn map[string]interface{}{"stdout": "", "stderr": "Empty command", "exit_code": 1.0}
\t}
\t
\tcmd := exec.Command(parts[0], parts[1:]...)
\tstdoutBytes, errOut := cmd.Output()
\texitCode := 0.0
\t
\tvar stderrStr string
\tif errOut != nil {
\t\tstderrStr = errOut.Error()
\t\tif exitErr, ok := errOut.(*exec.ExitError); ok {
\t\t\texitCode = float64(exitErr.ExitCode())
\t\t} else {
\t\t\texitCode = 1.0
\t\t}
\t}
\t
\treturn map[string]interface{}{
\t\t"stdout": string(stdoutBytes),
\t\t"stderr": stderrStr,
\t\t"exit_code": exitCode,
\t}
}

// Fetch helper
func fetch(urlStr interface{}, options interface{}) map[string]interface{} {
\tvar req *http.Request
\tvar err error
\t
\turl := urlStr.(string)
\t
\tif options != nil {
\t\toptMap := options.(map[string]interface{})
\t\tmethod := "GET"
\t\tif m, ok := optMap["method"]; ok {
\t\t\tmethod = m.(string)
\t\t}
\t\t
\t\tvar body io.Reader
\t\tif b, ok := optMap["body"]; ok {
\t\t\tbody = strings.NewReader(b.(string))
\t\t}
\t\t
\t\treq, err = http.NewRequest(method, url, body)
\t\t
\t\tif headers, ok := optMap["headers"]; ok {
\t\t\tfor k, v := range headers.(map[string]interface{}) {
\t\t\t\treq.Header.Set(k, v.(string))
\t\t\t}
\t\t}
\t} else {
\t\treq, err = http.NewRequest("GET", url, nil)
\t}
\t
\tif err != nil {
\t\treturn map[string]interface{}{"status": 500.0, "body": err.Error(), "headers": map[string]interface{}{}}
\t}
\t
\tresp, err := http.DefaultClient.Do(req)
\tif err != nil {
\t\treturn map[string]interface{}{"status": 500.0, "body": err.Error(), "headers": map[string]interface{}{}}
\t}
\tdefer resp.Body.Close()
\t
\tbodyBytes, _ := io.ReadAll(resp.Body)
\trespHeaders := map[string]interface{}{}
\tfor k, v := range resp.Header {
\t\trespHeaders[k] = v[0]
\t}
\t
\treturn map[string]interface{}{
\t\t"status": float64(resp.StatusCode),
\t\t"body": string(bodyBytes),
\t\t"headers": respHeaders,
\t}
}

// Convert system arguments
func get_args() []interface{} {
\targs := []interface{}{}
\tfor _, arg := range os.Args[1:] {
\t\targs = append(args, arg)
\t}
\treturn args
}

// Pause helper
func pause(sec interface{}) {
\tvar duration time.Duration
\tswitch s := sec.(type) {
\tcase float64:
\t\tduration = time.Duration(s * float64(time.Second))
\tcase int:
\t\tduration = time.Duration(s) * time.Second
\tdefault:
\t\tpanic(fmt.Sprintf("Invalid duration type: %T", sec))
\t}
\ttime.Sleep(duration)
}
"""

class TypeInferenceError(Exception):
    pass

class TypeInferrer:
    def __init__(self):
        # Symbol table maps variables to their inferred Go types: "float64", "string", "bool", "[]interface{}", "map[string]interface{}"
        self.symbol_table = {}

    def infer(self, node):
        if isinstance(node, ast_nodes.ProgramNode):
            for stmt in node.statements:
                self.infer(stmt)
        elif isinstance(node, ast_nodes.SetNode):
            expr_type = self.infer(node.value_expr)
            if node.name in self.symbol_table:
                if self.symbol_table[node.name] != expr_type:
                    raise TypeInferenceError(f"Static Type Conflict: Inferred variable '{node.name}' ({self.symbol_table[node.name]}) cannot be assigned a value of type {expr_type}")
            else:
                self.symbol_table[node.name] = expr_type
        elif isinstance(node, ast_nodes.LiteralNode):
            if isinstance(node.value, float) or isinstance(node.value, int):
                return "float64"
            elif isinstance(node.value, str):
                return "string"
            elif isinstance(node.value, bool):
                return "bool"
            return "interface{}"
        elif isinstance(node, ast_nodes.IdentifierNode):
            return self.symbol_table.get(node.name, "interface{}")
        elif isinstance(node, ast_nodes.BinaryOpNode):
            left_t = self.infer(node.left)
            right_t = self.infer(node.right)
            if node.op in [TokenType.PLUS]:
                if left_t == "float64" and right_t == "float64":
                    return "float64"
                elif left_t == "string" or right_t == "string":
                    return "string"
                return "interface{}"
            elif node.op in [TokenType.MINUS, TokenType.TIMES, TokenType.DIVIDED_BY, TokenType.WHAT_REMAINS_FROM, TokenType.TO_THE_POWER_OF]:
                return "float64"
            elif node.op in [TokenType.AND, TokenType.OR, TokenType.IS_EQUAL_TO, TokenType.IS_NOT_EQUAL_TO, TokenType.IS_GREATER_THAN, TokenType.IS_LESS_THAN]:
                return "bool"
            return "interface{}"
        elif isinstance(node, ast_nodes.ListNode):
            return "[]interface{}"
        elif isinstance(node, ast_nodes.EntityNode):
            return "map[string]interface{}"
        elif isinstance(node, ast_nodes.JsonParseNode):
            return "interface{}"
        elif isinstance(node, ast_nodes.JsonStringNode):
            return "string"
        elif isinstance(node, ast_nodes.FetchNode):
            self.symbol_table[node.var_name] = "map[string]interface{}"
            return "map[string]interface{}"
        elif isinstance(node, ast_nodes.RunCommandNode):
            self.symbol_table[node.output_var] = "map[string]interface{}"
            return "map[string]interface{}"
        elif isinstance(node, ast_nodes.BackgroundTaskNode):
            self.symbol_table[node.task_var_name] = "chan interface{}"
            return "chan interface{}"
        elif isinstance(node, ast_nodes.WaitNode):
            # Once joined, task channel resolves to interface{}
            self.symbol_table[node.task_var_name] = "interface{}"
            return "interface{}"
        return "interface{}"

class GoTranspiler:
    def __init__(self):
        self.inferrer = TypeInferrer()
        self.indent_level = 0
        self.declared_vars = set()

    def indent(self):
        return "\t" * self.indent_level

    def transpile(self, node):
        # 1. Run type inference pass to validate static type constraints
        self.inferrer.infer(node)
        
        # 2. Output the Go source
        output = GO_PRELUDE + "\nfunc main() {\n"
        self.indent_level = 1
        output += self.transpile_statements(node.statements)
        output += "}\n"
        return output

    def transpile_statements(self, statements):
        out = ""
        for stmt in statements:
            out += self.transpile_statement(stmt)
        return out

    def transpile_statement(self, stmt):
        if isinstance(stmt, ast_nodes.SayNode):
            return self.indent() + f"fmt.Println({self.transpile_expr(stmt.expr)})\n"
            
        elif isinstance(stmt, ast_nodes.SetNode):
            val_str = self.transpile_expr(stmt.value_expr)
            if stmt.name in self.declared_vars:
                return self.indent() + f"{stmt.name} = {val_str}\n"
            else:
                self.declared_vars.add(stmt.name)
                return self.indent() + f"{stmt.name} := {val_str}\n"

        elif isinstance(stmt, ast_nodes.IfNode):
            cond = self.transpile_expr(stmt.condition)
            out = self.indent() + f"if {cond} {{\n"
            self.indent_level += 1
            out += self.transpile_statements(stmt.then_branch.statements)
            self.indent_level -= 1
            
            if stmt.else_branch:
                out += self.indent() + "} else {\n"
                self.indent_level += 1
                out += self.transpile_statements(stmt.else_branch.statements)
                self.indent_level -= 1
            out += self.indent() + "}\n"
            return out

        elif isinstance(stmt, ast_nodes.WhileNode):
            cond = self.transpile_expr(stmt.condition)
            out = self.indent() + f"for {cond} {{\n"
            self.indent_level += 1
            out += self.transpile_statements(stmt.body.statements)
            self.indent_level -= 1
            out += self.indent() + "}\n"
            return out

        elif isinstance(stmt, ast_nodes.FunctionDeclNode):
            # Functions mapped to anonymous variable closures inside main to preserve parent scope
            params_str = ", ".join(f"{p[0]} interface{{}}" for p in stmt.params)
            out = self.indent() + f"{stmt.name} := func({params_str}) interface{{}} {{\n"
            self.indent_level += 1
            # Track inner variables as local inside closure
            old_vars = set(self.declared_vars)
            self.declared_vars.update(p[0] for p in stmt.params)
            out += self.transpile_statements(stmt.body.statements)
            self.declared_vars = old_vars
            out += self.indent() + "return nil\n"
            self.indent_level -= 1
            out += self.indent() + "}\n"
            # Prevent re-declaration issues in main
            self.declared_vars.add(stmt.name)
            return out

        elif isinstance(stmt, ast_nodes.ReturnNode):
            return self.indent() + f"return {self.transpile_expr(stmt.expr)}\n"

        elif isinstance(stmt, ast_nodes.PauseNode):
            sec_expr = self.transpile_expr(stmt.expr)
            return self.indent() + f"pause({sec_expr})\n"

        elif isinstance(stmt, ast_nodes.RunCommandNode):
            cmd_expr = self.transpile_expr(stmt.command_expr)
            if stmt.output_var in self.declared_vars:
                return self.indent() + f"{stmt.output_var} = run_command({cmd_expr})\n"
            else:
                self.declared_vars.add(stmt.output_var)
                return self.indent() + f"{stmt.output_var} := run_command({cmd_expr})\n"

        elif isinstance(stmt, ast_nodes.FetchNode):
            url_expr = self.transpile_expr(stmt.url_expr)
            payload_expr = self.transpile_expr(stmt.payload_expr) if stmt.payload_expr else "nil"
            if stmt.var_name in self.declared_vars:
                return self.indent() + f"{stmt.var_name} = fetch({url_expr}, {payload_expr})\n"
            else:
                self.declared_vars.add(stmt.var_name)
                return self.indent() + f"{stmt.var_name} := fetch({url_expr}, {payload_expr})\n"

        elif isinstance(stmt, ast_nodes.BackgroundTaskNode):
            # Maps cleanly to channel buffered initialization and closure-wrapped Goroutine execution
            action = stmt.action_node
            chan_name = f"{stmt.task_var_name}_chan"
            out = self.indent() + f"{chan_name} := make(chan interface{{}}, 1)\n"
            out += self.indent() + "go func() {\n"
            self.indent_level += 1
            out += self.indent() + f"{chan_name} <- {self.transpile_expr(action)}\n"
            out += self.indent() + f"close({chan_name})\n"
            self.indent_level -= 1
            out += self.indent() + "}()\n"
            # Retain channel state inside symbol table
            return out

        elif isinstance(stmt, ast_nodes.WaitNode):
            # Blocks and pulls value from the channel directly
            chan_name = f"{stmt.task_var_name}_chan"
            if stmt.task_var_name in self.declared_vars:
                return self.indent() + f"{stmt.task_var_name} = <-{chan_name}\n"
            else:
                self.declared_vars.add(stmt.task_var_name)
                return self.indent() + f"{stmt.task_var_name} := <-{chan_name}\n"

        # Fallback to expression evaluating
        expr_str = self.transpile_expr(stmt)
        if expr_str:
            return self.indent() + expr_str + "\n"
        return ""

    def transpile_expr(self, expr):
        if isinstance(expr, ast_nodes.LiteralNode):
            if isinstance(expr.value, str):
                # Safe escaping for strings in Go
                val = expr.value.replace('"', '\\"')
                return f'"{val}"'
            elif isinstance(expr.value, bool):
                return "true" if expr.value else "false"
            elif expr.value is None:
                return "nil"
            return str(expr.value)

        elif isinstance(expr, ast_nodes.IdentifierNode):
            return expr.name

        elif isinstance(expr, ast_nodes.BinaryOpNode):
            left = self.transpile_expr(expr.left)
            right = self.transpile_expr(expr.right)
            
            # Map logical operators
            if expr.op == TokenType.PLUS:
                return f"plus({left}, {right})"
            elif expr.op == TokenType.MINUS:
                return f"minus({left}, {right})"
            elif expr.op == TokenType.TIMES:
                return f"times({left}, {right})"
            elif expr.op == TokenType.DIVIDED_BY:
                return f"divided_by({left}, {right})"
            elif expr.op == TokenType.WHAT_REMAINS_FROM:
                return f"modulo({left}, {right})"
            elif expr.op == TokenType.TO_THE_POWER_OF:
                return f"power({left}, {right})"
            elif expr.op == TokenType.AND:
                return f"{left}.(bool) && {right}.(bool)"
            elif expr.op == TokenType.OR:
                return f"{left}.(bool) || {right}.(bool)"
            elif expr.op == TokenType.IS_EQUAL_TO:
                return f"{left} == {right}"
            elif expr.op == TokenType.IS_NOT_EQUAL_TO:
                return f"{left} != {right}"
            elif expr.op == TokenType.IS_GREATER_THAN:
                return f"{left}.(float64) > {right}.(float64)"
            elif expr.op == TokenType.IS_LESS_THAN:
                return f"{left}.(float64) < {right}.(float64)"
            return f"({left} {expr.op} {right})"

        elif isinstance(expr, ast_nodes.CallNode):
            args = ", ".join(self.transpile_expr(a) for a in expr.args)
            return f"{expr.name}({args})"

        elif isinstance(expr, ast_nodes.ListNode):
            elems = ", ".join(self.transpile_expr(e) for e in expr.elements)
            return f"[]interface{{}}{{{elems}}}"

        elif isinstance(expr, ast_nodes.ListAccessNode):
            idx = self.transpile_expr(expr.index_expr)
            lst = self.transpile_expr(expr.list_expr)
            return f"list_get({idx}, {lst})"

        elif isinstance(expr, ast_nodes.EntityNode):
            pairs = []
            for k, v in expr.pairs:
                pairs.append(f'"{k}": {self.transpile_expr(v)}')
            return f"map[string]interface{{}}{{{', '.join(pairs)}}}"

        elif isinstance(expr, ast_nodes.ObjectAccessNode):
            obj = self.transpile_expr(expr.obj_expr)
            return f'get({obj}, "{expr.key_name}")'

        elif isinstance(expr, ast_nodes.JsonParseNode):
            return f"json_parse({self.transpile_expr(expr.expr)})"

        elif isinstance(expr, ast_nodes.JsonStringNode):
            return f"json_string({self.transpile_expr(expr.expr)})"

        elif isinstance(expr, ast_nodes.SystemArgsNode):
            return "get_args()"

        elif isinstance(expr, ast_nodes.SystemTimeNode):
            return "float64(time.Now().Unix())"

        return ""

def main():
    if len(sys.argv) < 2:
        print("Usage: python3 transpile.py [file.dvn] [output.go]")
        sys.exit(1)
        
    src_file = sys.argv[1]
    out_file = sys.argv[2] if len(sys.argv) > 2 else "main.go"
    
    with open(src_file, "r") as f:
        text = f.read()
        
    lexer = Lexer(text)
    tokens = lexer.tokenize()
    
    parser = Parser(tokens)
    ast = parser.parse()
    
    transpiler = GoTranspiler()
    try:
        go_code = transpiler.transpile(ast)
        with open(out_file, "w") as f:
            f.write(go_code)
        print(f"🎉 Successfully transpiled {src_file} to {out_file}!")
    except TypeInferenceError as e:
        print(f"❌ Transpilation Type Check Failed: {e}")
        sys.exit(1)
    except Exception as e:
        print(f"❌ Transpilation failed: {e}")
        import traceback
        traceback.print_exc()
        sys.exit(1)

if __name__ == "__main__":
    main()
