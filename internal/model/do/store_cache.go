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

// StoreCache is the golang structure of table shop_store_cache for DAO operations like Where/Data.
type StoreCache struct {
	g.Meta    `orm:"table:shop_store_cache, do:true"`
	Key       interface{} // 缓存key
	Cache     interface{} // 缓存数据
	CreatedAt *gtime.Time //
	UpdatedAt *gtime.Time //
}

type StoreCacheListInput struct {
	ml.BaseList
	Where StoreCache // 查询条件
}

type StoreCacheListOutput struct {
	Items   []*entity.StoreCache // 列表
	Page    int                  // 分页号码
	Total   int                  // 总页数
	Records int                  // 数据总数
	Size    int                  // 单页数量
}
