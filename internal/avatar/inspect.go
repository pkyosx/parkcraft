package avatar

import (
	"fmt"
	"math/big"

	"go.starlark.net/syntax"
)

const (
	maxParams  = 255
	maxClauses = 50
	maxElifs   = 500
	// maxCaptures bounds what nested functions can make the compiler record:
	// every name may be captured once per enclosing function.
	maxCaptures = 200_000
)

// inspect refuses source that would be expensive to compile, or that holds
// constants the meter does not price. Compiling happens before metering starts.
func inspect(file *syntax.File) error {
	var failure error
	refuse := func(node syntax.Node, format string, args ...any) {
		if failure == nil {
			start, _ := node.Span()
			failure = &LoadError{Fault: Failed, Detail: FaultDetail{Message: fmt.Sprintf(format, args...), Line: int(start.Line)}}
		}
	}
	depth, captures, elifs := 0, 0, map[*syntax.IfStmt]int{}
	var stack []bool
	syntax.Walk(file, func(node syntax.Node) bool {
		if node == nil {
			if last := len(stack) - 1; last >= 0 {
				if stack[last] {
					depth--
				}
				stack = stack[:last]
			}
			return true
		}
		function := false
		switch node := node.(type) {
		case *syntax.DefStmt:
			function = true
			if len(node.Params) > maxParams {
				refuse(node, "函式參數超過 %d 個", maxParams)
			}
		case *syntax.LambdaExpr:
			function = true
			if len(node.Params) > maxParams {
				refuse(node, "函式參數超過 %d 個", maxParams)
			}
		case *syntax.Ident:
			if captures += depth; captures > maxCaptures {
				refuse(node, "巢狀函式使用太多名稱")
			}
		case *syntax.Comprehension:
			if len(node.Clauses) > maxClauses {
				refuse(node, "推導式超過 %d 段", maxClauses)
			}
		case *syntax.IfStmt:
			if len(node.False) == 1 {
				if next, ok := node.False[0].(*syntax.IfStmt); ok {
					if elifs[next] = elifs[node] + 1; elifs[next] > maxElifs {
						refuse(node, "連續的 elif 超過 %d 個", maxElifs)
					}
				}
			}
		case *syntax.Literal:
			if n, ok := node.Value.(*big.Int); ok && n.BitLen() > maxIntBits {
				refuse(node, "整數超過 %d 位元", maxIntBits)
			}
			if node.Token == syntax.BYTES {
				refuse(node, "不能使用 bytes")
			}
		}
		if failure != nil {
			return false
		}
		if function {
			depth++
		}
		stack = append(stack, function)
		return true
	})
	return failure
}
