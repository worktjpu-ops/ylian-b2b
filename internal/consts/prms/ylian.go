package prms

import "yinglianai.com/internal/model"

const (
	AuthYlMy       model.AuthResEnum = "YlMy"       // 我的
	AuthYlStat     model.AuthResEnum = "YlStat"     // 统计
	AuthYlEmployee model.AuthResEnum = "YlEmployee" // 账号管理

	AuthYlSellerManager model.AuthResEnum = "YlSellerManager" // 供应商管理
	AuthYlBuyerManager  model.AuthResEnum = "YlBuyerManager"  // 采购商管理

	AuthYlProduct model.AuthResEnum = "YlProduct" // 商品管理
	AuthYlOrder   model.AuthResEnum = "YlOrder"   // 订单管理
	AuthYlContent model.AuthResEnum = "YlContent" // 内容管理
	AuthYlFinance model.AuthResEnum = "YlFinance" // 财务管理
	AuthYlFee     model.AuthResEnum = "YlFee"     // 费用设置
)

var (
	YlSuper = append(YlAdmin, []model.AuthPerm{
		{AuthYlEmployee, []model.AuthActEnum{R, C, U, D}},
	}...)
	YlAdmin = []model.AuthPerm{
		{AuthYlMy, []model.AuthActEnum{R, C, U, D}},
		{AuthYlStat, []model.AuthActEnum{R, C, U, D}},
		{AuthYlBuyerManager, []model.AuthActEnum{R, C, U, D}},
		{AuthYlSellerManager, []model.AuthActEnum{R, C, U, D}},
		{AuthYlProduct, []model.AuthActEnum{R, C, U, D}},
		{AuthYlOrder, []model.AuthActEnum{R, C, U, D}},
		{AuthYlContent, []model.AuthActEnum{R, C, U, D}},
		{AuthYlFinance, []model.AuthActEnum{R, C, U, D}},
		{AuthYlFee, []model.AuthActEnum{R, C, U, D}},
	}
	YlSellerManager = []model.AuthPerm{
		{AuthYlMy, []model.AuthActEnum{R, C, U, D}},
		{AuthYlStat, []model.AuthActEnum{R}},
		{AuthYlSellerManager, []model.AuthActEnum{R, C, U, D}},
	}
	YlBuyerManager = []model.AuthPerm{
		{AuthYlMy, []model.AuthActEnum{R, C, U, D}},
		{AuthYlStat, []model.AuthActEnum{R}},
		{AuthYlBuyerManager, []model.AuthActEnum{R, C, U, D}},
	}
	YlProduct = []model.AuthPerm{
		{AuthYlMy, []model.AuthActEnum{R, C, U, D}},
		{AuthYlStat, []model.AuthActEnum{R}},
		{AuthYlProduct, []model.AuthActEnum{R, C, U, D}},
	}
	YlOrder = []model.AuthPerm{
		{AuthYlMy, []model.AuthActEnum{R, C, U, D}},
		{AuthYlStat, []model.AuthActEnum{R}},
		{AuthYlOrder, []model.AuthActEnum{R, C, U, D}},
	}
	YlSale = []model.AuthPerm{
		{AuthYlMy, []model.AuthActEnum{R, C, U, D}},
		{AuthYlStat, []model.AuthActEnum{R}},
		{AuthYlFee, []model.AuthActEnum{R, C, U, D}},
		{AuthYlOrder, []model.AuthActEnum{R}},
		{AuthYlProduct, []model.AuthActEnum{R}},
		{AuthYlBuyerManager, []model.AuthActEnum{R}},
		{AuthYlSellerManager, []model.AuthActEnum{R}},
	}
)
