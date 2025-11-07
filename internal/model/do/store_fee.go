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

// StoreFee is the golang structure of table shop_store_fee for DAO operations like Where/Data.
type StoreFee struct {
	g.Meta    `orm:"table:shop_store_fee, do:true"`
	Id        interface{} // 主键
	StoreId   interface{} // 供应商编码
	SrvId     interface{} // 服务ID: 付费服务：平台使用费 PlatformFee；平台基础服务费 BaseSrvFee；诚信经营保证金 DepositFee
	State     interface{} // 状态：10 可用;20 作废
	Detail    interface{} // 配置详情
	IsTrial   interface{} // 是否试用
	StartAt   interface{} // 生效日期
	EndAt     interface{} // 截止日期
	CreatedAt *gtime.Time //
	UpdatedAt *gtime.Time //
}

type StoreFeeListInput struct {
	ml.BaseList
	Where StoreFee // 查询条件
}

type StoreFeeListOutput struct {
	Items   []*entity.StoreFee // 列表
	Page    int                // 分页号码
	Total   int                // 总页数
	Records int                // 数据总数
	Size    int                // 单页数量
}
