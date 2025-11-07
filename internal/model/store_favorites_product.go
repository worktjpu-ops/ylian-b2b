package model

import (
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// ---------------------------------------------------------------------------------------------------------------------
// 商品SPU收藏：添加
// ---------------------------------------------------------------------------------------------------------------------

type StoreFavoritesProductAddInput struct {
	ProductList []*do.StoreFavoritesProduct `json:"product_list"` // 收藏商品
}

// ---------------------------------------------------------------------------------------------------------------------
// 商品SPU收藏列表
// ---------------------------------------------------------------------------------------------------------------------

// StoreFavoritesProductListInput 商品SPU收藏列表输入
type StoreFavoritesProductListInput struct {
	ml.BaseList
	Where do.StoreFavoritesProduct // 查询条件
}

// StoreFavoritesProductVo 商品SPU收藏(单个)
type StoreFavoritesProductVo struct {
	entity.StoreFavoritesProduct
}

// StoreFavoritesProductListOutput 商品SPU收藏列表输出
type StoreFavoritesProductListOutput struct {
	ProductList []*StoreFavoritesProductVo `json:"product_list"`
}
