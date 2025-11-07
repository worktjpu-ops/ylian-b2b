package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// ConsumeCombine is the golang structure of table pay_consume_combine for DAO operations like Where/Data.
type ConsumeCombine struct {
	g.Meta    `orm:"table:pay_consume_combine, do:true"`
	CtcId     interface{} // 交易编号-每次支付重新生成
	OrderIds  interface{} // 订单编号(DOT),最多支32 个
	ExtParam  interface{} // 预留字段，扩展参数
	CreatedAt *gtime.Time // 创建时间
	UpdatedAt *gtime.Time // 更新时间
}

type ConsumeCombineListInput struct {
	ml.BaseList
	Where ConsumeCombine // 查询条件
}

type ConsumeCombineListOutput struct {
	Items   []*entity.ConsumeCombine // 列表
	Page    int                      // 分页号码
	Total   int                      // 总页数
	Records int                      // 数据总数
	Size    int                      // 单页数量
}

type ConsumeCombineListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
