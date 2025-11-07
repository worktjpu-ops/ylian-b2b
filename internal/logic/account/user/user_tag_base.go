package user

import (
	"context"

	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sUserTagBase struct{}

func init() {
	service.RegisterUserTagBase(NewUserTagBase())
}

func NewUserTagBase() *sUserTagBase {
	return &sUserTagBase{}
}

// Find 查询数据
func (s *sUserTagBase) Find(ctx context.Context, in *do.UserTagBaseListInput) (out []*entity.UserTagBase, err error) {
	out, err = dao.UserTagBase.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sUserTagBase) List(ctx context.Context, in *do.UserTagBaseListInput) (out *do.UserTagBaseListOutput, err error) {
	out, err = dao.UserTagBase.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sUserTagBase) Add(ctx context.Context, in *do.UserTagBase) (lastInsertId int64, err error) {
	lastInsertId, err = dao.UserTagBase.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sUserTagBase) Edit(ctx context.Context, in *do.UserTagBase) (affected int64, err error) {
	_, err = dao.UserTagBase.Edit(ctx, in.TagId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sUserTagBase) Remove(ctx context.Context, id any) (affected int64, err error) {
	affected, err = dao.UserTagBase.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}
