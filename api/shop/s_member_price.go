package shop

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

// ---------------------------------------------------------------------------------------------------------------------
// 会员价管理: 列表
// ---------------------------------------------------------------------------------------------------------------------

type SellerMemberPriceListReq struct {
	g.Meta `path:"/shop/memberPrice/list" tags:"会员价管理" method:"get" summary:"会员价管理列表接口" auth:"res:SellerProtocolPrice:r"`

	model.PaginationInput
	Sort string `json:"sort"  d:"desc"         v:"in:desc,asc"                       dc:"排序条件" `
	Sidx string `json:"sidx"  d:"updated_at"   v:"required|in:updated_at"            dc:"排序字段" `
	model.TimeRange

	Search    string `json:"search"          v:"y_search"` // 搜索
	TagId     uint   `json:"tag_id"          `
	ItemId    uint64 `json:"item_id"         `
	ProductId uint64 `json:"product_id"      `
	UnitId    uint64 `json:"unit_id"         `
}

type SellerMemberPriceListRes model.SellerMemberPriceListOutput

// ---------------------------------------------------------------------------------------------------------------------
// 会员价管理: 新增
// ---------------------------------------------------------------------------------------------------------------------

type MemberPriceItem struct {
	TagId       uint    `json:"tag_id"                  v:"required#请输入标签"`
	ItemId      uint64  `json:"item_id"                 v:"required#请输入商品编号"`
	UnitId      uint64  `json:"unit_id"                 v:"required#请输入单位编号"`
	MemberPrice float64 `json:"member_price"            v:"min:0|max:10000000#请输入会员价|价格必须大于0|价格不能大于10000000"`
}

type SellerMemberPriceAddReq struct {
	g.Meta `path:"/shop/memberPrice/save" tags:"会员价管理" method:"post" summary:"会员价管理添加接口" auth:"res:SellerProtocolPrice:c"`

	Items []MemberPriceItem `json:"items" v:"required|y_max_len:100#请输入会员价"`
}
type SellerMemberPriceAddRes struct{}

// ---------------------------------------------------------------------------------------------------------------------
// 会员价管理: 删除
// ---------------------------------------------------------------------------------------------------------------------

type MemberPriceKey struct {
	TagId  uint   `json:"tag_id"                  v:"required#请输入标签"`
	UnitId uint64 `json:"unit_id"                 v:"required#请输入单位编号"`
	ItemId uint64 `json:"item_id"                 v:"required#请输入商品编号"` // 商品编号
}

type SellerMemberPriceRemoveReq struct {
	g.Meta `path:"/shop/memberPrice/remove" tags:"会员价管理" method:"post" summary:"会员价管理删除接口" auth:"res:SellerProtocolPrice:d"`
	Ids    []MemberPriceKey `json:"ids"   v:"required|y_max_len:100#请输入会员价"` // 会员价管理编号
}

type SellerMemberPriceRemoveRes struct {
}
