package product

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/errors/gerror"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sProductBrand struct{}

func init() {
	service.RegisterProductBrand(NewProductBrand())
}

func NewProductBrand() *sProductBrand {
	return &sProductBrand{}
}

// Get 读取品牌
func (s *sProductBrand) Get(ctx context.Context, id any) (out *entity.ProductBrand, err error) {
	var list []*entity.ProductBrand
	list, err = s.Gets(ctx, id)

	if err != nil {
		return nil, err
	}

	if len(list) > 0 {
		return list[0], nil
	}

	return out, nil
}

// Gets 读取多条品牌
func (s *sProductBrand) Gets(ctx context.Context, id any) (list []*entity.ProductBrand, err error) {
	err = dao.ProductBrand.Ctx(ctx).WherePri(id).Scan(&list)

	if err != nil {
		return nil, err
	}

	return list, nil
}

// Find 查询数据
func (s *sProductBrand) Find(ctx context.Context, in *do.ProductBrandListInput) (out []*entity.ProductBrand, err error) {
	out, err = dao.ProductBrand.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sProductBrand) List(ctx context.Context, in *do.ProductBrandListInput) (out *do.ProductBrandListOutput, err error) {
	out, err = dao.ProductBrand.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sProductBrand) Add(ctx context.Context, in *do.ProductBrand) (lastInsertId int64, err error) {
	lastInsertId, err = dao.ProductBrand.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sProductBrand) Edit(ctx context.Context, in *do.ProductBrand) (affected int64, err error) {
	_, err = dao.ProductBrand.Edit(ctx, in.BrandId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sProductBrand) Remove(ctx context.Context, id any) (affected int64, err error) {
	//是否有子项
	brandCount, err := dao.ProductType.Ctx(ctx).Count(do.ProductType{BrandIds: id})

	if err != nil {
		return 0, err
	}

	if brandCount > 0 {
		return 0, gerror.New(fmt.Sprintf("有 %d 条类型使用，不可删除", brandCount))
	}

	affected, err = dao.ProductBrand.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}
