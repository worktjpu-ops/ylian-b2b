package entity

// ProductBrand is the golang structure for table product_brand.
type ProductBrand struct {
	BrandId        uint   `json:"brand_id"        ` // 品牌编号
	BrandName      string `json:"brand_name"      ` // 品牌名称
	BrandCode      string `json:"brand_code"      ` // 品牌拼音
	BrandInitial   string `json:"brand_initial"   ` // 首字母
	BrandDesc      string `json:"brand_desc"      ` // 品牌描述
	CategoryId     uint   `json:"category_id"     ` // 所属分类:一级分类即可
	BrandShowType  uint   `json:"brand_show_type" ` // 展示方式(ENUM):1-图片; 2-文字  | 在“全部品牌”页面的展示方式，如果设置为“图片”则显示该品牌的“品牌图片标识”，如果设置为“文字”则显示该品牌的“品牌名”
	BrandImage     string `json:"brand_image"     ` // 品牌LOGO
	BrandRecommend bool   `json:"brand_recommend" ` // 是否推荐(BOOL):1-是; 0-否
	BrandEnable    bool   `json:"brand_enable"    ` // 是否启用(BOOL):1-启用; 0-禁用
	StoreId        uint   `json:"store_id"        ` // 店铺编号
	BrandApply     uint   `json:"brand_apply"     ` // 品牌申请(ENUM):0-申请中; 1-通过 | 申请功能是会员使用，系统后台默认为1
	BrandBg        string `json:"brand_bg"        ` // 背景图
	BrandSort      uint   `json:"brand_sort"      ` // 排序
}
