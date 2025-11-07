package store

import (
	"context"

	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sStoreShareRecord struct{}

func init() {
	service.RegisterStoreShareRecord(NewStoreShareRecord())
}

func NewStoreShareRecord() *sStoreShareRecord {
	return &sStoreShareRecord{}
}

// Get 查询一条记录
func (s *sStoreShareRecord) Get(ctx context.Context, id any) (out *entity.StoreShareRecord, err error) {
	var entities []*entity.StoreShareRecord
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
func (s *sStoreShareRecord) Gets(ctx context.Context, id any) (list []*entity.StoreShareRecord, err error) {
	list, err = dao.StoreShareRecord.Gets(ctx, id)
	if err != nil {
		return nil, err
	}

	return list, nil
}

// Find 查询数据
func (s *sStoreShareRecord) Find(ctx context.Context, in *do.StoreShareRecordListInput) (out []*entity.StoreShareRecord, err error) {
	out, err = dao.StoreShareRecord.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sStoreShareRecord) List(ctx context.Context, in *do.StoreShareRecordListInput) (out *do.StoreShareRecordListOutput, err error) {
	out, err = dao.StoreShareRecord.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sStoreShareRecord) Add(ctx context.Context, in *do.StoreShareRecord) (lastInsertId int64, err error) {
	lastInsertId, err = dao.StoreShareRecord.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sStoreShareRecord) Edit(ctx context.Context, in *do.StoreShareRecord) (affected int64, err error) {
	_, err = dao.StoreShareRecord.Edit(ctx, in.StoreId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sStoreShareRecord) Remove(ctx context.Context, id any) (affected int64, err error) {
	affected, err = dao.StoreShareRecord.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}
