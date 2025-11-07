package content

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/content"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
)

var (
	YlContentManage = cYlContentManage{}
)

type cYlContentManage struct{}

// 获取
func (c *cYlContentManage) Get(ctx context.Context, req *content.YlContentManageGetByKeyReq) (res *content.YlContentManageGetByKeyRes, err error) {
	output := content.YlContentManageGetByKeyRes{}
	//if err := gconv.Scan(req, &input); err != nil {
	//	return nil, err
	//}

	description, err := service.ConfigBase().Get(ctx, req.ConfigKey)

	if description != nil {
		output.ConfigValue = description.ConfigValue
		output.ConfigTitle = description.ConfigTitle
		output.ConfigKey = req.ConfigKey
	}

	return &output, err
}

// 获取
func (c *cYlContentManage) Set(ctx context.Context, req *content.YlContentManageSetByKeyReq) (res *content.YlContentManageSetByKeyRes, err error) {
	output := content.YlContentManageSetByKeyRes{}
	input := do.ConfigBase{}

	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}

	_, err = service.ConfigBase().Edit(ctx, &input)

	output.ConfigValue = req.ConfigValue
	output.ConfigKey = req.ConfigKey

	return &output, err
}
