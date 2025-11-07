package entity

// ArticleTag is the golang structure for table article_tag.
type ArticleTag struct {
	TagId    uint   `json:"tag_id"    ` // 标签编号
	TagName  string `json:"tag_name"  ` // 标签名称
	TagCount uint   `json:"tag_count" ` // 内容数量
	UserId   uint   `json:"user_id"   ` // 用户编号
	Version  uint   `json:"version"   ` // 版本
}
