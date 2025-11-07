package entity

// ProductMeta is the golang structure for table product_meta.
type ProductMeta struct {
	MetaId       string `json:"meta_id"       ` // Meta id:data_id-meta_key
	DataId       uint   `json:"data_id"       ` // product_id
	MetaKey      string `json:"meta_key"      ` // 键
	MetaValue    string `json:"meta_value"    ` // 值
	MetaDatatype string `json:"meta_datatype" ` // 数据类型
}
