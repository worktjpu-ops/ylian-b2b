// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// RechargeLevel is the golang structure for table recharge_level.
type RechargeLevel struct {
	RechargeLevelId          int64       `json:"recharge_level_id"          orm:"recharge_level_id"          ` // 编号
	RechargeLevelName        string      `json:"recharge_level_name"        orm:"recharge_level_name"        ` // 额度名称
	RechargeLevelImg         string      `json:"recharge_level_img"         orm:"recharge_level_img"         ` // 图片
	RechargeLevelValue       int64       `json:"recharge_level_value"       orm:"recharge_level_value"       ` // 充值额度
	RechargeLevelGift        float64     `json:"recharge_level_gift"        orm:"recharge_level_gift"        ` // 额外赠送
	RechargeLevelValidity    int64       `json:"recharge_level_validity"    orm:"recharge_level_validity"    ` // 有效期:按天计算
	RechargeLevelRate        float64     `json:"recharge_level_rate"        orm:"recharge_level_rate"        ` // 每日本金利息百分比
	RechargeLevelTime        *gtime.Time `json:"recharge_level_time"        orm:"recharge_level_time"        ` // 修改时间
	RechargeLevelRepeat      int         `json:"recharge_level_repeat"      orm:"recharge_level_repeat"      ` // 重复购买(BOOL):0-购买一次;1-不限制
	RechargeLevelDescription string      `json:"recharge_level_description" orm:"recharge_level_description" ` // 描述
	RechargeLevelDuration    float64     `json:"recharge_level_duration"    orm:"recharge_level_duration"    ` // 有效时长单位为年
}
