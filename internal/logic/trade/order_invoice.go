package trade

import (
	"context"

	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sOrderInvoice struct{}

func init() {
	service.RegisterOrderInvoice(NewOrderInvoice())
}

func NewOrderInvoice() *sOrderInvoice {
	return &sOrderInvoice{}
}

// Find 查询数据
func (s *sOrderInvoice) Find(ctx context.Context, in *do.OrderInvoiceListInput) (out []*entity.OrderInvoice, err error) {
	out, err = dao.OrderInvoice.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sOrderInvoice) List(ctx context.Context, in *do.OrderInvoiceListInput) (out *do.OrderInvoiceListOutput, err error) {
	out, err = dao.OrderInvoice.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sOrderInvoice) Add(ctx context.Context, in *do.OrderInvoice) (lastInsertId int64, err error) {
	lastInsertId, err = dao.OrderInvoice.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sOrderInvoice) Edit(ctx context.Context, in *do.OrderInvoice) (affected int64, err error) {
	_, err = dao.OrderInvoice.Edit(ctx, in.OrderInvoiceId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sOrderInvoice) Remove(ctx context.Context, id any) (affected int64, err error) {

	affected, err = dao.OrderInvoice.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}

// Remove 删除多条记录模式
func (s *sOrderInvoice) RemoveWhere(ctx context.Context, where *do.OrderInvoiceListInput) (affected int64, err error) {

	affected, err = dao.OrderInvoice.RemoveWhere(ctx, where)

	if err != nil {
		return 0, err
	}

	return affected, err
}
