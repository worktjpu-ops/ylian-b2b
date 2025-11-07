package sys

import (
	"context"

	"yinglianai.com/api/sys"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
)

var BuyerDistrict = new(cBuyerDistrict)

type cBuyerDistrict struct{}

func (c *cBuyerDistrict) DistrictTree(ctx context.Context, req *sys.BuyerDistrictTreeReq) (res sys.BuyerDistrictTreeRes, err error) {
	res, err = service.DistrictBase().Tree(ctx, &do.DistrictBaseListInput{})

	if err != nil {
	}

	return
}
