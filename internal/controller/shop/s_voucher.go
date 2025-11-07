package shop

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/shop"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

var (
	SellerVoucher = cSellerVoucher{}
)

type cSellerVoucher struct{}

// List 用户优惠券表-分页列表查询
func (c *cSellerVoucher) List(ctx context.Context, req *shop.UserVoucherReq) (res *shop.UserVoucherRes, err error) {
	input := do.UserVoucherListInput{}
	gconv.Scan(req, &input)

	ml.ConvertReqToInputWhere(req, &input.Where, &input.BaseList.WhereExt)

	result, err := service.UserVoucher().List(ctx, &input)
	if err != nil {
		return nil, err
	}

	gconv.Scan(result, &res)
	return
}
