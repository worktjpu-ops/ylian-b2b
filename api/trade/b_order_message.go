package trade

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

// ---------------------------------------------------------------------------------------------------------------------
// 添加
// ---------------------------------------------------------------------------------------------------------------------

type BuyerOrderMessageAddReq struct {
	g.Meta `path:"/trade/orderMessage/add" tags:"订单留言" method:"post" summary:"订单留言添加接口" auth:"res:BuyerOrder:u"`

	OrderId string `json:"order_id"    v:"required#请输入订单编号"`
	Remark  string `json:"remark"      v:"required|y_message#请输入留言内容"`
}
type BuyerOrderMessageAddRes struct{}

type BuyerOrderMessageEditReq struct {
	g.Meta `path:"/trade/orderMessage/edit" tags:"订单留言" method:"post" summary:"订单留言编辑接口" auth:"res:BuyerOrder:u"`

	Id      int64  `json:"id"          v:"required#请输入订单留言ID"`
	OrderId string `json:"order_id"    v:"required#请输入订单编号"`
	Remark  string `json:"remark"      v:"required|y_message#请输入留言内容"`
}
type BuyerOrderMessageRemoveReq struct {
	g.Meta `path:"/trade/orderMessage/remove" tags:"订单留言" method:"post" summary:"留言删除接口" auth:"res:BuyerOrder:u"`

	Ids []int64 `json:"ids"          v:"required#请输入留言ID"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 列表
// ---------------------------------------------------------------------------------------------------------------------

type BuyerOrderMessageListReq struct {
	g.Meta `path:"/trade/orderMessage/list" tags:"订单留言" method:"get" summary:"订单留言列表接口" auth:"res:BuyerOrder:r"`
	model.PaginationInput
	Sort string `json:"sort"  d:"desc"        v:"in:desc,asc"                       dc:"排序条件" `
	Sidx string `json:"sidx"  d:"created_at"  v:"required|in:created_at"            dc:"排序字段" `
	model.TimeRange

	OrderId string `json:"order_id"    v:"required#请输入订单编号"   dc:"订单编号"`
	Search  string `json:"search"      v:"y_search"` // 搜索
}

type BuyerOrderMessageListRes model.OrderRemarkListOutput
