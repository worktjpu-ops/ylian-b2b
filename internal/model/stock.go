package model

import (
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

type StockBillItemVo struct {
	StockBillItemId       int64             // 编号
	StockBillId           string            // 订单编号
	SupplierId            int64             // 供应商 id
	StoreId               uint              // 店铺编号
	OrderId               string            // 源单号码
	OrderItemId           uint64            // 订单商品表编号
	CategoryId            uint              // 分类
	ProductId             uint64            // 产品编号
	ItemId                uint64            // 货品编号
	UnitId                int64             // 单位编号
	ItemName              string            // 商品名称
	BillItemQuantity      float64           // 商品数量
	BillItemUnitPrice     float64           // 单价
	BillItemSubtotal      float64           // 小计
	WarehouseId           int64             // 所属仓库
	WarehouseItemQuantity int64             // 库存量
	BillTypeId            BillTypeEnum      // 业务类别(ENUM):2750-入库;2700-出库
	TransportTypeId       TransportTypeEnum // 库存类型(ENUM): TransportTypeId
	BillItemRemark        string            // 备注
}

type StockAddBillInput struct {
	StockBillId         string            // 购货(退货)单编号
	SupplierId          int64             // 供应商 id
	StoreId             uint              // 所属店铺
	OrderId             string            // 源单号码:一个订单一个出入库记录可以拆单
	BillTypeId          BillTypeEnum      // 业务类别purchase_type_id, sale_type_id(ENUM):2750-入库;2700-出库;2855-采购订单;2850-销售订单
	TransportTypeId     TransportTypeEnum // 库存类型(ENUM): TransportTypeId
	WarehouseId         int64             // 所属仓库
	EmployeeId          int64             // 经办人
	AdminId             uint              // 制单人
	StockBillOtherMoney float64           // 其它金额
	StockBillAmount     float64           // 单据金额
	StockBillSrcId      string            // 关联编号
	State               StockStateEnum    // 状态: 10-待审核;20-已审核；30-已删除；40-作废
	StateRemark         string            // 状态备注
	BillRemark          string            // 单据备注
	StockBillDate       *gtime.Time       // 单据日期

	Skus []*StockBillItemVo `json:"skus" dc:"商品明细"`
}

type StockAuditBillInput struct {
	StockBillId string            // 购货(退货)单编号
	Bill        *entity.StockBill `json:"-"`
	StoreId     uint              // 所属店铺
	EmployeeId  uint              // 经办人
	State       StockStateEnum    // 状态: 10-待审核;20-已审核；30-已删除；40-作废
	Reversal    bool              `json:"-"` // 是否反审核
}

// StockEditInput 库存编辑
type StockEditInput struct {
}

type StockListInput struct {
	ml.BaseList
	Where  *do.WarehouseItem // 查询条件
	Search string            `json:"search"      v:"y_search"` // 搜索
}

type StockWarehouseVo struct {
	Id     int64  `json:"id"     orm:"id"            ` // 仓库编号
	Number string `json:"number" orm:"number"        ` // 仓库编号
	Name   string `json:"name"   orm:"name"          ` // 仓库名称
}

type StockListVo struct {
	*entity.WarehouseItem
	Warehouse   *StockWarehouseVo    `json:"warehouse"`
	ProductItem *entity.ProductItem  `json:"product_item"`
	SkuSpec     []*ISpecVo           `json:"sku_spec"`
	ItemUnit    []*ProductItemUnitVo `json:"item_unit"`
}

type StockListOutput ml.Pagination[*StockListVo]

type StockBillListInput struct {
	ml.BaseList
	TimeRange
	Where  do.StockBill // 查询条件
	Search string       `json:"search"`
}

type StockBillListVo struct {
	*entity.StockBill
	Warehouse *StockWarehouseVo `json:"warehouse"`
}

type StockBillListOutput ml.Pagination[*StockBillListVo]

type StockBillDetailInput struct {
	ml.BaseList
	Where do.StockBillItem
}

type StockBillDetailOutput struct {
	StockBillListVo
	Skus []struct {
		*entity.StockBillItem
		SkuSpec  []*ISpecVo           `json:"sku_spec"      orm:"sku_spec"      ` // 商品规格
		ItemUnit []*ProductItemUnitVo `json:"item_unit"     orm:"item_unit"     ` // 商品单位
		UnitName string               `json:"unit_name"`
	} `json:"skus"`
}

type SellerStockImportInput struct {
	File *ghttp.UploadFile `json:"file"`
}

type SellerStockImportOutput struct {
	ErrFilePath string `json:"err_file_path"`
	StockId     string `json:"stock_id"`
}

type StockBillMakeAsInput struct {
	StockId string         `json:"stock_id"`
	StoreId uint           `json:"-"`
	UserId  uint           `json:"-"`
	State   StockStateEnum `json:"-"`
}

type StockTransferListInput struct {
	ml.BaseList
	Where  do.TransferBill
	Search string `json:"search"      v:"y_search"` // 搜索
}

type StockTransferListVo struct {
	*entity.TransferBill
	FromWarehouse *StockWarehouseVo `json:"from_warehouse"`
	ToWarehouse   *StockWarehouseVo `json:"to_warehouse"`
}

type StockTransferListOutput ml.Pagination[*StockTransferListVo]

type StockTransferDetailInput struct {
	Where do.TransferBill
}

type StockTransferDetailOutput struct {
	*entity.TransferBill
	FromWarehouse *StockWarehouseVo `json:"from_warehouse"`
	ToWarehouse   *StockWarehouseVo `json:"to_warehouse"`
	Skus          []struct {
		*entity.TransferBillItem
		SkuSpec  []*ISpecVo           `json:"sku_spec"      orm:"sku_spec"      ` // 商品规格
		ItemUnit []*ProductItemUnitVo `json:"item_unit"     orm:"item_unit"     ` // 商品单位
		UnitName string               `json:"unit_name"`
	} `json:"skus"`
}

type StockTransferCreateSku struct {
	ItemId     int64               `json:"item_id"       v:"required#请输入商品编号"`       // 商品编号
	UnitId     int64               `json:"unit_id"       v:"required#请输入单位编号"`       // 单位编号
	Quantity   float64             `json:"quantity"      v:"required|min:1#请输入商品数量"` // 购买商品数量
	UnitPrice  float64             `json:"unit_price"    v:"required|min:0#请输入商品单价" dc:"单价"`
	OriginItem *entity.ProductItem `json:"-"`
	Remark     string              `json:"remark" ` // 备注
}

type StockTransferCreateBillInput struct {
	FromWarehouseId int64                     `json:"from_warehouse_id"`
	ToWarehouseId   int64                     `json:"to_warehouse_id"`
	Remark          string                    `json:"remark"`
	StoreId         uint                      `json:"store_id"`
	UserId          uint                      `json:"user_id"`
	Skus            []*StockTransferCreateSku `json:"skus" dc:"商品明细"`
}

type StockTransferCreateBillOutput struct {
	BillId string `json:"bill_id"`
}

type StockTransferOverallAuditInput struct {
	BillId       string `json:"bill_id"`
	StoreId      uint   `json:"store_id"`
	UserId       uint   `json:"user_id"`
	TransferType string `json:"-"` // out, in
}

type StocktakingListInput struct {
	ml.BaseList
	Where       *do.StocktakingBase // 查询条件
	Search      string              `json:"search"      v:"y_search"` // 搜索盘点单号
	AuditStatus int                 `json:"audit_status"`             // 审核状态：0-待审核，1-已审核，2-已作废
	WarehouseId int                 `json:"warehouse_id"      `       // 仓库编号
	TimeRange
}

type StocktakingListVo struct {
	*entity.StocktakingBase
	Warehouse *StockWarehouseVo `json:"warehouse"`
}

type StocktakingListOutput ml.Pagination[*StocktakingListVo]

type StocktakingDetailVo struct {
	*entity.StocktakingItem
	ProductItem *entity.ProductItem  `json:"product_item"`
	Unit        []*ProductItemUnitVo `json:"unit"` //商品单位
	Spec        []*ISpecVo           `json:"spec"` //商品规格
}

type StocktakingDetailOutput ml.Pagination[*StocktakingDetailVo]

type StocktakingDetailInput struct {
	ml.BaseList
	Where   *do.StocktakingItem // 查询条件
	AuditId string              `json:"audit_id"      ` //盘点单号
}

type StocktakingItem struct {
	ProductId     int64   `json:"product_id"               `      // 商品编号（冗余）
	ItemId        int64   `json:"item_id"          `              // SKU
	UnitId        int     `json:"unit_id"            `            // 商品单位id（冗余）
	AuditQuantity float64 `json:"audit_quantity"          `       // 盘点数量
	AuditRemark   string  `json:"audit_remark"                  ` // 备注
}

type StocktakingAddInput struct {
	StoreId          uint               `json:"store_id"                  `                                // 所属店铺
	UserId           uint               `json:"user_id"                  `                                 // 制单人
	WarehouseId      int                `json:"warehouse_id"        `                                      // 仓库编号
	StocktakingItems []*StocktakingItem `json:"stocktaking_items"                 v:"required#请输入盘点商品SKU"` // 盘点商品
	AuditRemark      string             `json:"audit_remark"                  `                            // 备注
}

type StocktakingAddOutput struct {
	AuditId string `json:"audit_id"`
}

type StocktakingAuditInput struct {
	StoreId     uint   `json:"store_id"                  ` // 所属店铺
	UserId      uint   `json:"user_id"                  `  // 制单人
	AuditId     string `json:"audit_id"`                   // 库存盘点单号
	AuditStatus int    `json:"audit_status"`               // 审核状态：0-待审核，1-已审核，2-已作废
}

type StocktakingAuditOutput struct {
}

type StocktakingBaseInput struct {
	StoreId uint   `json:"store_id"                  ` // 所属店铺
	AuditId string `json:"audit_id"`                   // 库存盘点单号
}

type StocktakingBaseOutput struct {
	*entity.StocktakingBase
	Warehouse *entity.WarehouseBase `json:"warehouse"` // 仓库
}

type StocktakingExportInput struct {
	StoreId uint   `json:"store_id"                  ` // 所属店铺
	AuditId string `json:"audit_id"`                   // 库存盘点单号
}

type StocktakingExportOutput struct {
}

type StockAlarmListInput struct {
	ml.BaseList

	StoreId   uint   `json:"store_id"                  ` // 所属店铺
	Search    string `json:"search"      v:"y_search"`   // 搜索商品名称或者商品编码
	AlarmType string `json:"alarm_type"`                 // 异常告警类型
	GroupId   []uint `json:"group_id"  `                 // 商品分租
	ProductId uint64 `json:"product_id"`
}

type StockAlarmEditQuantityInput struct {
	StoreId         uint    `json:"store_id"            ` // 所属店铺
	ItemId          uint64  `json:"item_id"             `
	ItemMinQuantity float64 `json:"item_min_quantity"   ` // 最低安全库存
	ItemMaxQuantity float64 `json:"item_max_quantity"   ` // 最高安全库存
}

type StockAlarmEditQuantityOutput struct {
}

type StocktakingImportInput struct {
	File *ghttp.UploadFile `json:"file"`
}

type StocktakingImportOutput struct {
	ErrFilePath string `json:"err_file_path"`
	AuditId     string `json:"audit_id"`
}

type StocktakingTplProductInput struct {
	WarehouseId int    `json:"warehouse_id"        `                    // 仓库编号
	GroupId     []uint `json:"group_id"    where:"IN"                 ` // 商品分租
}

type StockAlarmListVo struct {
	*entity.ProductItem
	SkuSpec           []*ISpecVo           `json:"sku_spec"`
	ItemUnit          []*ProductItemUnitVo `json:"item_unit"`
	Quantity          float64              `json:"quantity"`
	AvailableQuantity float64              `json:"available_quantity"`
	WarehouseItem     []*StockAlarmWaVo    `json:"warehouse_item"`
}
type StockAlarmWaVo struct {
	*entity.WarehouseItem
	Name string `json:"name"   orm:"name"          ` // 仓库名称
}

type StockAlarmListOutput ml.Pagination[*StockAlarmListVo]
