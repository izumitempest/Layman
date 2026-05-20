from ast_nodes import *
from lexer import TokenType, Lexer
import sys
import os
import random
import time

class ReturnException(Exception):
    def __init__(self, value):
        self.value = value

class BreakException(Exception):
    pass

class ContinueException(Exception):
    pass

class Environment:
    def __init__(self, parent=None):
        self.variables = {}
        self.functions = {}
        self.locked_variables = set()
        self.parent = parent

    def set_var(self, name, value):
        if name in self.locked_variables:
            raise ValueError(f"Cannot reassign constant variable '{name}'")
        self.variables[name] = value

    def lock_var(self, name, value):
        if name in self.locked_variables:
            raise ValueError(f"Cannot reassign constant variable '{name}'")
        self.variables[name] = value
        self.locked_variables.add(name)

    def get_var(self, name):
        if name in self.variables:
            return self.variables[name]
        if self.parent:
            return self.parent.get_var(name)
        raise NameError(f"Undefined variable '{name}'")

    def set_func(self, name, func_node):
        self.functions[name] = func_node

    def get_func(self, name):
        if name in self.functions:
            return self.functions[name]
        if self.parent:
            return self.parent.get_func(name)
        raise NameError(f"Undefined function '{name}'")

class DVNRuntimeError(Exception):
    def __init__(self, message, line=None, column=None):
        super().__init__(message)
        self.message = message
        self.line = line
        self.column = column
        
    def __str__(self):
        loc = f" at line {self.line}, column {self.column}" if self.line is not None else ""
        return f"Runtime Error{loc}: {self.message}"

class Interpreter:
    def __init__(self):
        self.global_env = Environment()

    def find_module(self, path):
        candidates = [
            path,
            path + ".dvn",
            os.path.join("modules", path),
            os.path.join("modules", path + ".dvn")
        ]
        for candidate in candidates:
            if os.path.exists(candidate) and os.path.isfile(candidate):
                return candidate
        raise FileNotFoundError(f"Module '{path}' not found. Searched: {candidates}")

    def interpret(self, node, env=None):
        if env is None:
            env = self.global_env
            
        method_name = f'visit_{type(node).__name__}'
        visitor = getattr(self, method_name, self.generic_visit)
        
        try:
            return visitor(node, env)
        except (ReturnException, BreakException, ContinueException, DVNRuntimeError):
            raise
        except Exception as e:
            line = getattr(node, 'line', None)
            column = getattr(node, 'column', None)
            raise DVNRuntimeError(str(e), line, column)

    def generic_visit(self, node, env):
        raise Exception(f'No visit_{type(node).__name__} method')

    def visit_ProgramNode(self, node, env):
        result = None
        for statement in node.statements:
            result = self.interpret(statement, env)
        return result

    def visit_SetNode(self, node, env):
        value = self.interpret(node.value_expr, env)
        env.set_var(node.name, value)
        return value

    def visit_SayNode(self, node, env):
        value = self.interpret(node.expr, env)
        print(value)
        return value

    def visit_AskNode(self, node, env):
        prompt = self.interpret(node.prompt_expr, env)
        value = input(prompt)
        env.set_var(node.variable_name, value)
        return value

    def visit_IfNode(self, node, env):
        condition = self.interpret(node.condition, env)
        if condition:
            return self.interpret(node.then_branch, env)
        elif node.else_branch:
            return self.interpret(node.else_branch, env)
        return None

    def visit_WhileNode(self, node, env):
        result = None
        while self.interpret(node.condition, env):
            try:
                result = self.interpret(node.body, env)
            except BreakException:
                break
            except ContinueException:
                continue
        return result

    def visit_ForNode(self, node, env):
        start = self.interpret(node.start_expr, env)
        end = self.interpret(node.end_expr, env)
        
        step = 1 if start <= end else -1
        result = None
        for i in range(int(start), int(end) + step, step):
            env.set_var(node.variable_name, i)
            try:
                result = self.interpret(node.body, env)
            except BreakException:
                break
            except ContinueException:
                continue
        return result

    def visit_FunctionDeclNode(self, node, env):
        env.set_func(node.name, node)
        return None

    def visit_ReturnNode(self, node, env):
        value = self.interpret(node.expr, env)
        raise ReturnException(value)

    def visit_CallNode(self, node, env):
        func_node = env.get_func(node.name)
        
        total_params = len(func_node.params)
        args_provided = len(node.args)
        
        if args_provided > total_params:
            raise TypeError(f"Function '{node.name}' expects at most {total_params} arguments, got {args_provided}")
            
        args_values = [self.interpret(arg, env) for arg in node.args]
        
        new_env = Environment(self.global_env)
        
        for i, (param_name, default_expr) in enumerate(func_node.params):
            if i < args_provided:
                new_env.set_var(param_name, args_values[i])
            elif default_expr is not None:
                new_env.set_var(param_name, self.interpret(default_expr, self.global_env))
            else:
                raise TypeError(f"Function '{node.name}' missing required argument '{param_name}'")
            
        try:
            self.interpret(func_node.body, new_env)
        except ReturnException as e:
            return e.value
            
        return None

    def visit_BinaryOpNode(self, node, env):
        left = self.interpret(node.left, env)
        right = self.interpret(node.right, env)
        
        if node.op == TokenType.PLUS:
            if isinstance(left, str) or isinstance(right, str):
                return str(left) + str(right)
            return left + right
        elif node.op == TokenType.MINUS:
            return left - right
        elif node.op == TokenType.TIMES:
            return left * right
        elif node.op == TokenType.DIVIDED_BY:
            return left / right
        elif node.op == TokenType.WHAT_REMAINS_FROM:
            return left % right
        elif node.op == TokenType.TO_THE_POWER_OF:
            return left ** right
        elif node.op == TokenType.IS_EQUAL_TO:
            return left == right
        elif node.op == TokenType.IS_NOT_EQUAL_TO:
            return left != right
        elif node.op == TokenType.IS_GREATER_THAN:
            return left > right
        elif node.op == TokenType.IS_LESS_THAN:
            return left < right
        elif node.op == TokenType.AND:
            return left and right
        elif node.op == TokenType.OR:
            return left or right
            
        raise Exception(f"Unsupported binary operator {node.op}")

    def visit_UnaryOpNode(self, node, env):
        expr = self.interpret(node.expr, env)
        if node.op == TokenType.NOT:
            return not expr
        elif node.op == TokenType.MINUS:
            return -float(expr) if '.' in str(expr) else -int(expr)
        raise Exception(f"Unsupported unary operator {node.op}")

    def visit_LiteralNode(self, node, env):
        value = node.value
        if isinstance(value, str):
            import re
            pattern = re.compile(r'\{([a-zA-Z_][a-zA-Z0-9_]*)\}')
            def replacer(match):
                var_name = match.group(1)
                return str(env.get_var(var_name))
            return pattern.sub(replacer, value)
        return value

    def visit_IdentifierNode(self, node, env):
        return env.get_var(node.name)

    def visit_ListNode(self, node, env):
        return [self.interpret(element, env) for element in node.elements]

    def visit_ListAccessNode(self, node, env):
        index = self.interpret(node.index_expr, env)
        list_val = self.interpret(node.list_expr, env)
        
        if not isinstance(list_val, list):
            raise TypeError(f"Cannot access item of non-list type {type(list_val)}")
            
        idx = int(index) - 1
        
        if idx < 0 or idx >= len(list_val):
            raise IndexError(f"List index out of range: {index}")
            
        return list_val[idx]

    def visit_ListAddNode(self, node, env):
        value = self.interpret(node.value_expr, env)
        list_val = env.get_var(node.list_name)
        
        if not isinstance(list_val, list):
            raise TypeError(f"Cannot add to non-list type {type(list_val)}")
            
        list_val.append(value)
        return None

    def visit_EntityNode(self, node, env):
        entity = {}
        for key, val_expr in node.pairs:
            entity[key] = self.interpret(val_expr, env)
        return entity

    def visit_ObjectAccessNode(self, node, env):
        obj = self.interpret(node.obj_expr, env)
        if not isinstance(obj, dict):
            raise TypeError(f"Cannot access property '{node.key_name}' of non-object type {type(obj)}")
        if node.key_name not in obj:
            return None
        return obj[node.key_name]

    def visit_LockNode(self, node, env):
        value = self.interpret(node.value_expr, env)
        env.lock_var(node.name, value)
        return value

    def visit_IncreaseNode(self, node, env):
        value = self.interpret(node.value_expr, env)
        current_val = env.get_var(node.name)
        new_val = current_val + value
        env.set_var(node.name, new_val)
        return new_val

    def visit_DecreaseNode(self, node, env):
        value = self.interpret(node.value_expr, env)
        current_val = env.get_var(node.name)
        new_val = current_val - value
        env.set_var(node.name, new_val)
        return new_val

    def visit_CastNode(self, node, env):
        value = self.interpret(node.expr, env)
        if node.target_type == "number":
            try:
                return float(value) if '.' in str(value) else int(value)
            except ValueError:
                raise ValueError(f"Cannot cast '{value}' to number")
        elif node.target_type == "text":
            return str(value)
        raise Exception(f"Unsupported cast type {node.target_type}")

    def visit_IsANode(self, node, env):
        value = self.interpret(node.expr, env)
        target = node.target_type
        if target in ["number", "a number"]:
            return isinstance(value, (int, float))
        elif target == "text":
            return isinstance(value, str)
        elif target == "boolean":
            return isinstance(value, bool)
        elif target == "list":
            return isinstance(value, list)
        elif target in ["object", "entity"]:
            return isinstance(value, dict)
        return False

    def visit_TryCatchNode(self, node, env):
        try:
            return self.interpret(node.try_branch, env)
        except ReturnException:
            raise
        except Exception as e:
            return self.interpret(node.catch_branch, env)

    def visit_BreakNode(self, node, env):
        raise BreakException()

    def visit_ContinueNode(self, node, env):
        raise ContinueException()

    def visit_InspectNode(self, node, env):
        value = self.interpret(node.expr, env)
        
        for val_expr, body_node in node.cases:
            case_val = self.interpret(val_expr, env)
            if value == case_val:
                return self.interpret(body_node, env)
                
        if node.default_branch:
            return self.interpret(node.default_branch, env)
            
        return None

    def visit_ReadFileNode(self, node, env):
        file_path = self.interpret(node.file_path_expr, env)
        try:
            with open(file_path, 'r') as f:
                content = f.read()
                env.set_var(node.var_name, content)
                return content
        except Exception as e:
            raise RuntimeError(f"Error reading file '{file_path}': {e}")

    def visit_WriteFileNode(self, node, env):
        content = self.interpret(node.content_expr, env)
        file_path = self.interpret(node.file_path_expr, env)
        try:
            with open(file_path, 'w') as f:
                f.write(str(content))
                return None
        except Exception as e:
            raise RuntimeError(f"Error writing file '{file_path}': {e}")

    def visit_BringInNode(self, node, env):
        module_path = self.find_module(node.module_path)
        try:
            with open(module_path, 'r') as f:
                text = f.read()
            
            from parser_dvn import Parser
            
            lexer = Lexer(text)
            tokens = lexer.tokenize()
            parser = Parser(tokens)
            ast = parser.parse()
            
            self.interpret(ast, env)
            return None
        except Exception as e:
            raise RuntimeError(f"Error bringing in module '{module_path}': {e}")

    def visit_BorrowNode(self, node, env):
        module_path = self.find_module(node.module_path)
        try:
            with open(module_path, 'r') as f:
                text = f.read()
            
            from parser_dvn import Parser
            
            lexer = Lexer(text)
            tokens = lexer.tokenize()
            parser = Parser(tokens)
            ast = parser.parse()
            
            module_env = Environment(env.parent)
            self.interpret(ast, module_env)
            
            for item in node.items:
                if item in module_env.variables:
                    env.set_var(item, module_env.get_var(item))
                elif item in module_env.functions:
                    env.set_func(item, module_env.get_func(item))
                else:
                    raise RuntimeError(f"Cannot borrow '{item}' from '{module_path}': not found")
            return None
        except Exception as e:
            raise RuntimeError(f"Error borrowing from module '{module_path}': {e}")

    def visit_SystemArgsNode(self, node, env):
        return sys.argv

    def visit_SystemSecretsNode(self, node, env):
        return dict(os.environ)

    def visit_LengthNode(self, node, env):
        val = self.interpret(node.expr, env)
        return len(val)

    def visit_UppercaseNode(self, node, env):
        val = self.interpret(node.expr, env)
        return str(val).upper()

    def visit_ReplaceNode(self, node, env):
        target = str(self.interpret(node.target, env))
        replacement = str(self.interpret(node.replacement, env))
        expr = str(self.interpret(node.expr, env))
        return expr.replace(target, replacement)

    def visit_RoundNode(self, node, env):
        val = self.interpret(node.expr, env)
        return round(float(val))

    def visit_AbsNode(self, node, env):
        val = self.interpret(node.expr, env)
        return abs(float(val))

    def visit_RandomNode(self, node, env):
        start = int(self.interpret(node.start_expr, env))
        end = int(self.interpret(node.end_expr, env))
        return random.randint(start, end)

    def visit_SystemTimeNode(self, node, env):
        return time.time()

    def visit_PauseNode(self, node, env):
        val = float(self.interpret(node.expr, env))
        time.sleep(val)
        return None

    def visit_RunCommandNode(self, node, env):
        import subprocess
        cmd = self.interpret(node.cmd_expr, env)
        try:
            res = subprocess.run(str(cmd), shell=True, capture_output=True, text=True)
            obj = {
                "stdout": res.stdout,
                "stderr": res.stderr,
                "exit_code": res.returncode
            }
            env.set_var(node.var_name, obj)
            return obj
        except Exception as e:
            raise RuntimeError(f"Failed to execute command '{cmd}': {e}")

    def visit_FetchNode(self, node, env):
        import urllib.request
        import urllib.error
        import json
        url = self.interpret(node.url_expr, env)
        payload = self.interpret(node.payload_expr, env) if node.payload_expr else None
        
        req = urllib.request.Request(str(url))
        if payload is not None:
            if isinstance(payload, dict):
                method = payload.get("method", "POST")
                headers = payload.get("headers", {})
                body = payload.get("body", "")
                if not isinstance(headers, dict):
                    headers = {}
                
                req.method = str(method)
                for k, v in headers.items():
                    req.add_header(str(k), str(v))
                
                if body:
                    if isinstance(body, (dict, list)):
                        req.data = json.dumps(body).encode('utf-8')
                        if "Content-Type" not in headers:
                            req.add_header("Content-Type", "application/json")
                    else:
                        req.data = str(body).encode('utf-8')
            else:
                req.data = str(payload).encode('utf-8')
                req.method = "POST"
        
        req.add_header("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) Layman/1.0")
        
        try:
            with urllib.request.urlopen(req) as response:
                body_content = response.read().decode('utf-8')
                headers_dict = dict(response.headers)
                obj = {
                    "status": response.status,
                    "body": body_content,
                    "headers": headers_dict
                }
                env.set_var(node.var_name, obj)
                return obj
        except urllib.error.HTTPError as e:
            body_content = e.read().decode('utf-8') if e else ""
            obj = {
                "status": e.code,
                "body": body_content,
                "headers": dict(e.headers) if hasattr(e, "headers") else {}
            }
            env.set_var(node.var_name, obj)
            return obj
        except Exception as e:
            raise RuntimeError(f"Fetch failed for '{url}': {e}")

    def visit_BackgroundTaskNode(self, node, env):
        import threading
        task_state = {
            "thread": None,
            "result": None,
            "error": None,
            "done": False
        }
        
        def thread_runner():
            try:
                res = self.interpret(node.action_node, env)
                task_state["result"] = res
            except Exception as e:
                task_state["error"] = e
            finally:
                task_state["done"] = True
                
        t = threading.Thread(target=thread_runner)
        task_state["thread"] = t
        env.set_var(node.task_var_name, task_state)
        t.start()
        return task_state

    def visit_WaitNode(self, node, env):
        task_state = env.get_var(node.task_var_name)
        if not isinstance(task_state, dict) or "thread" not in task_state:
            raise TypeError(f"Variable '{node.task_var_name}' is not an active background task")
            
        t = task_state["thread"]
        if t and t.is_alive():
            t.join()
            
        if task_state["error"] is not None:
            raise RuntimeError(f"Background task '{node.task_var_name}' failed: {task_state['error']}")
            
        res = task_state["result"]
        env.set_var(node.task_var_name, res)
        return res

    def visit_JsonParseNode(self, node, env):
        import json
        val = self.interpret(node.expr, env)
        try:
            return json.loads(str(val))
        except Exception as e:
            raise RuntimeError(f"Failed to parse JSON: {e}")

    def visit_JsonStringNode(self, node, env):
        import json
        val = self.interpret(node.expr, env)
        try:
            return json.dumps(val, ensure_ascii=False)
        except Exception as e:
            raise RuntimeError(f"Failed to serialize to JSON: {e}")

