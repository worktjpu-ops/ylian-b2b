// Package pgsql_func 这里存放一些 pgsql 的工具函数
package pgsql_func

import (
	"fmt"
	"strings"
)

// CaseWhenCond represents a condition and the result for that condition in a CASE WHEN statement.
type CaseWhenCond struct {
	Cond   string
	Result string
}

// CaseWhen generates a SQL CASE WHEN statement with an optional alias.
// conditions is a slice of CaseWhenCond, each containing a condition and the corresponding result.
// defaultResult is the result for cases that do not match any of the conditions.
func CaseWhen(conds []CaseWhenCond, alias string, defResult string) string {
	var caseWhenClauses []string

	for _, cond := range conds {
		caseWhenClauses = append(caseWhenClauses, fmt.Sprintf("WHEN %s THEN '%s'", cond.Cond, cond.Result))
	}

	if defResult != "" {
		caseWhenClauses = append(caseWhenClauses, fmt.Sprintf("ELSE '%s'", defResult))
	}

	caseWhen := fmt.Sprintf("CASE %s END", strings.Join(caseWhenClauses, " "))

	if alias != "" {
		caseWhen += fmt.Sprintf(" AS %s", alias)
	}

	return caseWhen
}
