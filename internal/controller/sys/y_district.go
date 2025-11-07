package sys

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/sys"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

var (
	YlConfig = cYlConfig{}
)

type cYlConfig struct{}

// Tree
func (c *cYlConfig) DistrictBaseTree(ctx context.Context, req *sys.DistrictBaseTreeReq) (res sys.DistrictBaseTreeRes, err error) {
	input := do.DistrictBaseListInput{}
	gconv.Scan(req, &input)

	if !g.IsEmpty(req.DistrictName) {
		var likes = []*ml.WhereExt{{
			Column: dao.DistrictBase.Columns().DistrictName,
			Val:    "%" + req.DistrictName + "%",
			Symbol: ml.LIKE,
		}}

		input.WhereExt = likes
	}

	res, err = service.DistrictBase().Tree(ctx, &input)

	if err != nil {
	}

	return
}
