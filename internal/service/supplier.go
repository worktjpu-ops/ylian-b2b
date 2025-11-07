package service

import (
	"context"

	"yinglianai.com/internal/model"
)

type (
	ISupplierManage interface {
		// List 分页读取
		List(ctx context.Context, in *model.SupplierManageListInput) (out *model.SupplierManageListOutput, err error)
		// Statistics 获取统计数据
		Statistics(ctx context.Context, in *model.StoreStatisticsInput) (out *model.StoreStatisticsOutput, err error)
		// Tag 获取标签
		Tag(ctx context.Context, in *model.TagManageInput) (out model.TagManageOutput, err error)
	}
)

var (
	localSupplierManage ISupplierManage
)

func SupplierManage() ISupplierManage {
	if localSupplierManage == nil {
		panic("implement not found for interface ISupplierManage, forgot register?")
	}
	return localSupplierManage
}

func RegisterSupplierManage(i ISupplierManage) {
	localSupplierManage = i
}
