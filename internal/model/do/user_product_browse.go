package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// UserProductBrowse is the golang structure of table shop_user_product_browse for DAO operations like Where/Data.
type UserProductBrowse struct {
	g.Meta          `orm:"table:shop_user_product_browse, do:true"`
	ProductBrowseId interface{} // 浏览编号
	ItemId          interface{} // 商品编号
	StoreId         interface{} // 店铺编号
	BrowseUserId    interface{} // 会员编号
	BrowseStoreId   interface{} // 会员店铺编号
	BrowseDate      *gtime.Time // 浏览日期
	BrowseTime      *gtime.Time // 浏览时间
	CategoryId      interface{} // 商品分类
}

type UserProductBrowseListInput struct {
	ml.BaseList
	Where UserProductBrowse // 查询条件
}

type UserProductBrowseListOutput struct {
	Items   []*entity.UserProductBrowse // 列表
	Page    int                         // 分页号码
	Total   int                         // 总页数
	Records int                         // 数据总数
	Size    int                         // 单页数量
}
