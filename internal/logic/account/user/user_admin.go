package user

import (
	"context"

	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sUserAdmin struct{}

func init() {
	service.RegisterUserAdmin(NewUserAdmin())
}

func NewUserAdmin() *sUserAdmin {
	return &sUserAdmin{}
}

// Find 查询数据
func (s *sUserAdmin) Find(ctx context.Context, in *do.UserAdminListInput) (out []*entity.UserAdmin, err error) {
	out, err = dao.UserAdmin.Find(ctx, in)

	return out, err
}

// FindOne 查询活动数据
func (s *sUserAdmin) FindOne(ctx context.Context, in *do.UserAdminListInput) (out *entity.UserAdmin, err error) {
	list, err := dao.UserAdmin.Find(ctx, in)

	if err != nil {
		return nil, err
	}

	if len(list) > 0 {
		return list[0], nil
	}

	return out, err
}

// List 分页读取
func (s *sUserAdmin) List(ctx context.Context, in *do.UserAdminListInput) (out *do.UserAdminListOutput, err error) {
	out, err = dao.UserAdmin.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sUserAdmin) Add(ctx context.Context, in *do.UserAdmin) (lastInsertId int64, err error) {
	lastInsertId, err = dao.UserAdmin.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sUserAdmin) Edit(ctx context.Context, in *do.UserAdmin) (affected int64, err error) {
	_, err = dao.UserAdmin.Edit(ctx, in.UserId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sUserAdmin) Remove(ctx context.Context, id any) (affected int64, err error) {
	affected, err = dao.UserAdmin.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}
