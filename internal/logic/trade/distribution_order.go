package trade

import (
	"context"

	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sDistributionOrder struct{}

func init() {
	service.RegisterDistributionOrder(NewDistributionOrder())
}

func NewDistributionOrder() *sDistributionOrder {
	return &sDistributionOrder{}
}

// Find 查询数据
func (s *sDistributionOrder) Find(ctx context.Context, in *do.DistributionOrderListInput) (out []*entity.DistributionOrder, err error) {
	out, err = dao.DistributionOrder.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sDistributionOrder) List(ctx context.Context, in *do.DistributionOrderListInput) (out *do.DistributionOrderListOutput, err error) {
	out, err = dao.DistributionOrder.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sDistributionOrder) Add(ctx context.Context, in *do.DistributionOrder) (lastInsertId int64, err error) {
	lastInsertId, err = dao.DistributionOrder.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sDistributionOrder) Edit(ctx context.Context, in *do.DistributionOrder) (affected int64, err error) {
	_, err = dao.DistributionOrder.Edit(ctx, in.UoId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sDistributionOrder) Remove(ctx context.Context, id any) (affected int64, err error) {

	affected, err = dao.DistributionOrder.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}

// InitDistributionUserOrder 删除多条记录模式
func (s *sDistributionOrder) InitDistributionUserOrder(ctx context.Context, distributionOrderVo *model.DistributionOrderVo, itemRows []*do.OrderItem) (distFlag bool, err error) {
	return distFlag, err
}

func (s *sDistributionOrder) SettleDistributionUserOrder(ctx context.Context, orderId string) (distFlag bool, err error) {
	return distFlag, err
}
