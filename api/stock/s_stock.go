package stock

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

// SellerStockReq 仓库出入明细
type SellerStockReq struct {
	g.Meta `path:"/stock" tags:"库存" method:"get" summary:"库存明细" auth:"res:SelleStock:r"`

	model.PaginationInput

	Search      string   `json:"search"      v:"y_search"` // 搜索
	CategoryId  uint     `json:"category_id" dc:"分类"`
	WarehouseId []int    `json:"warehouse_id" dc:"仓库 id"`
	ProductId   []uint64 `json:"product_id"`
}

type SellerStockRes model.StockListOutput
