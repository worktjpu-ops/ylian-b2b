package service

import (
	"context"

	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
)

type (
	IStoreShareCode interface {
		// Get 查询数据
		Get(ctx context.Context, id any) (out *entity.StoreShareCode, err error)
		// Gets 读取多条兑换码
		Gets(ctx context.Context, id any) (list []*entity.StoreShareCode, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.StoreShareCodeListInput) (out []*entity.StoreShareCode, err error)
		// List 分页读取
		List(ctx context.Context, in *do.StoreShareCodeListInput) (out *do.StoreShareCodeListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.StoreShareCode) (code string, err error)
		// GenCode 生成分享码
		GenCode(ctx context.Context) string
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
		// Access 访问
		Access(ctx context.Context, buyerId, buyerStoreId uint, code string) (uint, error)
		// DoBindAccess 访问，绑定分享码
		DoBindAccess(ctx context.Context, buyerId, buyerStoreId uint, scene string) error
		// BindAccess 访问，绑定分享码
		BindAccess(ctx context.Context, buyerId, buyerStoreId uint, scene string) error
		// GetStoreIdFromCtx 从上下文获取店铺ID
		GetStoreIdFromCtx(ctx context.Context) (*entity.StoreShareCode, error)
	}
	IStoreShareRecord interface {
		// Get 查询数据
		Get(ctx context.Context, id any) (out *entity.StoreShareRecord, err error)
		// Gets 读取多条兑换码
		Gets(ctx context.Context, id any) (list []*entity.StoreShareRecord, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.StoreShareRecordListInput) (out []*entity.StoreShareRecord, err error)
		// List 分页读取
		List(ctx context.Context, in *do.StoreShareRecordListInput) (out *do.StoreShareRecordListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.StoreShareRecord) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.StoreShareRecord) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
	}
)

var (
	localStoreShareCode   IStoreShareCode
	localStoreShareRecord IStoreShareRecord
)

func StoreShareCode() IStoreShareCode {
	if localStoreShareCode == nil {
		panic("implement not found for interface IStoreShareCode, forgot register?")
	}
	return localStoreShareCode
}

func RegisterStoreShareCode(i IStoreShareCode) {
	localStoreShareCode = i
}

func StoreShareRecord() IStoreShareRecord {
	if localStoreShareRecord == nil {
		panic("implement not found for interface IStoreShareRecord, forgot register?")
	}
	return localStoreShareRecord
}

func RegisterStoreShareRecord(i IStoreShareRecord) {
	localStoreShareRecord = i
}
