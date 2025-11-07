package entity

// ProductAssistIndex is the golang structure for table product_assist_index.
type ProductAssistIndex struct {
	ProductAssistIndexId string `json:"product_assist_index_id" ` // product_id-assist_id
	ProductId            uint64 `json:"product_id"              ` // 商品公共表编号
	AssistId             uint   `json:"assist_id"               ` // 属性编号
	AssistItemId         string `json:"assist_item_id"          ` // 属性值(DOT)
}
