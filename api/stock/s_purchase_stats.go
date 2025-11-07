package stock

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model"
)

type SellerPurchaseStatOrderProductSummaryReq struct {
	g.Meta         `path:"/stock/purchase/stats/order/product/summary" tags:"供应商的采购" method:"get" summary:"采购明细 统计摘要" auth:"res:SellePurchase:r"`
	StartTime      *gtime.Time `json:"start_time" dc:"开始日期" v:"date-format:Y-m-d H:i:s#时间格式错误" field:"created_at" where:"GE"`
	EndTime        *gtime.Time `json:"end_time"   dc:"结束日期" v:"date-format:Y-m-d H:i:s#时间格式错误" field:"created_at" where:"LE"`
	SupplierId     *int64      `json:"supplier_id" field:"supplier_id"`          // 供应商 id
	OrderType      []int64     `json:"order_type" field:"order_type" where:"IN"` // 订单类型
	WarehouseId    *int64      `json:"warehouse_id" field:"warehouse_id"`        // 仓库 id
	GroupId        []int64     `json:"group_id"`                                 // 商品分类（分组） id
	StockIdSearch  *string     `json:"stock_id_search"`                          // 出入库单号
	State          []int       `json:"state"`                                    // 采购状态:同订单一样
	WarehouseState []int       `json:"warehouse_state"`                          // 未入库，部分入库，全部入库
	ProductSearch  string      `json:"product_search"`                           // 商品名称等搜索
	Search         *string     `json:"search" field:"order_id"`
}

type SellerPurchaseStatOrderProductSummaryRes model.PurchaseStatOrderProductSummaryOutput

type SellerPurchaseStatOrderProductListReq struct {
	g.Meta `path:"/stock/purchase/stats/order/product/list" tags:"供应商的采购" method:"get" summary:"采购明细 列表" auth:"res:SellePurchase:r"`
	model.PaginationInput
	StartTime      *gtime.Time `json:"start_time" dc:"开始日期" v:"date-format:Y-m-d H:i:s#时间格式错误" field:"created_at" where:"GE"`
	EndTime        *gtime.Time `json:"end_time"   dc:"结束日期" v:"date-format:Y-m-d H:i:s#时间格式错误" field:"created_at" where:"LE"`
	SupplierId     *int64      `json:"supplier_id" field:"supplier_id"`          // 供应商 id
	OrderType      []int64     `json:"order_type" field:"order_type" where:"IN"` // 订单类型
	WarehouseId    *int64      `json:"warehouse_id" field:"warehouse_id"`        // 仓库 id
	GroupId        []int64     `json:"group_id"`                                 // 商品分类（分组） id
	StockIdSearch  *string     `json:"stock_id_search"`                          // 出入库单号
	State          []int       `json:"state"`                                    // 采购状态:同订单一样
	WarehouseState []int       `json:"warehouse_state"`                          // 未入库，部分入库，全部入库
	ProductSearch  string      `json:"product_search"`                           // 商品名称等搜索
	Search         *string     `json:"search" field:"order_id"`
}

type SellerPurchaseStatOrderProductListRes model.PurchaseStatOrderProductListOutput

type SellerPurchaseStatLastProductListReq struct {
	g.Meta `path:"/stock/purchase/stats/last/product/list" tags:"供应商的采购" method:"get" summary:"采购明细 列表" auth:"res:SellePurchase:r"`
	model.PaginationInput
	StartTime      *gtime.Time `json:"start_time" dc:"开始日期" v:"date-format:Y-m-d H:i:s#时间格式错误" field:"created_at" where:"GE"`
	EndTime        *gtime.Time `json:"end_time"   dc:"结束日期" v:"date-format:Y-m-d H:i:s#时间格式错误" field:"created_at" where:"LE"`
	SupplierId     *int64      `json:"supplier_id" field:"supplier_id"`          // 供应商 id
	OrderType      []int64     `json:"order_type" field:"order_type" where:"IN"` // 订单类型
	WarehouseId    *int64      `json:"warehouse_id" field:"warehouse_id"`        // 仓库 id
	GroupId        []int64     `json:"group_id"`                                 // 商品分类（分组） id
	StockIdSearch  *string     `json:"stock_id_search"`                          // 出入库单号
	State          []int       `json:"state"`                                    // 采购状态:同订单一样
	WarehouseState []int       `json:"warehouse_state"`                          // 未入库，部分入库，全部入库
	ProductSearch  string      `json:"product_search"`                           // 商品名称等搜索
	Search         *string     `json:"search" field:"order_id"`
}

type SellerPurchaseStatLastProductListRes model.PurchaseStatLastProductListOutput

type SellerPurchaseStatOrderSupplierSummaryReq struct {
	g.Meta         `path:"/stock/purchase/stats/order/supplier/summary" tags:"供应商的采购" method:"get" summary:"采购明细- 按供应商 统计摘要" auth:"res:SellePurchase:r"`
	StartTime      *gtime.Time `json:"start_time" dc:"开始日期" v:"date-format:Y-m-d H:i:s#时间格式错误" field:"created_at" where:"GE"`
	EndTime        *gtime.Time `json:"end_time"   dc:"结束日期" v:"date-format:Y-m-d H:i:s#时间格式错误" field:"created_at" where:"LE"`
	SupplierId     *int64      `json:"supplier_id" field:"supplier_id"`          // 供应商 id
	OrderType      []int64     `json:"order_type" field:"order_type" where:"IN"` // 订单类型
	WarehouseId    *int64      `json:"warehouse_id" field:"warehouse_id"`        // 仓库 id
	GroupId        []int64     `json:"group_id"`                                 // 商品分类（分组） id
	StockIdSearch  *string     `json:"stock_id_search"`                          // 出入库单号
	State          []int       `json:"state"`                                    // 采购状态:同订单一样
	WarehouseState []int       `json:"warehouse_state"`                          // 未入库，部分入库，全部入库
	ProductSearch  string      `json:"product_search"`                           // 商品名称等搜索
	Search         *string     `json:"search" field:"order_id"`
}

type SellerPurchaseStatOrderSupplierSummaryRes model.PurchaseStatOrderSupplierSummaryOutput

type SellerPurchaseStatOrderSupplierListReq struct {
	g.Meta `path:"/stock/purchase/stats/order/supplier/list" tags:"供应商的采购" method:"get" summary:"采购明细 按供应商 列表" auth:"res:SellePurchase:r"`
	model.PaginationInput
	StartTime      *gtime.Time `json:"start_time" dc:"开始日期" v:"date-format:Y-m-d H:i:s#时间格式错误" field:"created_at" where:"GE"`
	EndTime        *gtime.Time `json:"end_time"   dc:"结束日期" v:"date-format:Y-m-d H:i:s#时间格式错误" field:"created_at" where:"LE"`
	SupplierId     *int64      `json:"supplier_id" field:"supplier_id"`          // 供应商 id
	OrderType      []int64     `json:"order_type" field:"order_type" where:"IN"` // 订单类型
	WarehouseId    *int64      `json:"warehouse_id" field:"warehouse_id"`        // 仓库 id
	GroupId        []int64     `json:"group_id"`                                 // 商品分类（分组） id
	StockIdSearch  *string     `json:"stock_id_search"`                          // 出入库单号
	State          []int       `json:"state"`                                    // 采购状态:同订单一样
	WarehouseState []int       `json:"warehouse_state"`                          // 未入库，部分入库，全部入库
	ProductSearch  string      `json:"product_search"`                           // 商品名称等搜索
	Search         *string     `json:"search" field:"order_id"`
}

type SellerPurchaseStatOrderSupplierListRes model.PurchaseStatOrderSupplierListOutput

type SellerPurchaseStatProductSummaryReq struct {
	g.Meta `path:"/stock/purchase/stats/stock/product/summary" tags:"供应商的采购" method:"get" summary:"采购出入库汇总-按商品" auth:"res:SellePurchase:r"`
	model.TimeRange
	OrderStartTime  *gtime.Time `json:"order_start_time" dc:"开始日期" v:"date-format:Y-m-d H:i:s#时间格式错误"`
	OrderEndTime    *gtime.Time `json:"order_end_time"   dc:"结束日期" v:"date-format:Y-m-d H:i:s#时间格式错误"`
	ProductSearch   string      `json:"product_search"`    // 商品名称等搜索
	SupplierId      int64       `json:"supplier_id"`       // 供应商 id
	TransportTypeId int64       `json:"transport_type_id"` // 运输方式
	WarehouseId     int64       `json:"warehouse_id"`      // 仓库 id
	GroupId         []int64     `json:"group_id"`          // 商品分类（分组） id
	StockIdSearch   string      `json:"stock_id_search"`   // 出入库单号
	Search          string      `json:"search"`            // 单号
}

type SellerPurchaseStatProductSummaryRes model.PurchaseStatStockProductSummaryOutput

type SellerPurchaseStatProductListReq struct {
	g.Meta `path:"/stock/purchase/stats/stock/product/list" tags:"供应商的采购" method:"get" summary:"采购出入库汇总-按商品 列表" auth:"res:SellePurchase:r"`
	model.PaginationInput
	model.TimeRange
	OrderStartTime  *gtime.Time `json:"order_start_time" dc:"开始日期" v:"date-format:Y-m-d H:i:s#时间格式错误"`
	OrderEndTime    *gtime.Time `json:"order_end_time"   dc:"结束日期" v:"date-format:Y-m-d H:i:s#时间格式错误"`
	ProductSearch   string      `json:"product_search"`    // 商品名称等搜索
	SupplierId      int64       `json:"supplier_id"`       // 供应商 id
	TransportTypeId int64       `json:"transport_type_id"` // 运输方式
	WarehouseId     int64       `json:"warehouse_id"`      // 仓库 id
	GroupId         []int64     `json:"group_id"`          // 商品分类（分组） id
	StockIdSearch   string      `json:"stock_id_search"`   // 出入库单号
	Search          string      `json:"search"`            // 单号
}

type SellerPurchaseStatProductListRes model.PurchaseStatStockProductListOutput

type SellerPurchaseStatSupplierSummaryReq struct {
	g.Meta `path:"/stock/purchase/stats/stock/supplier/summary" tags:"供应商的采购" method:"get" summary:"采购出入库汇总-按供应商" auth:"res:SellePurchase:r"`
	model.TimeRange
	OrderStartTime  *gtime.Time `json:"order_start_time" dc:"开始日期" v:"date-format:Y-m-d H:i:s#时间格式错误"`
	OrderEndTime    *gtime.Time `json:"order_end_time"   dc:"结束日期" v:"date-format:Y-m-d H:i:s#时间格式错误"`
	ProductSearch   string      `json:"product_search"`    // 商品名称等搜索
	SupplierId      int64       `json:"supplier_id"`       // 供应商 id
	TransportTypeId int64       `json:"transport_type_id"` // 运输方式
	WarehouseId     int64       `json:"warehouse_id"`      // 仓库 id
	GroupId         []int64     `json:"group_id"`          // 商品分类（分组） id
	StockIdSearch   string      `json:"stock_id_search"`   // 出入库单号
	Search          string      `json:"search"`            // 单号
}

type SellerPurchaseStatSupplierSummaryRes model.PurchaseStatStockSupplierSummaryOutput

type SellerPurchaseStatSupplierListReq struct {
	g.Meta `path:"/stock/purchase/stats/stock/supplier/list" tags:"供应商的采购" method:"get" summary:"采购出入库汇总-按供应商 列表" auth:"res:SellePurchase:r"`
	model.PaginationInput
	model.TimeRange
	OrderStartTime  *gtime.Time `json:"order_start_time" dc:"开始日期" v:"date-format:Y-m-d H:i:s#时间格式错误"`
	OrderEndTime    *gtime.Time `json:"order_end_time"   dc:"结束日期" v:"date-format:Y-m-d H:i:s#时间格式错误"`
	ProductSearch   string      `json:"product_search"`    // 商品名称等搜索
	SupplierId      int64       `json:"supplier_id"`       // 供应商 id
	TransportTypeId int64       `json:"transport_type_id"` // 运输方式
	WarehouseId     int64       `json:"warehouse_id"`      // 仓库 id
	GroupId         []int64     `json:"group_id"`          // 商品分类（分组） id
	StockIdSearch   string      `json:"stock_id_search"`   // 出入库单号
	Search          string      `json:"search"`            // 单号
}

type SellerPurchaseStatSupplierListRes model.PurchaseStatStockSupplierListOutput
