package parser

import "layman/lexer"

type Visitor interface {
	VisitProgramNode(n *ProgramNode) interface{}
	VisitSetNode(n *SetNode) interface{}
	VisitSayNode(n *SayNode) interface{}
	VisitAskNode(n *AskNode) interface{}
	VisitListNode(n *ListNode) interface{}
	VisitListAccessNode(n *ListAccessNode) interface{}
	VisitEntityNode(n *EntityNode) interface{}
	VisitObjectAccessNode(n *ObjectAccessNode) interface{}
	VisitIfNode(n *IfNode) interface{}
	VisitWhileNode(n *WhileNode) interface{}
	VisitForNode(n *ForNode) interface{}
	VisitFunctionDeclNode(n *FunctionDeclNode) interface{}
	VisitReturnNode(n *ReturnNode) interface{}
	VisitCallNode(n *CallNode) interface{}
	VisitBinaryOpNode(n *BinaryOpNode) interface{}
	VisitUnaryOpNode(n *UnaryOpNode) interface{}
	VisitLiteralNode(n *LiteralNode) interface{}
	VisitIdentifierNode(n *IdentifierNode) interface{}
	VisitTryCatchNode(n *TryCatchNode) interface{}
	VisitSystemArgsNode(n *SystemArgsNode) interface{}
	VisitSystemTimeNode(n *SystemTimeNode) interface{}
	VisitSystemSecretsNode(n *SystemSecretsNode) interface{}
	VisitRunCommandNode(n *RunCommandNode) interface{}
	VisitFetchNode(n *FetchNode) interface{}
	VisitBackgroundTaskNode(n *BackgroundTaskNode) interface{}
	VisitWaitNode(n *WaitNode) interface{}
	VisitJsonParseNode(n *JsonParseNode) interface{}
	VisitJsonStringNode(n *JsonStringNode) interface{}
	VisitPauseNode(n *PauseNode) interface{}
	VisitRandomNode(n *RandomNode) interface{}
	VisitVerifyNode(n *VerifyNode) interface{}
	VisitEnsureNode(n *EnsureNode) interface{}
	VisitBreakNode(n *BreakNode) interface{}
	VisitContinueNode(n *ContinueNode) interface{}
	VisitModifyNode(n *ModifyNode) interface{}
	VisitBringInNode(n *BringInNode) interface{}
	VisitBorrowNode(n *BorrowNode) interface{}
	VisitAddNode(n *AddNode) interface{}
	VisitCastNode(n *CastNode) interface{}
	VisitTypeCheckNode(n *TypeCheckNode) interface{}
	VisitLengthNode(n *LengthNode) interface{}
	VisitUppercaseNode(n *UppercaseNode) interface{}
	VisitReplaceNode(n *ReplaceNode) interface{}
	VisitRoundNode(n *RoundNode) interface{}
	VisitAbsNode(n *AbsNode) interface{}
	VisitReadFileNode(n *ReadFileNode) interface{}
	VisitWriteFileNode(n *WriteFileNode) interface{}
	VisitInspectNode(n *InspectNode) interface{}
}

type Node interface {
	Accept(visitor Visitor) interface{}
}

// 1. ProgramNode
type ProgramNode struct {
	Statements []Node
}
func (n *ProgramNode) Accept(v Visitor) interface{} { return v.VisitProgramNode(n) }

// 2. SetNode
type SetNode struct {
	Name      string
	ValueExpr Node
}
func (n *SetNode) Accept(v Visitor) interface{} { return v.VisitSetNode(n) }

// 3. SayNode
type SayNode struct {
	Expr Node
}
func (n *SayNode) Accept(v Visitor) interface{} { return v.VisitSayNode(n) }

// 4. AskNode
type AskNode struct {
	PromptExpr   Node
	VariableName string
}
func (n *AskNode) Accept(v Visitor) interface{} { return v.VisitAskNode(n) }

// 5. ListNode
type ListNode struct {
	Elements []Node
}
func (n *ListNode) Accept(v Visitor) interface{} { return v.VisitListNode(n) }

// 6. ListAccessNode
type ListAccessNode struct {
	IndexExpr Node
	ListExpr  Node
}
func (n *ListAccessNode) Accept(v Visitor) interface{} { return v.VisitListAccessNode(n) }

// 7. EntityNode
type EntityNode struct {
	Pairs []KeyValuePair
}
type KeyValuePair struct {
	Key   string
	Value Node
}
func (n *EntityNode) Accept(v Visitor) interface{} { return v.VisitEntityNode(n) }

// 8. ObjectAccessNode
type ObjectAccessNode struct {
	ObjExpr Node
	KeyName string
}
func (n *ObjectAccessNode) Accept(v Visitor) interface{} { return v.VisitObjectAccessNode(n) }

// 9. IfNode
type IfNode struct {
	Condition  Node
	ThenBranch *ProgramNode
	ElseBranch *ProgramNode
}
func (n *IfNode) Accept(v Visitor) interface{} { return v.VisitIfNode(n) }

// 10. WhileNode
type WhileNode struct {
	Condition Node
	Body      *ProgramNode
}
func (n *WhileNode) Accept(v Visitor) interface{} { return v.VisitWhileNode(n) }

// 11. ForNode
type ForNode struct {
	StartExpr Node
	EndExpr   Node
	VarName   string
	Body      *ProgramNode
}
func (n *ForNode) Accept(v Visitor) interface{} { return v.VisitForNode(n) }

// 12. FunctionDeclNode
type FunctionParam struct {
	Name        string
	DefaultExpr Node
}
type FunctionDeclNode struct {
	Name   string
	Params []FunctionParam
	Body   *ProgramNode
}
func (n *FunctionDeclNode) Accept(v Visitor) interface{} { return v.VisitFunctionDeclNode(n) }

// 13. ReturnNode
type ReturnNode struct {
	Expr Node
}
func (n *ReturnNode) Accept(v Visitor) interface{} { return v.VisitReturnNode(n) }

// 14. CallNode
type CallNode struct {
	Name string
	Args []Node
}
func (n *CallNode) Accept(v Visitor) interface{} { return v.VisitCallNode(n) }

// 15. BinaryOpNode
type BinaryOpNode struct {
	Left  Node
	Op    lexer.TokenType
	Right Node
}
func (n *BinaryOpNode) Accept(v Visitor) interface{} { return v.VisitBinaryOpNode(n) }

// 16. UnaryOpNode
type UnaryOpNode struct {
	Op   lexer.TokenType
	Expr Node
}
func (n *UnaryOpNode) Accept(v Visitor) interface{} { return v.VisitUnaryOpNode(n) }

// 17. LiteralNode
type LiteralNode struct {
	Value interface{} // Can be float64, string, bool, nil
}
func (n *LiteralNode) Accept(v Visitor) interface{} { return v.VisitLiteralNode(n) }

// 18. IdentifierNode
type IdentifierNode struct {
	Name string
}
func (n *IdentifierNode) Accept(v Visitor) interface{} { return v.VisitIdentifierNode(n) }

// 19. TryCatchNode
type TryCatchNode struct {
	TryBlock   *ProgramNode
	ErrorVar   string
	CatchBlock *ProgramNode
}
func (n *TryCatchNode) Accept(v Visitor) interface{} { return v.VisitTryCatchNode(n) }

// 20. SystemArgsNode
type SystemArgsNode struct{}
func (n *SystemArgsNode) Accept(v Visitor) interface{} { return v.VisitSystemArgsNode(n) }

// 21. SystemTimeNode
type SystemTimeNode struct{}
func (n *SystemTimeNode) Accept(v Visitor) interface{} { return v.VisitSystemTimeNode(n) }

type SystemSecretsNode struct{}
func (n *SystemSecretsNode) Accept(v Visitor) interface{} { return v.VisitSystemSecretsNode(n) }


// 22. RunCommandNode
type RunCommandNode struct {
	CommandExpr Node
	OutputVar   string
}
func (n *RunCommandNode) Accept(v Visitor) interface{} { return v.VisitRunCommandNode(n) }

// 23. FetchNode
type FetchNode struct {
	UrlExpr     Node
	PayloadExpr Node
	VarName     string
}
func (n *FetchNode) Accept(v Visitor) interface{} { return v.VisitFetchNode(n) }

// 24. BackgroundTaskNode
type BackgroundTaskNode struct {
	ActionNode  Node
	TaskVarName string
}
func (n *BackgroundTaskNode) Accept(v Visitor) interface{} { return v.VisitBackgroundTaskNode(n) }

// 25. WaitNode
type WaitNode struct {
	TaskVarName string
}
func (n *WaitNode) Accept(v Visitor) interface{} { return v.VisitWaitNode(n) }

// 26. JsonParseNode
type JsonParseNode struct {
	Expr Node
}
func (n *JsonParseNode) Accept(v Visitor) interface{} { return v.VisitJsonParseNode(n) }

// 27. JsonStringNode
type JsonStringNode struct {
	Expr Node
}
func (n *JsonStringNode) Accept(v Visitor) interface{} { return v.VisitJsonStringNode(n) }

// 28. PauseNode
type PauseNode struct {
	Expr Node
}
func (n *PauseNode) Accept(v Visitor) interface{} { return v.VisitPauseNode(n) }

// 29. RandomNode
type RandomNode struct {
	StartExpr Node
	EndExpr   Node
}
func (n *RandomNode) Accept(v Visitor) interface{} { return v.VisitRandomNode(n) }

// 30. VerifyNode
type VerifyNode struct {
	Description string
	Body        *ProgramNode
}
func (n *VerifyNode) Accept(v Visitor) interface{} { return v.VisitVerifyNode(n) }

// 31. EnsureNode
type EnsureNode struct {
	Expr Node
}
func (n *EnsureNode) Accept(v Visitor) interface{} { return v.VisitEnsureNode(n) }

// 32. BreakNode
type BreakNode struct {}
func (n *BreakNode) Accept(v Visitor) interface{} { return v.VisitBreakNode(n) }

// 33. ContinueNode
type ContinueNode struct {}
func (n *ContinueNode) Accept(v Visitor) interface{} { return v.VisitContinueNode(n) }

// 34. ModifyNode
type ModifyNode struct {
	Name  string
	IsInc bool
	Expr  Node
}
func (n *ModifyNode) Accept(v Visitor) interface{} { return v.VisitModifyNode(n) }

// 35. BringInNode
type BringInNode struct {
	Path string
}
func (n *BringInNode) Accept(v Visitor) interface{} { return v.VisitBringInNode(n) }

// BorrowNode
type BorrowNode struct {
	Items []string
	Path  string
}
func (n *BorrowNode) Accept(v Visitor) interface{} { return v.VisitBorrowNode(n) }

// 36. AddNode
type AddNode struct {
	ValueExpr Node
	ListName  string
}
func (n *AddNode) Accept(v Visitor) interface{} { return v.VisitAddNode(n) }

// 37. CastNode
type CastNode struct {
	Expr       Node
	TargetType string // "number", "text", "boolean"
}
func (n *CastNode) Accept(v Visitor) interface{} { return v.VisitCastNode(n) }

// 38. TypeCheckNode
type TypeCheckNode struct {
	Expr      Node
	CheckType string // "number", "text", "boolean", "list", "object"
}
func (n *TypeCheckNode) Accept(v Visitor) interface{} { return v.VisitTypeCheckNode(n) }

// 39. LengthNode
type LengthNode struct {
	Expr Node
}
func (n *LengthNode) Accept(v Visitor) interface{} { return v.VisitLengthNode(n) }

// 40. UppercaseNode
type UppercaseNode struct {
	Expr Node
}
func (n *UppercaseNode) Accept(v Visitor) interface{} { return v.VisitUppercaseNode(n) }

// 41. ReplaceNode
type ReplaceNode struct {
	Target      Node
	Replacement Node
	Expr        Node
}
func (n *ReplaceNode) Accept(v Visitor) interface{} { return v.VisitReplaceNode(n) }

// 42. RoundNode
type RoundNode struct {
	Expr Node
}
func (n *RoundNode) Accept(v Visitor) interface{} { return v.VisitRoundNode(n) }

// 43. AbsNode
type AbsNode struct {
	Expr Node
}
func (n *AbsNode) Accept(v Visitor) interface{} { return v.VisitAbsNode(n) }

// 44. ReadFileNode
type ReadFileNode struct {
	PathExpr Node
	VarName  string
}
func (n *ReadFileNode) Accept(v Visitor) interface{} { return v.VisitReadFileNode(n) }

// 45. WriteFileNode
type WriteFileNode struct {
	ContentExpr Node
	PathExpr    Node
}
func (n *WriteFileNode) Accept(v Visitor) interface{} { return v.VisitWriteFileNode(n) }

// 46. InspectNode (check/switch)
type InspectCase struct {
	ValueExpr Node
	Body      *ProgramNode
}

type InspectNode struct {
	Expr          Node
	Cases         []InspectCase
	DefaultBranch *ProgramNode
}
func (n *InspectNode) Accept(v Visitor) interface{} { return v.VisitInspectNode(n) }
