package store

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sStoreCoCity struct{}

func init() {
	service.RegisterStoreCoCity(NewStoreCoCity())
}

func NewStoreCoCity() *sStoreCoCity {
	return &sStoreCoCity{}
}

// Get 查询一条记录
func (s *sStoreCoCity) Get(ctx context.Context, id any) (out *entity.StoreCoCity, err error) {
	var entities []*entity.StoreCoCity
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
func (s *sStoreCoCity) Gets(ctx context.Context, id any) (list []*entity.StoreCoCity, err error) {
	list, err = dao.StoreCoCity.Gets(ctx, id)
	if err != nil {
		return nil, err
	}

	return list, nil
}

// Find 查询数据
func (s *sStoreCoCity) Find(ctx context.Context, in *do.StoreCoCityListInput) (out []*entity.StoreCoCity, err error) {
	out, err = dao.StoreCoCity.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sStoreCoCity) List(ctx context.Context, in *do.StoreCoCityListInput) (out *do.StoreCoCityListOutput, err error) {
	out, err = dao.StoreCoCity.List(ctx, in)

	return out, err
}

// Save 新增
func (s *sStoreCoCity) Save(ctx context.Context, in []*entity.StoreCoCity) error {
	storeIds := make([]uint, 0)
	data := make([]*do.StoreCoCity, 0, len(in))
	for _, v := range in {
		storeIds = append(storeIds, v.StoreId)
		data = append(data, &do.StoreCoCity{
			Meta:       g.Meta{},
			StoreId:    v.StoreId,
			ProvinceId: v.ProvinceId,
			Province:   v.Province,
			CityId:     v.CityId,
			City:       v.City,
		})
	}
	_, err := dao.StoreCoCity.RemoveWhere(ctx, &do.StoreCoCityListInput{
		Where: do.StoreCoCity{
			StoreId: storeIds,
		},
	})
	if err != nil {
		return err
	}
	_, err = dao.StoreCoCity.Saves(ctx, data)
	return err
}

// Remove 删除多条记录模式
func (s *sStoreCoCity) Remove(ctx context.Context, id any) (affected int64, err error) {
	affected, err = dao.StoreCoCity.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}
