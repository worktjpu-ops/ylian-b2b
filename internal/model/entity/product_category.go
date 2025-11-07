package entity

// ProductCategory is the golang structure for table product_category.
type ProductCategory struct {
	CategoryId             uint    `json:"category_id"              ` // 分类编号
	CategoryParentId       uint    `json:"category_parent_id"       ` // 分类父编号
	CategoryName           string  `json:"category_name"            ` // 分类名称
	CategoryImage          string  `json:"category_image"           ` // 分类图片
	TypeId                 uint    `json:"type_id"                  ` // 类型编号
	CategoryCommissionRate float64 `json:"category_commission_rate" ` // 分佣比例
	CategorySort           uint    `json:"category_sort"            ` // 排序
	CategoryIsEnable       bool    `json:"category_is_enable"       ` // 是否启用(BOOL):0-不显示;1-显示
}
