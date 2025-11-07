package trade

import (
	"context"

	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sDistributionOrderItem struct{}

func init() {
	service.RegisterDistributionOrderItem(NewDistributionOrderItem())
}

func NewDistributionOrderItem() *sDistributionOrderItem {
	return &sDistributionOrderItem{}
}

// Find 查询数据
func (s *sDistributionOrderItem) Find(ctx context.Context, in *do.DistributionOrderItemListInput) (out []*entity.DistributionOrderItem, err error) {
	out, err = dao.DistributionOrderItem.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sDistributionOrderItem) List(ctx context.Context, in *do.DistributionOrderItemListInput) (out *do.DistributionOrderItemListOutput, err error) {
	out, err = dao.DistributionOrderItem.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sDistributionOrderItem) Add(ctx context.Context, in *do.DistributionOrderItem) (lastInsertId int64, err error) {
	lastInsertId, err = dao.DistributionOrderItem.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sDistributionOrderItem) Edit(ctx context.Context, in *do.DistributionOrderItem) (affected int64, err error) {
	_, err = dao.DistributionOrderItem.Edit(ctx, in.UoiId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sDistributionOrderItem) Remove(ctx context.Context, id any) (affected int64, err error) {

	affected, err = dao.DistributionOrderItem.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}

func (s *sDistributionOrderItem) SettleDistributionUserOrder(ctx context.Context, orderId string) (flag bool, err error) {
	return
}
