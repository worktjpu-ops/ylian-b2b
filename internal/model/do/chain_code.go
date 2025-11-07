package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// ChainCode is the golang structure of table trade_chain_code for DAO operations like Where/Data.
type ChainCode struct {
	g.Meta             `orm:"table:trade_chain_code, do:true"`
	OrderId            interface{} // 订单编号
	ChainId            interface{} // 门店编号
	ItemId             interface{} // 订单商品编号
	ChainCode          interface{} // 虚拟码:pickupcode
	ChainCodeStatus    interface{} // 虚拟码状态(ENUM): 0-未使用; 1-已使用; 2-冻结
	ChainCodeUsetime   *gtime.Time // 虚拟兑换码使用时间
	VirtualServiceDate *gtime.Time //
	VirtualServiceTime *gtime.Time //
	UserId             interface{} // 用户编号
	StoreId            interface{} // 店铺编号
	ProductValidityEnd interface{} // 失效时间
}

type ChainCodeListInput struct {
	ml.BaseList
	Where ChainCode // 查询条件
}

type ChainCodeListOutput struct {
	Items   []*entity.ChainCode // 列表
	Page    int                 // 分页号码
	Total   int                 // 总页数
	Records int                 // 数据总数
	Size    int                 // 单页数量
}

type ChainCodeListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
