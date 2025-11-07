package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// StoreTransportItem is the golang structure of table shop_store_transport_item for DAO operations like Where/Data.
type StoreTransportItem struct {
	g.Meta                    `orm:"table:shop_store_transport_item, do:true"`
	TransportItemId           interface{} // 编号
	TransportTypeId           interface{} // 自定义物流模板编号
	TransportItemDefaultNum   interface{} // 默认数量
	TransportItemDefaultPrice interface{} // 默认运费
	TransportItemAddNum       interface{} // 增加数量
	TransportItemAddPrice     interface{} // 增加运费
	TransportItemCityIds      interface{} // 区域城市id(DOT):分区域全国都可售卖使用 * 代替id 价格需要根据重量等等计算物流费用
}

type StoreTransportItemListInput struct {
	ml.BaseList
	Where StoreTransportItem // 查询条件
}

type StoreTransportItemListOutput struct {
	Items   []*entity.StoreTransportItem // 列表
	Page    int                          // 分页号码
	Total   int                          // 总页数
	Records int                          // 数据总数
	Size    int                          // 单页数量
}

type StoreTransportItemListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
