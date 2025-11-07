package entity

// BuyerBase is the golang structure for table shop_store_base.
type BuyerBase struct {
	StoreId   uint   `json:"store_id"              `   // 供应商编号
	StoreName string `json:"store_name"            `   // 供应商名称
	StoreType uint   `json:"store_type"              ` // 供应商编号
}
