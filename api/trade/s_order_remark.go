package trade

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

// ---------------------------------------------------------------------------------------------------------------------
// 添加
// ---------------------------------------------------------------------------------------------------------------------

type SellerOrderRemarkAddReq struct {
	g.Meta `path:"/trade/orderRemark/add" tags:"订单备注" method:"post" summary:"订单备注添加接口" auth:"res:SellerOrder:u"`

	OrderId string `json:"order_id"    v:"required#请输入订单编号"`
	Remark  string `json:"remark"      v:"required|y_remark#请输入备注内容"`
}
type SellerOrderRemarkAddRes struct{}

type SellerOrderRemarkEditReq struct {
	g.Meta `path:"/trade/orderRemark/edit" tags:"订单备注" method:"post" summary:"订单备注编辑接口" auth:"res:SellerOrder:u"`

	Id      int64  `json:"id"          v:"required#请输入订单备注ID"`
	OrderId string `json:"order_id"    v:"required#请输入订单编号"`
	Remark  string `json:"remark"      v:"required|y_remark#请输入备注内容"`
}
type SellerOrderRemarkRemoveReq struct {
	g.Meta `path:"/trade/orderRemark/remove" tags:"订单备注" method:"post" summary:"备注删除接口" auth:"res:SellerOrder:u"`

	Ids []int64 `json:"ids"          v:"required#请输入备注ID"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 列表
// ---------------------------------------------------------------------------------------------------------------------

type SellerOrderRemarkListReq struct {
	g.Meta `path:"/trade/orderRemark/list" tags:"订单备注" method:"get" summary:"订单备注列表接口" auth:"res:SellerOrder:r"`
	model.PaginationInput
	Sort string `json:"sort"  d:"desc"        v:"in:desc,asc"                       dc:"排序条件" `
	Sidx string `json:"sidx"  d:"created_at"  v:"required|in:created_at"            dc:"排序字段" `
	model.TimeRange

	OrderId string `json:"order_id"    v:"required#请输入订单编号"   dc:"订单编号"`
	Search  string `json:"search"      v:"y_search"` // 搜索
}

type SellerOrderRemarkListRes model.OrderRemarkListOutput
