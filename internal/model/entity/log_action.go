// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// LogAction is the golang structure for table log_action.
type LogAction struct {
	LogId        int64       `json:"log_id"         orm:"log_id"         ` // 日志编号
	UserId       int64       `json:"user_id"        orm:"user_id"        ` // 用户 id
	UserAccount  string      `json:"user_account"   orm:"user_account"   ` // 用户账号
	Username     string      `json:"username"       orm:"username"       ` // 用户名
	StoreId      int64       `json:"store_id"       orm:"store_id"       ` // 店铺 id
	ActionId     string      `json:"action_id"      orm:"action_id"      ` // 行为id，如新增，编辑等
	ActionTypeId string      `json:"action_type_id" orm:"action_type_id" ` // 操作类型，订单，商品等
	Desc         string      `json:"desc"           orm:"desc"           ` // 操作描述
	RelatedId    string      `json:"related_id"     orm:"related_id"     ` // 关联id
	Ext          string      `json:"ext"            orm:"ext"            ` // 扩展内容，json 格式
	Url          string      `json:"url"            orm:"url"            ` // 请求 url
	Method       string      `json:"method"         orm:"method"         ` // 请求方法
	Request      string      `json:"request"        orm:"request"        ` // 请求内容
	Response     string      `json:"response"       orm:"response"       ` // 响应内容
	Ip           string      `json:"ip"             orm:"ip"             ` // 操作 IP
	Result       bool        `json:"result"         orm:"result"         ` // 操作结果，是否成功
	TraceId      string      `json:"trace_id"       orm:"trace_id"       ` // 跟踪 id
	ActionTime   *gtime.Time `json:"action_time"    orm:"action_time"    ` // 记录时间
	CreatedAt    *gtime.Time `json:"created_at"     orm:"created_at"     ` // 创建时间
	UpdatedAt    *gtime.Time `json:"updated_at"     orm:"updated_at"     ` // 更新时间
}
