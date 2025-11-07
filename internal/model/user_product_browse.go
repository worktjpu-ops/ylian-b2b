package model

import (
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// ---------------------------------------------------------------------------------------------------------------------
// 商品浏览记录
// ---------------------------------------------------------------------------------------------------------------------

type UserProductBrowseListInput struct {
	ml.BaseList
	TimeRange
	BrowseUserId  uint `json:"browse_user_id"`  // 会员编号
	BrowseStoreId uint `json:"browse_store_id"` // 会员店铺编号
}

type BuyerProductBrowseVo struct {
	Browse entity.UserProductBrowse `json:"browse" dc:"浏览记录"`
}

type BuyerProductBrowseListOutput struct {
	Items   []*BuyerProductBrowseVo `json:"items"    ` // 列表
	Page    int                     `json:"page"`      // 分页号码
	Total   int                     `json:"total"`     // 总页数
	Records int                     `json:"records"`   // 数据总数
	Size    int                     `json:"size"`      // 单页数量
}
