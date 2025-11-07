package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// UserProductBrowse is the golang structure for table user_product_browse.
type UserProductBrowse struct {
	ProductBrowseId int64       `json:"product_browse_id" orm:"product_browse_id" ` // 浏览编号
	ItemId          int64       `json:"item_id"           orm:"item_id"           ` // 商品编号
	StoreId         uint        `json:"store_id"          orm:"store_id"          ` // 店铺编号
	BrowseUserId    uint        `json:"browse_user_id"    orm:"browse_user_id"    ` // 会员编号
	BrowseStoreId   uint        `json:"browse_store_id"   orm:"browse_store_id"   ` // 会员店铺编号
	BrowseDate      *gtime.Time `json:"browse_date"       orm:"browse_date"       ` // 浏览日期
	BrowseTime      *gtime.Time `json:"browse_time"       orm:"browse_time"       ` // 浏览时间
	CategoryId      int         `json:"category_id"       orm:"category_id"       ` // 商品分类
}
