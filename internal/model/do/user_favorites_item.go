package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// UserFavoritesItem is the golang structure of table shop_user_favorites_item for DAO operations like Where/Data.
type UserFavoritesItem struct {
	g.Meta            `orm:"table:shop_user_favorites_item, do:true"`
	FavoritesItemId   interface{} // 收藏编号
	UserId            interface{} // 用户编号
	ItemId            interface{} // 商品编号
	FavoritesItemTime interface{} // 收藏时间
}

type UserFavoritesItemListInput struct {
	ml.BaseList
	Where UserFavoritesItem // 查询条件
}

type UserFavoritesItemListOutput struct {
	Items   []*entity.UserFavoritesItem // 列表
	Page    int                         // 分页号码
	Total   int                         // 总页数
	Records int                         // 数据总数
	Size    int                         // 单页数量
}
