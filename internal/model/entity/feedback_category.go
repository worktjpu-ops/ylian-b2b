package entity

// FeedbackCategory is the golang structure for table feedback_category.
type FeedbackCategory struct {
	FeedbackCategoryId     uint   `json:"feedback_category_id"     ` // 分类编号
	FeedbackCategoryName   string `json:"feedback_category_name"   ` // 分类名称
	FeedbackTypeId         uint   `json:"feedback_type_id"         ` // 反馈类型
	FeedbackCategoryEnable bool   `json:"feedback_category_enable" ` // 是否启用(BOOL):0-禁用;1-启用
}
