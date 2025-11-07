package sys

import (
	"context"

	"yinglianai.com/api/sys"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
)

var SellerDistrict = new(cSellerDistrict)

type cSellerDistrict struct{}

func (c *cSellerDistrict) DistrictTree(ctx context.Context, req *sys.SellerDistrictTreeReq) (res sys.SellerDistrictTreeRes, err error) {
	res, err = service.DistrictBase().Tree(ctx, &do.DistrictBaseListInput{})

	if err != nil {
	}

	return
}
