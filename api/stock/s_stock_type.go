package stock

import (
	"github.com/gogf/gf/v2/frame/g"
)

// SellerStockTypeReq 仓库出入库类型
type SellerStockTypeReq struct {
	g.Meta `path:"/stock/type" tags:"库存" method:"get" summary:"获取出入库类型" auth:"res:SelleStock:r"`
	Type   string `json:"type" v:"in:in,out" dc:"入库类型"`
}

type SellerStockTypeVo struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

type SellerStockTypeRes []SellerStockTypeVo
