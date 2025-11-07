package entity

// UserTagBase is the golang structure for table user_tag_base.
type UserTagBase struct {
	TagId      uint   `json:"tag_id"       ` // 标签编码
	TagTitle   string `json:"tag_title"    ` // 标签标题
	TagGroupId uint   `json:"tag_group_id" ` // 所属分类
	TagSort    uint   `json:"tag_sort"     ` // 配置排序:从小到大
	TagEnable  bool   `json:"tag_enable"   ` // 是否启用(BOOL):0-禁用;1-启用
	TagBuildin bool   `json:"tag_buildin"  ` // 系统内置(BOOL):1-是; 0-否
}
