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

// YeepayBank is the golang structure of table sys_yeepay_bank for DAO operations like Where/Data.
type YeepayBank struct {
	g.Meta    `orm:"table:sys_yeepay_bank, do:true"`
	BankId    interface{} // 易宝银行总行标识
	BankCode  interface{} // 总行编码
	BankName  interface{} // 总行名称
	BankShort interface{} // 总行简称
	BankNo    interface{} // 总行代号
	CreatedAt *gtime.Time // 创建时间
	UpdatedAt *gtime.Time // 更新时间
}

type YeepayBankListInput struct {
	ml.BaseList
	Where YeepayBank // 查询条件
}

type YeepayBankListOutput struct {
	Items   []*entity.YeepayBank // 列表
	Page    int                  // 分页号码
	Total   int                  // 总页数
	Records int                  // 数据总数
	Size    int                  // 单页数量
}
