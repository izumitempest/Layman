from lexer import TokenType, Token
from ast_nodes import *


class Parser:
    def __init__(self, tokens):
        self.tokens = tokens
        self.pos = 0

    def current_token(self):
        return self.tokens[self.pos]

    def advance(self):
        if self.pos < len(self.tokens) - 1:
            self.pos += 1
        return self.current_token()

    def match(self, expected_type):
        if self.current_token().type == expected_type:
            token = self.current_token()
            self.advance()
            return token
        return None

    def expect(self, expected_type, error_msg):
        token = self.match(expected_type)
        if not token:
            curr = self.current_token()
            raise SyntaxError(
                f"Expected {expected_type} at line {curr.line}, column {curr.column}. {error_msg}"
            )
        return token

    def parse(self):
        statements = []
        while self.current_token().type != TokenType.EOF:
            # Skip empty lines
            if self.current_token().type == TokenType.NEWLINE:
                self.advance()
                continue

            stmt = self.statement()
            if stmt:
                statements.append(stmt)

            # Expect newline or EOF after a statement
            if self.current_token().type != TokenType.EOF:
                self.expect(TokenType.NEWLINE, "Expected newline after statement")

        return ProgramNode(statements)

    def statement(self):
        curr = self.current_token()
        stmt = self._statement()
        if stmt and not hasattr(stmt, "line"):
            stmt.line = curr.line
            stmt.column = curr.column
        return stmt

    def _statement(self):
        curr = self.current_token()

        if curr.type == TokenType.LET:
            return self.let_statement()
        elif curr.type == TokenType.KEEP:
            return self.keep_statement()
        elif curr.type == TokenType.SAY:
            return self.say_statement()
        elif curr.type == TokenType.IF:
            return self.if_statement()
        elif curr.type == TokenType.KEEP_GOING_WHILE:
            return self.while_statement()
        elif curr.type == TokenType.FOR_EVERY_NUMBER_FROM:
            return self.for_statement()
        elif curr.type == TokenType.TO:
            # Beginning with 'to' implies function declaration
            return self.function_declaration()
        elif curr.type == TokenType.RETURN:
            return self.return_statement()
        elif curr.type == TokenType.DO:
            return self.call_statement()
        elif curr.type == TokenType.ASK:
            return self.ask_statement()
        elif curr.type == TokenType.ADD:
            return self.add_statement()
        elif curr.type == TokenType.INCREASE:
            return self.increase_statement()
        elif curr.type == TokenType.DECREASE:
            return self.decrease_statement()
        elif curr.type == TokenType.ATTEMPT:
            return self.try_catch_statement()
        elif curr.type == TokenType.BREAK:
            self.advance()  # Skip 'stop repeating'
            return BreakNode()
        elif curr.type == TokenType.CONTINUE:
            self.advance()  # Skip 'skip to next'
            return ContinueNode()
        elif curr.type == TokenType.CHECK:
            return self.inspect_statement()
        elif curr.type == TokenType.READ_FROM:
            return self.read_statement()
        elif curr.type == TokenType.WRITE:
            return self.write_statement()
        elif curr.type == TokenType.USE_EVERYTHING_FROM:
            return self.use_everything_statement()
        elif curr.type == TokenType.USE:
            return self.use_statement()
        elif curr.type == TokenType.PAUSE_FOR:
            return self.pause_statement()
        elif curr.type == TokenType.RUN_COMMAND:
            return self.run_command_statement()
        elif curr.type == TokenType.FETCH_FROM:
            return self.fetch_statement()
        elif curr.type == TokenType.WAIT_FOR:
            return self.wait_statement()
        else:
            # Expression statement (fallback)
            expr = self.expression()
            return expr

    def run_command_statement(self):
        self.advance()  # Skip 'run command'
        cmd_expr = self.expression()
        self.expect(
            TokenType.GETTING_OUTPUT_INTO,
            "Expected 'getting output into' in run command statement",
        )
        var_token = self.expect(
            TokenType.IDENTIFIER, "Expected variable name in run command statement"
        )
        return RunCommandNode(cmd_expr, var_token.value)

    def fetch_statement(self):
        self.advance()  # Skip 'fetch from'
        url_expr = self.expression()
        payload_expr = None
        if self.match(TokenType.WITH):
            payload_expr = self.expression()
        self.expect(TokenType.INTO, "Expected 'into' in fetch statement")
        var_token = self.expect(
            TokenType.IDENTIFIER, "Expected variable name in fetch statement"
        )
        return FetchNode(url_expr, payload_expr, var_token.value)

    def wait_statement(self):
        self.advance()  # Skip 'wait for'
        task_token = self.expect(
            TokenType.IDENTIFIER, "Expected task variable name after 'wait for'"
        )
        return WaitNode(task_token.value)

    def let_statement(self):
        self.advance()  # Skip 'let'
        name_token = self.expect(
            TokenType.IDENTIFIER, "Expected variable name after 'let'"
        )
        self.expect(TokenType.BE, "Expected 'be' after variable name")
        value_expr = self.expression()
        return SetNode(name_token.value, value_expr)

    def keep_statement(self):
        self.advance()  # Skip 'keep'
        name_token = self.expect(
            TokenType.IDENTIFIER, "Expected variable name after 'keep'"
        )
        self.expect(TokenType.AS, "Expected 'as' after variable name")
        value_expr = self.expression()
        return LockNode(name_token.value, value_expr)

    def say_statement(self):
        self.advance()  # Skip 'say'
        expr = self.expression()
        return SayNode(expr)

    def ask_statement(self):
        self.advance()  # Skip 'ask'
        prompt_expr = self.expression()
        self.expect(TokenType.AS, "Expected 'as' after prompt in ask statement")
        var_token = self.expect(
            TokenType.IDENTIFIER, "Expected variable name after 'as' in ask statement"
        )
        return AskNode(prompt_expr, var_token.value)

    def add_statement(self):
        self.advance()  # Skip 'add'
        value_expr = self.expression()
        self.expect(TokenType.TO, "Expected 'to' after value in add statement")
        list_token = self.expect(
            TokenType.IDENTIFIER, "Expected list name after 'to' in add statement"
        )
        return ListAddNode(value_expr, list_token.value)

    def increase_statement(self):
        self.advance()  # Skip 'increase'
        var_token = self.expect(
            TokenType.IDENTIFIER, "Expected variable name after 'increase'"
        )
        self.expect(
            TokenType.BY, "Expected 'by' after variable name in increase statement"
        )
        value_expr = self.expression()
        return IncreaseNode(var_token.value, value_expr)

    def decrease_statement(self):
        self.advance()  # Skip 'decrease'
        var_token = self.expect(
            TokenType.IDENTIFIER, "Expected variable name after 'decrease'"
        )
        self.expect(
            TokenType.BY, "Expected 'by' after variable name in decrease statement"
        )
        value_expr = self.expression()
        return DecreaseNode(var_token.value, value_expr)

    def try_catch_statement(self):
        self.advance()  # Skip 'attempt'

        try_statements = []
        while self.current_token().type not in [TokenType.ON_ERROR, TokenType.EOF]:
            if self.current_token().type == TokenType.NEWLINE:
                self.advance()
                continue
            try_statements.append(self.statement())
            if self.current_token().type != TokenType.EOF:
                self.expect(TokenType.NEWLINE, "Expected newline after statement")

        self.expect(TokenType.ON_ERROR, "Expected 'on error' after attempt block")

        catch_statements = []
        while self.current_token().type not in [TokenType.END, TokenType.EOF]:
            if self.current_token().type == TokenType.NEWLINE:
                self.advance()
                continue
            catch_statements.append(self.statement())
            if self.current_token().type != TokenType.EOF:
                self.expect(TokenType.NEWLINE, "Expected newline after statement")

        self.expect(TokenType.END, "Expected 'end' at the end of attempt statement")

        return TryCatchNode(ProgramNode(try_statements), ProgramNode(catch_statements))

    def inspect_statement(self):
        self.advance()  # Skip 'check'
        expr = self.expression()
        self.expect(TokenType.NEWLINE, "Expected newline after check expression")

        cases = []
        default_branch = None

        while self.current_token().type not in [TokenType.END, TokenType.EOF]:
            if self.current_token().type == TokenType.NEWLINE:
                self.advance()
                continue

            if self.current_token().type == TokenType.IF_IT_IS:
                self.advance()  # Skip 'if it is'
                val_expr = self.expression()
                self.expect(TokenType.THEN, "Expected 'then' after if it is expression")
                self.expect(TokenType.NEWLINE, "Expected newline after then")

                body_statements = []
                while self.current_token().type not in [
                    TokenType.IF_IT_IS,
                    TokenType.ELSE,
                    TokenType.END,
                    TokenType.EOF,
                ]:
                    if self.current_token().type == TokenType.NEWLINE:
                        self.advance()
                        continue
                    body_statements.append(self.statement())
                    if self.current_token().type != TokenType.EOF:
                        self.expect(
                            TokenType.NEWLINE, "Expected newline after statement"
                        )

                cases.append((val_expr, ProgramNode(body_statements)))

            elif self.current_token().type == TokenType.ELSE:
                self.advance()  # Skip 'else'
                self.expect(TokenType.NEWLINE, "Expected newline after else")

                body_statements = []
                while self.current_token().type not in [TokenType.END, TokenType.EOF]:
                    if self.current_token().type == TokenType.NEWLINE:
                        self.advance()
                        continue
                    body_statements.append(self.statement())
                    if self.current_token().type != TokenType.EOF:
                        self.expect(
                            TokenType.NEWLINE, "Expected newline after statement"
                        )

                default_branch = ProgramNode(body_statements)

            else:
                raise SyntaxError(
                    f"Expected 'if it is' or 'else' in check statement at line {self.current_token().line}"
                )

        self.expect(TokenType.END, "Expected 'end' at the end of check statement")

        return InspectNode(expr, cases, default_branch)

    def read_statement(self):
        self.advance()  # Skip 'read from'
        file_path_expr = self.expression()
        self.expect(TokenType.INTO, "Expected 'into' after file path in read statement")
        var_token = self.expect(
            TokenType.IDENTIFIER,
            "Expected variable name after 'into' in read statement",
        )
        return ReadFileNode(file_path_expr, var_token.value)

    def write_statement(self):
        self.advance()  # Skip 'write'
        content_expr = self.expression()
        self.expect(TokenType.INTO, "Expected 'into' after content in write statement")
        file_path_expr = self.expression()
        return WriteFileNode(content_expr, file_path_expr)

    def use_everything_statement(self):
        self.advance()  # Skip 'use everything from'
        module_path = self.expect(
            TokenType.STRING,
            "Expected module path as string after 'use everything from'",
        )
        return BringInNode(module_path.value)

    def use_statement(self):
        self.advance()  # Skip 'use'
        items = []
        item_token = self.expect(
            TokenType.IDENTIFIER, "Expected identifier after 'use'"
        )
        items.append(item_token.value)

        while self.match(TokenType.AND):
            item_token = self.expect(
                TokenType.IDENTIFIER, "Expected identifier after 'and'"
            )
            items.append(item_token.value)

        self.expect(TokenType.FROM, "Expected 'from' after items in use statement")
        module_path = self.expect(
            TokenType.STRING, "Expected module path as string after 'from'"
        )

        return BorrowNode(items, module_path.value)

    def pause_statement(self):
        self.advance()  # Skip 'pause for'
        expr = self.expression()
        self.expect(
            TokenType.SECONDS,
            "Expected 'seconds' or 'second' after amount in pause statement",
        )
        return PauseNode(expr)

    def if_statement(self):
        self.advance()  # Skip 'if'
        condition = self.expression()
        self.expect(TokenType.THEN, "Expected 'then' after if condition")

        then_statements = []
        while self.current_token().type not in [
            TokenType.ELSE,
            TokenType.END,
            TokenType.EOF,
        ]:
            if self.current_token().type == TokenType.NEWLINE:
                self.advance()
                continue
            then_statements.append(self.statement())
            if self.current_token().type != TokenType.EOF:
                self.expect(TokenType.NEWLINE, "Expected newline after statement")

        else_statements = None
        if self.current_token().type == TokenType.ELSE:
            self.advance()  # Skip 'else'
            else_statements = []
            while self.current_token().type not in [TokenType.END, TokenType.EOF]:
                if self.current_token().type == TokenType.NEWLINE:
                    self.advance()
                    continue
                else_statements.append(self.statement())
                if self.current_token().type != TokenType.EOF:
                    self.expect(TokenType.NEWLINE, "Expected newline after statement")

        self.expect(TokenType.END, "Expected 'end' at the end of if statement")

        return IfNode(
            condition,
            ProgramNode(then_statements),
            ProgramNode(else_statements) if else_statements else None,
        )

    def while_statement(self):
        self.advance()  # Skip 'keep going while'
        condition = self.expression()

        body_statements = []
        while self.current_token().type not in [TokenType.END, TokenType.EOF]:
            if self.current_token().type == TokenType.NEWLINE:
                self.advance()
                continue
            body_statements.append(self.statement())
            if self.current_token().type != TokenType.EOF:
                self.expect(TokenType.NEWLINE, "Expected newline after statement")

        self.expect(TokenType.END, "Expected 'end' at the end of keep going while loop")

        return WhileNode(condition, ProgramNode(body_statements))

    def for_statement(self):
        self.advance()  # Skip 'for every number from'
        start_expr = self.expression()
        self.expect(TokenType.TO, "Expected 'to' after start value in for loop")
        end_expr = self.expression()
        self.expect(TokenType.AS, "Expected 'as' after end value in for loop")
        var_token = self.expect(
            TokenType.IDENTIFIER, "Expected variable name after 'as' in for loop"
        )

        body_statements = []
        while self.current_token().type not in [TokenType.END, TokenType.EOF]:
            if self.current_token().type == TokenType.NEWLINE:
                self.advance()
                continue
            body_statements.append(self.statement())
            if self.current_token().type != TokenType.EOF:
                self.expect(TokenType.NEWLINE, "Expected newline after statement")

        self.expect(TokenType.END, "Expected 'end' at the end of for loop")

        return ForNode(
            start_expr, end_expr, var_token.value, ProgramNode(body_statements)
        )

    def function_declaration(self):
        self.advance()  # Skip 'to'
        name_token = self.expect(
            TokenType.IDENTIFIER, "Expected function name after 'to'"
        )

        params = []
        if self.match(TokenType.USING):
            param_token = self.expect(
                TokenType.IDENTIFIER, "Expected parameter name after 'using'"
            )
            default_expr = None
            if self.match(TokenType.DEFAULTING_TO):
                default_expr = self.expression()
            params.append((param_token.value, default_expr))

            while self.match(TokenType.AND):
                param_token = self.expect(
                    TokenType.IDENTIFIER, "Expected parameter name after 'and'"
                )
                default_expr = None
                if self.match(TokenType.DEFAULTING_TO):
                    default_expr = self.expression()
                params.append((param_token.value, default_expr))

        body_statements = []
        while self.current_token().type not in [TokenType.END, TokenType.EOF]:
            if self.current_token().type == TokenType.NEWLINE:
                self.advance()
                continue
            body_statements.append(self.statement())
            if self.current_token().type != TokenType.EOF:
                self.expect(TokenType.NEWLINE, "Expected newline after statement")

        self.expect(TokenType.END, "Expected 'end' at the end of function declaration")

        return FunctionDeclNode(name_token.value, params, ProgramNode(body_statements))

    def return_statement(self):
        self.advance()  # Skip 'return'
        expr = self.expression()
        return ReturnNode(expr)

    def call_statement(self):
        self.advance()  # Skip 'do'
        name_token = self.expect(
            TokenType.IDENTIFIER, "Expected function name after 'do'"
        )

        args = []
        if self.match(TokenType.USING):
            arg_expr = self.expression()
            args.append(arg_expr)

            while self.match(TokenType.AND):
                arg_expr = self.expression()
                args.append(arg_expr)

        if self.match(TokenType.IN_THE_BACKGROUND_AS):
            task_token = self.expect(
                TokenType.IDENTIFIER, "Expected task variable name after 'in the background as'"
            )
            return BackgroundTaskNode(CallNode(name_token.value, args), task_token.value)

        return CallNode(name_token.value, args)

    # Expression parsing with precedence
    def expression(self):
        curr = self.current_token()
        expr = self._expression()
        if expr and not hasattr(expr, "line"):
            expr.line = curr.line
            expr.column = curr.column
        return expr

    def _expression(self):
        return self.or_expr()

    def or_expr(self):
        node = self.and_expr()
        while self.current_token().type == TokenType.OR:
            op = self.current_token().type
            self.advance()
            right = self.and_expr()
            node = BinaryOpNode(node, op, right)
        return node

    def and_expr(self):
        node = self.comparison_expr()
        while self.current_token().type == TokenType.AND:
            op = self.current_token().type
            self.advance()
            right = self.comparison_expr()
            node = BinaryOpNode(node, op, right)
        return node

    def comparison_expr(self):
        node = self.additive_expr()
        while self.current_token().type in [
            TokenType.IS_EQUAL_TO,
            TokenType.IS_NOT_EQUAL_TO,
            TokenType.IS_GREATER_THAN,
            TokenType.IS_LESS_THAN,
            TokenType.IS_A,
        ]:
            op = self.current_token().type
            self.advance()
            if op == TokenType.IS_A:
                type_token = self.current_token()
                if type_token.type in [
                    TokenType.A_NUMBER,
                    TokenType.TEXT_KEYWORD,
                    TokenType.BOOLEAN_KEYWORD,
                    TokenType.LIST_KEYWORD,
                    TokenType.ENTITY_KEYWORD,
                ]:
                    self.advance()
                    node = IsANode(node, type_token.value)
                else:
                    raise SyntaxError(
                        f"Expected type name after 'is a' at line {type_token.line}"
                    )
            else:
                right = self.additive_expr()
                node = BinaryOpNode(node, op, right)
        return node

    def additive_expr(self):
        node = self.multiplicative_expr()
        while self.current_token().type in [TokenType.PLUS, TokenType.MINUS]:
            op = self.current_token().type
            self.advance()
            right = self.multiplicative_expr()
            node = BinaryOpNode(node, op, right)
        return node

    def multiplicative_expr(self):
        node = self.power_expr()
        while self.current_token().type in [TokenType.TIMES, TokenType.DIVIDED_BY]:
            op = self.current_token().type
            self.advance()
            right = self.power_expr()
            node = BinaryOpNode(node, op, right)
        return node

    def power_expr(self):
        node = self.unary_expr()
        while self.current_token().type == TokenType.TO_THE_POWER_OF:
            op = self.current_token().type
            self.advance()
            right = self.unary_expr()
            node = BinaryOpNode(node, op, right)
        return node

    def unary_expr(self):
        if self.current_token().type in [TokenType.NOT, TokenType.MINUS]:
            op = self.current_token().type
            self.advance()
            expr = self.unary_expr()
            return UnaryOpNode(op, expr)
        return self.primary_expr()

    def primary_expr(self):
        node = self.base_primary_expr()

        while self.current_token().type == TokenType.APOSTROPHE_S:
            self.advance()  # Skip 's
            key_token = self.expect(
                TokenType.IDENTIFIER, "Expected property name after 's"
            )
            node = ObjectAccessNode(node, key_token.value)

        return node

    def base_primary_expr(self):
        curr = self.current_token()

        if curr.type in [TokenType.NUMBER, TokenType.STRING, TokenType.BOOLEAN]:
            self.advance()
            return LiteralNode(curr.value)
        elif curr.type == TokenType.EMPTY:
            self.advance()
            return LiteralNode(None)
        elif curr.type == TokenType.SYSTEM_ARGUMENTS:
            self.advance()
            return SystemArgsNode()
        elif curr.type == TokenType.SYSTEM_SECRETS:
            self.advance()
            return SystemSecretsNode()
        elif curr.type == TokenType.IDENTIFIER:
            self.advance()
            return IdentifierNode(curr.value)
        elif curr.type == TokenType.DO:
            # Inline function call in expression
            return self.call_statement()
        elif curr.type == TokenType.MAKE:
            self.advance()  # Skip 'make'
            expr = self.expression()
            type_token = self.current_token()
            if type_token.type == TokenType.A_NUMBER:
                self.advance()
                return CastNode("number", expr)
            elif type_token.type == TokenType.TEXT_KEYWORD:
                self.advance()
                return CastNode("text", expr)
            else:
                raise SyntaxError(
                    f"Expected 'a number' or 'text' after make expression at line {type_token.line}"
                )
        elif curr.type == TokenType.ITEM:
            self.advance()  # Skip 'item'
            index_expr = self.expression()
            self.expect(TokenType.FROM, "Expected 'from' after index in list access")
            list_expr = self.expression()
            return ListAccessNode(index_expr, list_expr)
        elif curr.type == TokenType.A_LIST_CONTAINING:
            self.advance()  # Skip 'a list containing'
            elements = []
            elements.append(self.expression())
            while self.match(TokenType.COMMA):
                elements.append(self.expression())
            return ListNode(elements)
        elif curr.type == TokenType.AN_OBJECT_WHERE:
            self.advance()  # Skip 'an object where'
            pairs = []
            key_token = self.expect(TokenType.IDENTIFIER, "Expected key name in object")
            self.expect(TokenType.IS, "Expected 'is' after key in object")
            val_expr = self.comparison_expr()
            pairs.append((key_token.value, val_expr))
            while self.match(TokenType.AND):
                key_token = self.expect(
                    TokenType.IDENTIFIER, "Expected key name in object after 'and'"
                )
                self.expect(TokenType.IS, "Expected 'is' after key in object")
                val_expr = self.comparison_expr()
                pairs.append((key_token.value, val_expr))
            return EntityNode(pairs)
        elif curr.type == TokenType.LPAREN:
            self.advance()  # Skip '('
            expr = self.expression()
            self.expect(TokenType.RPAREN, "Expected ')' after expression")
            return expr
        elif curr.type == TokenType.THE_LENGTH_OF:
            self.advance()  # Skip 'the length of'
            expr = self.expression()
            return LengthNode(expr)
        elif curr.type == TokenType.THE_UPPERCASE_OF:
            self.advance()  # Skip 'the uppercase of'
            expr = self.expression()
            return UppercaseNode(expr)
        elif curr.type == TokenType.REPLACE:
            self.advance()  # Skip 'replace'
            target = self.expression()
            self.expect(
                TokenType.WITH, "Expected 'with' after target in replace expression"
            )
            replacement = self.expression()
            self.expect(
                TokenType.INSIDE,
                "Expected 'inside' after replacement in replace expression",
            )
            expr = self.expression()
            return ReplaceNode(target, replacement, expr)
        elif curr.type == TokenType.ROUND:
            self.advance()  # Skip 'round'
            expr = self.expression()
            return RoundNode(expr)
        elif curr.type == TokenType.THE_POSITIVE_VERSION_OF:
            self.advance()  # Skip 'the positive version of'
            expr = self.expression()
            return AbsNode(expr)
        elif curr.type == TokenType.WHAT_REMAINS_FROM:
            self.advance()  # Skip 'what remains from'
            left = self.power_expr()
            self.expect(
                TokenType.DIVIDED_BY, "Expected 'divided by' in modulo expression"
            )
            right = self.expression()
            return BinaryOpNode(left, TokenType.WHAT_REMAINS_FROM, right)
        elif curr.type == TokenType.A_RANDOM_NUMBER_BETWEEN:
            self.advance()  # Skip 'a random number between'
            start_expr = self.comparison_expr()
            self.expect(
                TokenType.AND, "Expected 'and' after start expression in random number"
            )
            end_expr = self.expression()
            return RandomNode(start_expr, end_expr)
        elif curr.type == TokenType.THE_CURRENT_SYSTEM_TIME:
            self.advance()  # Skip 'the current system time'
            return SystemTimeNode()
        elif curr.type == TokenType.JSON_PARSED_FROM:
            self.advance()  # Skip 'json parsed from'
            expr = self.expression()
            return JsonParseNode(expr)
        elif curr.type == TokenType.JSON_STRING_OF:
            self.advance()  # Skip 'json string of'
            expr = self.expression()
            return JsonStringNode(expr)
        else:
            raise SyntaxError(
                f"Unexpected token {curr.type} in expression at line {curr.line}, column {curr.column}"
            )
