package buyer

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/shop/buyer"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
)

var (
	YlBuyerAccount = cYlBuyerAccount{}
)

type cYlBuyerAccount struct{}

// SoftRemove 软删除账号
func (c *cYlBuyerAccount) SoftRemove(ctx context.Context, req *buyer.YlBuyerUserSoftRemoveReq) (res *buyer.YlBuyerUserSoftRemoveRes, err error) {

	errSoftRemove := service.User().SoftRemove(ctx, req.UserId)

	if errSoftRemove != nil {
		err = errSoftRemove
	}

	res = &buyer.YlBuyerUserSoftRemoveRes{}

	return
}

func (c *cYlBuyerAccount) List(ctx context.Context, req *buyer.YlBuyerUserListReq) (res *buyer.YlBuyerUserListRes, err error) {
	input := model.UserInfoListInput{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}
	input.UserType = consts.UserTypeBuyer

	var result, errSrv = service.UserInfo().GetList(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	res = (*buyer.YlBuyerUserListRes)(result)

	return res, nil
}
