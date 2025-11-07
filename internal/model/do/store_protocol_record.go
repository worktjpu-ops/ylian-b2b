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

// StoreProtocolRecord is the golang structure of table shop_store_protocol_record for DAO operations like Where/Data.
type StoreProtocolRecord struct {
	g.Meta       `orm:"table:shop_store_protocol_record, do:true"`
	Id           interface{} // 协议价记录编号
	StoreId      interface{} // 供应商编号
	BuyerStoreId interface{} // 采购商编号
	SellerId     interface{} // 供应商用户
	Content      interface{} // 记录
	CreatedAt    *gtime.Time //
	UpdatedAt    *gtime.Time //
}

type StoreProtocolRecordListInput struct {
	ml.BaseList
	Where StoreProtocolRecord // 查询条件
}

type StoreProtocolRecordListOutput struct {
	Items   []*entity.StoreProtocolRecord // 列表
	Page    int                           // 分页号码
	Total   int                           // 总页数
	Records int                           // 数据总数
	Size    int                           // 单页数量
}
