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

// StoreShareRecord is the golang structure of table shop_store_share_record for DAO operations like Where/Data.
type StoreShareRecord struct {
	g.Meta        `orm:"table:shop_store_share_record, do:true"`
	ShareRecordId interface{} // 店铺分享编码
	Code          interface{} // 分享码
	StoreId       interface{} // 店铺编号
	BuyerId       interface{} // 用户编号
	CreatedAt     *gtime.Time // 创建时间
	UpdatedAt     *gtime.Time // 更新时间
}

type StoreShareRecordListInput struct {
	ml.BaseList
	Where StoreShareRecord // 查询条件
}

type StoreShareRecordListOutput struct {
	Items   []*entity.StoreShareRecord // 列表
	Page    int                        // 分页号码
	Total   int                        // 总页数
	Records int                        // 数据总数
	Size    int                        // 单页数量
}
