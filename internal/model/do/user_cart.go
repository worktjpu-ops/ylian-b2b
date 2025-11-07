package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// UserCart is the golang structure of table trade_user_cart for DAO operations like Where/Data.
type UserCart struct {
	g.Meta         `orm:"table:trade_user_cart, do:true"`
	CartId         interface{} // 编号
	UserId         interface{} // 买家编号
	StoreId        interface{} // 店铺编号
	ChainId        interface{} // 门店编号
	ProductId      interface{} // 产品编号
	ItemId         interface{} // 商品编号
	CartQuantity   interface{} // 购买商品数量
	CartType       interface{} // 购买类型(ENUM):1-购买; 2-积分兑换; 3-赠品; 4-活动促销
	ActivityId     interface{} // 活动Id-加价购等等加入购物的需要提示
	ActivityItemId interface{} // 加入购物车所属活动Item编号
	CartSelect     interface{} // 选中状态(BOOL):0-未选;1-已选
	CartTtl        interface{} // 有效时间戳
	CartTime       interface{} // 添加时间戳
	CartFile       interface{} // 文件
	Version        interface{} // 版本
}

type UserCartListInput struct {
	ml.BaseList
	Where UserCart // 查询条件

	CartSelect interface{} // 选中状态(BOOL):0-未选;1-已选
	UdId       interface{} // 地址编号 或者 地址数据Map
}

type UserCartListOutput struct {
	Items   []*entity.UserCart // 列表
	Page    int                // 分页号码
	Total   int                // 总页数
	Records int                // 数据总数
	Size    int                // 单页数量
}

type UserCartListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
