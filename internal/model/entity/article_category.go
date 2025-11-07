package entity

// ArticleCategory is the golang structure for table article_category.
type ArticleCategory struct {
	CategoryId       uint   `json:"category_id"        ` // 分类编号
	CategoryName     string `json:"category_name"      ` // 分类名称
	CategoryParentId uint   `json:"category_parent_id" ` // 上级编号
	CategoryImageUrl string `json:"category_image_url" ` // 分类图标
	CategoryKeywords string `json:"category_keywords"  ` // 分类关键词
	CategoryDesc     string `json:"category_desc"      ` // 分类描述
	CategoryCount    uint   `json:"category_count"     ` // 内容数量
	CategoryTemplate string `json:"category_template"  ` // 分类模板
	CategoryAlias    string `json:"category_alias"     ` // 分类别名
	CategoryOrder    uint   `json:"category_order"     ` // 分类排序
	CategoryBuildin  bool   `json:"category_buildin"   ` // 系统内置(BOOL):0-非内置;1-内置;
	CategoryIsLeaf   bool   `json:"category_is_leaf"   ` // 叶节点(BOOL):0-否;1-是;
}
