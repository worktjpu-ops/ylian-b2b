package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// UserInfo is the golang structure for table user_info.
type UserInfo struct {
	UserId               uint        `json:"user_id"                `   // 用户编号
	UserAccount          string      `json:"user_account"           `   // 用户账号
	UserNickname         string      `json:"user_nickname"          `   // 用户昵称
	UserAvatar           string      `json:"user_avatar"            `   // 用户头像
	UserState            uint        `json:"user_state"             `   // 状态(ENUM):0-锁定;1-已激活;2-未激活;
	UserMobile           string      `json:"user_mobile"            `   // 手机号码(mobile)
	UserIntl             string      `json:"user_intl"              `   // 国家编码
	UserGender           uint        `json:"user_gender"            `   // 性别(ENUM):0-保密;1-男;  2-女;
	UserBirthday         *gtime.Time `json:"user_birthday"          `   // 生日(DATE)
	UserEmail            string      `json:"user_email"             `   // 用户邮箱(email)
	UserLevelId          uint        `json:"user_level_id"          `   // 等级编号
	UserRealname         string      `json:"user_realname"          `   // 真实姓名
	UserIdcard           string      `json:"user_idcard"            `   // 身份证
	UserIdcardImages     string      `json:"user_idcard_images"     `   // 身份证图片(DTO)
	UserIsAuthentication uint        `json:"user_is_authentication" `   // 认证状态(ENUM):0-未认证;1-待审核;2-认证通过;3-认证失败
	TagIds               string      `json:"tag_ids"                `   // 用户标签(DOT)
	UserFrom             uint        `json:"user_from"              `   // 用户来源(ENUM):2310-其它;2311-pc;2312-H5;2313-APP;2314-小程序;2315-公众号
	UserNew              bool        `json:"user_new"               `   // 新人标识(BOOL):0-不是;1-是
	UserType             string      `json:"user_type" orm:"user_type"` // 用户类型
}
