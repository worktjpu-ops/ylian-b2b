// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// RechargeLevel is the golang structure of table pay_recharge_level for DAO operations like Where/Data.
type RechargeLevel struct {
	g.Meta                   `orm:"table:pay_recharge_level, do:true"`
	RechargeLevelId          interface{} // 编号
	RechargeLevelName        interface{} // 额度名称
	RechargeLevelImg         interface{} // 图片
	RechargeLevelValue       interface{} // 充值额度
	RechargeLevelGift        interface{} // 额外赠送
	RechargeLevelValidity    interface{} // 有效期:按天计算
	RechargeLevelRate        interface{} // 每日本金利息百分比
	RechargeLevelTime        *gtime.Time // 修改时间
	RechargeLevelRepeat      interface{} // 重复购买(BOOL):0-购买一次;1-不限制
	RechargeLevelDescription interface{} // 描述
	RechargeLevelDuration    interface{} // 有效时长单位为年
}
