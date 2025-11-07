package store

import (
	"context"
	"github.com/gogf/gf/v2/database/gdb"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sStoreInvoice struct{}

func init() {
	service.RegisterStoreInvoice(NewStoreInvoice())
}

func NewStoreInvoice() *sStoreInvoice {
	return &sStoreInvoice{}
}

// Get 读取用户优惠券
func (s *sStoreInvoice) Get(ctx context.Context, id any) (out *entity.StoreInvoice, err error) {
	return dao.StoreInvoice.Get(ctx, id)
}
func (s *sStoreInvoice) Find(ctx context.Context, in *model.StoreInvoiceListInput) (out []*entity.StoreInvoice, err error) {
	out, err = dao.StoreInvoice.Find(ctx, in)
	return
}

func (s *sStoreInvoice) List(ctx context.Context, in *model.StoreInvoiceListInput) (out *model.StoreInvoiceListOutput, err error) {
	out, err = dao.StoreInvoice.List(ctx, in)

	return out, err
}

// Add 新增发票
func (s *sStoreInvoice) Add(ctx context.Context, in *do.StoreInvoice) (err error) {
	err = dao.StoreInvoice.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		_, errSave := dao.StoreInvoice.Add(ctx, in)

		if errSave != nil {
			return errSave
		}
		return nil
	})

	return
}

// Edit 编辑发票
func (s *sStoreInvoice) Edit(ctx context.Context, in *do.StoreInvoice) (err error) {
	err = dao.StoreInvoice.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		_, errSave := dao.StoreInvoice.Edit(ctx, in.InvoiceId, in)

		if errSave != nil {
			return errSave
		}
		return nil
	})

	return
}

func (s *sStoreInvoice) Remove(ctx context.Context, id any) (err error) {
	err = dao.StoreInvoice.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		_, errRemove := dao.StoreInvoice.Remove(ctx, id)

		if errRemove != nil {
			return errRemove
		}
		return nil
	})
	return err
}
