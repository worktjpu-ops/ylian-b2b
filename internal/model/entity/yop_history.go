// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// YopHistory is the golang structure for table yop_history.
type YopHistory struct {
	Pid       int64       `json:"pid"        orm:"pid"        ` // 自增 id
	TraceId   string      `json:"trace_id"   orm:"trace_id"   ` // 请求 id
	Method    string      `json:"method"     orm:"method"     ` // 请求方法
	Url       string      `json:"url"        orm:"url"        ` // 请求 url
	ReqBody   string      `json:"req_body"   orm:"req_body"   ` // 请求 body
	ResBody   string      `json:"res_body"   orm:"res_body"   ` // 响应 body
	CallType  string      `json:"call_type"  orm:"call_type"  ` // 请求类型，request、notify
	CreatedAt *gtime.Time `json:"created_at" orm:"created_at" ` // 创建时间
	UpdatedAt *gtime.Time `json:"updated_at" orm:"updated_at" ` //
}
