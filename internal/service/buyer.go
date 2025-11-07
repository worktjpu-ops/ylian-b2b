package service

import (
	"context"

	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
)

type (
	IBuyerManage interface {
		// List 分页读取
		List(ctx context.Context, in *do.BuyerManageListInput) (out *do.BuyerManageListOutput, err error)
		Statistics(ctx context.Context, in *model.StoreStatisticsInput) (out *model.StoreStatisticsOutput, err error)
		// Add 添加
		//Add(ctx context.Context, in *do.BuyerManage) (out int64, err error)
		// Edit 编辑
		//Edit(ctx context.Context, in *do.BuyerManage) (affected int64, err error)
	}
	//IBuyerBase interface {
	// List 分页读取
	//	List(ctx context.Context, in *do.BuyerBaseListInput) (out *do.BuyerBaseListOutput, err error)
	//	// Add 添加
	//	Add(ctx context.Context, in *do.BuyerBase) (out int64, err error)
	//	// Edit 编辑
	//	Edit(ctx context.Context, in *do.BuyerBase) (affected int64, err error)
	//}
	//IBuyerInfo interface {
	// List 分页读取
	//	List(ctx context.Context, in *do.BuyerInfoListInput) (out *do.BuyerInfoListOutput, err error)
	//	// Add 添加
	//	Add(ctx context.Context, in *do.BuyerInfo) (out int64, err error)
	// Edit 编辑
	//	Edit(ctx context.Context, in *do.BuyerInfo) (affected int64, err error)
	//}
)

var (
	localBuyerManage IBuyerManage
	//localBuyerBase   IBuyerBase
	//localBuyerInfo   IBuyerInfo
)

func BuyerManage() IBuyerManage {
	if localBuyerManage == nil {
		panic("implement not found for interface IBuyerManage, forgot register?")
	}
	return localBuyerManage
}

func RegisterBuyerManage(i IBuyerManage) {
	localBuyerManage = i
}

//func BuyerBase() IBuyerBase {
//	if localBuyerBase == nil {
//		panic("implement not found for interface IBuyerBase, forgot register?")
//	}
//	return localBuyerBase
//}

//func RegisterBuyerBase(i IBuyerBase) {
//	localBuyerBase = i
//}

//func BuyerInfo() IBuyerInfo {
//	if localBuyerBase == nil {
//		panic("implement not found for interface IBuyerInfo, forgot register?")
//	}
//	return localBuyerInfo
//}

//func RegisterBuyerInfo(i IBuyerInfo) {
//	localBuyerInfo = i
//}
