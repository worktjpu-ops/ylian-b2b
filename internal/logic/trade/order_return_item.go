package trade

import (
	"context"

	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sOrderReturnItem struct{}

func init() {
	service.RegisterOrderReturnItem(NewOrderReturnItem())
}

func NewOrderReturnItem() *sOrderReturnItem {
	return &sOrderReturnItem{}
}

// Get 读取订单
func (s *sOrderReturnItem) Get(ctx context.Context, id any) (out *entity.OrderReturnItem, err error) {
	var list []*entity.OrderReturnItem
	list, err = s.Gets(ctx, id)

	if err != nil {
		return nil, err
	}

	if len(list) > 0 {
		return list[0], nil
	}

	return out, nil
}

// Gets 读取多条订单
func (s *sOrderReturnItem) Gets(ctx context.Context, id any) (list []*entity.OrderReturnItem, err error) {
	err = dao.OrderReturnItem.Ctx(ctx).WherePri(id).Scan(&list)

	if err != nil {
		return nil, err
	}

	return list, nil
}

// Find 查询数据
func (s *sOrderReturnItem) Find(ctx context.Context, in *do.OrderReturnItemListInput) (out []*entity.OrderReturnItem, err error) {
	out, err = dao.OrderReturnItem.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sOrderReturnItem) List(ctx context.Context, in *do.OrderReturnItemListInput) (out *do.OrderReturnItemListOutput, err error) {
	out, err = dao.OrderReturnItem.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sOrderReturnItem) Add(ctx context.Context, in *do.OrderReturnItem) (lastInsertId int64, err error) {
	lastInsertId, err = dao.OrderReturnItem.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sOrderReturnItem) Edit(ctx context.Context, in *do.OrderReturnItem) (affected int64, err error) {
	_, err = dao.OrderReturnItem.Edit(ctx, in.OrderReturnItemId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sOrderReturnItem) Remove(ctx context.Context, id any) (affected int64, err error) {

	affected, err = dao.OrderReturnItem.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}
