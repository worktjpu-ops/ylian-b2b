package entity

// ProductInfo is the golang structure for table product_info.
type ProductInfo struct {
	ProductId              uint64 `json:"product_id"               ` // 产品编号
	ProductAssist          string `json:"product_assist"           ` // 属性(JSON) - 辅助属性及VAL
	ProductSpec            string `json:"product_spec"             ` // @废弃 规格(JSON)-规格、规格值、goods_id  规格不需要全选就可以添加对应数据[{'id' : spec_id, 'name' : spec_name, 'item':[{'id' : spec_item_id, 'name' : spec_item_name}, {'id' : spec_item_id, 'name' : spec_item_name}]},{'id' : spec_id, 'name' : spec_name, 'item':[{'id' : spec_item_id, 'name' : spec_item_name}, {'id' : spec_item_id, 'name' : spec_item_name}]}]
	ProductDetail          string `json:"product_detail"           ` // 商品描述
	ProductMetaTitle       string `json:"product_meta_title"       ` // Meta Tag 标题
	ProductMetaDescription string `json:"product_meta_description" ` // Meta Tag 描述
	ProductMetaKeyword     string `json:"product_meta_keyword"     ` // Meta Tag 关键字
	SpecIds                string `json:"spec_ids"                 ` // @废弃 规格类别编号
}
