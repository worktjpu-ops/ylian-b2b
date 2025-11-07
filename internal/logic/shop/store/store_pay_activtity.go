package store

import (
	"context"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sStorePayActivity struct{}

func init() {
	service.RegisterStorePayActivity(NewStorePayActivity())
}

func NewStorePayActivity() *sStorePayActivity {
	return &sStorePayActivity{}
}

// Get 查询一条记录
func (s *sStorePayActivity) Get(ctx context.Context, id any) (out *entity.StorePayActivity, err error) {
	var entities []*entity.StorePayActivity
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
func (s *sStorePayActivity) Gets(ctx context.Context, id any) (list []*entity.StorePayActivity, err error) {
	list, err = dao.StorePayActivity.Gets(ctx, id)
	if err != nil {
		return nil, err
	}

	return list, nil
}

// Find 查询数据
func (s *sStorePayActivity) Find(ctx context.Context, in *do.StorePayActivityListInput) (out []*entity.StorePayActivity, err error) {
	out, err = dao.StorePayActivity.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sStorePayActivity) List(ctx context.Context, in *do.StorePayActivityListInput) (out *do.StorePayActivityListOutput, err error) {
	out, err = dao.StorePayActivity.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sStorePayActivity) Add(ctx context.Context, in *do.StorePayActivity) (lastInsertId int64, err error) {
	lastInsertId, err = dao.StorePayActivity.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sStorePayActivity) Edit(ctx context.Context, in *do.StorePayActivity) (affected int64, err error) {
	_, err = dao.StorePayActivity.Edit(ctx, in.PayActivityId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sStorePayActivity) Remove(ctx context.Context, id any) (affected int64, err error) {
	affected, err = dao.StorePayActivity.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}
