package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// StockBill is the golang structure for table stock_bill.
type StockBill struct {
	StockBillId         string      `json:"stock_bill_id"          orm:"stock_bill_id"          ` // 购货(退货)单编号
	StoreId             uint        `json:"store_id"               orm:"store_id"               ` // 所属店铺
	OrderId             string      `json:"order_id"               orm:"order_id"               ` // 源单号码:一个订单一个出入库记录可以拆单
	SupplierId          int64       `json:"supplier_id"            orm:"supplier_id"            ` // 供应商 id
	BillTypeId          int         `json:"bill_type_id"           orm:"bill_type_id"           ` // 业务类别purchase_type_id, sale_type_id(ENUM):2750-入库;2700-出库;2855-采购订单;2850-销售订单
	TransportTypeId     int         `json:"transport_type_id"      orm:"transport_type_id"      ` // 库存类型(ENUM): TransportTypeId
	WarehouseId         int64       `json:"warehouse_id"           orm:"warehouse_id"           ` // 所属仓库
	EmployeeId          int64       `json:"employee_id"            orm:"employee_id"            ` // 经办人
	AdminId             int64       `json:"admin_id"               orm:"admin_id"               ` // 制单人
	StockBillOtherMoney float64     `json:"stock_bill_other_money" orm:"stock_bill_other_money" ` // 其它金额
	StockBillAmount     float64     `json:"stock_bill_amount"      orm:"stock_bill_amount"      ` // 单据金额
	StockBillSrcId      string      `json:"stock_bill_src_id"      orm:"stock_bill_src_id"      ` // 关联编号
	State               int         `json:"state"                  orm:"state"                  ` // 状态: 10-待审核;20-已审核；30-已删除；40-作废
	StateRemark         string      `json:"state_remark"           orm:"state_remark"           ` // 状态备注
	BillRemark          string      `json:"bill_remark"            orm:"bill_remark"            ` // 单据备注
	StockBillDate       *gtime.Time `json:"stock_bill_date"        orm:"stock_bill_date"        ` // 单据日期
	CreatedAt           *gtime.Time `json:"created_at"             orm:"created_at"             ` //
	UpdatedAt           *gtime.Time `json:"updated_at"             orm:"updated_at"             ` //
}
