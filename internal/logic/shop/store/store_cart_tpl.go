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

type sStoreCartTpl struct{}

func init() {
	service.RegisterStoreCartTpl(NewStoreCartTpl())
}

func NewStoreCartTpl() *sStoreCartTpl {
	return &sStoreCartTpl{}
}

// Add 新增模板
func (s *sStoreCartTpl) Add(ctx context.Context, in *do.StoreCartTpl) (err error) {
	err = dao.StoreCartTpl.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		_, errSave := dao.StoreCartTpl.Add(ctx, in)

		if errSave != nil {
			return errSave
		}
		return nil
	})

	return
}

// Edit 新增模板
func (s *sStoreCartTpl) Edit(ctx context.Context, in *do.StoreCartTpl) (err error) {
	err = dao.StoreCartTpl.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		_, errSave := dao.StoreCartTpl.Edit(ctx, in.TplId, in)

		if errSave != nil {
			return errSave
		}
		return nil
	})
	return
}

// Remove 删除模板
func (s *sStoreCartTpl) Remove(ctx context.Context, id any) (err error) {
	err = dao.StoreCartTpl.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		_, errRemove := dao.StoreCartTpl.Remove(ctx, id)

		if errRemove != nil {
			return errRemove
		}
		return nil
	})

	return err
}

// List 模板列表
func (s *sStoreCartTpl) List(ctx context.Context, in *model.StoreCartTplListInput) (out *model.StoreCartTplListOutput, err error) {
	// 模板列表
	return dao.StoreCartTpl.List(ctx, in)
}

// Find 查询数据
func (s *sStoreCartTpl) Find(ctx context.Context, in *model.StoreCartTplListInput) (out []*entity.StoreCartTpl, err error) {
	out, err = dao.StoreCartTpl.Find(ctx, in)
	return
}

// Get 查询数据
func (s *sStoreCartTpl) Get(ctx context.Context, id any) (out *entity.StoreCartTpl, err error) {
	return dao.StoreCartTpl.Get(ctx, id)
}
