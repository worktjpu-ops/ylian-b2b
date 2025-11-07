package entity

// FeedbackType is the golang structure for table feedback_type.
type FeedbackType struct {
	FeedbackTypeId     uint   `json:"feedback_type_id"     ` // 类型编号
	FeedbackTypeName   string `json:"feedback_type_name"   ` // 类型名称
	FeedbackTypeEnable bool   `json:"feedback_type_enable" ` // 是否启用(BOOL):0-禁用;1-启用
	FeedbackTypeGenus  uint   `json:"feedback_type_genus"  ` // 所属身份(ENUM):1-会员所属;2-经销商所属
}
