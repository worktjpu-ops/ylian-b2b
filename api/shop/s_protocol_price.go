package shop

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

// ---------------------------------------------------------------------------------------------------------------------
// 协议价管理: 列表
// ---------------------------------------------------------------------------------------------------------------------

type SellerH5ProtocolPriceListReq struct {
	g.Meta `path:"/shop/protocolPrice/list" tags:"协议价管理" method:"get" summary:"协议价管理列表接口" auth:"res:SellerProtocolPrice:r"`

	model.PaginationInput
	Sort string `json:"sort"  d:"desc"         v:"in:desc,asc"                       dc:"排序条件" `
	Sidx string `json:"sidx"  d:"updated_at"   v:"required|in:updated_at"            dc:"排序字段" `
	model.TimeRange

	Search       string `json:"search"          v:"y_search"` // 搜索
	BuyerStoreId uint   `json:"buyer_store_id" `
	ProductId    uint64 `json:"product_id"        `
}

type SellerH5ProtocolPriceListRes model.SellerH5ProtocolPriceListOutput

// ---------------------------------------------------------------------------------------------------------------------
// 协议价管理: 列表
// ---------------------------------------------------------------------------------------------------------------------

type SellerPcProtocolPriceListReq struct {
	g.Meta `path:"/pc/shop/protocolPrice/list" tags:"协议价管理" method:"get" summary:"协议价管理列表接口" auth:"res:SellerProtocolPrice:r"`

	model.PaginationInput
	Sort string `json:"sort"  d:"desc"         v:"in:desc,asc"                       dc:"排序条件" `
	Sidx string `json:"sidx"  d:"updated_at"   v:"required|in:updated_at"            dc:"排序字段" `
	model.TimeRange

	Search       string `json:"search"          v:"y_search"` // 搜索
	BuyerStoreId uint   `json:"buyer_store_id" `
	ProductId    uint64 `json:"product_id"        `
}

type SellerPcProtocolPriceListRes model.SellerPcProtocolPriceListOutput

// ---------------------------------------------------------------------------------------------------------------------
// 协议价管理: 新增
// ---------------------------------------------------------------------------------------------------------------------

type ProtocolPriceItem struct {
	BuyerStoreId  uint    `json:"buyer_store_id"          v:"required#请输入客户编号"`
	ItemId        uint64  `json:"item_id"                 v:"required#请输入商品编号"`
	UnitId        uint64  `json:"unit_id"                 v:"required#请输入单位编号"`
	ProtocolPrice float64 `json:"protocol_price"          v:"min:0|max:10000000#请输入协议价|价格必须大于0|价格不能大于10000000"`
}

type SellerProtocolPriceAddReq struct {
	g.Meta `path:"/shop/protocolPrice/add" tags:"协议价管理" method:"post" summary:"协议价管理添加接口" auth:"res:SellerProtocolPrice:c"`

	Items []ProtocolPriceItem `json:"items" v:"required|y_max_len:100#请输入协议价"`
}
type SellerProtocolPriceAddRes struct{}

// ---------------------------------------------------------------------------------------------------------------------
// 协议价管理: 编辑
// ---------------------------------------------------------------------------------------------------------------------

type SellerProtocolPriceEditReq struct {
	g.Meta `path:"/shop/protocolPrice/edit" tags:"协议价管理" method:"post" summary:"协议价管理编辑接口" auth:"res:SellerProtocolPrice:u"`

	Items []ProtocolPriceItem `json:"items" v:"required|y_max_len:100#请输入协议价"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 协议价管理: 删除
// ---------------------------------------------------------------------------------------------------------------------

type ProtocolPriceKey struct {
	BuyerStoreId uint   `json:"buyer_store_id"          v:"required#请输入客户编号"` // 店铺编号
	ItemId       uint64 `json:"item_id"                 v:"required#请输入商品编号"` // 商品编号
	UnitId       uint64 `json:"unit_id"                 v:"required#请输入单位编号"`
}

type SellerProtocolPriceRemoveReq struct {
	g.Meta `path:"/shop/protocolPrice/remove" tags:"协议价管理" method:"post" summary:"协议价管理删除接口" auth:"res:SellerProtocolPrice:d"`
	Ids    []ProtocolPriceKey `json:"ids"   v:"required|y_max_len:100#请输入协议价"` // 协议价管理编号
}

type SellerProtocolPriceRemoveRes struct {
}
