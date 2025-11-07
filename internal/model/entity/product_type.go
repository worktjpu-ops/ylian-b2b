package entity

// ProductType is the golang structure for table product_type.
type ProductType struct {
	TypeId      uint   `json:"type_id"       ` // 编号
	TypeName    string `json:"type_name"     ` // 类型名称
	TypeRemark  string `json:"type_remark"   ` // 备注
	CategoryId  uint   `json:"category_id"   ` // 分类编号-快捷定位功能
	SpecIds     string `json:"spec_ids"      ` // 规格编号(DOT)
	BrandIds    string `json:"brand_ids"     ` // 品牌编号(DOT)
	AssistIds   string `json:"assist_ids"    ` // 辅助属性(DOT)
	TypeIsDraft bool   `json:"type_is_draft" ` // 是否草稿(ENUM):1-草稿;0-发布
	TypeBuildin bool   `json:"type_buildin"  ` // 系统内置(BOOL):1-内置; 0-非内置
}
