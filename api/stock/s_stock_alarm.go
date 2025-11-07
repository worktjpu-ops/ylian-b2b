package stock

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

// SellerStockAlarmReq 库存告警
type SellerStockAlarmReq struct {
	g.Meta `path:"/stock/alarm/list" tags:"库存告警" method:"get" summary:"库存告警列表" auth:"res:SelleStock:r"`
	model.PaginationInput

	AlarmType   string `json:"alarm_type" dc:"异常告警类型" d:"all" v:"required|in:all,expired_product,near_expiration_product,min_quantity,max_quantity#请输入异常告警方式" dc:"全部-all; 过期商品-expired_product; 临期商品-near_expiration_product; 低于最低库存-min_quantity; 高于最高库存-max_quantity"`
	WarehouseId []int  `json:"warehouse_id" dc:"仓库 id"`
	Search      string `json:"search"      v:"y_search"`                // 搜索商品名称或者商品编码
	GroupId     []uint `json:"group_id"    where:"IN"                 ` // 商品分租
	ProductId   uint64 `json:"product_id"`
}

type SellerStockAlarmRes model.StockAlarmListOutput

// SellerStockAlarmEditQuantityReq 库存告警-编辑最低库存告警值，最高库存告警值
type SellerStockAlarmEditQuantityReq struct {
	g.Meta `path:"/stock/alarm/edit/quantity" tags:"库存告警" method:"post" summary:"库存告警-库存数量告警设置" auth:"res:SelleStock:u"`

	ItemId          uint64  `json:"item_id"             v:"required#请输入商品编码"`
	ItemMinQuantity float64 `json:"item_min_quantity"   ` // 最低安全库存
	ItemMaxQuantity float64 `json:"item_max_quantity"   ` // 最高安全库存
}

type SellerStockAlarmEditQuantityRes struct {
}
