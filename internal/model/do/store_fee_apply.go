// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// StoreFeeApply is the golang structure of table shop_store_fee_apply for DAO operations like Where/Data.
type StoreFeeApply struct {
	g.Meta      `orm:"table:shop_store_fee_apply, do:true"`
	ApplyId     interface{} // 主键
	StoreId     interface{} // 供应商编码
	AdminId     interface{} // 操作管理员
	ApplyFrom   interface{} // 申请来源：颖链客服申请 y2y,供应商申请 s2y
	State       interface{} // 状态：10 待审核;20 通过;30 不通过
	Cfg         interface{} // 付费订阅详情： StoreConfigFeeOutput
	IsSoftTrial interface{} // 是否包含pc软件订阅试用
	SalePrice   interface{} // 售价
	PayAmount   interface{} // 实付金额
	ApplyAt     *gtime.Time // 申请日期
	AuditAt     *gtime.Time // 审核日期
	PayAt       *gtime.Time // 支付日期
	CreatedAt   *gtime.Time //
	UpdatedAt   *gtime.Time //
}

type StoreFeeApplyListInput struct {
	ml.BaseList
	Where StoreFeeApply // 查询条件
}

type StoreFeeApplyListOutput struct {
	Items   []*entity.StoreFeeApply // 列表
	Page    int                     // 分页号码
	Total   int                     // 总页数
	Records int                     // 数据总数
	Size    int                     // 单页数量
}
