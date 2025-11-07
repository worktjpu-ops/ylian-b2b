package material

import (
	"context"

	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sMaterialBase struct{}

func init() {
	service.RegisterMaterialBase(New())
}

func New() *sMaterialBase {
	return &sMaterialBase{}
}

// Find 查询数据
func (s *sMaterialBase) Find(ctx context.Context, in *do.MaterialBaseListInput) (out []*entity.MaterialBase, err error) {
	out, err = dao.MaterialBase.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sMaterialBase) List(ctx context.Context, in *do.MaterialBaseListInput) (out *do.MaterialBaseListOutput, err error) {
	out, err = dao.MaterialBase.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sMaterialBase) Add(ctx context.Context, in *do.MaterialBase) (lastInsertId int64, err error) {
	lastInsertId, err = dao.MaterialBase.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sMaterialBase) Edit(ctx context.Context, in *do.MaterialBase) (affected int64, err error) {
	_, err = dao.MaterialBase.Edit(ctx, in.MaterialId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sMaterialBase) Remove(ctx context.Context, id any) (affected int64, err error) {
	affected, err = dao.MaterialBase.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}
