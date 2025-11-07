// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// ProductCommentTag is the golang structure for table product_comment_tag.
type ProductCommentTag struct {
	TagId      int64  `json:"tagId"      orm:"tag_id"      ` // 标签编码
	TagTitle   string `json:"tagTitle"   orm:"tag_title"   ` // 标签标题
	TagSort    int    `json:"tagSort"    orm:"tag_sort"    ` // 配置排序:从小到大
	TagEnable  bool   `json:"tagEnable"  orm:"tag_enable"  ` // 是否启用(BOOL):0-禁用;1-启用
	TagBuildin bool   `json:"tagBuildin" orm:"tag_buildin" ` // 系统内置(BOOL):1-是; 0-否
}
