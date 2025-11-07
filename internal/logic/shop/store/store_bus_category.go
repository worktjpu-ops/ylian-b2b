package store

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sStoreBusCategory struct{}

func init() {
	service.RegisterStoreBusCategory(NewStoreBusCategory())
}

func NewStoreBusCategory() *sStoreBusCategory {
	return &sStoreBusCategory{}
}

// Get 查询一条记录
func (s *sStoreBusCategory) Get(ctx context.Context, id any) (out *entity.StoreBusCategory, err error) {
	var entities []*entity.StoreBusCategory
	entities, err = s.Gets(ctx, id)

	if err != nil {
		return nil, err
	}

	if len(entities) > 0 {
		return entities[0], nil
	}

	return nil, nil
}

// Gets 读取多条兑换码
func (s *sStoreBusCategory) Gets(ctx context.Context, id any) (list []*entity.StoreBusCategory, err error) {
	list, err = dao.StoreBusCategory.Gets(ctx, id)
	if err != nil {
		return nil, err
	}

	return list, nil
}

// Find 查询数据
func (s *sStoreBusCategory) Find(ctx context.Context, in *do.StoreBusCategoryListInput) (out []*entity.StoreBusCategory, err error) {
	out, err = dao.StoreBusCategory.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sStoreBusCategory) List(ctx context.Context, in *do.StoreBusCategoryListInput) (out *do.StoreBusCategoryListOutput, err error) {
	out, err = dao.StoreBusCategory.List(ctx, in)

	return out, err
}

// Save 新增
func (s *sStoreBusCategory) Save(ctx context.Context, in []*entity.StoreBusCategory) error {
	storeIds := make([]uint, 0)
	data := make([]*do.StoreBusCategory, 0, len(in))
	for _, v := range in {
		storeIds = append(storeIds, v.StoreId)
		vo := &do.StoreBusCategory{}
		if err := gconv.Scan(v, &vo); err != nil {
			return err
		}
		data = append(data, vo)
	}
	_, err := dao.StoreBusCategory.RemoveWhere(ctx, &do.StoreBusCategoryListInput{
		Where: do.StoreBusCategory{
			StoreId: storeIds,
		},
	})
	if err != nil {
		return err
	}
	_, err = dao.StoreBusCategory.Saves(ctx, data)
	return err
}

// Remove 删除多条记录模式
func (s *sStoreBusCategory) Remove(ctx context.Context, id any) (affected int64, err error) {
	affected, err = dao.StoreBusCategory.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}
