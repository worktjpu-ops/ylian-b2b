package shop

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

// BuyerFavoritesProductVo 收藏商品（单个Vo）
type BuyerFavoritesProductVo struct {
	ProductId uint64 `json:"product_id"    v:"required#请输入产品编号"  dc:"产品编号"` // 产品编号
}

// BuyerFavoritesProductAddReq 商品收藏新增请求
type BuyerFavoritesProductAddReq struct {
	g.Meta `path:"/shop/favoritesSPU/add" tags:"收藏商品" method:"post" summary:"收藏商品新增接口" auth:"res:BuyerCart:c"`

	ProductList []*BuyerFavoritesProductVo `json:"product_list" v:"required"  dc:"商品清单"`
}

// BuyerFavoritesProductAddRes 商品收藏新增响应
type BuyerFavoritesProductAddRes struct{}

// BuyerFavoritesProductRemoveReq 商品收藏删除请求
type BuyerFavoritesProductRemoveReq struct {
	g.Meta `path:"/shop/favoritesSPU/remove" tags:"收藏商品" method:"post" summary:"收藏商品删除接口" auth:"res:BuyerCart:d"`

	ProductIds []uint64 `json:"product_ids" v:"required#请输入商品编号"  dc:"商品ID"` // 商品ID
}

// BuyerFavoritesProductRemoveRes 商品收藏删除响应
type BuyerFavoritesProductRemoveRes struct {
}

// BuyerFavoritesProductListReq 商品收藏列表请求
type BuyerFavoritesProductListReq struct {
	g.Meta `path:"/shop/favoritesSPU/list" tags:"收藏商品" method:"get" summary:"收藏商品列表接口" auth:"res:BuyerCart:r"`
}

// BuyerFavoritesProductListRes 商品收藏列表响应
type BuyerFavoritesProductListRes model.StoreFavoritesProductListOutput

// BuyerFavoritesProductListExtraReq 商品收藏列表请求(含详细SPU、SKU相关信息)
type BuyerFavoritesProductListExtraReq struct {
	g.Meta `path:"/shop/favoritesSPU/listExtra" tags:"收藏商品" method:"get" summary:"收藏商品列表接口" auth:"res:BuyerCart:r"`
	model.PaginationInput
	Search       string `json:"search"         v:"y_search"` // 搜索
	IsContainSku bool   `json:"is_contain_sku"`
}

// BuyerFavoritesProductListExtraRes 商品收藏列表响应(含详细SPU、SKU相关信息)
type BuyerFavoritesProductListExtraRes model.BuyerSpuListOutput
