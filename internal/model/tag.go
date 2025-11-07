package model

type TagVo struct {
	StoreId uint   `json:"store_id"` // 店铺编号
	TagName string `json:"tag_name"` // 标签名称
}
type TagManageOutput = []*TagVo
type TagManageInput struct {
	StoreType uint `json:"store_type"` //标签类型
}
