package service

import (
	"context"
	"time"

	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
)

type (
	IConfigBase interface {
		GetBool(ctx context.Context, id any, defaultValue bool) (res bool)
		GetStr(ctx context.Context, id any, defaultValue string) (res string)
		GetInt(ctx context.Context, id any, defaultValue int) (res int)
		GetInt64(ctx context.Context, id any, defaultValue int64) (res int64)
		GetUint(ctx context.Context, id any, defaultValue uint) (res uint)
		GetFloat(ctx context.Context, id any, defaultValue float64) (res float64)
		// Get 读取属性
		Get(ctx context.Context, id any) (config *entity.ConfigBase, err error)
		// Gets 读取多条属性
		Gets(ctx context.Context, id any) (list []*entity.ConfigBase, err error)
		// Find 查询数据
		Find(ctx context.Context, in *model.ConfigBaseListInput) (out []*entity.ConfigBase, err error)
		// List 分页读取
		List(ctx context.Context, in *model.ConfigBaseListInput) (out *model.ConfigBaseListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.ConfigBase) (lastInsertId interface{}, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.ConfigBase) (affected int64, err error)
		// Save 保存
		Save(ctx context.Context, in *do.ConfigBase) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
		// GetDefaultImage 系统默认图片
		GetDefaultImage(ctx context.Context) (defaultImage string)
		// getOrderStateList 读取订单状态选项
		GetOrderStateList(ctx context.Context) (optionsList []*model.SelectVo, err error)
		// getNextOrderStateId 读取配置，根据当前orderStateId获得下一状态 sc_order_process
		GetNextOrderStateId(ctx context.Context, orderStateId uint) (nextOrderStateId uint, err error)
		// getAllNextOrderStateId 读取配置，根据当前orderStateId获得下一状态 sc_order_process
		GetAllNextOrderStateId(ctx context.Context, orderStateId uint) (nextOrderStateId uint, err error)
		// GetPaymentChannelList 取得支付渠道
		GetPaymentChannelList(ctx context.Context) (optionsList []*model.SelectVo, err error)
		// GetPaymentChannelCode 读取配置，根据paymentChannelId读取paymentChannelCode
		GetPaymentChannelCode(ctx context.Context, paymentChannelId uint) (string, error)
		// GetReturnStateList 读取订单状态选项
		GetReturnStateList(ctx context.Context) (optionsList []*model.SelectVo, err error)
		// GetErrStateList 读取错误状态选项
		GetErrStateList(ctx context.Context) (optionsList []*model.SelectVo, err error)
		// GetStateIdList 订单启用状态List
		GetStateIdList(ctx context.Context) (res []uint, err error)
		// Init 初始化
		Init(ctx context.Context) (res bool, err error)
		// IfInvoicing 是否启用进销存管理
		IfInvoicing(ctx context.Context) (res bool)
		// IfPlantformFx 是否启用分销
		IfPlantformFx(ctx context.Context) (res bool)
		// IfSupplierMarket 是否启用供应商市场
		IfSupplierMarket(ctx context.Context) (res bool)
		// GetSiteInfo 初始化
		GetSiteInfo(ctx context.Context, sourceUccCode string) (res map[string]interface{}, err error)
		// ifIm
		IfIm(ctx context.Context) (res bool)
		IfB2B(ctx context.Context) (res bool)
		IfChain(ctx context.Context) (res bool)
		IfEdu(ctx context.Context) (res bool)
		IfB2bHall(ctx context.Context) (res bool)
		IfMultilang(ctx context.Context) (res bool)
		IfSns(ctx context.Context) (res bool)
		IfSubsite(ctx context.Context) (res bool)
		GetLatestPremiumPtTime(ctx context.Context) (res int)
		GetRecommendedBuyerStore(ctx context.Context) (res []uint)
		GetRecommendedSellerStore(ctx context.Context) (res []uint)
		GetBestSellerTopN(ctx context.Context) (res int)
		GetOrderAutoCancelTime(ctx context.Context) time.Duration
	}
	IConfigType interface {
		// Find 查询数据
		Find(ctx context.Context, in *do.ConfigTypeListInput) (out []*entity.ConfigType, err error)
		// List 分页读取
		List(ctx context.Context, in *do.ConfigTypeListInput) (out *do.ConfigTypeListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.ConfigType) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.ConfigType) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
	}
)

var (
	localConfigBase IConfigBase
	localConfigType IConfigType
)

func ConfigBase() IConfigBase {
	if localConfigBase == nil {
		panic("implement not found for interface IConfigBase, forgot register?")
	}
	return localConfigBase
}

func RegisterConfigBase(i IConfigBase) {
	localConfigBase = i
}

func ConfigType() IConfigType {
	if localConfigType == nil {
		panic("implement not found for interface IConfigType, forgot register?")
	}
	return localConfigType
}

func RegisterConfigType(i IConfigType) {
	localConfigType = i
}
