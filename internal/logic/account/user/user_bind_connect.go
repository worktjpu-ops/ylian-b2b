package user

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sUserBindConnect struct{}

func init() {
	service.RegisterUserBindConnect(NewUserBindConnect())
}

func NewUserBindConnect() *sUserBindConnect {
	return &sUserBindConnect{}
}

// GetByBindId 读取兑换码
func (s *sUserBindConnect) GetByBindId(ctx context.Context, id any, userType model.UserTypeEnum) (out *entity.UserBindConnect, err error) {
	if g.IsEmpty(id) {
		return nil, nil
	}
	err = dao.UserBindConnect.Ctx(ctx).
		Where(dao.UserBindConnect.Columns().BindId, id).
		Where(dao.UserBindConnect.Columns().UserType, userType).Scan(&out)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// Find 查询数据
func (s *sUserBindConnect) Find(ctx context.Context, in *do.UserBindConnectListInput) (out []*entity.UserBindConnect, err error) {
	out, err = dao.UserBindConnect.Find(ctx, &in.BaseList, in.Where)

	return out, err
}

// List 分页读取
func (s *sUserBindConnect) List(ctx context.Context, in *do.UserBindConnectListInput) (out *do.UserBindConnectListOutput, err error) {
	out, err = dao.UserBindConnect.List(ctx, &in.BaseList, in.Where)

	return out, err
}

// Add 新增
func (s *sUserBindConnect) Add(ctx context.Context, in *do.UserBindConnect) (lastInsertId int64, err error) {
	lastInsertId, err = dao.UserBindConnect.Save(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sUserBindConnect) Edit(ctx context.Context, in *do.UserBindConnect) (affected int64, err error) {
	_, err = dao.UserBindConnect.Save(ctx, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sUserBindConnect) Remove(ctx context.Context, id any) (affected int64, err error) {
	affected, err = dao.UserBindConnect.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}
