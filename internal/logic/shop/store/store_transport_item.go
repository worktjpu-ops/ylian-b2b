package store

import (
	"context"

	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sStoreTransportItem struct{}

func init() {
	service.RegisterStoreTransportItem(NewStoreTransportItem())
}

func NewStoreTransportItem() *sStoreTransportItem {
	return &sStoreTransportItem{}
}

// Find 查询数据
func (s *sStoreTransportItem) Find(ctx context.Context, in *do.StoreTransportItemListInput) (out []*entity.StoreTransportItem, err error) {
	out, err = dao.StoreTransportItem.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sStoreTransportItem) List(ctx context.Context, in *do.StoreTransportItemListInput) (out *do.StoreTransportItemListOutput, err error) {
	out, err = dao.StoreTransportItem.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sStoreTransportItem) Add(ctx context.Context, in *do.StoreTransportItem) (lastInsertId int64, err error) {
	lastInsertId, err = dao.StoreTransportItem.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sStoreTransportItem) Edit(ctx context.Context, in *do.StoreTransportItem) (affected int64, err error) {
	_, err = dao.StoreTransportItem.Edit(ctx, in.TransportItemId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sStoreTransportItem) Remove(ctx context.Context, id any) (affected int64, err error) {
	affected, err = dao.StoreTransportItem.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}
