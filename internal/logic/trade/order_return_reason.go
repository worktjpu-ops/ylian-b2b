package trade

import (
	"context"

	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sOrderReturnReason struct{}

func init() {
	service.RegisterOrderReturnReason(NewOrderReturnReason())
}

func NewOrderReturnReason() *sOrderReturnReason {
	return &sOrderReturnReason{}
}

// Find 查询数据
func (s *sOrderReturnReason) Find(ctx context.Context, in *do.OrderReturnReasonListInput) (out []*entity.OrderReturnReason, err error) {
	out, err = dao.OrderReturnReason.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sOrderReturnReason) List(ctx context.Context, in *do.OrderReturnReasonListInput) (out *do.OrderReturnReasonListOutput, err error) {
	out, err = dao.OrderReturnReason.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sOrderReturnReason) Add(ctx context.Context, in *do.OrderReturnReason) (lastInsertId int64, err error) {
	lastInsertId, err = dao.OrderReturnReason.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sOrderReturnReason) Edit(ctx context.Context, in *do.OrderReturnReason) (affected int64, err error) {
	_, err = dao.OrderReturnReason.Edit(ctx, in.ReturnReasonId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sOrderReturnReason) Remove(ctx context.Context, id any) (affected int64, err error) {
	affected, err = dao.OrderReturnReason.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}
