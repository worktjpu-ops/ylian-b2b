package user

import (
	"context"

	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sUserInvoice struct{}

func init() {
	service.RegisterUserInvoice(NewUserInvoice())
}

func NewUserInvoice() *sUserInvoice {
	return &sUserInvoice{}
}

// Get 读取兑换码
func (s *sUserInvoice) Get(ctx context.Context, id any) (out *entity.UserInvoice, err error) {
	var list []*entity.UserInvoice
	list, err = s.Gets(ctx, id)

	if err != nil {
		return nil, err
	}

	if len(list) > 0 {
		return list[0], nil
	}

	return out, nil
}

// Gets 读取多条兑换码
func (s *sUserInvoice) Gets(ctx context.Context, id any) (list []*entity.UserInvoice, err error) {
	err = dao.UserInvoice.Ctx(ctx).WherePri(id).Scan(&list)

	if err != nil {
		return nil, err
	}

	return list, nil
}

// Find 查询数据
func (s *sUserInvoice) Find(ctx context.Context, in *do.UserInvoiceListInput) (out []*entity.UserInvoice, err error) {
	out, err = dao.UserInvoice.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sUserInvoice) List(ctx context.Context, in *do.UserInvoiceListInput) (out *do.UserInvoiceListOutput, err error) {
	out, err = dao.UserInvoice.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sUserInvoice) Add(ctx context.Context, in *do.UserInvoice) (lastInsertId int64, err error) {
	lastInsertId, err = dao.UserInvoice.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sUserInvoice) Edit(ctx context.Context, in *do.UserInvoice) (affected int64, err error) {
	_, err = dao.UserInvoice.Edit(ctx, in.UserInvoiceId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sUserInvoice) Remove(ctx context.Context, id any) (affected int64, err error) {

	affected, err = dao.UserInvoice.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}
