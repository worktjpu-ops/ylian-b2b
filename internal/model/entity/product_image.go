package entity

// ProductImage is the golang structure for table product_image.
type ProductImage struct {
	ProductImageId   uint64 `json:"product_image_id"   ` // 商品图片编号
	ProductId        uint64 `json:"product_id"         ` // 产品编号:product_id-color_id
	StoreId          uint   `json:"store_id"           ` // 店铺编号
	ColorId          int64  `json:"color_id"           ` // 系统默认颜色规格Id/spec_item_id, 如果没有则一条记录为0
	ColorName        string `json:"color_name"         ` // 规格值
	ItemImageDefault string `json:"item_image_default" ` // 商品主图
	ItemImageOther   string `json:"item_image_other"   ` // 副图(DOT)
	ItemVideo        string `json:"item_video"         ` // 视频地址
}
