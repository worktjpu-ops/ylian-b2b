package trade

import (
	"context"

	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sOrderData struct{}

func init() {
	service.RegisterOrderData(NewOrderData())
}

func NewOrderData() *sOrderData {
	return &sOrderData{}
}

// Get 读取订单
func (s *sOrderData) Get(ctx context.Context, id any) (out *entity.OrderData, err error) {
	var list []*entity.OrderData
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
func (s *sOrderData) Gets(ctx context.Context, id any) (list []*entity.OrderData, err error) {
	list, err = dao.OrderData.Gets(ctx, id)

	if err != nil {
		return nil, err
	}

	return list, nil
}

// Find 查询数据
func (s *sOrderData) Find(ctx context.Context, in *do.OrderDataListInput) (out []*entity.OrderData, err error) {
	out, err = dao.OrderData.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sOrderData) List(ctx context.Context, in *do.OrderDataListInput) (out *do.OrderDataListOutput, err error) {
	out, err = dao.OrderData.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sOrderData) Add(ctx context.Context, in *do.OrderData) (lastInsertId int64, err error) {
	lastInsertId, err = dao.OrderData.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sOrderData) Edit(ctx context.Context, in *do.OrderData) (affected int64, err error) {
	_, err = dao.OrderData.Edit(ctx, in.OrderId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sOrderData) Remove(ctx context.Context, id any) (affected int64, err error) {

	affected, err = dao.OrderData.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}
