package store

import (
	"context"

	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sStoreCache struct{}

func init() {
	service.RegisterStoreCache(NewStoreCache())
}

func NewStoreCache() *sStoreCache {
	return &sStoreCache{}
}

// Get 查询一条记录
func (s *sStoreCache) Get(ctx context.Context, key string) (out *entity.StoreCache, err error) {
	return dao.StoreCache.FindOne(ctx, &do.StoreCacheListInput{
		Where: do.StoreCache{
			Key: key,
		},
	})
}

// Save 新增
func (s *sStoreCache) Save(ctx context.Context, in *do.StoreCache) error {
	_, err := dao.StoreCache.Save(ctx, in)
	if err != nil {
		return err
	}
	return err
}

// Remove 删除多条记录模式
func (s *sStoreCache) Remove(ctx context.Context, key string) error {
	_, err := dao.StoreCache.RemoveWhere(ctx, &do.StoreCacheListInput{
		Where: do.StoreCache{
			Key: key,
		},
	})

	if err != nil {
		return err
	}

	return err
}
