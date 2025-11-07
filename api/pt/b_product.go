package pt

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/entity"
)

// ---------------------------------------------------------------------------------------------------------------------
// 商品列表
// ---------------------------------------------------------------------------------------------------------------------

type BuyerSpuListReq struct {
	g.Meta `path:"/pt/spu/list" tags:"商品管理" method:"get" summary:"商品列表接口" auth:"res:BuyerProduct:r"`
	model.PaginationInput
	Sort string `json:"sort"  d:"desc"               v:"in:desc,asc" dc:"排序条件" `
	Sidx string `json:"sidx"           v:"required|in:comprehensive"            dc:"排序字段" ` //sale,evaluate,price 这些字段，暂时未用到

	model.TimeRange
	Search       string   `json:"search"         v:"y_search"`                              // 搜索
	CategoryId   []uint   `json:"category_id" where:"IN"                 `                  // <作废> 商品类目
	GroupId      []uint   `json:"group_id"    where:"IN"                 `                  // 商品分租
	MallGroupId  []uint   `json:"mall_group_id"    where:"IN"                 `             // 商城商品分租
	ProductId    []uint64 `json:"product_id"  `                                             // 商品编号
	StoreId      uint     `json:"store_id"                               `                  // 店铺编号
	Tag          string   `json:"tag"         v:"in:BestSeller,LatestPremiumPt" where:"IN"` // <作废> 商品标签 BestSeller-热卖； 优品上新-LatestPremiumPt；同行热选-PeerHotSelection（暂时未用到）
	TagId        []uint   `json:"tag_id"    where:"IN"                 `                    // 商品标签（以这个为准，Tag作废）
	IsContainSku bool     `json:"is_contain_sku"`
}

type BuyerSpuListRes model.BuyerSpuListOutput

// ---------------------------------------------------------------------------------------------------------------------
// 商品详情
// ---------------------------------------------------------------------------------------------------------------------

type BuyerSpuDetailReq struct {
	g.Meta `path:"/pt/spu/getProductDetail" tags:"商品管理" method:"get" summary:"商品信息接口" auth:"res:BuyerProduct:r"`

	ProductId uint64 `json:"product_id"          v:"required#请输入商品编号"` // 产品编号
}

type BuyerSpuDetailRes model.BuyerSpuDetailOutput

// ---------------------------------------------------------------------------------------------------------------------
// 商品采购商视角
// ---------------------------------------------------------------------------------------------------------------------

// BuyerPtForBuyerListReq 同行列表请求
type BuyerPtForBuyerListReq struct {
	g.Meta `path:"/pt/buyer/list" tags:"同行热选" method:"get" summary:"同行列表接口" auth:"res:BuyerProduct:r"`

	model.PaginationInput
	model.TimeRange
	Search string `json:"search"         v:"y_search"` // 搜索
}

// BuyerPtForBuyerListRes 同行列表响应
type BuyerPtForBuyerListRes struct {
	Items   interface{} `json:"items"    dc:"分页数据内容"`
	Page    int         `json:"page"`    // 分页号码
	Total   int         `json:"total"`   // 总页数
	Records int         `json:"records"` // 数据总数
	Size    int         `json:"size"`    // 单页数量
}

// ---------------------------------------------------------------------------------------------------------------------
// 供应商视角
// ---------------------------------------------------------------------------------------------------------------------

// BuyerPtForSellerListReq 同行列表请求
type BuyerPtForSellerListReq struct {
	g.Meta `path:"/pt/seller/list" tags:"同行热选" method:"get" summary:"供应商同行列表接口" auth:"res:BuyerProduct:r"`

	model.PaginationInput
	model.TimeRange
	Search string `json:"search"         v:"y_search"` // 搜索
}

// BuyerPtForSellerListRes 同行列表响应
type BuyerPtForSellerListRes struct {
	Items   interface{} `json:"items"    dc:"分页数据内容"`
	Page    int         `json:"page"`    // 分页号码
	Total   int         `json:"total"`   // 总页数
	Records int         `json:"records"` // 数据总数
	Size    int         `json:"size"`    // 单页数量
}

// ---------------------------------------------------------------------------------------------------------------------
// 商品类型
// ---------------------------------------------------------------------------------------------------------------------

// BuyerPtCategoryTreeReq 商品分类树请求
type BuyerPtCategoryTreeReq struct {
	g.Meta `path:"/pt/product/treeCategory" tags:"商品" method:"get" summary:"商品分类列表接口" auth:"res:BuyerProduct:r"`

	CategoryParentId uint   `json:"category_parent_id" d:"0" description:"分类父编号"`
	CategoryName     string `json:"category_name"       description:"分类名称"`
	CategoryIsEnable bool   `json:"category_is_enable" d:"true"  description:"是否启用(BOOL):0-不显示;1-显示"`
}

// BuyerPtCategoryTreeRes 商品分类列表响应
type BuyerPtCategoryTreeRes []*model.CategoryTreeNode

// ---------------------------------------------------------------------------------------------------------------------
// 分组树
// ---------------------------------------------------------------------------------------------------------------------

// BuyerPtGroupTreeReq 商品分组树
type BuyerPtGroupTreeReq struct {
	g.Meta `path:"/pt/productGroup/tree" tags:"商品" method:"get" summary:"商品分组Tree" auth:"res:BuyerProduct:r"`

	Search  string `json:"search"         v:"y_search"`                    // 搜索
	StoreId uint   `json:"store_id"       v:"required#请输入店铺编号"           ` // 店铺编号
}

// BuyerPtGroupTreeRes 商品分组树响应
type BuyerPtGroupTreeRes []*model.GroupTreeNode

// BuyerPtGroupYlMallTreeReq 商城商品分组树
type BuyerPtGroupYlMallTreeReq struct {
	g.Meta `path:"/pt/productGroup/ylMall/tree" tags:"商品" method:"get" summary:"商品分组Tree" auth:"res:BuyerProduct:r"`

	Search string `json:"search"         v:"y_search"` // 搜索
	//StoreId uint   `json:"store_id"       v:"required#请输入店铺编号"           ` // 店铺编号
}

// BuyerPtGroupYlMallTreeRes 商城商品分组树响应
type BuyerPtGroupYlMallTreeRes []*model.GroupTreeNode

// ---------------------------------------------------------------------------------------------------------------------
// 商品标签
// ---------------------------------------------------------------------------------------------------------------------

type BuyerPtTagListReq struct {
	g.Meta `path:"/pt/productTag/list" tags:"标签管理" method:"get" summary:"标签列表接口"  auth:"res:BuyerProduct:r"`

	model.PaginationInput
	Sort string `json:"sort"  d:"desc"               v:"in:desc,asc" dc:"排序条件" `
	Sidx string `json:"sidx"  d:"created_at"         v:"required|in:created_at"            dc:"排序字段" `

	Search  string `json:"search"         v:"y_search"`                    // 搜索
	StoreId uint   `json:"store_id"       v:"required#请输入店铺编号"           ` // 店铺编号
}

type BuyerPtTagListRes model.BuyerPtTagOutput

// ---------------------------------------------------------------------------------------------------------------------
// 搜索条件
// ---------------------------------------------------------------------------------------------------------------------

type BuyerPtSearchFilterReq struct {
	g.Meta `path:"/pt/search/filter" tags:"商品" method:"get" summary:"商品分类过滤属性" auth:"res:BuyerProduct:r"`

	CategoryId uint `json:"category_id"             v:"required#请输入商品分类编号"     ` // 商品分类
}

// BuyerPtSearchFilterRes 	商品分类过滤属性
type BuyerPtSearchFilterRes struct {
	Assists   []*model.ProductAssistOutput `json:"assists" description:"分类辅助属性"`
	Contracts []*entity.ContractType       `json:"contracts" description:"服务"`
	Markets   []interface{}                `json:"markets" description:"商圈"`
	Children  []*entity.ProductCategory    `json:"children" description:"下级分类"`
	Parent    []*entity.ProductCategory    `json:"parent" description:"上级分类"`
	Brands    []*entity.ProductBrand       `json:"brands" description:"品牌"`
	Info      *entity.ProductCategory      `json:"info" description:"信息"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 搜索记录
// ---------------------------------------------------------------------------------------------------------------------

// BuyerPtSearchHistoryReq 用户最新搜索记录及系统推荐搜索关键词
type BuyerPtSearchHistoryReq struct {
	g.Meta `path:"/pt/search/history" tags:"商品" method:"get" summary:"搜索记录" auth:"res:BuyerProduct:r"`
}

// BuyerPtSearchHistoryRes 用户最新搜索记录及系统推荐搜索关键词
type BuyerPtSearchHistoryRes struct {
	SearchHistoryWords []string           `json:"search_history_words"`
	SearchHotWords     []string           `json:"search_hot_words"`
	SuggestSearchWords model.SearchWordVo `json:"suggest_search_words"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 搜索建议
// ---------------------------------------------------------------------------------------------------------------------

// BuyerPtSearchSuggestionReq 搜索建议
type BuyerPtSearchSuggestionReq struct {
	g.Meta `path:"/pt/search/suggestion" tags:"商品" method:"get" summary:"搜索建议" auth:"res:BuyerProduct:r"`

	Search string `json:"search"         v:"y_search"` // 搜索
	Type   string `json:"type"           v:"required|in:product,seller"`
}

// BuyerPtSearchSuggestionRes 用户最新搜索记录及系统推荐搜索关键词
type BuyerPtSearchSuggestionRes struct {
	Items []*model.SearchSuggestion `json:"items"`
}
