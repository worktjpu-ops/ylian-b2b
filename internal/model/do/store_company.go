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

// StoreCompany is the golang structure of table shop_store_company for DAO operations like Where/Data.
type StoreCompany struct {
	g.Meta         `orm:"table:shop_store_company, do:true"`
	CompanyAssocId interface{} //
	CompanyStoreId interface{} // 集团编码
	StoreGroupId   interface{} // 集团组织编码
	StoreId        interface{} // 店铺编号
	CreatedAt      *gtime.Time // 创建时间
	UpdatedAt      *gtime.Time // 更新时间
}

type StoreCompanyListInput struct {
	ml.BaseList
	Where StoreCompany // 查询条件
}

type StoreCompanyListOutput struct {
	Items   []*entity.StoreCompany // 列表
	Page    int                    // 分页号码
	Total   int                    // 总页数
	Records int                    // 数据总数
	Size    int                    // 单页数量
}
