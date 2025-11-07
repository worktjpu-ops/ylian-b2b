package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// ExpressBase is the golang structure of table sys_express_base for DAO operations like Where/Data.
type ExpressBase struct {
	g.Meta           `orm:"table:sys_express_base, do:true"`
	ExpressId        interface{} // 快递编号
	ExpressName      interface{} // 快递名称
	ExpressPinyin    interface{} // 快递编码
	ExpressPinyin100 interface{} // 快递公司100
	ExpressSite      interface{} // 快递官网
	ExpressIsFav     interface{} // 是否常用
	ExpressOrder     interface{} // 快递排序:越小越靠前
	ExpressEnable    interface{} // 启用状态(BOOL):0-禁用;1-启用
}

type ExpressBaseListInput struct {
	ml.BaseList
	Where ExpressBase // 查询条件
}

type ExpressBaseListOutput struct {
	Items   []*entity.ExpressBase // 列表
	Page    int                   // 分页号码
	Total   int                   // 总页数
	Records int                   // 数据总数
	Size    int                   // 单页数量
}

type ExpressBaseListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
