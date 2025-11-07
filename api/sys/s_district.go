package sys

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

type SellerDistrictTreeReq struct {
	g.Meta `path:"/sys/district/tree" tags:"区域管理" method:"get" summary:"获得地址区域" auth:"unauthorized"`
}

type SellerDistrictTreeRes []*model.DistrictTreeNode
