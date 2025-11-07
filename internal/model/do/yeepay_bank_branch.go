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

// YeepayBankBranch is the golang structure of table sys_yeepay_bank_branch for DAO operations like Where/Data.
type YeepayBankBranch struct {
	g.Meta         `orm:"table:sys_yeepay_bank_branch, do:true"`
	BankId         interface{} // 易宝银行总行标识
	BankName       interface{} // 总行名称
	BankNo         interface{} // 总行代号
	BankCode       interface{} // 总行编码
	BankBranchName interface{} // 支行名称
	BankBranchNo   interface{} // 支行代号
	Province       interface{} // 省份
	City           interface{} // 市
	ProvinceId     interface{} // 省编号
	CityId         interface{} // 市编号
	CountyId       interface{} // 县
	County         interface{} // 县区
	CreatedAt      *gtime.Time // 创建时间
	UpdatedAt      *gtime.Time // 更新时间
}

type YeepayBankBranchListInput struct {
	ml.BaseList
	Where YeepayBankBranch // 查询条件
}

type YeepayBankBranchListOutput struct {
	Items   []*entity.YeepayBankBranch // 列表
	Page    int                        // 分页号码
	Total   int                        // 总页数
	Records int                        // 数据总数
	Size    int                        // 单页数量
}
