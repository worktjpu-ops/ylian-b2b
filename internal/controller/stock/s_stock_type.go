package stock

import (
	"context"

	"yinglianai.com/api/stock"
	"yinglianai.com/internal/consts"
)

// TypeList 出入库类型
func (c *cSellerStock) TypeList(_ context.Context, req *stock.SellerStockTypeReq) (res stock.SellerStockTypeRes, err error) {
	if req.Type == "in" {
		res = []stock.SellerStockTypeVo{
			{ID: uint(consts.StockInOther), Name: "手工入库"},
			{ID: uint(consts.StockInReturn), Name: "退货入库"},
		}
		return
	}
	if req.Type == "out" {
		res = []stock.SellerStockTypeVo{
			{ID: uint(consts.StockOutOther), Name: "手工出库"},
		}
		return
	}
	return
}
