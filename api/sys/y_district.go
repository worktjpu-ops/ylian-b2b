package sys

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

type DistrictBaseTreeReq struct {
	g.Meta `path:"/sys/district/tree" tags:"区域管理" method:"get" summary:"获得地址区域" auth:"res:YlMy:c"`

	DistrictName string `json:"district_name"      ` // 地区名称
	DistrictBaseAdd
}

type DistrictBaseTreeRes []*model.DistrictTreeNode
