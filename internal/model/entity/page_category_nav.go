package entity

// PageCategoryNav is the golang structure for table page_category_nav.
type PageCategoryNav struct {
	CategoryNavId     uint   `json:"category_nav_id"     ` // 编号
	CategoryNavName   string `json:"category_nav_name"   ` // 分类名称
	CategoryNavImage  string `json:"category_nav_image"  ` // 分类图片
	CategoryIds       string `json:"category_ids"        ` // 推荐分类(DOT)
	ItemIds           string `json:"item_ids"            ` // 推荐商品(DOT)
	BrandIds          string `json:"brand_ids"           ` // 推荐品牌(DOT)
	CategoryNavAdv    string `json:"category_nav_adv"    ` // 广告数据(JSON)
	CategoryNavType   uint   `json:"category_nav_type"   ` // 模板分类(ENUM):1-分类模板1;2-商品模板
	CategoryNavOrder  uint   `json:"category_nav_order"  ` // 排序
	CategoryNavEnable bool   `json:"category_nav_enable" ` // 是否启用(BOOL):0-不显示;1-显示
}
