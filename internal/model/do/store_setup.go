// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// StoreSetup is the golang structure of table shop_store_setup for DAO operations like Where/Data.
type StoreSetup struct {
	g.Meta              `orm:"table:shop_store_setup, do:true"`
	StoreId             interface{} // 店铺编号
	IsEnableAudit       interface{} // 是否开启审核功能
	OrderProcess        interface{} // 订单流程
	ReturnProcess       interface{} // 退货流程
	OrderFullPayAudit   interface{} // 订单支付全款时自动审核通过
	OrderFullPayFinance interface{} // 订单支付全款时自动审核通过
	SplitOrder          interface{} // 是否自动拆单
	ShippedExpired      interface{} // 订单发货超时
	ShippedWillExpired  interface{} // 订单发货即将超时
	FriendApplyAudit    interface{} // 好友申请自动通过
	IsWts               interface{} // 是否开启wts
}
type StoreSetupListInput struct {
	ml.BaseList
	Where StoreSetup // 查询条件
}

type StoreSetupListOutput struct {
	Items   []*entity.StoreSetup // 列表
	Page    int                  // 分页号码
	Total   int                  // 总页数
	Records int                  // 数据总数
	Size    int                  // 单页数量
}
