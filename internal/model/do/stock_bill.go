package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// StockBill is the golang structure of table invoicing_stock_bill for DAO operations like Where/Data.
type StockBill struct {
	g.Meta              `orm:"table:invoicing_stock_bill, do:true"`
	StockBillId         interface{} // 购货(退货)单编号
	StoreId             interface{} // 所属店铺
	SupplierId          interface{} // 供应商 id
	OrderId             interface{} // 源单号码:一个订单一个出入库记录可以拆单
	BillTypeId          interface{} // 业务类别purchase_type_id, sale_type_id(ENUM):2750-入库;2700-出库;2855-采购订单;2850-销售订单
	TransportTypeId     interface{} // 库存类型(ENUM): TransportTypeId
	WarehouseId         interface{} // 所属仓库
	EmployeeId          interface{} // 经办人
	AdminId             interface{} // 制单人
	StockBillOtherMoney interface{} // 其它金额
	StockBillAmount     interface{} // 单据金额
	StockBillSrcId      interface{} // 关联编号
	State               interface{} // 状态: 10-待审核;20-已审核；30-已删除；40-作废
	StateRemark         interface{} // 状态备注
	BillRemark          interface{} // 单据备注
	StockBillDate       *gtime.Time // 单据日期
	CreatedAt           *gtime.Time //
	UpdatedAt           *gtime.Time //
}
