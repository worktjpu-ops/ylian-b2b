package stock

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

type SellerWarehouseEditStorageLocationReq struct {
	g.Meta `path:"/stock/warehouse/storage_location" tags:"仓库管理" method:"post" summary:"设置仓库商品货位" auth:"res:SellerWarehouse:u"`

	WarehouseId int    `json:"warehouse_id" v:"required#请输入仓库编号" dc:"仓库 id"`
	ItemId      []uint `json:"item_id" v:"required#请输入商品ID"`
	ZoneCode    string `json:"zone_code" v:"required|regex:^[a-zA-Z0-9]{1,3}$#请输入区域代码|区域代码格式错误"`    // 区域代码
	RowNum      string `json:"row_num" v:"required-with:ShelfNum|regex:^\\d{1,5}$#请输入排号|排号格式错误"`    // 排号（横向）
	ShelfNum    string `json:"shelf_num" v:"required-with:ColumnNum|regex:^\\d{1,5}$#请输入层号｜层号格式错误"` // 层号（纵向）
	ColumnNum   string `json:"column_num" v:"regex:^\\d{1,5}$#请输入层号｜层号格式错误"`                        // 列号（深度）
}

type SellerWarehouseEditStorageLocationRes model.StockBillListOutput
