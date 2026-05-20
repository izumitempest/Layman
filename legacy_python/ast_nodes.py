class ASTNode:
    pass

class ProgramNode(ASTNode):
    def __init__(self, statements):
        self.statements = statements

class SetNode(ASTNode):
    def __init__(self, name, value_expr):
        self.name = name
        self.value_expr = value_expr

class SayNode(ASTNode):
    def __init__(self, expr):
        self.expr = expr

class AskNode(ASTNode):
    def __init__(self, prompt_expr, variable_name):
        self.prompt_expr = prompt_expr
        self.variable_name = variable_name

class ListNode(ASTNode):
    def __init__(self, elements):
        self.elements = elements

class ListAccessNode(ASTNode):
    def __init__(self, index_expr, list_expr):
        self.index_expr = index_expr
        self.list_expr = list_expr

class ListAddNode(ASTNode):
    def __init__(self, value_expr, list_name):
        self.value_expr = value_expr
        self.list_name = list_name

class EntityNode(ASTNode):
    def __init__(self, pairs):
        self.pairs = pairs

class ObjectAccessNode(ASTNode):
    def __init__(self, obj_expr, key_name):
        self.obj_expr = obj_expr
        self.key_name = key_name

class LockNode(ASTNode):
    def __init__(self, name, value_expr):
        self.name = name
        self.value_expr = value_expr

class IncreaseNode(ASTNode):
    def __init__(self, name, value_expr):
        self.name = name
        self.value_expr = value_expr

class DecreaseNode(ASTNode):
    def __init__(self, name, value_expr):
        self.name = name
        self.value_expr = value_expr

class IfNode(ASTNode):
    def __init__(self, condition, then_branch, else_branch=None):
        self.condition = condition
        self.then_branch = then_branch
        self.else_branch = else_branch

class WhileNode(ASTNode):
    def __init__(self, condition, body):
        self.condition = condition
        self.body = body

class ForNode(ASTNode):
    def __init__(self, start_expr, end_expr, variable_name, body):
        self.start_expr = start_expr
        self.end_expr = end_expr
        self.variable_name = variable_name
        self.body = body

class FunctionDeclNode(ASTNode):
    def __init__(self, name, params, body):
        self.name = name
        self.params = params
        self.body = body

class ReturnNode(ASTNode):
    def __init__(self, expr):
        self.expr = expr

class CallNode(ASTNode):
    def __init__(self, name, args):
        self.name = name
        self.args = args

class BinaryOpNode(ASTNode):
    def __init__(self, left, op, right):
        self.left = left
        self.op = op
        self.right = right

class UnaryOpNode(ASTNode):
    def __init__(self, op, expr):
        self.op = op
        self.expr = expr

class LiteralNode(ASTNode):
    def __init__(self, value):
        self.value = value

class IdentifierNode(ASTNode):
    def __init__(self, name):
        self.name = name

class CastNode(ASTNode):
    def __init__(self, target_type, expr):
        self.target_type = target_type
        self.expr = expr

class IsANode(ASTNode):
    def __init__(self, expr, target_type):
        self.expr = expr
        self.target_type = target_type

class TryCatchNode(ASTNode):
    def __init__(self, try_branch, catch_branch):
        self.try_branch = try_branch
        self.catch_branch = catch_branch

class BreakNode(ASTNode):
    pass

class ContinueNode(ASTNode):
    pass

class InspectNode(ASTNode):
    def __init__(self, expr, cases, default_branch=None):
        self.expr = expr
        self.cases = cases
        self.default_branch = default_branch

class ReadFileNode(ASTNode):
    def __init__(self, file_path_expr, var_name):
        self.file_path_expr = file_path_expr
        self.var_name = var_name

class WriteFileNode(ASTNode):
    def __init__(self, content_expr, file_path_expr):
        self.content_expr = content_expr
        self.file_path_expr = file_path_expr

class BringInNode(ASTNode):
    def __init__(self, module_path):
        self.module_path = module_path

class BorrowNode(ASTNode):
    def __init__(self, items, module_path):
        self.items = items
        self.module_path = module_path

class SystemArgsNode(ASTNode):
    pass

class SystemSecretsNode(ASTNode):
    pass

class LengthNode(ASTNode):
    def __init__(self, expr):
        self.expr = expr

class UppercaseNode(ASTNode):
    def __init__(self, expr):
        self.expr = expr

class ReplaceNode(ASTNode):
    def __init__(self, target, replacement, expr):
        self.target = target
        self.replacement = replacement
        self.expr = expr

class RoundNode(ASTNode):
    def __init__(self, expr):
        self.expr = expr

class AbsNode(ASTNode):
    def __init__(self, expr):
        self.expr = expr

class RandomNode(ASTNode):
    def __init__(self, start_expr, end_expr):
        self.start_expr = start_expr
        self.end_expr = end_expr

class SystemTimeNode(ASTNode):
    pass

class PauseNode(ASTNode):
    def __init__(self, expr):
        self.expr = expr

class RunCommandNode(ASTNode):
    def __init__(self, cmd_expr, var_name):
        self.cmd_expr = cmd_expr
        self.var_name = var_name

class FetchNode(ASTNode):
    def __init__(self, url_expr, payload_expr, var_name):
        self.url_expr = url_expr
        self.payload_expr = payload_expr
        self.var_name = var_name

class BackgroundTaskNode(ASTNode):
    def __init__(self, action_node, task_var_name):
        self.action_node = action_node
        self.task_var_name = task_var_name

class WaitNode(ASTNode):
    def __init__(self, task_var_name):
        self.task_var_name = task_var_name

class JsonParseNode(ASTNode):
    def __init__(self, expr):
        self.expr = expr

class JsonStringNode(ASTNode):
    def __init__(self, expr):
        self.expr = expr


