package trade

import (
	"context"

	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sOrderDeliveryAddress struct{}

func init() {
	service.RegisterOrderDeliveryAddress(NewOrderDeliveryAddress())
}

func NewOrderDeliveryAddress() *sOrderDeliveryAddress {
	return &sOrderDeliveryAddress{}
}

// Get 读取订单
func (s *sOrderDeliveryAddress) Get(ctx context.Context, id any) (out *entity.OrderDeliveryAddress, err error) {
	var list []*entity.OrderDeliveryAddress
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
func (s *sOrderDeliveryAddress) Gets(ctx context.Context, id any) (list []*entity.OrderDeliveryAddress, err error) {
	err = dao.OrderDeliveryAddress.Ctx(ctx).WherePri(id).Scan(&list)

	if err != nil {
		return nil, err
	}

	return list, nil
}

// Find 查询数据
func (s *sOrderDeliveryAddress) Find(ctx context.Context, in *do.OrderDeliveryAddressListInput) (out []*entity.OrderDeliveryAddress, err error) {
	out, err = dao.OrderDeliveryAddress.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sOrderDeliveryAddress) List(ctx context.Context, in *do.OrderDeliveryAddressListInput) (out *do.OrderDeliveryAddressListOutput, err error) {
	out, err = dao.OrderDeliveryAddress.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sOrderDeliveryAddress) Add(ctx context.Context, in *do.OrderDeliveryAddress) (lastInsertId int64, err error) {
	lastInsertId, err = dao.OrderDeliveryAddress.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sOrderDeliveryAddress) Edit(ctx context.Context, in *do.OrderDeliveryAddress) (affected int64, err error) {
	_, err = dao.OrderDeliveryAddress.Edit(ctx, in.OrderId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sOrderDeliveryAddress) Remove(ctx context.Context, id any) (affected int64, err error) {

	affected, err = dao.OrderDeliveryAddress.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}

// Save 报错
func (s *sOrderDeliveryAddress) Save(ctx context.Context, in *do.OrderDeliveryAddress) (affected int64, err error) {
	return dao.OrderDeliveryAddress.Save(ctx, in)
}
