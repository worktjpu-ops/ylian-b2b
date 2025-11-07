package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// NumberSeq is the golang structure of table sys_number_seq for DAO operations like Where/Data.
type NumberSeq struct {
	g.Meta `orm:"table:sys_number_seq, do:true"`
	Prefix interface{} // 前缀
	Number interface{} // 增长值
}

type NumberSeqListInput struct {
	ml.BaseList
	Where NumberSeq // 查询条件
}

type NumberSeqListOutput struct {
	Items   []*entity.NumberSeq // 列表
	Page    int                 // 分页号码
	Total   int                 // 总页数
	Records int                 // 数据总数
	Size    int                 // 单页数量
}

type NumberSeqListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
