package ml

import (
	"github.com/gogf/gf/v2/database/gdb"
)

type BaseOrder struct {
	Sort string
	Sidx string
}

type WhereExt struct {
	Column string
	Val    any
	Symbol int
}

type BaseList struct {
	Page int `json:"page"  d:"1"  v:"min:1#分页号码错误"  dc:"分页号码"`
	Size int `json:"size" d:"10" v:"max:1999999#分页数量最大500条"  dc:"分页数量"`

	Sort string `json:"sort"  d:"asc"  dc:"排序条件"`
	Sidx string `json:"sidx"  dc:"排序字段"`

	Order     []*BaseOrder
	WhereExt  []*WhereExt
	WhereLike []*WhereExt
}

// Pagination 列表输出
type Pagination[T any] struct {
	Items   []T `json:"items" dc:"分页数据内容"`
	Page    int `json:"page"`    // 分页号码
	Total   int `json:"total"`   // 总页数
	Records int `json:"records"` // 数据总数
	Size    int `json:"size"`    // 单页数量
}

/**例如
      query.WhereExt = append(query.WhereExt, &ml.WhereExt{
			Val: ml.QueryFunc(func(q *gdb.Model) *gdb.Model {
				q = q.Where(dao.ActivityBase.Columns().ActState, consts.ActivityStateNormal)
				m := q.Builder().
					WhereOr(dao.ActivityBase.Columns().ActValidityType, consts.ActivityValidityTypeForever).
					WhereOr(dao.ActivityBase.Columns().ActValidityType, consts.ActivityValidityTypeWithInDate).
					WhereOr(
						q.Builder().
							Where(dao.ActivityBase.Columns().ActValidityType, consts.ActivityValidityTypeWithInPeriod).
							WhereGT(dao.ActivityBase.Columns().ActEndAt, gtime.Now()),
					)

				return q.Where(m)
			}),
			Symbol: ml.FIND_Func,
		})
*/

// QueryFunc 查询函数
type QueryFunc func(q *gdb.Model) *gdb.Model
