package entity

// ProductAssistItem is the golang structure for table product_assist_item.
type ProductAssistItem struct {
	AssistItemId   uint   `json:"assist_item_id"   ` // 选项编号
	AssistItemName string `json:"assist_item_name" ` // 选项名称
	AssistId       uint   `json:"assist_id"        ` // 属性编号
	AssistItemSort uint   `json:"assist_item_sort" ` // 选项排序
}
