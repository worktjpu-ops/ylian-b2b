// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// ActivityBase is the golang structure for table activity_base.
type ActivityBase struct {
	ActId              int64       `json:"act_id"               orm:"act_id"               ` // 权益卡编号
	StoreId            int64       `json:"store_id"             orm:"store_id"             ` // 发放人店铺编号
	UserId             int64       `json:"user_id"              orm:"user_id"              ` // 发放人
	ActName            string      `json:"act_name"             orm:"act_name"             ` // 活动名称
	ActState           int         `json:"act_state"            orm:"act_state"            ` // 活动状态(ENUM):1-正常;2-已结束;3-管理员关闭;4-商家关闭
	ActTypeId          []int       `json:"act_type_id"          orm:"act_type_id"          ` // 权益类型: 1001 会员价；1002 打折；1003 包邮
	ActRule            string      `json:"act_rule"             orm:"act_rule"             ` // 活动规则(JSON):不检索
	ActValidityType    string      `json:"act_validity_type"    orm:"act_validity_type"    ` // 卡有效期类型: Forever 永久有效；WithInDate 限期天内有效；WithInPeriod 限期时间段内有效；
	ActValidityRule    string      `json:"act_validity_rule"    orm:"act_validity_rule"    ` // 卡有效期规则
	ActStartAt         *gtime.Time `json:"act_start_at"         orm:"act_start_at"         ` // 活动开始时间，用于检索
	ActEndAt           *gtime.Time `json:"act_end_at"           orm:"act_end_at"           ` // 活动结束时间，用于检索
	ActReceiveType     string      `json:"act_receive_type"     orm:"act_receive_type"     ` // 领取类型：GetIt 直接领取；Pay 付费领取；Condition 满足条件领取
	ActReceiveRule     string      `json:"act_receive_rule"     orm:"act_receive_rule"     ` // 领取规则：{}
	ActReceiveLimit    int         `json:"act_receive_limit"    orm:"act_receive_limit"    ` // 领取限制，用于检索：-1 不限次数，>0 限制次数
	ActOverdueDisposal string      `json:"act_overdue_disposal" orm:"act_overdue_disposal" ` // 过期处置：NoEnjoy 无法享受该权益卡；
	ActBackColor       string      `json:"act_back_color"       orm:"act_back_color"       ` // 活动背景色
	ActBackImage       string      `json:"act_back_image"       orm:"act_back_image"       ` // 活动背图片
	ActRemark          string      `json:"act_remark"           orm:"act_remark"           ` // 活动须知
	ActSetting         string      `json:"act_setting"          orm:"act_setting"          ` // 激活设置
	ActProtocolConfirm bool        `json:"act_protocol_confirm" orm:"act_protocol_confirm" ` // 协议确认
	CustomSrvPhone     string      `json:"custom_srv_phone"     orm:"custom_srv_phone"     ` // 客服电话
	CreatedAt          *gtime.Time `json:"created_at"           orm:"created_at"           ` //
	UpdatedAt          *gtime.Time `json:"updated_at"           orm:"updated_at"           ` //
}
