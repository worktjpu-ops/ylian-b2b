package entity

// UserDistribution is the golang structure for table user_distribution.
type UserDistribution struct {
	UserId             uint   `json:"user_id"               ` // 用户编号
	UserParentId       uint   `json:"user_parent_id"        ` // 上级用户编号
	UserPartnerId      uint   `json:"user_partner_id"       ` // 所属城市合伙人
	UserTeamCount      uint   `json:"user_team_count"       ` // 团队人数
	UserProvinceTeamId uint   `json:"user_province_team_id" ` // 所属省公司
	UserCityTeamId     uint   `json:"user_city_team_id"     ` // 所属市公司
	UserCountyTeamId   uint   `json:"user_county_team_id"   ` // 所属区公司
	RoleLevelId        uint   `json:"role_level_id"         ` // 角色等级
	UccId              uint   `json:"ucc_id"                ` // 渠道编号
	ActivityId         uint   `json:"activity_id"           ` // 活动编号
	UserTime           uint64 `json:"user_time"             ` // 注册时间
	UserFansNum        uint   `json:"user_fans_num"         ` // 粉丝数量:冗余
	UserIsSp           bool   `json:"user_is_sp"            ` // 服务商(BOOL):0-否;1-是;
	UserIsDa           uint   `json:"user_is_da"            ` // 区代理(BOOL):0-否;1-是为区Id;
	UserIsCa           uint   `json:"user_is_ca"            ` // 市代理(BOOL):0-否;1-是为市Id;
	UserIsPa           uint   `json:"user_is_pa"            ` // 省代理(BOOL):0-否;1-是为省Id;
	UserIsPt           bool   `json:"user_is_pt"            ` // 城市合伙人(BOOL):0-否;1-是;
	UserActive         bool   `json:"user_active"           ` // 是否有效(BOOL):0-未生效;1-有效
	UserVoucherIds     string `json:"user_voucher_ids"      ` // 分销优惠券
}
