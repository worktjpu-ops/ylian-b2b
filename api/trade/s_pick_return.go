package trade

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model"
)

// ---------------------------------------------------------------------------------------------------------------------
// 退单列表
// ---------------------------------------------------------------------------------------------------------------------

type SellerPickReturnListReq struct {
	g.Meta `path:"/trade/pickReturn/list" tags:"退单" method:"get" summary:"退单列表接口" auth:"res:SellerPickReturn:r"`

	model.PaginationInput
	Sort string `json:"sort"  d:"desc"        v:"in:desc,asc"                       dc:"排序条件" `
	Sidx string `json:"sidx"  d:"created_at"  v:"required|in:created_at"            dc:"排序字段" `
	model.TimeRange

	Search                string `json:"search"                     v:"y_search"` // 搜索
	SearchBuyerStore      string `json:"search_buyer_store"         v:"y_search"` // 搜索客户
	SearchSNote           string `json:"search_note"                v:"y_search"` // 搜索备注
	SearchDeliveryAddress string `json:"search_delivery_address"    v:"y_search"` // 收货地址
	SearchSku             string `json:"search_sku"                 v:"y_search"` // 商品信息
	SearchSaleMan         string `json:"search_sale_man"            v:"y_search"` // 业务员
	SearchCreator         string `json:"search_creator"             v:"y_search"` // 制单人

	State        []model.PkRnStateEnum        `json:"state"`
	ReceiveState []model.PkRnReceiveStateEnum `json:"receive_state"`
	PayState     []model.PkRnPayStateEnum     `json:"pay_state"`
}

type SellerPickReturnListRes model.PickReturnListOutput

// ---------------------------------------------------------------------------------------------------------------------
// 退单详情
// ---------------------------------------------------------------------------------------------------------------------

type SellerPickReturnDetailReq struct {
	g.Meta `path:"/trade/pickReturn/detail" tags:"退单" method:"get" summary:"退单列表接口" auth:"res:SellerPickReturn:r"`

	PickReturnId string `json:"pick_return_id" v:"required#请输入出库退单编号"` // 出库退单编号
}

type SellerPickReturnDetailRes model.PickReturnDetail

// ---------------------------------------------------------------------------------------------------------------------
// 新增退单
// ---------------------------------------------------------------------------------------------------------------------

type PickReturnAddItem struct {
	ItemId          int64   `json:"item_id"       v:"required#请输入商品编号"` // 商品编号
	UnitId          int64   `json:"unit_id"       v:"required#请输入单位编号"` // 单位编号
	Quantity        float64 `json:"quantity"      v:"required#请输入数量"`   // 商品数量
	Price           float64 `json:"price"         v:"required#请输入价格"`   // 商品价格
	Remark          string  `json:"remark"`                             // 备注
	StockBillItemId int64   `json:"stock_bill_item_id"`                 //
}

type SellerPickReturnAddParams struct {
	OrderId      string              `json:"order_id"      `                         // 订单编号
	StockBillId  string              `json:"stock_bill_id" `                         // 出库单编号
	BuyerStoreId uint                `json:"buyer_store_id"    v:"required#请输入客户编号"` // 客户
	EmployeeId   uint                `json:"employee_id"       `                     // 业务员
	Remark       string              `json:"remark"`                                 // 备注
	UdId         int64               `json:"ud_id"             `                     // 收货地址编号
	Items        []PickReturnAddItem `json:"items" v:"required#请输入商品"`
}
type SellerPickReturnAddReq struct {
	g.Meta `path:"/trade/pickReturn/add" tags:"退单" method:"post" summary:"退单添加接口" auth:"res:SellerPickReturn:c"`

	SellerPickReturnAddParams
}

type SellerPickReturnAddRes struct{}

// ---------------------------------------------------------------------------------------------------------------------
// 编辑退单
// ---------------------------------------------------------------------------------------------------------------------

type SellerPickReturnEditReq struct {
	g.Meta `path:"/trade/pickReturn/edit" tags:"退单" method:"post" summary:"退单添加接口" auth:"res:SellerPickReturn:u"`

	PickReturnId string `json:"pick_return_id" v:"required#请输入出库退单编号"` // 出库退单编号
	SellerPickReturnAddParams
}

type SellerPickReturnEditRes struct {
	PickReturnId string `json:"pick_return_id"` // 出库退单编号
}

// ---------------------------------------------------------------------------------------------------------------------
// 审核退单
// ---------------------------------------------------------------------------------------------------------------------

type SellerPickReturnAuditReq struct {
	g.Meta `path:"/trade/pickReturn/audit" tags:"退单" method:"post" summary:"退单审核接口" auth:"res:SellerPickReturn:u"`

	Ids    []string            `json:"ids" v:"required#请输入出库退单编号"` // 出库退单编号
	State  model.PkRnStateEnum `json:"state"`
	Reason string              `json:"reason"`
}

type SellerPickReturnAuditRes struct {
	PickReturnId []string          `json:"pick_return_id"   ` // 退单号
	Err          map[string]string `json:"err"         `      // 退单失败原因
}

// ---------------------------------------------------------------------------------------------------------------------
// 回退退单
// ---------------------------------------------------------------------------------------------------------------------

type SellerPickReturnReBackReq struct {
	g.Meta `path:"/trade/pickReturn/reback" tags:"退单" method:"post" summary:"回退退单接口" auth:"res:SellerPickReturn:u"`

	PickReturnId string `json:"pick_return_id" v:"required#请输入出库退单编号"` // 出库退单编号
	Reason       string `json:"reason"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 退单入库
// ---------------------------------------------------------------------------------------------------------------------

type SellerPickReturnStockReturnReq struct {
	g.Meta `path:"/trade/pickReturn/stockReturn" tags:"退单" method:"post" summary:"退单入库接口" auth:"res:SellerPickReturn:u"`

	PickReturnId string `json:"pick_return_id" v:"required#请输入出库退单编号"` // 出库退单编号
	WarehouseId  uint   `json:"warehouse_id"   v:"required#请选择入库仓库"`   // 仓库编号
}

// ---------------------------------------------------------------------------------------------------------------------
// 删除退单
// ---------------------------------------------------------------------------------------------------------------------

type SellerPickReturnRemoveReq struct {
	g.Meta `path:"/trade/pickReturn/remove" tags:"退单" method:"post" summary:"退单删除接口" auth:"res:SellerPickReturn:d"`
	Ids    []string `json:"ids"    ` // 订单退单编号
}

type SellerPickReturnRemoveRes struct {
}

// ---------------------------------------------------------------------------------------------------------------------
// 退单退款
// ---------------------------------------------------------------------------------------------------------------------

type SellerPickReturnPayReq struct {
	g.Meta `path:"/trade/pickReturn/pay" tags:"退单" method:"post" summary:"退单退款接口" auth:"res:SellerPickReturn:u"`

	PickReturnId     string      `json:"pick_return_id" v:"required#请输入出库退单编号"` // 出库退单编号
	PaymentChannelId uint        `json:"payment_channel_id"`                    // 支付渠道
	PaymentTypeId    uint        `json:"payment_type_id"`                       // 支付方式(ENUM):1301-货到付款; 1302-在线支付; 1303-白条支付; 1304-现金支付; 1305-线下支付;
	BankID           int64       `json:"bank_id" `                              // 账户ID
	PayTime          *gtime.Time `json:"pay_time"`
	PayRemark        string      `json:"pay_remark"`
	PayAmount        float64     `json:"pay_amount"`
	PayDiscount      float64     `json:"pay_discount"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 添加
// ---------------------------------------------------------------------------------------------------------------------

type SellerPickReturnRemarkAddReq struct {
	g.Meta `path:"/trade/pickReturn/remark/add" tags:"退单" method:"post" summary:"备注添加接口" auth:"res:SellerPickReturn:u"`

	PickReturnId string `json:"pick_return_id" v:"required#请输入出库退单编号"` // 出库退单编号
	Remark       string `json:"remark"      v:"required|y_remark#请输入备注内容"`
}
type SellerPickReturnRemarkAddRes struct{}

type SellerPickReturnRemarkEditReq struct {
	g.Meta `path:"/trade/pickReturn/remark/edit" tags:"退单" method:"post" summary:"备注编辑接口" auth:"res:SellerPickReturn:u"`

	Id     int64  `json:"id"          v:"required#请输入备注ID"`
	Remark string `json:"remark"      v:"required|y_remark#请输入备注内容"`
}
type SellerPickReturnRemarkRemoveReq struct {
	g.Meta `path:"/trade/pickReturn/remark/remove" tags:"退单" method:"post" summary:"备注删除接口" auth:"res:SellerPickReturn:u"`

	Ids []int64 `json:"ids"          v:"required#请输入备注ID"`
}
type SellerPickReturnRemarkListReq struct {
	g.Meta `path:"/trade/pickReturn/remark/list" tags:"退单" method:"get" summary:"备注列表接口" auth:"res:SellerPickReturn:r"`
	model.PaginationInput
	Sort string `json:"sort"  d:"desc"        v:"in:desc,asc"                       dc:"排序条件" `
	Sidx string `json:"sidx"  d:"created_at"  v:"required|in:created_at"            dc:"排序字段" `
	model.TimeRange

	PickReturnId string `json:"pick_return_id" v:"required#请输入出库退单编号"` // 出库退单编号
	Search       string `json:"search"      v:"y_search"`              // 搜索
}

type SellerPickReturnRemarkListRes model.OrderRemarkListOutput
