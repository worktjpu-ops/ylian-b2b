package entity

// UserFavoritesItem is the golang structure for table user_favorites_item.
type UserFavoritesItem struct {
	FavoritesItemId   uint   `json:"favorites_item_id"   ` // 收藏编号
	UserId            uint   `json:"user_id"             ` // 用户编号
	ItemId            uint64 `json:"item_id"             ` // 商品编号
	FavoritesItemTime uint64 `json:"favorites_item_time" ` // 收藏时间
}
