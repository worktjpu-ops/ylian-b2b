package account

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/google/uuid"
	"yinglianai.com/api/account"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

var (
	YlUserInfo = cYlUserInfo{}
)

type cYlUserInfo struct{}

// =================== 管理端使用 =========================

func (c *cYlUserInfo) List(ctx context.Context, req *account.UserInfoListReq) (res *account.UserInfoListRes, err error) {
	input := do.UserInfoListInput{}
	gconv.Scan(req, &input)

	ml.ConvertReqToInputWhere(req, &input.Where, &input.WhereExt)

	var result, error = service.UserInfo().List(ctx, &input)

	if error != nil {
		err = error
	}

	gconv.Scan(result, &res)

	return
}

// Add 新增菜单
func (c *cYlUserInfo) Add(ctx context.Context, req *account.UserInfoAddReq) (res *account.UserInfoEditRes, err error) {

	input := &model.RegisterInput{}
	gconv.Struct(req, input)

	//input.BindType = consts.ACCOUNT

	if g.IsEmpty(req.Password) {
		input.Password = "yinglian@2024" + uuid.New().String()
	}

	// 系统登录
	userId, err := service.Register().DoRegister(ctx, input)

	if err != nil {
		return res, err
	}

	res = &account.UserInfoEditRes{
		UserId: userId,
	}

	return
}

// Edit 编辑菜单
func (c *cYlUserInfo) Edit(ctx context.Context, req *account.UserInfoEditReq) (res *account.UserInfoEditRes, err error) {

	input := do.UserInfo{}
	gconv.Scan(req, &input)

	var result, error = service.UserInfo().Edit(ctx, &input)
	//var result, error = service.UserInfo().Edit(ctx, req)

	if error != nil {
		err = error
	}

	res = &account.UserInfoEditRes{
		UserId: result,
	}

	return
}

// Remove 删除菜单
func (c *cYlUserInfo) Remove(ctx context.Context, req *account.UserInfoRemoveReq) (res *account.UserInfoRemoveRes, err error) {

	var _, error = service.UserInfo().Remove(ctx, req.UserId)

	/*
		input := do.UserInfo{}
		input.UserInfoTime = gtime.Now()
		input.UserId = req.UserId[0]
		input.UserInfoSort = 0

		var _, error = service.UserInfo().Edit(ctx, &input)
	*/

	if error != nil {
		err = error
	}

	res = &account.UserInfoRemoveRes{}

	return
}

// SoftRemove 软删除账号
func (c *cYlUserInfo) SoftRemove(ctx context.Context, req *account.UserInfoSoftRemoveReq) (res *account.UserInfoSoftRemoveRes, err error) {

	//var _, error = service.UserInfo().Remove(ctx, req.UserId)

	errSoftRemove := service.User().SoftRemove(ctx, req.UserId)

	if errSoftRemove != nil {
		err = errSoftRemove
	}

	res = &account.UserInfoSoftRemoveRes{}

	return
}

// GetUserData 用户详细信息表-通过user_id查询
func (c *cYlUserInfo) GetUserData(ctx context.Context, req *account.GetUserDataReq) (res *account.GetUserDataRes, err error) {
	// 检查 userId 参数是否为空
	userId := req.UserId
	if g.IsEmpty(userId) {
		// 获取当前登录用户的ID
		userId = service.BizCtx().GetUserId(ctx)
	}

	// 调用 service 层方法获取用户详细信息
	userInfoOutput, err := service.UserInfo().GetUserData(ctx, userId)
	if err != nil {
		return nil, err
	}

	// 将结果赋值给返回值
	gconv.Scan(userInfoOutput, &res)
	return res, nil
}

// PassWordEdit 编辑菜单
func (c *cYlUserInfo) PassWordEdit(ctx context.Context, req *account.UserInfoPassWordEditReq) (res *account.UserInfoPassWordEditRes, err error) {

	result, err := service.UserInfo().PassWordEdit(ctx, req.UserId, req.Password)

	if err != nil {
		err = err
	}

	res = &account.UserInfoPassWordEditRes{
		UserId: result,
	}

	return
}
