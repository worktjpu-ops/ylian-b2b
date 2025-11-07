package ml

import (
	"fmt"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gstructs"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
)

func ConvertReqToInputWhere(source, target interface{}, whereExt *[]*WhereExt) error {
	sourceFields, err := gstructs.Fields(gstructs.FieldsInput{
		Pointer:         source,
		RecursiveOption: gstructs.RecursiveOptionNone,
	})
	if err != nil {
		return gerror.Wrap(err, "source error")
	}

	targetFields, err := gstructs.Fields(gstructs.FieldsInput{
		Pointer:         target,
		RecursiveOption: gstructs.RecursiveOptionNone,
	})
	if err != nil {
		return gerror.Wrap(err, "target error:")
	}

	for _, sourceField := range sourceFields {
		if !sourceField.Value.IsValid() || sourceField.Value.IsZero() {
			continue
		}

		queryField := sourceField.Tag("field")
		queryType := sourceField.Tag("where")
		queryExist := sourceField.Tag("exist")
		columnName := sourceField.Name()
		if columnName == "Meta" || queryExist == "false" {
			continue
		}

		if queryField != "" {
			columnName = gstr.CaseCamel(queryField)
		}

		for _, field := range targetFields {
			fieldName := field.Name()
			if fieldName == "Meta" || columnName != fieldName {
				continue
			}

			if queryType == "" {
				queryType = "EQ"
			}
			switch queryType {
			case "EQ":
				*whereExt = append(*whereExt, &WhereExt{
					Column: columnName,
					Val:    sourceField.Value.Interface(),
					Symbol: EQ,
				})
			case "NE":
				*whereExt = append(*whereExt, &WhereExt{
					Column: columnName,
					Val:    sourceField.Value.Interface(),
					Symbol: NE,
				})
			case "GT":
				*whereExt = append(*whereExt, &WhereExt{
					Column: columnName,
					Val:    sourceField.Value.Interface(),
					Symbol: GT,
				})
			case "GE":
				*whereExt = append(*whereExt, &WhereExt{
					Column: columnName,
					Val:    sourceField.Value.Interface(),
					Symbol: GE,
				})
			case "LT":
				*whereExt = append(*whereExt, &WhereExt{
					Column: columnName,
					Val:    sourceField.Value.Interface(),
					Symbol: LT,
				})
			case "LE":
				*whereExt = append(*whereExt, &WhereExt{
					Column: columnName,
					Val:    sourceField.Value.Interface(),
					Symbol: LE,
				})
			case "LIKE":
				*whereExt = append(*whereExt, &WhereExt{
					Column: columnName,
					Val:    "%" + sourceField.Value.String() + "%",
					Symbol: LIKE,
				})
			case "NOT_LIKE":
				*whereExt = append(*whereExt, &WhereExt{
					Column: columnName,
					Val:    "%" + sourceField.Value.String() + "%",
					Symbol: NOT_LIKE,
				})
			case "LIKE_LEFT":
				*whereExt = append(*whereExt, &WhereExt{
					Column: columnName,
					Val:    sourceField.Value.String() + "%",
					Symbol: LIKE_LEFT,
				})
			case "LIKE_RIGHT":
				*whereExt = append(*whereExt, &WhereExt{
					Column: columnName,
					Val:    "%" + sourceField.Value.String(),
					Symbol: LIKE_RIGHT,
				})
			case "IS_NULL":
				*whereExt = append(*whereExt, &WhereExt{
					Column: columnName,
					Val:    nil,
					Symbol: IS_NULL,
				})
			case "IS_NOT_NULL":
				*whereExt = append(*whereExt, &WhereExt{
					Column: columnName,
					Val:    nil,
					Symbol: IS_NOT_NULL,
				})
			case "IN":
				*whereExt = append(*whereExt, &WhereExt{
					Column: columnName,
					Val:    sourceField.Value.Interface(),
					Symbol: IN,
				})
			case "NOT_IN":
				*whereExt = append(*whereExt, &WhereExt{
					Column: columnName,
					Val:    sourceField.Value.Interface(),
					Symbol: NOT_IN,
				})
			case "IN_STR":
				*whereExt = append(*whereExt, &WhereExt{
					Column: columnName,
					Val:    sourceField.Value.Interface(),
					Symbol: IN_STR,
				})
			case "IN_ARR":
				*whereExt = append(*whereExt, &WhereExt{
					Column: columnName,
					Val:    sourceField.Value.Interface(),
					Symbol: IN_ARR,
				})
			case "NOT_IN_STR":
				*whereExt = append(*whereExt, &WhereExt{
					Column: columnName,
					Val:    sourceField.Value.Interface(),
					Symbol: NOT_IN_STR,
				})
			case "FIND_IN_SET":
				*whereExt = append(*whereExt, &WhereExt{
					Column: columnName,
					Val:    sourceField.Value.Interface(),
					Symbol: FIND_IN_SET,
				})
			case "FIND_IN_SET_STR":
				*whereExt = append(*whereExt, &WhereExt{
					Column: columnName,
					Val:    sourceField.Value.Interface(),
					Symbol: FIND_IN_SET_STR,
				})
			case "FIND_IN_ARR":
				*whereExt = append(*whereExt, &WhereExt{
					Column: columnName,
					Val:    sourceField.Value.Interface(),
					Symbol: FIND_IN_ARR,
				})
			case "FIND_IN_ARR_STR":
				*whereExt = append(*whereExt, &WhereExt{
					Column: columnName,
					Val:    sourceField.Value.Interface(),
					Symbol: FIND_IN_ARR_STR,
				})
			default:
				panic(fmt.Sprintf("QueryType: %s is wrong", queryType))
			}
		}
	}

	return nil
}

func BuildWhere(query *gdb.Model, whereLike []*WhereExt, whereExt []*WhereExt) *gdb.Model {
	// 处理 whereLike 条件
	for _, c := range whereLike {
		query = query.WhereLike(CaseSnake(c.Column), c.Val.(string))
	}

	// 处理 whereExt 条件
	for _, c := range whereExt {
		switch c.Symbol {
		case EQ:
			query = query.Where(CaseSnake(c.Column), c.Val)
		case NE:
			query = query.WhereNot(CaseSnake(c.Column), c.Val)
		case GT:
			query = query.WhereGT(CaseSnake(c.Column), c.Val)
		case GE:
			query = query.WhereGTE(CaseSnake(c.Column), c.Val)
		case LT:
			query = query.WhereLT(CaseSnake(c.Column), c.Val)
		case LE:
			query = query.WhereLTE(CaseSnake(c.Column), c.Val)
		case LIKE:
			query = query.WhereLike(CaseSnake(c.Column), c.Val.(string))
		case NOT_LIKE:
			query = query.WhereNotLike(CaseSnake(c.Column), c.Val.(string))
		case LIKE_LEFT:
			query = query.WhereLike(CaseSnake(c.Column), c.Val.(string))
		case LIKE_RIGHT:
			query = query.WhereLike(CaseSnake(c.Column), c.Val.(string))
		case IS_NULL:
			query = query.WhereNull(CaseSnake(c.Column))
		case IS_NOT_NULL:
			query = query.WhereNotNull(CaseSnake(c.Column))
		case IN:
			if !g.IsEmpty(c.Val) {
				query = query.WhereIn(CaseSnake(c.Column), c.Val)
			}
		case NOT_IN:
			if !g.IsEmpty(c.Val) {
				query = query.WhereNotIn(CaseSnake(c.Column), c.Val)
			}
		case IN_STR:
			if !g.IsEmpty(c.Val) {
				query = query.WhereIn(CaseSnake(c.Column), gstr.Split(c.Val.(string), ","))
			}
		case IN_ARR:
			v := g.NewVar(c.Val)
			if !v.IsEmpty() && v.IsSlice() {
				m := query.Builder()
				for _, u := range v.Slice() {
					m = m.Wheref(fmt.Sprintf(`? = ANY(%s)`, CaseSnake(c.Column)), u)
				}
				query = query.Where(m)
			}
		case NOT_IN_STR:
			if !g.IsEmpty(c.Val) {
				query = query.WhereNotIn(CaseSnake(c.Column), gstr.Split(c.Val.(string), ","))
			}
		case FIND_IN_SET:
			if !g.IsEmpty(c.Val) {
				m := query.Builder()
				for _, u := range gconv.SliceInt64(gstr.Split(c.Val.(string), ",")) {
					m = m.WhereOrf(fmt.Sprintf(`? = ANY(string_to_array(%s, ','))`, CaseSnake(c.Column)), u)
				}
				query = query.WhereOr(m)
			}
		case FIND_IN_SET_STR:
			if !g.IsEmpty(c.Val) {
				m := query.Builder()
				for _, u := range gconv.SliceStr(gstr.Split(c.Val.(string), ",")) {
					if u != "" {
						m = m.WhereOrf(fmt.Sprintf(`? = ANY(string_to_array(%s, ','))`, CaseSnake(c.Column)), u)
					}
				}
				query = query.WhereOr(m)
			}
		case FIND_IN_ARR:
			v := g.NewVar(c.Val)
			if !v.IsEmpty() && v.IsSlice() {
				m := query.Builder()
				for _, u := range v.Slice() {
					m = m.WhereOrf(fmt.Sprintf(`? = ANY(%s)`, CaseSnake(c.Column)), u)
				}
				query = query.Where(m)
			}
		case FIND_IN_ARR_STR: // 只能是字符串数组
			if !g.IsEmpty(c.Val) {
				m := query.Builder()
				for _, u := range gconv.SliceStr(gstr.Split(c.Val.(string), ",")) {
					if u != "" {
						m = m.WhereOrf(fmt.Sprintf(`? = ANY(%s)`, CaseSnake(c.Column)), u)
					}
				}
				query = query.Where(m)
			}
		case FIND_Func:
			if queryFunc, ok := c.Val.(QueryFunc); ok {
				query = queryFunc(query)
			} else {
				panic(fmt.Sprint("QueryFunc is wrong"))
			}
		}
	}

	return query
}
func CaseSnake(s string) string {
	if strings.Index(s, ".") >= 0 {
		return s
	}

	return gstr.CaseSnake(s)
}
func BuildOrder(query *gdb.Model, sidx string, sort string) *gdb.Model {
	// 处理排序条件
	if !g.IsEmpty(sidx) {
		if gstr.Equal(strings.ToUpper(sort), ORDER_BY_DESC) {
			query = query.OrderDesc(CaseSnake(sidx))
		} else {
			query = query.OrderAsc(CaseSnake(sidx))
		}
	}

	return query
}
