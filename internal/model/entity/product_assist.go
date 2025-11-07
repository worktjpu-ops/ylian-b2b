package entity

// ProductAssist is the golang structure for table product_assist.
type ProductAssist struct {
	AssistId       uint   `json:"assist_id"        ` // 辅助属性编号
	AssistName     string `json:"assist_name"      ` // 辅助属性名称
	TypeId         uint   `json:"type_id"          ` // 所属类型编号
	CategoryId     uint   `json:"category_id"      ` // 分类编号:只在后台快捷定位中起作用
	AssistItem     string `json:"assist_item"      ` // 辅助属性选项(DOT)
	AssistFormat   string `json:"assist_format"    ` // 显示类型(LIST):select-select;checkbox-checkbox;radio-radio;text-text;
	AssistIsSearch bool   `json:"assist_is_search" ` // 是否被搜索(BOOL):0-不搜索; 1-搜索
	AssistSort     uint   `json:"assist_sort"      ` // 辅助属性排序
}
