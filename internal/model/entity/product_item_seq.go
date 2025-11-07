package entity

// ProductItemSeq is the golang structure for table product_item_seq.
type ProductItemSeq struct {
	ProductItemSeqId  string `json:"product_item_seq_id"  ` // 编号:md5product_item_seq_val
	ProductItemSeqVal string `json:"product_item_seq_val" ` // 编号值
	ItemId            uint64 `json:"item_id"              ` // 商品编号-SKU编号
	ProductId         uint64 `json:"product_id"           ` // 产品编号
}
