package model

import (
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

type PurchaseListInput struct {
	ml.BaseList
	TimeRange
	Where     do.SupplierOrder
	Search    string `json:"search" v:"y_search"` // 搜索
	OrderType int    `json:"-"`
}

type PurchaseListVo struct {
	*entity.SupplierOrder
	Warehouse struct {
		Id     int64  `json:"id"     orm:"id"            ` // 仓库编号
		Number string `json:"number" orm:"number"        ` // 仓库编号
		Name   string `json:"name"   orm:"name"          ` // 仓库名称
	} `json:"warehouse"`
}

type PurchaseListOutput = ml.Pagination[*PurchaseListVo]

type PurchaseCreateSku struct {
	ItemId     int64               `json:"item_id"       v:"required#请输入商品编号"`                       // 商品编号
	UnitId     int64               `json:"unit_id"       v:"required#请输入单位编号"`                       // 单位编号
	Quantity   float64             `json:"quantity"      v:"required|min:0.01#请输入商品数量|商品数量最小为 0.01"` // 购买商品数量
	UnitPrice  float64             `json:"unit_price"    v:"required|min:0#请输入商品单价" dc:"单价"`
	OriginItem *entity.ProductItem `json:"-"`
	Remark     string              `json:"remark" ` // 备注
}

type PurchaseCreateInput struct {
	SupplierId   int64       `json:"supplier_id" v:"required|min:1#请选择供应商"` // 供应商编号
	WarehouseId  int64       `json:"warehouse_id" v:"min:0#请选择仓库"`          // 仓库 id
	UserId       uint        `json:"-"`
	StoreId      uint        `json:"-"`
	OrderType    int         `json:"-"`
	DeliveryTime *gtime.Time `json:"delivery_time"` // 交货时间
	Remark       string      `json:"remark" `       // 备注
	Skus         []*PurchaseCreateSku
}

type PurchaseCreateOutput struct {
	OrderId string `json:"order_id"`
}

type PurchaseDetailInput struct {
	Where do.SupplierOrder
}

type PurchaseDetailItemVo struct {
	*entity.SupplierOrderItem
	Warehouse struct {
		Id     int64  `json:"id"     orm:"id"            ` // 仓库编号
		Number string `json:"number" orm:"number"        ` // 仓库编号
		Name   string `json:"name"   orm:"name"          ` // 仓库名称
	} `json:"warehouse"`
	SkuSpec  []*ISpecVo           `json:"sku_spec"      orm:"sku_spec"      ` // 商品规格
	ItemUnit []*ProductItemUnitVo `json:"item_unit"     orm:"item_unit"     ` // 商品单位
	UnitName string               `json:"unit_name"`
	NeedSign float64              `json:"need_sign"`
}

type PurchaseDetailOutput struct {
	*entity.SupplierOrder
	Warehouse struct {
		Id     int64  `json:"id"     orm:"id"            ` // 仓库编号
		Number string `json:"number" orm:"number"        ` // 仓库编号
		Name   string `json:"name"   orm:"name"          ` // 仓库名称
	} `json:"warehouse"`
	Supplier *entity.Supplier        `json:"supplier"`
	Skus     []*PurchaseDetailItemVo `json:"skus"`
}

type PurchaseAuditInput struct {
	OrderId   string `json:"order_id"`
	StoreId   uint   `json:"-"`
	OrderType int    `json:"-"`
}

type PurchaseSignStockSku struct {
	ItemId   uint64  `json:"item_id"       v:"required#请输入商品编号"`                      // 商品编号
	Quantity float64 `json:"quantity"      v:"required|min:0.01#请输入商品数量商品数量最小为 0.01"` // 购买商品数量
	Remark   string  `json:"remark"      d:"" `                                       // 备注
}

type PurchaseSignStockInput struct {
	OrderId     string                  `json:"order_id"`
	WarehouseId int64                   `json:"warehouse_id" v:"required|min:1#请选择仓库"` // 仓库 idß
	StoreId     uint                    `json:"-"`
	UserId      uint                    `json:"-"`
	OrderType   int                     `json:"-"`
	Skus        []*PurchaseSignStockSku `json:"skus" v:"required|min:1#请输入商品"`
}

type PurchaseSignStockOutput struct {
	OrderId string `json:"order_id"`
	StockId string `json:"stock_id"`
}

type PurchaseBillInput struct {
	ml.BaseList
	Where do.StockBill
	TimeRange
	Search string `json:"search" v:"y_search"` // 搜索
}

type PurchaseBillSkuVo struct {
	*entity.StockBillItem
	ProductItem *entity.ProductItem  `json:"product_item"`
	SkuSpec     []*ISpecVo           `json:"sku_spec"`
	ItemUnit    []*ProductItemUnitVo `json:"item_unit"`
}

type PurchaseBillVo struct {
	*entity.StockBill
	Warehouse struct {
		Id     int64  `json:"id"     orm:"id"            ` // 仓库编号
		Number string `json:"number" orm:"number"        ` // 仓库编号
		Name   string `json:"name"   orm:"name"          ` // 仓库名称
	} `json:"warehouse"`
	Skus []*PurchaseBillSkuVo `json:"skus"`
}

type PurchaseBillOutput = ml.Pagination[*PurchaseBillVo]

type PurchaseListPaymentInput struct {
	ml.BaseList
	Where do.SupplierOrderPayment
}

type PurchaseListPaymentOutput = []*entity.SupplierOrderPayment

type PurchaseStatPaymentInput struct {
	OrderId string `json:"order_id"`
	StoreId uint
}
type PurchaseStatPaymentOutput struct {
	OrderId       string  `json:"order_id"`
	Amount        float64 `json:"amount"`
	AmountPaid    float64 `json:"amount_paid"`
	PendingAmount float64 `json:"pending_amount"`
}

type PurchaseCreatePaymentInput struct {
	UserId       uint        `json:"user_id"`
	StoreId      uint        `json:"store_id"`
	OrderId      string      `json:"order_id"`
	Amount       float64     `json:"amount" v:"required|min:0.01#请输入支付金额"`
	PayTime      *gtime.Time `json:"pay_time"`
	TradeTypeId  uint        `json:"-"`
	OrderType    int         `json:"-"`
	PayAccountId int64       `json:"pay_account_id"`
	Remark       string      `json:"remark"`
}

type PurchaseCreatePaymentOutput struct {
	PayId int64
}

type PurchasePaymentMakeAsInput struct {
	OrderId     string `json:"order_id"`
	UserId      uint   `json:"-"`
	PayId       int64  `json:"pay_id"`
	TradeTypeId uint   `json:"-"`
	VoidRemark  string `json:"void_remark"`
	OrderType   int    `json:"-"`
	StoreId     uint
}

type PurchaseStatLastProductListInput struct {
	ml.BaseList
	Where     do.SupplierOrderItem
	LastPrice int `json:"-"`
}

type PurchaseStatLastProductListItem struct {
	ItemId       uint64 `json:"item_id"`
	UnitId       uint64 `json:"unit_id"`
	ProductId    int64  `json:"product_id"`
	ProductGroup struct {
		GroupId   int64  `json:"group_id"`   // 分类编号
		GroupName string `json:"group_name"` // 分类名称
	} `json:"product_group"`
	SupplierId   int64     `json:"supplier_id"`
	RecentPrices []float64 `json:"recent_prices"` // 最近 n 次价格
	MaxPrice     float64   `json:"max_price"`
	MinPrice     float64   `json:"min_price"`
	AvgPrice     float64   `json:"avg_price"`
	ProductItem  struct {
		ItemId     uint64 `json:"item_id"`
		ItemName   string `json:"item_name"`
		ItemNumber string `json:"item_number"`
	} `json:"product_item"`
	SkuSpec  []*ISpecVo           `json:"sku_spec"`
	ItemUnit []*ProductItemUnitVo `json:"item_unit"`
	Supplier struct {
		SupplierId int64  `json:"supplier_id"` // 供应商 id
		Name       string `json:"name"`        // 供应商名称
		Code       string `json:"code"`        // 供应商编码
	} `json:"supplier"`
}

type PurchaseStatLastProductListOutput = ml.Pagination[*PurchaseStatLastProductListItem]

type PurchaseStatOrderProductSummaryInput struct {
	ml.BaseList
	Where do.SupplierOrderItem
}

type PurchaseStatOrderProductSummaryOutput struct {
	OrderCount              int     `json:"order_count"`                // 采购订单数量
	ItemQuantityCount       float64 `json:"item_quantity_count"`        // 采购订单商品数量
	ItemQuantityReturnCount float64 `json:"item_quantity_return_count"` // 采购退单商品数量
	TotalOrderAmount        float64 `json:"total_order_amount"`         // 采购订单总金额
	TotalOrderReturnAmount  float64 `json:"total_order_return_amount"`  // 采购退单总金额
	TotalItemQuantity       float64 `json:"total_item_quantity"`        // 合计数量
	TotalAmount             float64 `json:"total_amount"`               // 合计金额
}

type PurchaseStatOrderProductListInput struct {
	ml.BaseList
	Where  do.SupplierOrderItem
	Search string `json:"search" v:"y_search"` // 搜索
}

type PurchaseStatOrderProductListItem struct {
	*entity.SupplierOrderItem
	ProductId    int64 `json:"product_id"`
	ProductGroup struct {
		GroupId   int64  `json:"group_id"`   // 分类编号
		GroupName string `json:"group_name"` // 分类名称
	} `json:"product_group"`
	ProductItem struct {
		ItemId     uint64 `json:"item_id"`
		ItemName   string `json:"item_name"`
		ItemNumber string `json:"item_number"`
	} `json:"product_item"`
	SkuSpec  []*ISpecVo         `json:"sku_spec"`
	ItemUnit *ProductItemUnitVo `json:"item_unit"`
	Supplier struct {
		SupplierId int64  `json:"supplier_id"` // 供应商 id
		Name       string `json:"name"`        // 供应商名称
		Code       string `json:"code"`        // 供应商编码
	} `json:"supplier"`
}

type PurchaseStatOrderProductListOutput = ml.Pagination[*PurchaseStatOrderProductListItem]

type PurchaseStatOrderSupplierSummaryInput struct {
	ml.BaseList
	Where  do.SupplierOrderItem
	Search string `json:"search" v:"y_search"` // 搜索
}

type PurchaseStatOrderSupplierSummaryOutput struct {
	OrderCount              int     `json:"order_count"`                // 采购订单数量
	ItemQuantityCount       float64 `json:"item_quantity_count"`        // 采购订单商品数量
	ItemQuantityReturnCount float64 `json:"item_quantity_return_count"` // 采购退单商品数量
	TotalOrderAmount        float64 `json:"total_order_amount"`         // 采购订单总金额
	TotalOrderReturnAmount  float64 `json:"total_order_return_amount"`  // 采购退单总金额
	TotalItemQuantity       float64 `json:"total_item_quantity"`        // 合计数量
	TotalAmount             float64 `json:"total_amount"`               // 合计金额
}

type PurchaseStatOrderSupplierListInput struct {
	ml.BaseList
	Where  do.SupplierOrderItem
	Search string `json:"search" v:"y_search"` // 搜索
}

type PurchaseStatOrderSupplierListItem struct {
	ItemId       int64 `json:"item_id"`
	ProductId    int64 `json:"product_id"`
	ProductGroup struct {
		GroupId   int64  `json:"group_id"`   // 分类编号
		GroupName string `json:"group_name"` // 分类名称
	} `json:"product_group"`
	SupplierId int64 `json:"supplier_id"`
	Supplier   struct {
		SupplierId int64  `json:"supplier_id"` // 供应商 id
		Name       string `json:"name"`        // 供应商名称
		Code       string `json:"code"`        // 供应商编码
	} `json:"supplier"`
	ProductItem struct {
		ItemId     uint64 `json:"item_id"`
		ItemName   string `json:"item_name"`
		ItemNumber string `json:"item_number"`
	} `json:"product_item"`
	SkuSpec  []*ISpecVo         `json:"sku_spec"`
	ItemUnit *ProductItemUnitVo `json:"item_unit"`
	UnitId   int64              `json:"unit_id"`

	OrderUnitQuantityCount       float64 `json:"order_unit_quantity_count"`        // 采购订单数量
	OrderReturnUnitQuantityCount float64 `json:"order_return_unit_quantity_count"` // 采购退单数量
	TotalOrderAmount             float64 `json:"total_order_amount"`               // 采购订单总金额
	TotalOrderReturnAmount       float64 `json:"total_order_return_amount"`        // 采购退单总金额

	TotalQuantityCount float64 `json:"total_quantity_count"` // 合计数量
	TotalAmount        float64 `json:"total_amount"`         // 合计金额
}

type PurchaseStatOrderSupplierListOutput = ml.Pagination[*PurchaseStatOrderSupplierListItem]

type PurchaseStatStockProductSummaryInput struct {
	ml.BaseList
	Where  do.StockBill
	Search string `json:"search" v:"y_search"` // 搜索
}

type PurchaseStatStockProductSummaryOutput struct {
	OrderCount             int     `json:"order_count"`               // 采购订单数量
	OrderReturnCount       int     `json:"order_return_count"`        // 采购退单数量
	TotalOrderAmount       float64 `json:"total_order_amount"`        // 采购订单总金额
	TotalOrderReturnAmount float64 `json:"total_order_return_amount"` // 采购退单总金额
	TotalAmount            float64 `json:"total_amount"`              // 合计金额
}

type PurchaseStatStockProductListInput struct {
	ml.BaseList
	Where  do.StockBillItem
	Search string `json:"search" v:"y_search"` // 搜索
}

type PurchaseStatProductListItem struct {
	ItemId       int64 `json:"item_id"`
	ProductId    int64 `json:"product_id"`
	ProductGroup struct {
		GroupId   int64  `json:"group_id"`   // 分类编号
		GroupName string `json:"group_name"` // 分类名称
	} `json:"product_group"`
	ProductItem struct {
		ItemId     uint64 `json:"item_id"`
		ItemName   string `json:"item_name"`
		ItemNumber string `json:"item_number"`
	} `json:"product_item"`
	SkuSpec  []*ISpecVo         `json:"sku_spec"`
	ItemUnit *ProductItemUnitVo `json:"item_unit"`
	UnitId   int64              `json:"unit_id"`

	OrderUnitQuantityCount       float64 `json:"order_unit_quantity_count"`        // 采购订单数量
	OrderReturnUnitQuantityCount float64 `json:"order_return_unit_quantity_count"` // 采购退单数量
	TotalOrderAmount             float64 `json:"total_order_amount"`               // 采购订单总金额
	TotalOrderReturnAmount       float64 `json:"total_order_return_amount"`        // 采购退单总金额

	TotalQuantityCount float64 `json:"total_quantity_count"` // 合计数量
	TotalAmount        float64 `json:"total_amount"`         // 合计金额
}

type PurchaseStatStockProductListOutput = ml.Pagination[*PurchaseStatProductListItem]

type PurchaseStatStockSupplierSummaryInput struct {
	ml.BaseList
	Where  do.StockBill
	Search string `json:"search" v:"y_search"` // 搜索
}

type PurchaseStatStockSupplierSummaryOutput struct {
	OrderCount             int     `json:"order_count"`               // 采购订单数量
	OrderReturnCount       int     `json:"order_return_count"`        // 采购退单数量
	TotalOrderAmount       float64 `json:"total_order_amount"`        // 采购订单总金额
	TotalOrderReturnAmount float64 `json:"total_order_return_amount"` // 采购退单总金额
	TotalAmount            float64 `json:"total_amount"`              // 合计金额
}

type PurchaseStatStockSupplierListInput struct {
	ml.BaseList
	Where  do.StockBillItem
	Search string `json:"search" v:"y_search"` // 搜索
}

type PurchaseStatSupplierProductListItem struct {
	ItemId       int64 `json:"item_id"`
	ProductId    int64 `json:"product_id"`
	ProductGroup struct {
		GroupId   int64  `json:"group_id"`   // 分类编号
		GroupName string `json:"group_name"` // 分类名称
	} `json:"product_group"`
	SupplierId int64 `json:"supplier_id"`
	Supplier   struct {
		SupplierId int64  `json:"supplier_id"` // 供应商 id
		Name       string `json:"name"`        // 供应商名称
		Code       string `json:"code"`        // 供应商编码
	} `json:"supplier"`
	ProductItem struct {
		ItemId     uint64 `json:"item_id"`
		ItemName   string `json:"item_name"`
		ItemNumber string `json:"item_number"`
	} `json:"product_item"`
	SkuSpec  []*ISpecVo         `json:"sku_spec"`
	ItemUnit *ProductItemUnitVo `json:"item_unit"`
	UnitId   int64              `json:"unit_id"`

	OrderUnitQuantityCount       float64 `json:"order_unit_quantity_count"`        // 采购订单数量
	OrderReturnUnitQuantityCount float64 `json:"order_return_unit_quantity_count"` // 采购退单数量
	TotalOrderAmount             float64 `json:"total_order_amount"`               // 采购订单总金额
	TotalOrderReturnAmount       float64 `json:"total_order_return_amount"`        // 采购退单总金额

	TotalQuantityCount float64 `json:"total_quantity_count"` // 合计数量
	TotalAmount        float64 `json:"total_amount"`         // 合计金额
}

type PurchaseStatStockSupplierListOutput = ml.Pagination[*PurchaseStatSupplierProductListItem]
