package trade

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
	"yinglianai.com/utility/core/ml"
)

type SellerOrderLogisticsAddReq struct {
	g.Meta `path:"/trade/orderLogistics/add" tags:"物流信息" method:"post" summary:"出货单添加接口" auth:"res:SellerLogistics:c"`

	model.OrderLogisticAddInput
}

type SellerOrderLogisticsShippingReq struct {
	g.Meta `path:"/trade/orderLogistics/shipping" tags:"物流信息" method:"post" summary:"出货单发货接口" auth:"res:SellerLogistics:u"`

	model.OrderLogisticShippingInput
}

type SellerOrderLogisticsEditRes struct{}

type SellerOrderLogisticsRemoveReq struct {
	g.Meta           `path:"/trade/orderLogistics/remove" tags:"物流信息" method:"post" summary:"物流信息删除接口" auth:"res:SellerLogistics:d"`
	OrderLogisticsId uint64 `json:"order_logistics_id"    ` // 订单出货单编号
}

type SellerOrderLogisticsRemoveRes struct {
}

type SellerOrderLogisticsListReq struct {
	g.Meta `path:"/trade/orderLogistics/list" tags:"物流信息" method:"get" summary:"物流信息列表接口" auth:"res:SellerLogistics:r"`

	Search  string `json:"search"         v:"y_search"` // 搜索
	OrderId string `json:"order_id"       v:"required#请输入订单编号"   dc:"订单编号"`
}

type SellerOrderLogisticsListRes []*model.LogisticListOutput

type SellerOrderLogisticsDetailReq struct {
	g.Meta `path:"/trade/orderLogistics/detail" tags:"物流信息" method:"get" summary:"物流信息列表接口" auth:"res:SellerLogistics:r"`

	Search           string `json:"search"         v:"y_search"` // 搜索
	OrderId          string `json:"order_id"       v:"required#请输入订单编号"   dc:"订单编号"`
	LogisticId       string `json:"logistic_id"    v:"required#请输入出货单编号"` // 出货单编号
	IsShowItemNumber bool   `json:"is_show_item_number"`                  // 是否展示商品编号，打印
	IsShowDelivery   bool   `json:"is_show_delivery"`                     // 是否展示配送地址, 打印
	IsShowBuyerStore bool   `json:"is_show_buyer_store"`                  // 是否展示买家店铺信息, 打印
}

type SellerOrderLogisticsDetailRes model.LogisticListOutput

// ---------------------------------------------------------------------------------------------------------------------
// 物流公司信息
// ---------------------------------------------------------------------------------------------------------------------

type SellerExpressListReq struct {
	g.Meta `path:"/trade/express/list" tags:"交易订单" method:"get" summary:"快递公司列表接口" auth:"res:SellerOrder:r"`
	ml.BaseList

	ExpressId   uint   `json:"express_id"         `              // 快递编号
	ExpressName string `json:"express_name"  where:"LIKE"      ` // 快递名称
	Search      string `json:"search"         v:"y_search"`      // 搜索
}

type SellerExpressListRes struct {
	Items   interface{} `json:"items"    dc:"分页数据内容"`
	Page    int         `json:"page"`    // 分页号码
	Total   int         `json:"total"`   // 总页数
	Records int         `json:"records"` // 数据总数
	Size    int         `json:"size"`    // 单页数量
}

// ---------------------------------------------------------------------------------------------------------------------
// sku发货地址
// ---------------------------------------------------------------------------------------------------------------------

type SkuShippingAddressListReq struct {
	g.Meta `path:"/trade/sku/shippingAddress/list" tags:"物流信息" method:"get" summary:"sku发货地址列表接口" auth:"res:SellerLogistics:r"`

	OrderItemId []int64 `json:"order_item_id"     v:"required#请输入订单编号"` // 订单项编号
}

type SkuShippingAddressListRes []*model.LogisticsAddress
