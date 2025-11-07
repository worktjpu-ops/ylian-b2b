package entity

// ActivityType is the golang structure for table activity_type.
type ActivityType struct {
	ActivityTypeId        uint   `json:"activity_type_id"        ` // 类型编号
	ActivityTypeName      string `json:"activity_type_name"      ` // 类型名称
	ActivityTypeTitle     string `json:"activity_type_title"     ` // 类型标题
	ActivityTypeIcon      string `json:"activity_type_icon"      ` // 类型图标
	ActivityTypeIntroduce string `json:"activity_type_introduce" ` // 活动介绍
	ActivityTypePrize     string `json:"activity_type_prize"     ` // 活动奖励(JSON):待扩展
	ActivityTypeSort      uint   `json:"activity_type_sort"      ` // 活动排序
	ActivityTypeEnable    bool   `json:"activity_type_enable"    ` // 是否启用(BOOL):0-不启用;1-启用
}
