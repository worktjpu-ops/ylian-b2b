package supplier

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/shop/supplier"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
)

var (
	YlSupplierAccount = cYlSupplierAccount{}
)

type cYlSupplierAccount struct{}

// SoftRemove 软删除账号
func (c *cYlSupplierAccount) SoftRemove(ctx context.Context, req *supplier.YlSupplierUserSoftRemoveReq) (res *supplier.YlSupplierUserSoftRemoveRes, err error) {

	errSoftRemove := service.User().SoftRemove(ctx, req.UserId)

	if errSoftRemove != nil {
		err = errSoftRemove
	}

	res = &supplier.YlSupplierUserSoftRemoveRes{}

	return
}

func (c *cYlSupplierAccount) List(ctx context.Context, req *supplier.YlSupplierUserListReq) (res *supplier.YlSupplierUserListRes, err error) {
	input := model.UserInfoListInput{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}
	input.UserType = consts.UserTypeSeller

	var result, errSrv = service.UserInfo().GetList(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	res = (*supplier.YlSupplierUserListRes)(result)

	return res, nil
}
