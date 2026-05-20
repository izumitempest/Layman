import re
from enum import Enum, auto

class TokenType(Enum):
    # Keywords
    LET = auto()
    BE = auto()
    SAY = auto()
    IF = auto()
    THEN = auto()
    ELSE = auto()
    END = auto()
    KEEP_GOING_WHILE = auto()
    FOR_EVERY_NUMBER_FROM = auto()
    TO = auto()
    AS = auto()
    TO_FUNC = auto()
    USING = auto()
    RETURN = auto()
    DO = auto()
    ASK = auto()
    
    # Lists
    A_LIST_CONTAINING = auto()
    ITEM = auto()
    FROM = auto()
    ADD = auto()
    
    # Objects
    AN_OBJECT_WHERE = auto()
    IS = auto()
    APOSTROPHE_S = auto()
    
    # Constants
    KEEP = auto()
    
    # Math & Casting
    WHAT_REMAINS_FROM = auto()
    TO_THE_POWER_OF = auto()
    INCREASE = auto()
    DECREASE = auto()
    BY = auto()
    MAKE = auto()
    A_NUMBER = auto()
    TEXT_KEYWORD = auto()
    BOOLEAN_KEYWORD = auto()
    LIST_KEYWORD = auto()
    ENTITY_KEYWORD = auto()
    IS_A = auto()
    ATTEMPT = auto()
    ON_ERROR = auto()
    BREAK = auto()
    CONTINUE = auto()
    CHECK = auto()
    IF_IT_IS = auto()
    DEFAULTING_TO = auto()
    
    # Imports
    USE_EVERYTHING_FROM = auto()
    USE = auto()
    
    # File I/O
    READ_FROM = auto()
    INTO = auto()
    WRITE = auto()
    
    # Stdlib
    THE_LENGTH_OF = auto()
    THE_UPPERCASE_OF = auto()
    REPLACE = auto()
    WITH = auto()
    INSIDE = auto()
    ROUND = auto()
    THE_POSITIVE_VERSION_OF = auto()
    A_RANDOM_NUMBER_BETWEEN = auto()
    THE_CURRENT_SYSTEM_TIME = auto()
    PAUSE_FOR = auto()
    SECONDS = auto()
    SYSTEM_ARGUMENTS = auto()
    SYSTEM_SECRETS = auto()
    RUN_COMMAND = auto()
    GETTING_OUTPUT_INTO = auto()
    FETCH_FROM = auto()
    IN_THE_BACKGROUND_AS = auto()
    WAIT_FOR = auto()
    JSON_PARSED_FROM = auto()
    JSON_STRING_OF = auto()
    
    # Operators
    PLUS = auto()
    MINUS = auto()
    TIMES = auto()
    DIVIDED_BY = auto()
    IS_EQUAL_TO = auto()
    IS_NOT_EQUAL_TO = auto()
    IS_GREATER_THAN = auto()
    IS_LESS_THAN = auto()
    AND = auto()
    OR = auto()
    NOT = auto()
    
    # Literals
    NUMBER = auto()
    STRING = auto()
    BOOLEAN = auto()
    EMPTY = auto()
    IDENTIFIER = auto()
    
    # Special
    NEWLINE = auto()
    EOF = auto()
    NOTE = auto()
    WHITESPACE = auto()
    LPAREN = auto()
    RPAREN = auto()
    COMMA = auto()

class Token:
    def __init__(self, type_, value, line, column):
        self.type = type_
        self.value = value
        self.line = line
        self.column = column

    def __repr__(self):
        return f"Token({self.type}, {repr(self.value)}, {self.line}:{self.column})"

class Lexer:
    def __init__(self, text):
        self.text = text
        self.pos = 0
        self.line = 1
        self.column = 1
        self.tokens = []

        # Define token patterns in order of precedence (specific phrases first)
        self.patterns = [
            (TokenType.NOTE, r'#!.*'),
            (TokenType.NOTE, r'note:.*'),
            
            # Stdlib (multi-word first)
            (TokenType.A_RANDOM_NUMBER_BETWEEN, r'\ba random number between\b'),
            (TokenType.THE_CURRENT_SYSTEM_TIME, r'\bthe current system time\b'),
            (TokenType.THE_LENGTH_OF, r'\bthe length of\b'),
            (TokenType.THE_UPPERCASE_OF, r'\bthe uppercase of\b'),
            (TokenType.THE_POSITIVE_VERSION_OF, r'\bthe positive version of\b'),
            (TokenType.PAUSE_FOR, r'\bpause for\b'),
            
            # Subprocess & HTTP Connectivity
            (TokenType.RUN_COMMAND, r'\brun command\b'),
            (TokenType.GETTING_OUTPUT_INTO, r'\bgetting output into\b'),
            (TokenType.FETCH_FROM, r'\bfetch from\b'),
            (TokenType.IN_THE_BACKGROUND_AS, r'\bin the background as\b'),
            (TokenType.WAIT_FOR, r'\bwait for\b'),
            (TokenType.JSON_PARSED_FROM, r'\bjson parsed from\b'),
            (TokenType.JSON_STRING_OF, r'\bjson string of\b'),
            
            # Complex/Multi-word Layman commands
            (TokenType.FOR_EVERY_NUMBER_FROM, r'\bfor every number from\b'),
            (TokenType.KEEP_GOING_WHILE, r'\bkeep going while\b'),
            (TokenType.WHAT_REMAINS_FROM, r'\bwhat remains from\b'),
            (TokenType.A_LIST_CONTAINING, r'\ba list containing\b'),
            (TokenType.AN_OBJECT_WHERE, r'\ban object where\b'),
            (TokenType.USE_EVERYTHING_FROM, r'\buse everything from\b'),
            (TokenType.READ_FROM, r'\bread from\b'),
            (TokenType.IF_IT_IS, r'\bif it is\b'),
            (TokenType.TO_THE_POWER_OF, r'\bto the power of\b'),
            (TokenType.IS_EQUAL_TO, r'\bis equal to\b'),
            (TokenType.IS_NOT_EQUAL_TO, r'\bis not equal to\b'),
            (TokenType.IS_GREATER_THAN, r'\bis greater than\b'),
            (TokenType.IS_LESS_THAN, r'\bis less than\b'),
            (TokenType.DIVIDED_BY, r'\bdivided by\b'),
            (TokenType.A_NUMBER, r'\b(a )?number\b'),
            (TokenType.BREAK, r'\bstop repeating\b'),
            (TokenType.CONTINUE, r'\bskip to next\b'),
            (TokenType.SYSTEM_ARGUMENTS, r'\bsystem arguments\b'),
            (TokenType.SYSTEM_SECRETS, r'\bsystem secrets\b'),
            (TokenType.ON_ERROR, r'\bon error\b'),
            (TokenType.DEFAULTING_TO, r'\bdefaulting to\b'),
            
            # Singles & simple keywords
            (TokenType.LET, r'\blet\b'),
            (TokenType.BE, r'\bbe\b'),
            (TokenType.SAY, r'\bsay\b'),
            (TokenType.IF, r'\bif\b'),
            (TokenType.THEN, r'\bthen\b'),
            (TokenType.ELSE, r'\belse\b'),
            (TokenType.END, r'\bend\b'),
            (TokenType.TO, r'\bto\b'),
            (TokenType.AS, r'\bas\b'),
            (TokenType.USING, r'\busing\b'),
            (TokenType.RETURN, r'\breturn\b'),
            (TokenType.DO, r'\bdo\b'),
            (TokenType.ASK, r'\bask\b'),
            (TokenType.ITEM, r'\bitem\b'),
            (TokenType.FROM, r'\bfrom\b'),
            (TokenType.ADD, r'\badd\b'),
            (TokenType.IS_A, r'\bis a\b'),
            (TokenType.IS, r'\bis\b'),
            (TokenType.KEEP, r'\bkeep\b'),
            (TokenType.INCREASE, r'\bincrease\b'),
            (TokenType.DECREASE, r'\bdecrease\b'),
            (TokenType.BY, r'\bby\b'),
            (TokenType.MAKE, r'\bmake\b'),
            (TokenType.TEXT_KEYWORD, r'\btext\b'),
            (TokenType.BOOLEAN_KEYWORD, r'\bboolean\b'),
            (TokenType.LIST_KEYWORD, r'\blist\b'),
            (TokenType.ENTITY_KEYWORD, r'\bobject\b'), # object replaces entity type check
            (TokenType.ATTEMPT, r'\battempt\b'),
            (TokenType.CHECK, r'\bcheck\b'),
            (TokenType.USE, r'\buse\b'),
            (TokenType.INTO, r'\binto\b'),
            (TokenType.WRITE, r'\bwrite\b'),
            
            # Stdlib simple
            (TokenType.REPLACE, r'\breplace\b'),
            (TokenType.WITH, r'\bwith\b'),
            (TokenType.INSIDE, r'\binside\b'),
            (TokenType.ROUND, r'\bround\b'),
            (TokenType.SECONDS, r'\bseconds?\b'),
            
            # Operators
            (TokenType.PLUS, r'\bplus\b'),
            (TokenType.MINUS, r'\bminus\b'),
            (TokenType.TIMES, r'\btimes\b'),
            (TokenType.AND, r'\band\b'),
            (TokenType.OR, r'\bor\b'),
            (TokenType.NOT, r'\bnot\b'),
            
            # Literals
            (TokenType.BOOLEAN, r'\btrue\b|\bfalse\b'),
            (TokenType.EMPTY, r'\bempty\b'),
            (TokenType.NUMBER, r'\b\d+(\.\d+)?\b'),
            (TokenType.STRING, r'"(?:[^"\\]|\\.)*"'),
            
            # Apostrophe-s for object access
            (TokenType.APOSTROPHE_S, r"['’]s\b"),
            
            (TokenType.IDENTIFIER, r'\b[a-zA-Z_][a-zA-Z0-9_]*\b'),
            (TokenType.LPAREN, r'\('),
            (TokenType.RPAREN, r'\)'),
            (TokenType.COMMA, r','),
            (TokenType.NEWLINE, r'\n'),
            (TokenType.WHITESPACE, r'[ \t]+'),
        ]
        
        # Compile patterns
        self.compiled_patterns = [(t, re.compile(p)) for t, p in self.patterns]

    def tokenize(self):
        while self.pos < len(self.text):
            match_found = False
            for token_type, pattern in self.compiled_patterns:
                match = pattern.match(self.text, self.pos)
                if match:
                    value = match.group(0)
                    
                    if token_type == TokenType.WHITESPACE:
                        # Skip whitespace
                        pass
                    elif token_type == TokenType.NOTE:
                        # Skip comments
                        pass
                    else:
                        # Create token
                        if token_type == TokenType.NUMBER:
                            val = float(value) if '.' in value else int(value)
                        elif token_type == TokenType.BOOLEAN:
                            val = True if value == 'true' else False
                        elif token_type == TokenType.STRING:
                            val = value[1:-1].replace('\\"', '"').replace('\\n', '\n').replace('\\t', '\t').replace('\\\\', '\\')
                        else:
                            val = value
                            
                        self.tokens.append(Token(token_type, val, self.line, self.column))
                        
                    # Update position
                    self.pos = match.end()
                    
                    # Update line and column
                    if token_type == TokenType.NEWLINE:
                        self.line += 1
                        self.column = 1
                    else:
                        self.column += len(value)
                        
                    match_found = True
                    break
                    
            if not match_found:
                raise SyntaxError(f"Unexpected character '{self.text[self.pos]}' at line {self.line}, column {self.column}")
                
        self.tokens.append(Token(TokenType.EOF, None, self.line, self.column))
        return self.tokens
