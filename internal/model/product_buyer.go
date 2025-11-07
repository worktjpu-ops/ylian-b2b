package model

import (
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// ---------------------------------------------------------------------------------------------------------------------
// 采购商，同行视角
// ---------------------------------------------------------------------------------------------------------------------

type BuyerProductBuyerListInput struct {
	ml.BaseList
	TimeRange
	Search string `json:"search"                  ` // 搜索
}

type BuyerProductBuyerListVo struct {
	StoreBaseVo
	IsFollowed bool                `json:"is_followed"`
	Top        []*StoreBaseTradeVo `json:"top"` // 买家店铺信息
}

type BuyerProductBuyerListOutput struct {
	Items   []*BuyerProductBuyerListVo `json:"items"    ` // 列表
	Page    int                        `json:"page"`      // 分页号码
	Total   int                        `json:"total"`     // 总页数
	Records int                        `json:"records"`   // 数据总数
	Size    int                        `json:"size"`      // 单页数量
}

// ---------------------------------------------------------------------------------------------------------------------
// 采购商，供应商视角
// ---------------------------------------------------------------------------------------------------------------------

type BuyerProductSellerListInput struct {
	ml.BaseList
	TimeRange
	Search string `json:"search"                  ` // 搜索
}

type BuyerProductSellerListVo struct {
	StoreBaseVo
	IsFollowed bool                `json:"is_followed"`
	Top        []*StoreBaseTradeVo `json:"top"` // 买家店铺信息
}

type BuyerProductSellerListOutput struct {
	Items   []*BuyerProductSellerListVo `json:"items"    ` // 列表
	Page    int                         `json:"page"`      // 分页号码
	Total   int                         `json:"total"`     // 总页数
	Records int                         `json:"records"`   // 数据总数
	Size    int                         `json:"size"`      // 单页数量
}

// ---------------------------------------------------------------------------------------------------------------------
// 搜索建议
// ---------------------------------------------------------------------------------------------------------------------

type SearchSuggestionInput struct {
	Search string `json:"search"`
	Type   string `json:"type"`
}

type SearchSuggestion struct {
	Search     string `json:"search"`
	Suggestion string `json:"suggestion"`
	HitNum     int    `json:"hit_num"`
}

type BuyerProductCommentInput struct {
	StoreId uint   `json:"store_id"` // 店铺编号
	ItemId  uint64 `json:"item_id"`  // SKU编号
}

type BuyerProductCommentOutput struct {
	Items   []*entity.ProductComment `json:"items"    ` // 列表
	Page    int                      `json:"page"`      // 分页号码
	Total   int                      `json:"total"`     // 总页数
	Records int                      `json:"records"`   // 数据总数
	Size    int                      `json:"size"`      // 单页数量
}

// StatNameNum 统计名称
type StatNameNum struct {
	ItemName string `json:"item_name"` // 买家店铺编号
	HitNum   int    `json:"hit_num"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 商品详情
// ---------------------------------------------------------------------------------------------------------------------

type BuyerProductIndexVo struct {
	ProductId    uint64 `json:"product_id"                  `      // 产品编号:定为SPU编号
	ProductName  string `json:"product_name"                `      // 产品名称
	ProductImage string `json:"product_image"           `          // 商品主图
	StoreId      uint   `json:"store_id"                    `      // 店铺编号
	CategoryId   uint   `json:"category_id"                 `      // 商品分类
	GroupId      int    `json:"group_id"                    `      // 自定义分组ID
	MallGroupId  int    `json:"mall_group_id"                    ` // 商城分组ID

	TransportTypeId      uint        `json:"transport_type_id"       `     // 选择售卖区域:完成售卖区域及运费设置
	ProductQuantity      float64     `json:"product_quantity"            ` // 商品库存:冗余计算
	ProductStateId       uint        `json:"product_state_id"            ` // 商品状态(ENUM):1001-正常;1002-下架仓库中;1003-待审核; 1000-违规禁售
	ProductUnitPriceMin  float64     `json:"product_unit_price_min"      ` // 最低单价
	ProductUnitPriceMax  float64     `json:"product_unit_price_max"      ` // 最高单价
	ProductSaleNum       float64     `json:"product_sale_num"            ` // 销售数量
	ProductFavoriteNum   uint        `json:"product_favorite_num"        ` // 收藏数量
	ProductClick         uint        `json:"product_click"               ` // 点击数量
	ProductEvaluationNum uint        `json:"product_evaluation_num"      ` // 评价次数
	ProductInventoryLock uint        `json:"product_inventory_lock"      ` // 库存锁定(ENUM):1001-下单锁定;1002-支付锁定;
	CreatedAt            *gtime.Time `json:"created_at"`                   // 创建时间
	UpdatedAt            *gtime.Time `json:"updated_at"`                   // 跟新时间
	SaleAt               *gtime.Time `json:"sale_at"`                      // 跟新时间
}

type BuyerSpuListVo struct {
	BuyerProductIndexVo
	Skus []*BuyerSkuListVo `json:"skus"`
}
type BuyerSpuListOutput ml.Pagination[*BuyerSpuListVo]

// ---------------------------------------------------------------------------------------------------------------------
// 商品SPU列表
// ---------------------------------------------------------------------------------------------------------------------

type BuyerSpuListInput struct {
	ml.BaseList
	TimeRange
	Search                  string             `json:"search"               ` // 搜索
	CategoryId              []uint             `json:"category_id"          ` // 商品类目
	GroupId                 []uint             `json:"group_id"             ` // 商品分组
	MallGroupId             []uint             `json:"mall_group_id"        ` // 商品分组
	ProductId               []uint64           `json:"product_id"           ` // 商品编号
	Tag                     string             `json:"tag"                  ` // 商品标签
	TagId                   []uint             `json:"tag_id"               ` // 商品标签（以这个为准，Tag作废）
	ProductStateId          []ProductStateEnum `json:"product_state_id"     ` // 商品状态(ENUM):1001-正常;1002-下架仓库中;1003-待审核; 1000-违规禁售
	StoreId                 uint               `json:"store_id"             ` // 所属店铺
	IsContainSku            bool               `json:"is_contain_sku"       `
	BuyerStoreId            uint               `json:"-"`
	IsFilerFavoritesProduct bool               `json:"-"` // 是否过滤收藏商品
}

// ---------------------------------------------------------------------------------------------------------------------
// 商品SKU列表
// ---------------------------------------------------------------------------------------------------------------------

type BuyerSkuListInput struct {
	ml.BaseList
	TimeRange
	Search         string             `json:"search"                  ` // 搜索
	CategoryId     []uint             `json:"category_id"  `            // 商品分类
	ItemId         []uint64           `json:"item_id"  `
	ProductId      []uint64           `json:"product_id"  `
	Tag            string             `json:"tag"`                          // 商品标签
	ProductStateId []ProductStateEnum `json:"product_state_id"            ` // 商品状态(ENUM):1001-正常;1002-下架仓库中;1003-待审核; 1000-违规禁售
	StoreId        uint               `json:"store_id"             `        // 所属店铺

	IsShowSaleNum bool `json:"is_show_sale_num"`
}

type BuyerSkuDetailVo struct {
	entity.ProductItem
	SkuSpec     []*ISpecVo                `json:"sku_spec" `
	ItemUnit    []*BuyerProductItemUnitVo `json:"item_unit" `
	MinorInfoVo *SkuMinorInfo             `json:"minor_info_vo"`
}

type BuyerSkuListVo struct {
	BuyerSkuDetailVo
	SaleNum float64 `json:"sale_num"` // 销售数量
}

type BuyerSkuListOutput ml.Pagination[*BuyerSkuListVo]

type BuyerSpuDetailOutput struct {
	ProductIndex *BuyerProductIndexVo `json:"product_index" `
	Skus         []*BuyerSkuDetailVo  `json:"skus" `

	ProductDetail string                   `json:"product_detail"           ` // 商品描述
	ReleaseScope  []*ProductReleaseScopeVo `json:"release_scope"`
	ScopeOpt      ScopeOptEnum             `json:"scope_opt"`       // 可见范围运算：IN 当前分组可见；NOT 当前分组不可见
	IsMyFavorites bool                     `json:"is_my_favorites"` // true说明在我的收藏列表，false说明不在
	LastComments  []*entity.ProductComment `json:"last_comments" `
	CommentNum    int                      `json:"comment_num" `
}
