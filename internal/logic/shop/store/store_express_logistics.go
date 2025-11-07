package store

import (
	"context"

	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sStoreExpressLogistics struct{}

func init() {
	service.RegisterStoreExpressLogistics(NewStoreExpressLogistics())
}

func NewStoreExpressLogistics() *sStoreExpressLogistics {
	return &sStoreExpressLogistics{}
}

// Find 查询数据
func (s *sStoreExpressLogistics) Find(ctx context.Context, in *do.StoreExpressLogisticsListInput) (out []*entity.StoreExpressLogistics, err error) {
	out, err = dao.StoreExpressLogistics.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sStoreExpressLogistics) List(ctx context.Context, in *do.StoreExpressLogisticsListInput) (out *do.StoreExpressLogisticsListOutput, err error) {
	out, err = dao.StoreExpressLogistics.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sStoreExpressLogistics) Add(ctx context.Context, in *do.StoreExpressLogistics) (lastInsertId int64, err error) {
	lastInsertId, err = dao.StoreExpressLogistics.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sStoreExpressLogistics) Edit(ctx context.Context, in *do.StoreExpressLogistics) (affected int64, err error) {
	_, err = dao.StoreExpressLogistics.Edit(ctx, in.LogisticsId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sStoreExpressLogistics) Remove(ctx context.Context, id any) (affected int64, err error) {
	affected, err = dao.StoreExpressLogistics.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}
