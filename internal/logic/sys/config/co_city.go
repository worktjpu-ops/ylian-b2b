package config

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/errors/gerror"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sCoCity struct{}

func init() {
	service.RegisterCoCity(NewCoCity())
}

func NewCoCity() *sCoCity {
	return &sCoCity{}
}

// Get 查询数据
func (s *sCoCity) Get(ctx context.Context, id any) (out *entity.CoCity, err error) {
	out, err = dao.CoCity.Get(ctx, id)

	return out, err
}

// Gets 查询数据
func (s *sCoCity) Gets(ctx context.Context, id any) (out []*entity.CoCity, err error) {
	out, err = dao.CoCity.Gets(ctx, id)

	return out, err
}

// Find 查询数据
func (s *sCoCity) Find(ctx context.Context, in *do.CoCityListInput) (out []*entity.CoCity, err error) {
	out, err = dao.CoCity.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sCoCity) List(ctx context.Context, in *do.CoCityListInput) (out *do.CoCityListOutput, err error) {
	out, err = dao.CoCity.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sCoCity) Add(ctx context.Context, in *do.CoCity) (lastInsertId int64, err error) {
	lastInsertId, err = dao.CoCity.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sCoCity) Edit(ctx context.Context, in *do.CoCity) (affected int64, err error) {
	_, err = dao.CoCity.Edit(ctx, in.CoId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sCoCity) Remove(ctx context.Context, id any) (affected int64, err error) {

	count, err := dao.StoreExpressLogistics.Ctx(ctx).Count(do.StoreExpressLogistics{ExpressId: id})

	if err != nil {
		return 0, err
	}

	if count > 0 {
		return 0, gerror.New(fmt.Sprintf("有 %d 条物流，不可删除", count))
	}

	affected, err = dao.CoCity.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}
