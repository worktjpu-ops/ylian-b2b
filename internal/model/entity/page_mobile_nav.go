package entity

// PageMobileNav is the golang structure for table page_mobile_nav.
type PageMobileNav struct {
	CategoryId    uint   `json:"category_id"    ` // 商品类别编号-一级分类使用
	CategoryName  string `json:"category_name"  ` // 分类名称
	CategoryAlias string `json:"category_alias" ` // 分类别名
	CategoryImage string `json:"category_image" ` // 分类图片
	PageId        uint64 `json:"page_id"        ` // 页面编号
	CategoryOrder uint   `json:"category_order" ` // 排序
	SubsiteId     string `json:"subsite_id"     ` // 分站id
}
