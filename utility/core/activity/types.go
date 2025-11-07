package activity

import "github.com/gogf/gf/v2/frame/g"

// FyKeyVal 结构体
type FyKeyVal struct {
	Key   string `json:"key"`
	Value *g.Var `json:"value"`
}

// ActRuleIVo 活动规则结构体
type ActRuleIVo struct {
	ActType int        `json:"act_type" v:"required"` // 权益类型: 1001 会员价；1002 打折；1003 包邮
	Rule    []FyKeyVal `json:"rule"`
}
type ActRuleVo []*ActRuleIVo

// ActValidityRuleVo 卡有效期规则
type ActValidityRuleVo struct {
	ActValidityType string     `json:"act_validity_type" v:"required"` // 卡有效期类型: Forever 永久有效；WithInDate 限期天内有效；WithInPeriod 限期时间段内有效；
	Rule            []FyKeyVal `json:"rule"`
}

// ActReceiveRuleVo 领取规则
type ActReceiveRuleVo struct {
	ActReceiveType string     `json:"act_receive_type"  v:"required"` // 领取类型：GetIt 直接领取；Pay 付费领取；Condition 满足条件领取
	Rule           []FyKeyVal `json:"rule"`
}

// ActSettingVo 激活设置
type ActSettingVo struct {
	IsVerifyPhone bool       `json:"is_verify_phone"`
	IsPerfectInfo bool       `json:"is_perfect_info"`
	Rule          []FyKeyVal `json:"rule"`
}

func Get(rule []FyKeyVal, key string) *g.Var {
	for i := range rule {
		if rule[i].Key == key {
			return rule[i].Value
		}
	}
	return nil
}
