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

// StoreShareCode is the golang structure of table shop_store_share_code for DAO operations like Where/Data.
type StoreShareCode struct {
	g.Meta      `orm:"table:shop_store_share_code, do:true"`
	ShareCodeId interface{} // 店铺分享链接编码
	StoreId     interface{} // 店铺编号
	SellerId    interface{} // 用户编号
	Code        interface{} // 分享码
	CreatedAt   *gtime.Time // 创建时间
	UpdatedAt   *gtime.Time // 更新时间
	ExpiredAt   *gtime.Time // 过期时间，0默认不过期
}

type StoreShareCodeListInput struct {
	ml.BaseList
	Where StoreShareCode // 查询条件
}

type StoreShareCodeListOutput struct {
	Items   []*entity.StoreShareCode // 列表
	Page    int                      // 分页号码
	Total   int                      // 总页数
	Records int                      // 数据总数
	Size    int                      // 单页数量
}
