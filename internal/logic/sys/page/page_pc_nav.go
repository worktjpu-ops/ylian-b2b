package page

import (
	"context"

	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sPagePcNav struct{}

func init() {
	service.RegisterPagePcNav(NewPagePcNav())
}

func NewPagePcNav() *sPagePcNav {
	return &sPagePcNav{}
}

// Find 查询数据
func (s *sPagePcNav) Find(ctx context.Context, in *do.PagePcNavListInput) (out []*entity.PagePcNav, err error) {
	out, err = dao.PagePcNav.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sPagePcNav) List(ctx context.Context, in *do.PagePcNavListInput) (out *do.PagePcNavListOutput, err error) {
	out, err = dao.PagePcNav.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sPagePcNav) Add(ctx context.Context, in *do.PagePcNav) (lastInsertId int64, err error) {
	lastInsertId, err = dao.PagePcNav.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sPagePcNav) Edit(ctx context.Context, in *do.PagePcNav) (affected int64, err error) {
	_, err = dao.PagePcNav.Edit(ctx, in.NavId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sPagePcNav) Remove(ctx context.Context, id any) (affected int64, err error) {

	affected, err = dao.PagePcNav.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}
