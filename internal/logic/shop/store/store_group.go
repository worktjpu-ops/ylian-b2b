package store

import (
	"context"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sStoreGroup struct{}

func init() {
	service.RegisterStoreGroup(NewStoreGroup())
}

func NewStoreGroup() *sStoreGroup {
	return &sStoreGroup{}
}

// Gets 读取多条兑换码
func (s *sStoreGroup) deal(ctx context.Context, list []*entity.StoreGroup) error {
	if len(list) == 0 {
		return nil
	}
	return nil
}

// Get 查询一条记录
func (s *sStoreGroup) Get(ctx context.Context, id any) (out *entity.StoreGroup, err error) {
	var entities []*entity.StoreGroup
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
func (s *sStoreGroup) Gets(ctx context.Context, id any) (list []*entity.StoreGroup, err error) {
	list, err = dao.StoreGroup.Gets(ctx, id)
	if err != nil {
		return nil, err
	}
	if errDeal := s.deal(ctx, list); errDeal != nil {
		return nil, errDeal
	}
	return list, nil
}

// Find 查询数据
func (s *sStoreGroup) Find(ctx context.Context, in *do.StoreGroupListInput) (out []*entity.StoreGroup, err error) {
	out, err = dao.StoreGroup.Find(ctx, in)
	if err != nil {
		return nil, err
	}
	if errDeal := s.deal(ctx, out); errDeal != nil {
		return nil, errDeal
	}
	return out, err
}

// List 分页读取
func (s *sStoreGroup) List(ctx context.Context, in *do.StoreGroupListInput) (out *do.StoreGroupListOutput, err error) {
	out, err = dao.StoreGroup.List(ctx, in)
	if err != nil {
		return nil, err
	}
	if errDeal := s.deal(ctx, out.Items); errDeal != nil {
		return nil, errDeal
	}
	return out, err
}

// Add 新增
func (s *sStoreGroup) Add(ctx context.Context, in *do.StoreGroup) (lastInsertId int64, err error) {
	lastInsertId, err = dao.StoreGroup.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sStoreGroup) Edit(ctx context.Context, in *do.StoreGroup) (affected int64, err error) {
	_, err = dao.StoreGroup.Edit(ctx, in.StoreGroupId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sStoreGroup) Remove(ctx context.Context, id any) (affected int64, err error) {

	affected, err = dao.StoreGroup.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}
